package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"time"

	"github.com/YerzhanAkhmetov/birthday/internal/constant"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/common/session"
	twofaModel "github.com/YerzhanAkhmetov/birthday/internal/domain/login2fa/model"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/user/model"
	"github.com/YerzhanAkhmetov/birthday/internal/errs"
	tgModel "github.com/YerzhanAkhmetov/birthday/internal/service/telegram/model"
)

// Тексты 2FA и оповещений (решения 26, 28, 29).
const (
	TextTwofaAsk   = "🔐 Вход в «Дни рождения»\nЛогин: %s\nIP: %s\n\nЭто вы? Ответ ждём 5 минут."
	TextBtnOk      = "✅ Это я"
	TextBtnNo      = "❌ Это не я"
	TextLockAlert  = "🔒 Вход в аккаунт «%s» закрыт на %d мин.: 3 неверных пароля подряд с IP %s."
	alertTimeout   = 15 * time.Second
	TwofaPending   = "pending"
	TwofaOk        = "ok"
	TwofaDenied    = "denied"
	TwofaExpired   = "expired"
	twofaNotFound  = "Запрос на вход не найден — войдите ещё раз"
	twofaSendError = "Не удалось отправить подтверждение в Telegram, попробуйте позже"
)

// startTwoFactor — нужно ли подтверждение входа; нужно → сообщение с кнопками и id ожидания.
// "" — подтверждение не нужно (не админ, 2FA выключена, нет Telegram, устройство уже подтверждено).
func (u *Usecase) startTwoFactor(ctx context.Context, user *model.Main, ip string, now time.Time) (string, error) {
	if user.Role != session.RoleAdmin || !u.TwoFactorOn() || u.deviceTrusted(ctx, user) {
		return "", nil
	}
	chatId, err := u.users.TgChatId(ctx, user.Id)
	if err != nil {
		return "", fmt.Errorf("users.TgChatId: %w", err)
	}
	if chatId == 0 {
		// без Telegram пускаем (иначе первый админ не войдёт никогда), на сайте — баннер
		slog.Warn("login: admin without telegram, 2fa skipped", "user_id", user.Id)
		return "", nil
	}

	id, err := u.twofa.Create(ctx, user.Id, ip, now)
	if err != nil {
		return "", fmt.Errorf("twofa.Create: %w", err)
	}
	_, err = u.bot.SendButtons(ctx, chatId, fmt.Sprintf(TextTwofaAsk, user.Login, ip), []tgModel.Button{
		{Text: TextBtnOk, Data: twofaModel.CallbackData(id, true)},
		{Text: TextBtnNo, Data: twofaModel.CallbackData(id, false)},
	})
	if err != nil {
		te := tgModel.AsError(err)
		slog.Error("login: 2fa message not sent", "user_id", user.Id, "error", te.Error())
		if te.Kind == tgModel.ErrForbidden {
			// админ сам заблокировал бота — отвязываем, как в рассылке (решение 27 п.8)
			if err = u.users.BlockTelegram(ctx, user.Id, now); err != nil {
				slog.Error("login: block telegram", "user_id", user.Id, "error", err)
			}
		}
		// не пускаем: иначе 2FA обходилась бы сбоем Telegram (решение 29, В1)
		return "", errs.ErrFull{Err: errs.TelegramFailed, Desc: twofaSendError}
	}
	slog.Info("login: 2fa requested", "user_id", user.Id)
	return id, nil
}

// deviceTrusted — в браузере cookie устройства этого же пользователя и той же версии токенов
// (смена пароля / «выйти везде» сбрасывают и её).
func (u *Usecase) deviceTrusted(ctx context.Context, user *model.Main) bool {
	tok := session.Device(ctx)
	if tok == "" {
		return false
	}
	id, ver, err := u.tokens.ParseDevice(tok)
	return err == nil && id == user.Id && ver == user.TokenVersion
}

// TwoFactorResult — ответ опроса. При TwofaOk — пользователь, токен входа и токен устройства.
type TwoFactorResult struct {
	Status      string
	User        *model.Main
	Token       string
	DeviceToken string
}

// TwoFactor — опрос: ответил ли админ. Только с того IP, где вводили пароль (решение 29, В2).
func (u *Usecase) TwoFactor(ctx context.Context, id string) (*TwoFactorResult, error) {
	ip := clientIP(ctx)
	now := u.now()
	if !u.poll.Allow("2fa:"+ip, now) {
		return nil, tooMany(time.Minute)
	}
	rec, found, err := u.twofa.Get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("twofa.Get: %w", err)
	}
	if !found || rec.Ip != ip {
		return nil, errs.ErrFull{Err: errs.ObjectNotFound, Desc: twofaNotFound}
	}
	switch {
	case rec.Expired(now):
		return &TwoFactorResult{Status: TwofaExpired}, nil
	case rec.Status == twofaModel.StatusPending:
		return &TwoFactorResult{Status: TwofaPending}, nil
	case rec.Status == twofaModel.StatusDenied:
		return &TwoFactorResult{Status: TwofaDenied}, nil
	}

	// ok — забираем один раз: параллельный опрос получит 404
	rec, found, err = u.twofa.Consume(ctx, id, ip)
	if err != nil {
		return nil, fmt.Errorf("twofa.Consume: %w", err)
	}
	if !found {
		return nil, errs.ErrFull{Err: errs.ObjectNotFound, Desc: twofaNotFound}
	}
	user, found, err := u.users.Get(ctx, rec.UserId, false)
	if err != nil {
		return nil, fmt.Errorf("users.Get: %w", err)
	}
	if !found || !user.Active {
		// пока ждали, админа выключили
		return &TwoFactorResult{Status: TwofaDenied}, nil
	}
	tok, err := u.tokens.Issue(user.Id, user.TokenVersion, now)
	if err != nil {
		return nil, fmt.Errorf("tokens.Issue: %w", err)
	}
	dev, err := u.tokens.IssueDevice(user.Id, user.TokenVersion, now, constant.DeviceTTL)
	if err != nil {
		return nil, fmt.Errorf("tokens.IssueDevice: %w", err)
	}
	slog.Info("login ok (2fa)", "user_id", user.Id)
	return &TwoFactorResult{Status: TwofaOk, User: user, Token: tok, DeviceToken: dev}, nil
}

// alertLocked — админам в Telegram: логин закрыт после 3 неверных паролей (раз на блокировку, решение 28).
// В фоне: ответ на вход не ждёт Telegram.
func (u *Usecase) alertLocked(login, ip string, locked time.Duration) {
	if !u.bot.Enabled() {
		return
	}
	if !u.alerts.Allow("lock", u.now()) {
		slog.Warn("login: lock alert skipped (too many)", "ip", ip)
		return
	}
	text := fmt.Sprintf(TextLockAlert, login, max(int(math.Round(locked.Minutes())), 1), ip)
	u.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), alertTimeout)
		defer cancel()
		chats, err := u.users.AdminTgChatIds(ctx)
		if err != nil {
			slog.Error("login: lock alert: admin chats", "error", err)
			return
		}
		for _, chatId := range chats {
			if err = u.bot.SendMessage(ctx, chatId, text); err != nil && !errors.Is(err, context.Canceled) {
				slog.Warn("login: lock alert not sent", "error", tgModel.AsError(err).Error())
			}
		}
	})
}
