package auth

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/YerzhanAkhmetov/birthday/internal/constant"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/common/session"
	twofaModel "github.com/YerzhanAkhmetov/birthday/internal/domain/login2fa/model"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/user/model"
	"github.com/YerzhanAkhmetov/birthday/internal/errs"
	"github.com/YerzhanAkhmetov/birthday/internal/service/password"
	"github.com/YerzhanAkhmetov/birthday/internal/service/ratelimit"
	tgModel "github.com/YerzhanAkhmetov/birthday/internal/service/telegram/model"
	"github.com/YerzhanAkhmetov/birthday/internal/service/token"
)

// ---- подделки ----

type fakeUsers struct {
	byLogin map[string]*model.Main
	hash    string
	tg      map[int64]int64 // user → chat
	blocked []int64
	// сброс пароля (шаг 12а-1): живой код у пользователя, сколько раз вводили, что записали
	resetCode    map[int64]string
	resetTries   map[int64]int
	resetHash    map[int64]string
	resetCodeErr error
	resetSeq     int
}

func (f *fakeUsers) Get(_ context.Context, id int64, _ bool) (*model.Main, bool, error) {
	for _, u := range f.byLogin {
		if u.Id == id {
			c := *u
			return &c, true, nil
		}
	}
	return nil, false, nil
}
func (f *fakeUsers) GetAuthByLogin(_ context.Context, login string) (*model.Auth, bool, error) {
	u, ok := f.byLogin[login]
	if !ok {
		return nil, false, nil
	}
	return &model.Auth{Id: u.Id, PasswordHash: f.hash, Active: u.Active}, true, nil
}
func (f *fakeUsers) GetPasswordHash(context.Context, int64) (string, error) { return f.hash, nil }
func (f *fakeUsers) CountActiveAdmins(context.Context) (int64, error)       { return 1, nil }
func (f *fakeUsers) Create(context.Context, *model.Edit) (int64, error)     { return 0, nil }
func (f *fakeUsers) Update(context.Context, int64, *model.Edit) error       { return nil }
func (f *fakeUsers) TgChatId(_ context.Context, id int64) (int64, error)    { return f.tg[id], nil }
func (f *fakeUsers) AdminTgChatIds(context.Context) ([]int64, error)        { return []int64{900, 901}, nil }
func (f *fakeUsers) BlockTelegram(_ context.Context, id int64, _ time.Time) error {
	f.blocked = append(f.blocked, id)
	delete(f.tg, id)
	return nil
}

func (f *fakeUsers) NewPwdResetCode(_ context.Context, id int64, _ time.Time) (string, error) {
	if f.resetCodeErr != nil {
		return "", f.resetCodeErr
	}
	f.resetSeq++
	code := fmt.Sprintf("%06d", 100000+f.resetSeq)
	f.resetCode[id], f.resetTries[id] = code, 0
	return code, nil
}

// ResetPassword — как домен: 5 попыток на код, верный код гасится.
func (f *fakeUsers) ResetPassword(_ context.Context, id int64, code, passwordHash string, _ time.Time) error {
	live, ok := f.resetCode[id]
	if !ok || f.resetTries[id] >= model.PwdResetMaxAttempts {
		return model.ErrPwdResetCodeInvalid
	}
	f.resetTries[id]++
	if code != live {
		return model.ErrPwdResetCodeInvalid
	}
	delete(f.resetCode, id)
	f.resetHash[id] = passwordHash
	return nil
}

// fakeLocks — блокировка после 3 ошибок на пару (как в домене, без времени)
type fakeLocks struct {
	fails    map[string]int
	unlocked []string // ResetLogin
}

func (f *fakeLocks) LockedFor(_ context.Context, login, ip string, _ time.Time) (time.Duration, error) {
	if f.fails[login+ip] >= 3 {
		return 15 * time.Minute, nil
	}
	return 0, nil
}
func (f *fakeLocks) Fail(_ context.Context, login, ip string, _ time.Time) (time.Duration, error) {
	f.fails[login+ip]++
	if f.fails[login+ip] == 3 {
		return 15 * time.Minute, nil
	}
	return 0, nil
}
func (f *fakeLocks) Reset(_ context.Context, login, ip string) error {
	delete(f.fails, login+ip)
	return nil
}
func (f *fakeLocks) ResetLogin(_ context.Context, login string) error {
	f.unlocked = append(f.unlocked, login)
	return nil
}

type auditRec struct {
	Actor  int64
	Action string
	Target int64
}

type fakeAudit struct{ recs []auditRec }

func (f *fakeAudit) Log(_ context.Context, actor int64, action string, target int64) {
	f.recs = append(f.recs, auditRec{actor, action, target})
}

type sent struct {
	ChatId  int64
	Text    string
	Buttons []tgModel.Button
}

type fakeBot struct {
	mu      sync.Mutex
	enabled bool
	err     error
	sent    []sent
}

func (f *fakeBot) Enabled() bool { return f.enabled }
func (f *fakeBot) SendMessage(_ context.Context, chatId int64, text string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, sent{ChatId: chatId, Text: text})
	return f.err
}
func (f *fakeBot) SendButtons(_ context.Context, chatId int64, text string, b []tgModel.Button) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return 0, f.err
	}
	f.sent = append(f.sent, sent{chatId, text, b})
	return 1, nil
}

type fakeTwofa struct{ recs map[string]*twofaModel.Main }

func (f *fakeTwofa) Create(_ context.Context, userId int64, ip string, now time.Time) (string, error) {
	id := fmt.Sprintf("00000000-0000-4000-8000-%012d", len(f.recs)+1)
	f.recs[id] = &twofaModel.Main{Id: id, UserId: userId, Ip: ip, Status: twofaModel.StatusPending, ExpiresAt: now.Add(twofaModel.TTL)}
	return id, nil
}
func (f *fakeTwofa) Get(_ context.Context, id string) (*twofaModel.Main, bool, error) {
	r, ok := f.recs[id]
	if !ok {
		return nil, false, nil
	}
	c := *r
	return &c, true, nil
}
func (f *fakeTwofa) Consume(_ context.Context, id, ip string) (*twofaModel.Main, bool, error) {
	r, ok := f.recs[id]
	if !ok || r.Status != twofaModel.StatusOk || r.Ip != ip {
		return nil, false, nil
	}
	delete(f.recs, id)
	return r, true, nil
}

// ---- окружение ----

const (
	pass    = "мама-чай-2026"
	ip      = "10.0.0.5"
	adminTg = int64(555)
)

var now = time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC)

type env struct {
	uc     *Usecase
	users  *fakeUsers
	bot    *fakeBot
	twofa  *fakeTwofa
	tokens *token.Service
	locks  *fakeLocks
	audit  *fakeAudit
}

func newEnv(t *testing.T, admin2fa bool) *env {
	t.Helper()
	hash, err := password.Hash(pass)
	require.NoError(t, err)
	tokens, err := token.New("0123456789abcdef0123456789abcdef", constant.SessionTTL)
	require.NoError(t, err)
	e := &env{
		users: &fakeUsers{hash: hash, tg: map[int64]int64{1: adminTg}, byLogin: map[string]*model.Main{
			"boss": {Id: 1, Login: "boss", Role: session.RoleAdmin, Active: true, TokenVersion: 3},
			"ann":  {Id: 2, Login: "ann", Role: session.RoleEditor, Active: true},
		}},
		bot:    &fakeBot{enabled: true},
		twofa:  &fakeTwofa{recs: map[string]*twofaModel.Main{}},
		tokens: tokens,
		locks:  &fakeLocks{fails: map[string]int{}},
		audit:  &fakeAudit{},
	}
	e.users.resetCode, e.users.resetTries, e.users.resetHash = map[int64]string{}, map[int64]int{}, map[int64]string{}
	e.uc = New(Deps{
		Users: e.users, Locks: e.locks, Tokens: tokens,
		Limiter: ratelimit.New(100, time.Minute), Poll: ratelimit.New(100, time.Minute), Alerts: ratelimit.New(100, time.Hour),
		Bot: e.bot, Twofa: e.twofa, Audit: e.audit, Admin2FA: admin2fa,
		Reset: ResetLimits{
			Ip: ratelimit.New(100, time.Minute), LoginMin: ratelimit.New(100, time.Minute), LoginHour: ratelimit.New(100, time.Hour),
		},
	})
	e.uc.now = func() time.Time { return now }
	e.uc.async = func(f func()) { f() }
	return e
}

// isCode — код ошибки из errs.ErrFull (у него нет Unwrap, errors.Is не подходит).
func isCode(err error, code error) bool {
	f, ok := errs.AsErrFull(err)
	return ok && f.Err == code
}

func ctxFrom(ipAddr, device string) context.Context {
	return session.WithDevice(session.WithIP(context.Background(), ipAddr), device)
}

// ---- сценарии входа ----

func TestLogin_AdminNeedsTwoFactor(t *testing.T) {
	e := newEnv(t, true)
	res, err := e.uc.Login(ctxFrom(ip, ""), "boss", pass)
	require.NoError(t, err)

	assert.NotEmpty(t, res.TwoFactorId)
	assert.Empty(t, res.Token, "cookie не выдаём, пока не подтвердил")
	require.Len(t, e.bot.sent, 1)
	assert.Equal(t, adminTg, e.bot.sent[0].ChatId)
	assert.Equal(t, fmt.Sprintf(TextTwofaAsk, "boss", ip), e.bot.sent[0].Text)
	assert.Equal(t, []tgModel.Button{
		{Text: TextBtnOk, Data: twofaModel.CallbackData(res.TwoFactorId, true)},
		{Text: TextBtnNo, Data: twofaModel.CallbackData(res.TwoFactorId, false)},
	}, e.bot.sent[0].Buttons)
}

func TestLogin_NoTwoFactor(t *testing.T) {
	cases := []struct {
		Name     string
		Login    string
		Admin2fa bool
		Bot      bool
		NoTg     bool
	}{
		{"не админ", "ann", true, true, false},
		{"ADMIN_2FA=false", "boss", false, true, false},
		{"бот не настроен", "boss", true, false, false},
		{"у админа нет Telegram — пускаем (баннер)", "boss", true, true, true},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			e := newEnv(t, c.Admin2fa)
			e.bot.enabled = c.Bot
			if c.NoTg {
				e.users.tg = map[int64]int64{}
			}
			res, err := e.uc.Login(ctxFrom(ip, ""), c.Login, pass)
			require.NoError(t, err)
			assert.Empty(t, res.TwoFactorId)
			assert.NotEmpty(t, res.Token)
			assert.Empty(t, e.bot.sent)
		})
	}
}

func TestLogin_TrustedDevice(t *testing.T) {
	e := newEnv(t, true)
	dev, err := e.tokens.IssueDevice(1, 3, now, constant.DeviceTTL)
	require.NoError(t, err)

	res, err := e.uc.Login(ctxFrom(ip, dev), "boss", pass)
	require.NoError(t, err)
	assert.NotEmpty(t, res.Token, "устройство подтверждено — без 2FA")
	assert.Empty(t, e.bot.sent)

	for name, bad := range map[string]func() string{
		"старая версия токенов (сменил пароль)": func() string { s, _ := e.tokens.IssueDevice(1, 2, now, constant.DeviceTTL); return s },
		"чужое устройство":                      func() string { s, _ := e.tokens.IssueDevice(2, 3, now, constant.DeviceTTL); return s },
		"сессия вместо устройства":              func() string { s, _ := e.tokens.Issue(1, 3, now); return s },
		"просрочено": func() string {
			s, _ := e.tokens.IssueDevice(1, 3, now.Add(-31*24*time.Hour), constant.DeviceTTL)
			return s
		},
	} {
		res, err = e.uc.Login(ctxFrom(ip, bad()), "boss", pass)
		require.NoError(t, err, name)
		assert.NotEmpty(t, res.TwoFactorId, name)
	}
}

func TestToken_DeviceIsNotSession(t *testing.T) {
	e := newEnv(t, true)
	dev, err := e.tokens.IssueDevice(1, 3, time.Now(), constant.DeviceTTL)
	require.NoError(t, err)
	_, _, err = e.tokens.Parse(dev)
	assert.ErrorIs(t, err, token.ErrInvalid, "cookie устройства не даёт входа")
}

func TestLogin_TelegramFailed(t *testing.T) {
	e := newEnv(t, true)
	e.bot.err = &tgModel.Error{Kind: tgModel.ErrTemporary, Desc: "timeout"}
	res, err := e.uc.Login(ctxFrom(ip, ""), "boss", pass)
	assert.Nil(t, res)
	assert.True(t, isCode(err, errs.TelegramFailed), "Telegram не ответил — не пускаем")
	assert.Empty(t, e.users.blocked)
}

func TestLogin_AdminBlockedBot(t *testing.T) {
	e := newEnv(t, true)
	e.bot.err = &tgModel.Error{Kind: tgModel.ErrForbidden, Code: 403}
	_, err := e.uc.Login(ctxFrom(ip, ""), "boss", pass)
	assert.True(t, isCode(err, errs.TelegramFailed))
	assert.Equal(t, []int64{1}, e.users.blocked, "403 — Telegram отвязан, как в рассылке")
}

// ---- опрос ----

func TestTwoFactor_Flow(t *testing.T) {
	e := newEnv(t, true)
	res, err := e.uc.Login(ctxFrom(ip, ""), "boss", pass)
	require.NoError(t, err)
	id := res.TwoFactorId

	got, err := e.uc.TwoFactor(ctxFrom(ip, ""), id)
	require.NoError(t, err)
	assert.Equal(t, TwofaPending, got.Status)

	_, err = e.uc.TwoFactor(ctxFrom("10.9.9.9", ""), id)
	assert.True(t, isCode(err, errs.ObjectNotFound), "другой IP — не найдено")

	e.twofa.recs[id].Status = twofaModel.StatusOk // админ нажал «Это я»
	got, err = e.uc.TwoFactor(ctxFrom(ip, ""), id)
	require.NoError(t, err)
	assert.Equal(t, TwofaOk, got.Status)
	assert.Equal(t, int64(1), got.User.Id)
	uid, ver, err := e.tokens.Parse(got.Token)
	require.NoError(t, err)
	assert.Equal(t, []any{int64(1), 3}, []any{uid, ver})
	uid, ver, err = e.tokens.ParseDevice(got.DeviceToken)
	require.NoError(t, err)
	assert.Equal(t, []any{int64(1), 3}, []any{uid, ver})

	_, err = e.uc.TwoFactor(ctxFrom(ip, ""), id)
	assert.True(t, isCode(err, errs.ObjectNotFound), "cookie выдаётся один раз")
}

func TestTwoFactor_DeniedAndExpired(t *testing.T) {
	e := newEnv(t, true)
	res, err := e.uc.Login(ctxFrom(ip, ""), "boss", pass)
	require.NoError(t, err)

	e.twofa.recs[res.TwoFactorId].Status = twofaModel.StatusDenied
	got, err := e.uc.TwoFactor(ctxFrom(ip, ""), res.TwoFactorId)
	require.NoError(t, err)
	assert.Equal(t, TwofaDenied, got.Status)
	assert.Empty(t, got.Token)

	res, err = e.uc.Login(ctxFrom(ip, ""), "boss", pass)
	require.NoError(t, err)
	e.uc.now = func() time.Time { return now.Add(twofaModel.TTL) }
	got, err = e.uc.TwoFactor(ctxFrom(ip, ""), res.TwoFactorId)
	require.NoError(t, err)
	assert.Equal(t, TwofaExpired, got.Status)
}

func TestTwoFactor_UnknownId(t *testing.T) {
	e := newEnv(t, true)
	for _, id := range []string{"", "garbage", "00000000-0000-4000-8000-999999999999"} {
		_, err := e.uc.TwoFactor(ctxFrom(ip, ""), id)
		assert.True(t, isCode(err, errs.ObjectNotFound), id)
	}
}

// ---- 3 неверных пароля ----

func TestLogin_LockAlertsAdmins(t *testing.T) {
	e := newEnv(t, true)
	for range 3 {
		_, _ = e.uc.Login(ctxFrom(ip, ""), "ann", "wrong-pass")
	}
	assert.Equal(t, []sent{
		{ChatId: 900, Text: fmt.Sprintf(TextLockAlert, "ann", 15, ip)},
		{ChatId: 901, Text: fmt.Sprintf(TextLockAlert, "ann", 15, ip)},
	}, e.bot.sent, "одно сообщение каждому админу")

	_, err := e.uc.Login(ctxFrom(ip, ""), "ann", "wrong-pass")
	assert.True(t, isCode(err, errs.TooManyAttempts))
	assert.Len(t, e.bot.sent, 2, "пока закрыто — повторно не пишем")
	f, _ := errs.AsErrFull(err)
	assert.Contains(t, f.Desc, "Обратитесь к администратору")
}

func TestLogin_LockUnknownLoginNoAlert(t *testing.T) {
	e := newEnv(t, true)
	for range 3 {
		_, _ = e.uc.Login(ctxFrom(ip, ""), "ghost", "wrong-pass")
	}
	assert.Empty(t, e.bot.sent, "несуществующий логин — только WARN в лог")
}
