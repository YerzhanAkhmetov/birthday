package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	auditModel "github.com/YerzhanAkhmetov/birthday/internal/domain/audit/model"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/common/session"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/user/model"
	"github.com/YerzhanAkhmetov/birthday/internal/service/password"
	tgModel "github.com/YerzhanAkhmetov/birthday/internal/service/telegram/model"
	"github.com/YerzhanAkhmetov/birthday/internal/util"
)

// «Забыли пароль?» — только админ с привязанным Telegram (шаг 12а-1, решения grill-me 2026-11-30).
// Редактору и просмотру пароль по-прежнему сбрасывает админ.
const (
	TextResetCode = "🔑 Код для сброса пароля «Дни рождения»: %s\nЛогин: %s\nIP: %s\n\n" +
		"Действует 15 минут. Никому его не сообщайте.\nЕсли это не вы — ничего не делайте: пароль не изменится."
	TextResetDone = "✅ Пароль от «Дни рождения» изменён кодом из Telegram (IP %s). Входы на других устройствах закрыты.\n" +
		"Если это не вы — срочно сообщите другому администратору."
	TextResetAlert   = "⚠️ Пароль админа «%s» сброшен кодом из Telegram (IP %s).\nЕсли это неожиданно — свяжитесь с ним лично."
	resetSendTimeout = 15 * time.Second
	resetCodeInvalid = "Неверный или устаревший код — запросите новый"
)

// PasswordReset — запросить код. Ответ один и тот же для любого логина (нет такого, не админ,
// выключен, нет Telegram, бот не настроен): по ответу нельзя узнать, кто есть в системе.
// Код уходит в Telegram в фоне — ответ не ждёт Telegram.
func (u *Usecase) PasswordReset(ctx context.Context, login string) error {
	login = NormalizeLogin(login)
	if login == "" {
		return util.Fields{"login": util.FieldRequired}.Err("Введите логин")
	}
	ip := clientIP(ctx)
	now := u.now()
	if !u.reset.Ip.Allow("reset:"+ip, now) {
		return tooMany(time.Minute)
	}
	if !LoginRe.MatchString(login) {
		return nil
	}
	if !u.reset.LoginMin.Allow(login, now) {
		return tooMany(time.Minute)
	}
	if !u.reset.LoginHour.Allow(login, now) {
		return tooMany(time.Hour)
	}

	user, chatId, err := u.resetTarget(ctx, login)
	if err != nil {
		return err
	}
	if user == nil {
		return nil
	}
	code, err := u.users.NewPwdResetCode(ctx, user.Id, now)
	if err != nil {
		return fmt.Errorf("users.NewPwdResetCode: %w", err)
	}
	text := fmt.Sprintf(TextResetCode, code, user.Login, ip)
	userId := user.Id
	u.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), resetSendTimeout)
		defer cancel()
		if err := u.bot.SendMessage(ctx, chatId, text); err != nil {
			slog.Warn("password reset: code not sent", "user_id", userId, "error", tgModel.AsError(err).Error())
			return
		}
		slog.Info("password reset: code sent", "user_id", userId)
	})
	return nil
}

// resetTarget — кому можно сбросить: активный админ с Telegram и бот настроен. Иначе nil (без ошибки).
func (u *Usecase) resetTarget(ctx context.Context, login string) (*model.Main, int64, error) {
	if !u.bot.Enabled() {
		slog.Warn("password reset: bot disabled")
		return nil, 0, nil
	}
	auth, found, err := u.users.GetAuthByLogin(ctx, login)
	if err != nil {
		return nil, 0, fmt.Errorf("users.GetAuthByLogin: %w", err)
	}
	if !found || !auth.Active {
		return nil, 0, nil
	}
	user, found, err := u.users.Get(ctx, auth.Id, false)
	if err != nil {
		return nil, 0, fmt.Errorf("users.Get: %w", err)
	}
	if !found || user.Role != session.RoleAdmin {
		slog.Info("password reset: not allowed (not admin)", "user_id", auth.Id)
		return nil, 0, nil
	}
	chatId, err := u.users.TgChatId(ctx, user.Id)
	if err != nil {
		return nil, 0, fmt.Errorf("users.TgChatId: %w", err)
	}
	if chatId == 0 {
		slog.Warn("password reset: admin without telegram", "user_id", user.Id)
		return nil, 0, nil
	}
	return user, chatId, nil
}

// PasswordResetConfirm — код из Telegram + новый пароль. Сессию не выдаём: дальше обычный вход
// (админу — с «Это я», решение 1 grill-me). Старые сессии выходят, блокировка логина снимается.
func (u *Usecase) PasswordResetConfirm(ctx context.Context, login, code, next string) error {
	login = NormalizeLogin(login)
	ip := clientIP(ctx)
	now := u.now()
	if !u.reset.Ip.Allow("reset:"+ip, now) {
		return tooMany(time.Minute)
	}
	f := util.Fields{}
	if login == "" {
		f["login"] = util.FieldRequired
	}
	if code == "" {
		f["code"] = util.FieldRequired
	}
	if c := password.Check(next, login); c != "" {
		f["new_password"] = c
	}
	if err := f.Err("Проверьте код и пароль"); err != nil {
		return err
	}
	badCode := util.Fields{"code": util.FieldInvalid}.Err(resetCodeInvalid)

	if !LoginRe.MatchString(login) {
		return badCode
	}
	auth, found, err := u.users.GetAuthByLogin(ctx, login)
	if err != nil {
		return fmt.Errorf("users.GetAuthByLogin: %w", err)
	}
	if !found || !auth.Active {
		return badCode
	}
	user, found, err := u.users.Get(ctx, auth.Id, false)
	if err != nil {
		return fmt.Errorf("users.Get: %w", err)
	}
	if !found || user.Role != session.RoleAdmin {
		return badCode
	}

	newHash, err := password.Hash(next)
	if err != nil {
		return fmt.Errorf("password.Hash: %w", err)
	}
	if err = u.users.ResetPassword(ctx, user.Id, code, newHash, now); err != nil {
		if errors.Is(err, model.ErrPwdResetCodeInvalid) {
			slog.Info("password reset: wrong code", "user_id", user.Id)
			return badCode
		}
		return fmt.Errorf("users.ResetPassword: %w", err)
	}
	if err = u.locks.ResetLogin(ctx, login); err != nil {
		// пароль уже сменён — не отказываем, блокировка снимется сама по времени
		slog.Error("password reset: unlock login", "user_id", user.Id, "error", err)
	}
	u.audit.Log(ctx, user.Id, auditModel.UserPasswordTg, user.Id)
	slog.Info("password reset via telegram", "user_id", user.Id)
	u.notifyReset(user, ip)
	return nil
}

// notifyReset — самому админу «Пароль изменён», остальным админам — предупреждение (решение 1 grill-me).
func (u *Usecase) notifyReset(user *model.Main, ip string) {
	u.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), resetSendTimeout)
		defer cancel()
		self, err := u.users.TgChatId(ctx, user.Id)
		if err != nil {
			slog.Error("password reset notify: own chat", "user_id", user.Id, "error", err)
		}
		if self != 0 {
			if err = u.bot.SendMessage(ctx, self, fmt.Sprintf(TextResetDone, ip)); err != nil {
				slog.Warn("password reset notify: own message not sent", "user_id", user.Id, "error", tgModel.AsError(err).Error())
			}
		}
		chats, err := u.users.AdminTgChatIds(ctx)
		if err != nil {
			slog.Error("password reset notify: admin chats", "error", err)
			return
		}
		text := fmt.Sprintf(TextResetAlert, user.Login, ip)
		for _, chatId := range chats {
			if chatId == self {
				continue
			}
			if err = u.bot.SendMessage(ctx, chatId, text); err != nil {
				slog.Warn("password reset notify: admin message not sent", "error", tgModel.AsError(err).Error())
			}
		}
	})
}
