package service

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	chatModel "github.com/YerzhanAkhmetov/birthday/internal/domain/chat/model"
	contactModel "github.com/YerzhanAkhmetov/birthday/internal/domain/contact/model"
	dmModel "github.com/YerzhanAkhmetov/birthday/internal/domain/dmlog/model"
	notifModel "github.com/YerzhanAkhmetov/birthday/internal/domain/notification/model"
	personModel "github.com/YerzhanAkhmetov/birthday/internal/domain/person/model"
	templateModel "github.com/YerzhanAkhmetov/birthday/internal/domain/template/model"
	userModel "github.com/YerzhanAkhmetov/birthday/internal/domain/user/model"
	"github.com/YerzhanAkhmetov/birthday/internal/service/greeting"
	tgModel "github.com/YerzhanAkhmetov/birthday/internal/service/telegram/model"
)

// ---- подделки зависимостей (руками) ----

// fakeChats — chatI
type fakeChats struct {
	items  []*chatModel.Main
	sent   map[int64]time.Time
	errors map[int64]string
}

func (f *fakeChats) List(context.Context, *chatModel.ListReq) ([]*chatModel.Main, int64, error) {
	// как БД: каждый тик — свежие копии (статус ошибки читается из «базы»)
	out := make([]*chatModel.Main, 0, len(f.items))
	for _, c := range f.items {
		cp := *c
		out = append(out, &cp)
	}
	return out, int64(len(out)), nil
}
func (f *fakeChats) MarkSent(_ context.Context, id int64, at time.Time) error {
	f.sent[id] = at
	delete(f.errors, id)
	for _, c := range f.items {
		if c.Id == id {
			c.LastError, c.LastErrorAt, c.LastSentAt = "", time.Time{}, at
		}
	}
	return nil
}
func (f *fakeChats) MarkError(_ context.Context, id int64, msg string, at time.Time) error {
	f.errors[id] = msg
	for _, c := range f.items {
		if c.Id == id {
			c.LastError, c.LastErrorAt = msg, at
		}
	}
	return nil
}

// fakePersons — personI
type fakePersons struct{ items []*personModel.Main }

func (f *fakePersons) List(_ context.Context, pars *personModel.ListReq) ([]*personModel.Main, int64, error) {
	if pars.Ids == nil { // без фильтра — все (личка «Родные»)
		return f.items, int64(len(f.items)), nil
	}
	var out []*personModel.Main
	for _, p := range f.items {
		for _, id := range *pars.Ids {
			if p.Id == id {
				out = append(out, p)
			}
		}
	}
	return out, int64(len(out)), nil
}

// fakeTemplates — templateI
type fakeTemplates struct{ items map[int64]*templateModel.Main }

func (f *fakeTemplates) Get(_ context.Context, id int64, _ bool) (*templateModel.Main, bool, error) {
	t, ok := f.items[id]
	return t, ok, nil
}

// fakeNotifs — notificationI: журнал в памяти с той же логикой Claim, что в SQL
type fakeNotifs struct {
	mu     sync.Mutex
	logs   map[notifModel.Key]*notifModel.Log
	locked bool
	now    func() time.Time
}

func (f *fakeNotifs) TryLock(context.Context) (func(), bool, error) {
	if f.locked {
		return nil, false, nil
	}
	return func() {}, true, nil
}
func (f *fakeNotifs) Get(_ context.Context, k notifModel.Key) (*notifModel.Log, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	l, ok := f.logs[k]
	if !ok {
		return nil, false, nil
	}
	cp := *l
	return &cp, true, nil
}
func (f *fakeNotifs) Claim(_ context.Context, k notifModel.Key, prev int) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	l, ok := f.logs[k]
	if prev == 0 {
		if ok {
			return false, nil
		}
		f.logs[k] = &notifModel.Log{Key: k, Status: notifModel.StatusFailed, Attempts: 1, CreatedAt: f.now()}
		return true, nil
	}
	if !ok || l.Status != notifModel.StatusFailed || l.Attempts != prev {
		return false, nil
	}
	l.Attempts++
	return true, nil
}
func (f *fakeNotifs) MarkSent(_ context.Context, k notifModel.Key, _ time.Time) error {
	f.logs[k].Status = notifModel.StatusSent
	return nil
}
func (f *fakeNotifs) GiveUp(_ context.Context, k notifModel.Key) error {
	f.logs[k].Attempts = max(f.logs[k].Attempts, notifModel.MaxAttempts)
	return nil
}

// fakeUsers — userI
type fakeUsers struct {
	admins  []int64
	dm      []*userModel.DmUser
	blocked map[int64]time.Time
}

func (f *fakeUsers) AdminTgChatIds(context.Context) ([]int64, error) { return f.admins, nil }
func (f *fakeUsers) DmUsers(context.Context) ([]*userModel.DmUser, error) {
	// как БД: только с привязанным Telegram, свежие копии
	var out []*userModel.DmUser
	for _, u := range f.dm {
		if _, ok := f.blocked[u.Id]; !ok {
			cp := *u
			out = append(out, &cp)
		}
	}
	return out, nil
}
func (f *fakeUsers) BlockTelegram(_ context.Context, id int64, at time.Time) error {
	if f.blocked == nil {
		f.blocked = map[int64]time.Time{}
	}
	f.blocked[id] = at
	return nil
}
func (f *fakeUsers) MarkDmError(_ context.Context, id int64, at time.Time) error {
	for _, u := range f.dm {
		if u.Id == id {
			u.DmErrorAt = at
		}
	}
	return nil
}

// fakeContacts — contactI: только записи владельца
type fakeContacts struct{ items []*contactModel.Main }

func (f *fakeContacts) List(_ context.Context, pars *contactModel.ListReq) ([]*contactModel.Main, int64, error) {
	var out []*contactModel.Main
	for _, c := range f.items {
		if c.OwnerUserId == pars.OwnerUserId {
			out = append(out, c)
		}
	}
	return out, int64(len(out)), nil
}

// fakeDms — dmLogI: та же логика, что fakeNotifs
type fakeDms struct {
	logs map[dmModel.Key]*dmModel.Log
	now  func() time.Time
}

func (f *fakeDms) Get(_ context.Context, k dmModel.Key) (*dmModel.Log, bool, error) {
	l, ok := f.logs[k]
	if !ok {
		return nil, false, nil
	}
	cp := *l
	return &cp, true, nil
}
func (f *fakeDms) Claim(_ context.Context, k dmModel.Key, prev int) (bool, error) {
	l, ok := f.logs[k]
	if prev == 0 {
		if ok {
			return false, nil
		}
		f.logs[k] = &dmModel.Log{Key: k, Status: dmModel.StatusFailed, Attempts: 1, CreatedAt: f.now()}
		return true, nil
	}
	if !ok || l.Status != dmModel.StatusFailed || l.Attempts != prev {
		return false, nil
	}
	l.Attempts++
	return true, nil
}
func (f *fakeDms) MarkSent(_ context.Context, k dmModel.Key, _ time.Time) error {
	f.logs[k].Status = dmModel.StatusSent
	return nil
}
func (f *fakeDms) GiveUp(_ context.Context, k dmModel.Key) error {
	f.logs[k].Attempts = max(f.logs[k].Attempts, dmModel.MaxAttempts)
	return nil
}

// fakeBot — botI: в группу отвечает по очереди из replies (nil — успех), дальше — успех; админам — успех.
// В личку пользователя userTg — по очереди из dmReplies.
type fakeBot struct {
	enabled   bool
	replies   []error
	dmReplies []error
	sent      []sentMsg
}

type sentMsg struct {
	ChatId int64
	Text   string
}

func (f *fakeBot) Enabled() bool { return f.enabled }
func (f *fakeBot) SendMessage(_ context.Context, chatId int64, text string) error {
	f.sent = append(f.sent, sentMsg{chatId, text})
	if chatId == userTg && len(f.dmReplies) > 0 {
		err := f.dmReplies[0]
		f.dmReplies = f.dmReplies[1:]
		return err
	}
	if chatId != groupId || len(f.replies) == 0 {
		return nil
	}
	err := f.replies[0]
	f.replies = f.replies[1:]
	return err
}

// ---- обвязка ----

const (
	groupId = -1001
	adminTg = 777
	userTg  = 555
)

type env struct {
	svc      *Service
	chats    *fakeChats
	notifs   *fakeNotifs
	users    *fakeUsers
	contacts *fakeContacts
	bot      *fakeBot
	now      time.Time
}

func newEnv(t *testing.T, replies ...error) *env {
	t.Helper()
	e := &env{now: time.Date(2026, 3, 21, 9, 0, 0, 0, time.UTC)}
	e.chats = &fakeChats{
		items: []*chatModel.Main{{Id: 1, Name: "Семья", ExternalId: groupId, NotifyTime: "09:00", DaysBefore: 3,
			TemplateDayId: 10, TemplateBeforeId: 11, RecipientIds: []int64{1, 2}}},
		sent: map[int64]time.Time{}, errors: map[int64]string{},
	}
	e.notifs = &fakeNotifs{logs: map[notifModel.Key]*notifModel.Log{}, now: func() time.Time { return e.now }}
	e.bot = &fakeBot{enabled: true, replies: replies}
	e.users = &fakeUsers{admins: []int64{adminTg}}
	e.contacts = &fakeContacts{}
	dms := &fakeDms{logs: map[dmModel.Key]*dmModel.Log{}, now: func() time.Time { return e.now }}
	e.svc = New(e.chats,
		&fakePersons{items: []*personModel.Main{
			{Id: 1, LastName: "Байсеитова", FirstName: "Куляш", BirthDate: greeting.Date(1974, 3, 21), BirthYearKnown: true},
			{Id: 2, LastName: "Иванов", FirstName: "Пётр", BirthDate: greeting.Date(2000, 3, 24)},
		}},
		e.contacts,
		&fakeTemplates{items: map[int64]*templateModel.Main{
			10: {Id: 10, Kind: "day", Text: "🎉 {фио} — {возраст}"},
			11: {Id: 11, Kind: "before", Text: "⏰ Через {дней}: {фио} — {возраст} ({дата})"},
		}},
		e.notifs, dms, e.users, e.bot, time.UTC)
	e.svc.now = func() time.Time { return e.now }
	return e
}

func (e *env) tick(t *testing.T) {
	t.Helper()
	require.NoError(t, e.svc.Tick(context.Background()))
}

func (e *env) texts(chatId int64) []string {
	var out []string
	for _, m := range e.bot.sent {
		if m.ChatId == chatId {
			out = append(out, m.Text)
		}
	}
	return out
}

var (
	errTemp      = &tgModel.Error{Kind: tgModel.ErrTemporary, Desc: "timeout"}
	errForbidden = &tgModel.Error{Kind: tgModel.ErrForbidden, Code: 403, Desc: "bot was kicked"}
)

// ---- сценарии ----

func TestTick_SendsDayAndBefore(t *testing.T) {
	e := newEnv(t)
	e.tick(t)
	assert.Equal(t, []string{
		"🎉 Байсеитова Куляш — 52 года",
		"⏰ Через 3 дня: Иванов Пётр (24 марта)", // год неизвестен — возраст и « — » убраны
	}, e.texts(groupId))
	assert.Empty(t, e.texts(adminTg))
	assert.Contains(t, e.chats.sent, int64(1))

	// повторный тик в тот же день — ничего не шлём (журнал)
	e.now = e.now.Add(time.Hour)
	e.tick(t)
	assert.Len(t, e.texts(groupId), 2)
}

func TestTick_TimeWindow(t *testing.T) {
	cases := []struct {
		Name string
		At   time.Time
		Sent int
	}{
		{"08:59 — рано", time.Date(2026, 3, 21, 8, 59, 0, 0, time.UTC), 0},
		{"15:00 — досылка", time.Date(2026, 3, 21, 15, 0, 0, 0, time.UTC), 2},
		{"22:00 — поздно", time.Date(2026, 3, 21, 22, 0, 0, 0, time.UTC), 0},
		{"завтра — вчерашнее не досылаем", time.Date(2026, 3, 22, 9, 0, 0, 0, time.UTC), 0},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			e := newEnv(t)
			e.now = c.At
			e.tick(t)
			assert.Len(t, e.texts(groupId), c.Sent)
		})
	}
}

func TestTick_RetryThenSuccess(t *testing.T) {
	e := newEnv(t, errTemp) // первое сообщение (Куляш) — ошибка сети
	e.tick(t)
	assert.Len(t, e.texts(groupId), 2, "1 неудачная + 1 удачная (Пётр)")
	assert.Empty(t, e.chats.errors, "после 1-й неудачи ошибку на карточку не пишем")

	e.now = e.now.Add(5 * time.Minute)
	e.tick(t)
	assert.Len(t, e.texts(groupId), 2, "через 5 минут рано повторять")

	e.now = e.now.Add(5 * time.Minute) // 10 минут от первой попытки
	e.tick(t)
	require.Len(t, e.texts(groupId), 3)
	assert.Equal(t, "🎉 Байсеитова Куляш — 52 года", e.texts(groupId)[2])
	assert.Empty(t, e.texts(adminTg))
}

func TestTick_ThreeFailuresAlertAdminOnce(t *testing.T) {
	e := newEnv(t, errTemp, errTemp, errTemp, errTemp, errTemp, errTemp) // всё падает
	for _, add := range []time.Duration{0, 10 * time.Minute, 30 * time.Minute, 30 * time.Minute} {
		e.now = e.now.Add(add)
		e.tick(t)
	}
	assert.Len(t, e.texts(groupId), 6, "по 3 попытки на каждого из двух, 4-й тик — ничего")
	assert.Equal(t, "Telegram не отвечает — попробуем ещё раз позже", e.chats.errors[1])
	assert.Equal(t, []string{"⚠️ Не удалось отправить поздравление в чат «Семья»: Telegram не отвечает — попробуем ещё раз позже."},
		e.texts(adminTg), "два сбоя в одном чате за день — одно сообщение админу")
}

func TestTick_PermanentErrorNoRetry(t *testing.T) {
	e := newEnv(t, errForbidden, errForbidden)
	e.tick(t)
	assert.Len(t, e.texts(groupId), 2)
	assert.Contains(t, e.chats.errors[1], "Бот не в группе")
	assert.Len(t, e.texts(adminTg), 1)

	e.now = e.now.Add(time.Hour) // 403 не повторяем
	e.tick(t)
	assert.Len(t, e.texts(groupId), 2)
	assert.Len(t, e.texts(adminTg), 1)
}

func TestTick_ErrorEarlierTodayNoSecondAlert(t *testing.T) {
	e := newEnv(t, errForbidden, errForbidden)
	e.chats.items[0].LastError = "старая"
	e.chats.items[0].LastErrorAt = e.now.Add(-time.Hour) // сегодня уже сообщали
	e.tick(t)
	assert.Empty(t, e.texts(adminTg))

	e2 := newEnv(t, errForbidden, errForbidden)
	e2.chats.items[0].LastErrorAt = e2.now.Add(-24 * time.Hour) // вчера — сегодня снова сообщаем
	e2.tick(t)
	assert.Len(t, e2.texts(adminTg), 1)
}

func TestTick_SuccessClearsError(t *testing.T) {
	e := newEnv(t)
	e.chats.errors[1] = "старая ошибка"
	e.tick(t)
	assert.Empty(t, e.chats.errors)
}

func TestTick_RateLimitShortWait(t *testing.T) {
	e := newEnv(t, &tgModel.Error{Kind: tgModel.ErrRateLimited, Code: 429, RetryAfter: 10 * time.Millisecond})
	e.tick(t)
	assert.Len(t, e.texts(groupId), 3, "429 → короткая пауза и повтор тут же, потом второе сообщение")
	assert.Empty(t, e.chats.errors)
}

func TestTick_LockBusy(t *testing.T) {
	e := newEnv(t)
	e.notifs.locked = true // рассылает другой процесс
	e.tick(t)
	assert.Empty(t, e.bot.sent)
}

func TestTick_TemplateMissing(t *testing.T) {
	e := newEnv(t)
	e.chats.items[0].TemplateDayId = 999
	e.tick(t)
	assert.Equal(t, []string{"⏰ Через 3 дня: Иванов Пётр (24 марта)"}, e.texts(groupId), "без шаблона — пропуск, остальное идёт")
}

func TestTick_NoAdminsWithTelegram(t *testing.T) {
	e := newEnv(t, errForbidden, errForbidden)
	e.svc.users = &fakeUsers{}
	e.tick(t)
	assert.Contains(t, e.chats.errors[1], "Бот не в группе")
	assert.Empty(t, e.texts(adminTg))
}

func TestRun_BotDisabledReturns(t *testing.T) {
	e := newEnv(t)
	e.bot.enabled = false
	done := make(chan struct{})
	go func() { e.svc.Run(context.Background()); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Run без токена должен сразу выйти")
	}
}

func TestRun_StopsOnCancel(t *testing.T) {
	e := newEnv(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { e.svc.Run(ctx); close(done) }()
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run должен остановиться по отмене ctx")
	}
}
