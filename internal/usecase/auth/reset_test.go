package auth

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	auditModel "github.com/YerzhanAkhmetov/birthday/internal/domain/audit/model"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/common/session"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/user/model"
	"github.com/YerzhanAkhmetov/birthday/internal/errs"
	"github.com/YerzhanAkhmetov/birthday/internal/service/ratelimit"
	"github.com/YerzhanAkhmetov/birthday/internal/util"
)

// fieldCode — код ошибки поля из errs.ErrFull ("" — нет такой ошибки).
func fieldCode(err error, field string) string {
	f, ok := errs.AsErrFull(err)
	if !ok {
		return ""
	}
	return f.Fields[field]
}

// ---- «Забыли пароль?»: запрос кода ----

func TestPasswordReset_Request(t *testing.T) {
	cases := []struct {
		Name     string
		Login    string
		Setup    func(e *env)
		WantSent bool   // ушёл ли код в Telegram
		WantErr  string // поле с ошибкой ("" — ответ пустой 200)
	}{
		// ---- код уходит ----
		{Name: "админ с Telegram", Login: "boss", WantSent: true},
		{Name: "логин в другом регистре и с пробелами", Login: "  BOSS ", WantSent: true},

		// ---- тот же пустой ответ, но кода нет ----
		{Name: "редактор с Telegram — сброс только у админа", Login: "ann", Setup: func(e *env) { e.users.tg[2] = 777 }},
		{Name: "нет такого логина", Login: "nobody"},
		{Name: "мусор вместо логина", Login: "<script>"},
		{Name: "админ выключен", Login: "boss", Setup: func(e *env) { e.users.byLogin["boss"].Active = false }},
		{Name: "админ без Telegram", Login: "boss", Setup: func(e *env) { delete(e.users.tg, 1) }},
		{Name: "бот не настроен", Login: "boss", Setup: func(e *env) { e.bot.enabled = false }},
		{Name: "Telegram не ответил — всё равно пустой ответ", Login: "boss", WantSent: true,
			Setup: func(e *env) { e.bot.err = errors.New("telegram down") }},

		// ---- ошибки ----
		{Name: "пустой логин", Login: "  ", WantErr: "login"},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			e := newEnv(t, true)
			if c.Setup != nil {
				c.Setup(e)
			}
			err := e.uc.PasswordReset(ctxFrom(ip, ""), c.Login)
			if c.WantErr != "" {
				assert.Equal(t, util.FieldRequired, fieldCode(err, c.WantErr))
				assert.Empty(t, e.bot.sent)
				return
			}
			require.NoError(t, err, "ответ одинаковый для любого логина")
			if !c.WantSent {
				assert.Empty(t, e.bot.sent)
				assert.Empty(t, e.users.resetCode, "код не создаём")
				return
			}
			code := e.users.resetCode[1]
			require.Len(t, code, 6)
			require.Len(t, e.bot.sent, 1)
			assert.Equal(t, adminTg, e.bot.sent[0].ChatId, "только в личку самого админа")
			assert.Equal(t, fmt.Sprintf(TextResetCode, code, "boss", ip), e.bot.sent[0].Text)
		})
	}
}

func TestPasswordReset_Limits(t *testing.T) {
	cases := []struct {
		Name   string
		Limits ResetLimits
		Logins []string // запросы по порядку; последний должен упасть с 429
	}{
		{Name: "на логин: 1 в минуту", Logins: []string{"boss", "boss"},
			Limits: ResetLimits{Ip: ratelimit.New(100, time.Minute), LoginMin: ratelimit.New(1, time.Minute), LoginHour: ratelimit.New(100, time.Hour)}},
		{Name: "на логин: 5 в час", Logins: []string{"boss", "boss", "boss"},
			Limits: ResetLimits{Ip: ratelimit.New(100, time.Minute), LoginMin: ratelimit.New(100, time.Minute), LoginHour: ratelimit.New(2, time.Hour)}},
		{Name: "с IP — на любые логины", Logins: []string{"boss", "ann", "nobody"},
			Limits: ResetLimits{Ip: ratelimit.New(2, time.Minute), LoginMin: ratelimit.New(100, time.Minute), LoginHour: ratelimit.New(100, time.Hour)}},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			e := newEnv(t, true)
			e.uc.reset = c.Limits
			last := len(c.Logins) - 1
			for i, l := range c.Logins[:last] {
				require.NoError(t, e.uc.PasswordReset(ctxFrom(ip, ""), l), "запрос %d", i+1)
			}
			err := e.uc.PasswordReset(ctxFrom(ip, ""), c.Logins[last])
			assert.True(t, isCode(err, errs.TooManyAttempts), "ждём 429, а пришло %v", err)
		})
	}
}

// ---- «Забыли пароль?»: код + новый пароль ----

const newPass = "кот-чай-2027"

func TestPasswordResetConfirm(t *testing.T) {
	cases := []struct {
		Name     string
		Login    string
		Code     func(live string) string // что ввели (live — код из Telegram)
		Password string
		Setup    func(e *env)
		WantErr  map[string]string // поле → код ошибки; nil — успех
		WantUsed bool              // попытка ввода кода потрачена (при ошибке)
	}{
		// ---- успех ----
		{Name: "верный код", Login: "boss", Code: same, Password: newPass},
		{Name: "логин в другом регистре", Login: " Boss ", Code: same, Password: newPass},

		// ---- неверный код: один и тот же ответ ----
		{Name: "чужой код", Login: "boss", Code: fixed("999999"), Password: newPass,
			WantErr: map[string]string{"code": "invalid"}, WantUsed: true},
		{Name: "редактор с живым кодом", Login: "ann", Code: fixed("123456"), Password: newPass,
			Setup: func(e *env) { e.users.resetCode[2] = "123456" }, WantErr: map[string]string{"code": "invalid"}},
		{Name: "нет такого логина", Login: "nobody", Code: same, Password: newPass, WantErr: map[string]string{"code": "invalid"}},
		{Name: "мусор вместо логина", Login: "<script>", Code: same, Password: newPass, WantErr: map[string]string{"code": "invalid"}},
		{Name: "админ выключен", Login: "boss", Code: same, Password: newPass,
			Setup: func(e *env) { e.users.byLogin["boss"].Active = false }, WantErr: map[string]string{"code": "invalid"}},
		{Name: "5 неверных — верный уже не подходит", Login: "boss", Code: same, Password: newPass,
			Setup: func(e *env) { e.users.resetTries[1] = model.PwdResetMaxAttempts }, WantErr: map[string]string{"code": "invalid"}},

		// ---- ошибки полей: попытку не тратим ----
		{Name: "пустой код", Login: "boss", Code: fixed(""), Password: newPass, WantErr: map[string]string{"code": "required"}},
		{Name: "короткий пароль", Login: "boss", Code: same, Password: "123", WantErr: map[string]string{"new_password": "too_short"}},
		{Name: "пароль = логин + цифры", Login: "boss", Code: same, Password: "Boss-2026!", WantErr: map[string]string{"new_password": "too_common"}},
		{Name: "пустой логин", Login: "", Code: same, Password: newPass, WantErr: map[string]string{"login": "required"}},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			e := newEnv(t, true)
			require.NoError(t, e.uc.PasswordReset(ctxFrom(ip, ""), "boss"))
			live := e.users.resetCode[1]
			e.bot.sent = nil
			if c.Setup != nil {
				c.Setup(e)
			}

			err := e.uc.PasswordResetConfirm(ctxFrom(ip, ""), c.Login, c.Code(live), c.Password)

			if c.WantErr != nil {
				for f, code := range c.WantErr {
					assert.Equal(t, code, fieldCode(err, f), "поле %s, ошибка: %v", f, err)
				}
				assert.Empty(t, e.users.resetHash, "пароль не меняли")
				assert.Empty(t, e.locks.unlocked)
				assert.Empty(t, e.audit.recs)
				assert.Empty(t, e.bot.sent)
				if !c.WantUsed && c.Setup == nil {
					assert.Zero(t, e.users.resetTries[1], "попытку ввода кода не тратим")
				}
				return
			}

			require.NoError(t, err)
			assert.NotEmpty(t, e.users.resetHash[1], "новый пароль записан")
			assert.Equal(t, []string{"boss"}, e.locks.unlocked, "блокировка входа снята")
			assert.Equal(t, []auditRec{{1, auditModel.UserPasswordTg, 1}}, e.audit.recs)
			require.Len(t, e.bot.sent, 3, "себе + двум другим админам")
			assert.Equal(t, sent{ChatId: adminTg, Text: fmt.Sprintf(TextResetDone, ip)}, e.bot.sent[0])
			for _, s := range e.bot.sent[1:] {
				assert.Contains(t, []int64{900, 901}, s.ChatId)
				assert.Equal(t, fmt.Sprintf(TextResetAlert, "boss", ip), s.Text)
			}
			for _, s := range e.bot.sent {
				assert.NotContains(t, s.Text, live, "код в уведомлениях не повторяем")
			}

			// повтор тем же кодом — код уже погашен
			err = e.uc.PasswordResetConfirm(ctxFrom(ip, ""), "boss", live, newPass+"!")
			assert.Equal(t, "invalid", fieldCode(err, "code"))
		})
	}
}

// Сбой Telegram при уведомлениях не отменяет смену пароля.
func TestPasswordResetConfirm_NotifyFails(t *testing.T) {
	e := newEnv(t, true)
	require.NoError(t, e.uc.PasswordReset(ctxFrom(ip, ""), "boss"))
	e.bot.err = errors.New("telegram down")
	require.NoError(t, e.uc.PasswordResetConfirm(ctxFrom(ip, ""), "boss", e.users.resetCode[1], newPass))
	assert.NotEmpty(t, e.users.resetHash[1])
}

// Новый код отменяет старый.
func TestPasswordReset_NewCodeCancelsOld(t *testing.T) {
	e := newEnv(t, true)
	require.NoError(t, e.uc.PasswordReset(ctxFrom(ip, ""), "boss"))
	old := e.users.resetCode[1]
	require.NoError(t, e.uc.PasswordReset(ctxFrom(ip, ""), "boss"))
	require.NotEqual(t, old, e.users.resetCode[1])

	err := e.uc.PasswordResetConfirm(ctxFrom(ip, ""), "boss", old, newPass)
	assert.Equal(t, "invalid", fieldCode(err, "code"))
	require.NoError(t, e.uc.PasswordResetConfirm(ctxFrom(ip, ""), "boss", e.users.resetCode[1], newPass))
}

// Роль проверяем по актуальной записи: админа понизили между запросом и вводом кода → отказ.
func TestPasswordResetConfirm_DemotedAdmin(t *testing.T) {
	e := newEnv(t, true)
	require.NoError(t, e.uc.PasswordReset(ctxFrom(ip, ""), "boss"))
	e.users.byLogin["boss"].Role = session.RoleEditor
	err := e.uc.PasswordResetConfirm(ctxFrom(ip, ""), "boss", e.users.resetCode[1], newPass)
	assert.Equal(t, "invalid", fieldCode(err, "code"))
	assert.Empty(t, e.users.resetHash)
}

func same(live string) string { return live }

func fixed(v string) func(string) string { return func(string) string { return v } }
