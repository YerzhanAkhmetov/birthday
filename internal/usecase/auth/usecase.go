// Package auth — вход, проверка сессии, смена своего пароля (решение 26).
package auth

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/YerzhanAkhmetov/birthday/internal/domain/common/session"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/user/model"
	"github.com/YerzhanAkhmetov/birthday/internal/errs"
	"github.com/YerzhanAkhmetov/birthday/internal/service/password"
	"github.com/YerzhanAkhmetov/birthday/internal/util"
)

const (
	maxLoginLen  = 64 // в login_lock пишем не длиннее
	ipLimit      = 10 // попыток входа в минуту с одного IP (на любые логины)
	ipLimitEvery = time.Minute
)

// LoginRe — тот же формат, что CHECK в миграции.
var LoginRe = regexp.MustCompile(`^[a-z0-9_.-]{3,32}$`)

type Usecase struct {
	users    UserServiceI
	locks    LockServiceI
	tokens   TokenI
	limiter  LimiterI // попытки входа с IP
	poll     LimiterI // опрос ожидания 2FA с IP
	alerts   LimiterI // сообщения админам о блокировках (защита от спама с ботнета)
	bot      BotI
	twofa    TwofaServiceI
	audit    AuditI
	reset    ResetLimits
	admin2fa bool
	now      func() time.Time
	async    func(f func()) // в фоне (тесты подменяют на синхронный вызов)
}

// Deps — зависимости входа. Admin2FA — env ADMIN_2FA.
type Deps struct {
	Users    UserServiceI
	Locks    LockServiceI
	Tokens   TokenI
	Limiter  LimiterI
	Poll     LimiterI
	Alerts   LimiterI
	Bot      BotI
	Twofa    TwofaServiceI
	Audit    AuditI
	Reset    ResetLimits
	Admin2FA bool
}

// ResetLimits — лимиты «Забыли пароль?» (шаг 12а-1): с IP (запрос и ввод кода), на логин в минуту и в час.
type ResetLimits struct {
	Ip        LimiterI
	LoginMin  LimiterI
	LoginHour LimiterI
}

func New(d Deps) *Usecase {
	return &Usecase{
		users: d.Users, locks: d.Locks, tokens: d.Tokens, limiter: d.Limiter, poll: d.Poll, alerts: d.Alerts,
		bot: d.Bot, twofa: d.Twofa, audit: d.Audit, reset: d.Reset, admin2fa: d.Admin2FA,
		now: time.Now, async: func(f func()) { go f() },
	}
}

// TwoFactorOn — 2FA админов работает (env + бот): админ без Telegram видит баннер.
func (u *Usecase) TwoFactorOn() bool {
	return u.admin2fa && u.bot.Enabled()
}

// BotEnabled — бот настроен: фронт включает кнопки «Тест» и «Подключить Telegram».
func (u *Usecase) BotEnabled() bool {
	return u.bot.Enabled()
}

// NormalizeLogin — нижний регистр, без пробелов по краям.
func NormalizeLogin(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// LoginResult — вход: либо пользователь + токен, либо (админ на новом устройстве) только TwoFactorId.
type LoginResult struct {
	User        *model.Main
	Token       string
	TwoFactorId string
}

// Login — пароль верный → пользователь и новый токен; админ на новом устройстве → ждём «Это я» в Telegram.
// Ошибка неверного пароля всегда одна: «Неверный логин или пароль».
func (u *Usecase) Login(ctx context.Context, login, pass string) (*LoginResult, error) {
	login = NormalizeLogin(login)
	if len([]rune(login)) > maxLoginLen {
		login = string([]rune(login)[:maxLoginLen])
	}
	f := util.Fields{}
	if login == "" {
		f["login"] = util.FieldRequired
	}
	if pass == "" {
		f["password"] = util.FieldRequired
	}
	if err := f.Err("Введите логин и пароль"); err != nil {
		return nil, err
	}

	ip := clientIP(ctx)
	now := u.now()

	if !u.limiter.Allow("ip:"+ip, now) {
		return nil, tooMany(ipLimitEvery)
	}
	wait, err := u.locks.LockedFor(ctx, login, ip, now)
	if err != nil {
		return nil, fmt.Errorf("locks.LockedFor: %w", err)
	}
	if wait > 0 {
		return nil, tooMany(wait)
	}

	auth, found, err := u.users.GetAuthByLogin(ctx, login)
	if err != nil {
		return nil, fmt.Errorf("users.GetAuthByLogin: %w", err)
	}
	hash := ""
	if found {
		hash = auth.PasswordHash
	}
	// bcrypt считаем всегда (и для несуществующего логина) — по времени не понять, есть ли логин
	ok := password.Verify(hash, pass) && found && auth.Active
	if !ok {
		locked, err := u.locks.Fail(ctx, login, ip, now)
		if err != nil {
			return nil, fmt.Errorf("locks.Fail: %w", err)
		}
		if locked > 0 {
			slog.Warn("login locked", "ip", ip, "user_id", userIdOrZero(found, auth))
			if found {
				// несуществующий логин — только WARN, иначе боты заспамят админов (решение 28)
				u.alertLocked(login, ip, locked)
			}
			return nil, tooMany(locked)
		}
		return nil, errs.ErrFull{Err: errs.InvalidCredentials, Desc: "Неверный логин или пароль"}
	}

	if err = u.locks.Reset(ctx, login, ip); err != nil {
		return nil, fmt.Errorf("locks.Reset: %w", err)
	}

	user, _, err := u.users.Get(ctx, auth.Id, true)
	if err != nil {
		return nil, fmt.Errorf("users.Get: %w", err)
	}
	twofaId, err := u.startTwoFactor(ctx, user, ip, now)
	if err != nil {
		return nil, err
	}
	if twofaId != "" {
		return &LoginResult{TwoFactorId: twofaId}, nil
	}
	tok, err := u.tokens.Issue(user.Id, user.TokenVersion, now)
	if err != nil {
		return nil, fmt.Errorf("tokens.Issue: %w", err)
	}
	slog.Info("login ok", "user_id", user.Id)
	return &LoginResult{User: user, Token: tok}, nil
}

// Authenticate — токен из cookie → пользователь. Каждый запрос: подпись, срок, пользователь есть,
// вход разрешён, версия токена совпадает (смена пароля / «выйти везде» → старые токены не работают).
func (u *Usecase) Authenticate(ctx context.Context, tok string) (*session.User, error) {
	if tok == "" {
		return nil, errs.NotAuthorized
	}
	id, ver, err := u.tokens.Parse(tok)
	if err != nil {
		return nil, errs.NotAuthorized
	}
	user, found, err := u.users.Get(ctx, id, false)
	if err != nil {
		return nil, fmt.Errorf("users.Get: %w", err)
	}
	if !found || !user.Active || user.TokenVersion != ver {
		return nil, errs.NotAuthorized
	}
	return &session.User{
		Id:                 user.Id,
		Login:              user.Login,
		Role:               user.Role,
		MustChangePassword: user.MustChangePassword,
		TokenVersion:       user.TokenVersion,
	}, nil
}

func (u *Usecase) Me(ctx context.Context) (*model.Main, error) {
	me, err := session.Require(ctx, session.RoleViewer)
	if err != nil {
		return nil, err
	}
	user, _, err := u.users.Get(ctx, me.Id, true)
	if err != nil {
		return nil, fmt.Errorf("users.Get: %w", err)
	}
	return user, nil
}

// ChangePassword — свой пароль: нужен текущий. Старые токены (другие устройства) перестают работать,
// этому устройству — новый токен.
func (u *Usecase) ChangePassword(ctx context.Context, current, next string) (string, error) {
	me, err := session.Require(ctx, session.RoleViewer)
	if err != nil {
		return "", err
	}
	now := u.now()
	// укравший сессию не должен перебирать текущий пароль без ограничений
	if !u.limiter.Allow("pw:"+strconv.FormatInt(me.Id, 10), now) {
		return "", tooMany(ipLimitEvery)
	}

	hash, err := u.users.GetPasswordHash(ctx, me.Id)
	if err != nil {
		return "", fmt.Errorf("users.GetPasswordHash: %w", err)
	}
	f := util.Fields{}
	if current == "" {
		f["current_password"] = util.FieldRequired
	} else if !password.Verify(hash, current) {
		f["current_password"] = util.FieldInvalid
	}
	if code := password.Check(next, me.Login); code != "" {
		f["new_password"] = code
	} else if next == current {
		f["new_password"] = "same_as_old"
	}
	if err = f.Err("Проверьте пароль"); err != nil {
		return "", err
	}

	newHash, err := password.Hash(next)
	if err != nil {
		return "", fmt.Errorf("password.Hash: %w", err)
	}
	if err = u.users.Update(ctx, me.Id, &model.Edit{
		PasswordHash:       &newHash,
		MustChangePassword: new(false),
		BumpTokenVersion:   true,
	}); err != nil {
		return "", fmt.Errorf("users.Update: %w", err)
	}
	tok, err := u.tokens.Issue(me.Id, me.TokenVersion+1, now)
	if err != nil {
		return "", fmt.Errorf("tokens.Issue: %w", err)
	}
	slog.Info("password changed", "user_id", me.Id)
	return tok, nil
}

// LogoutAll — «Выйти на всех устройствах»: все токены пользователя перестают работать.
func (u *Usecase) LogoutAll(ctx context.Context) error {
	me, err := session.Require(ctx, session.RoleViewer)
	if err != nil {
		return err
	}
	if err = u.users.Update(ctx, me.Id, &model.Edit{BumpTokenVersion: true}); err != nil {
		return fmt.Errorf("users.Update: %w", err)
	}
	return nil
}

// EnsureFirstAdmin — при старте: нет ни одного активного админа → создаём из env (раунд 5, п.6).
// Пароль из env временный: после входа попросит сменить.
func (u *Usecase) EnsureFirstAdmin(ctx context.Context, login, pass string) error {
	n, err := u.users.CountActiveAdmins(ctx)
	if err != nil {
		return fmt.Errorf("users.CountActiveAdmins: %w", err)
	}
	if n > 0 {
		return nil
	}
	login = NormalizeLogin(login)
	if !LoginRe.MatchString(login) {
		return fmt.Errorf("нет ни одного админа: задайте ADMIN_LOGIN (латиница, цифры, _ . -, 3–32 символа)")
	}
	if code := password.Check(pass, ""); code == password.FieldTooShort || code == password.FieldTooLong {
		return fmt.Errorf("нет ни одного админа: ADMIN_PASSWORD — от %d символов", password.MinRunes)
	}
	hash, err := password.Hash(pass)
	if err != nil {
		return fmt.Errorf("password.Hash: %w", err)
	}
	if _, err = u.users.Create(ctx, &model.Edit{
		DisplayName:        new("Администратор"),
		Login:              &login,
		PasswordHash:       &hash,
		MustChangePassword: new(true),
		Role:               new(session.RoleAdmin),
		Active:             new(true),
	}); err != nil {
		return fmt.Errorf("users.Create (логин %q занят не-админом?): %w", login, err)
	}
	slog.Info("first admin created from env", "login", login)
	return nil
}

// tooMany — 429 + через сколько минут пробовать (в полях — для фронта).
func tooMany(wait time.Duration) error {
	// округляем до ближайшей минуты (15 мин 0.2 с → «15», а не «16»), но не меньше 1
	mins := max(int(math.Round(wait.Minutes())), 1)
	return errs.ErrFull{
		Err:    errs.TooManyAttempts,
		Desc:   fmt.Sprintf("Слишком много попыток, попробуйте через %d мин. Обратитесь к администратору.", mins),
		Fields: map[string]string{"retry_after_min": strconv.Itoa(mins)},
	}
}

// clientIP — IP из контекста; мусор → 0.0.0.0 (колонка inet).
func clientIP(ctx context.Context) string {
	ip, err := netip.ParseAddr(session.IP(ctx))
	if err != nil {
		return "0.0.0.0"
	}
	return ip.Unmap().String()
}

func userIdOrZero(found bool, a *model.Auth) int64 {
	if found {
		return a.Id
	}
	return 0
}
