package service

import (
	"context"
	"fmt"
	"log/slog"
	"math"

	auditModel "github.com/YerzhanAkhmetov/birthday/internal/domain/audit/model"
	twofaModel "github.com/YerzhanAkhmetov/birthday/internal/domain/login2fa/model"
	tgModel "github.com/YerzhanAkhmetov/birthday/internal/service/telegram/model"
)

// Тексты 2FA: сообщение с кнопками заменяется одним из них (кнопки пропадают).
const (
	TextTwofaOk      = "✅ Вход подтверждён (IP %s)."
	TextTwofaDenied  = "❌ Вход отклонён (IP %s). С этого адреса вход закрыт на %d мин.\n\nПароль знает кто-то ещё — смените его на сайте: профиль → «Сменить пароль»."
	TextTwofaExpired = "⌛ Время вышло — вход не выполнен. Если это были вы, войдите на сайте ещё раз."
	TextTwofaDone    = "Ответ уже получен."
	TextTwofaForeign = "Это не ваш запрос."
)

// callback — нажатие кнопки «Это я / Это не я». Принимаем только от Telegram того самого админа.
func (s *Service) callback(ctx context.Context, c *tgModel.Callback) error {
	id, ok, valid := twofaModel.ParseCallback(c.Data)
	if !valid {
		s.answer(ctx, c.Id, "")
		return nil
	}
	now := s.now()
	rec, found, err := s.twofa.Get(ctx, id)
	if err != nil {
		return fmt.Errorf("twofa.Get: %w", err)
	}
	if !found {
		// записи старше суток чистятся — кнопку нажали очень поздно
		s.answer(ctx, c.Id, "")
		s.edit(ctx, c, TextTwofaExpired)
		return nil
	}
	chatId, err := s.users.TgChatId(ctx, rec.UserId)
	if err != nil {
		return fmt.Errorf("users.TgChatId: %w", err)
	}
	if chatId == 0 || chatId != c.FromId {
		// сообщение переслали или нажал кто-то в группе — не засчитываем
		slog.Warn("tgbot: 2fa answer from another telegram", "user_id", rec.UserId)
		s.answer(ctx, c.Id, TextTwofaForeign)
		return nil
	}

	decided, accepted, err := s.twofa.Decide(ctx, id, ok, now)
	if err != nil {
		return fmt.Errorf("twofa.Decide: %w", err)
	}
	if !accepted {
		// уже ответили (второе нажатие) или 5 минут прошло
		if rec.Expired(now) {
			s.answer(ctx, c.Id, "")
			s.edit(ctx, c, TextTwofaExpired)
		} else {
			s.answer(ctx, c.Id, TextTwofaDone)
		}
		return nil
	}

	if ok {
		slog.Info("tgbot: 2fa confirmed", "user_id", decided.UserId)
		s.answer(ctx, c.Id, "")
		s.edit(ctx, c, fmt.Sprintf(TextTwofaOk, decided.Ip))
		return nil
	}

	user, _, err := s.users.Get(ctx, decided.UserId, true)
	if err != nil {
		return fmt.Errorf("users.Get: %w", err)
	}
	locked, err := s.locks.LockNow(ctx, user.Login, decided.Ip, now)
	if err != nil {
		return fmt.Errorf("locks.LockNow: %w", err)
	}
	s.audit.Log(ctx, user.Id, auditModel.Login2faDenied, user.Id)
	slog.Warn("tgbot: 2fa denied", "user_id", user.Id, "ip", decided.Ip)
	s.answer(ctx, c.Id, "")
	s.edit(ctx, c, fmt.Sprintf(TextTwofaDenied, decided.Ip, max(int(math.Round(locked.Minutes())), 1)))
	return nil
}

// answer — убрать «часики» с кнопки (ошибка — не сбой: человек уже нажал).
func (s *Service) answer(ctx context.Context, callbackId, text string) {
	if err := s.bot.AnswerCallback(ctx, callbackId, text); err != nil {
		slog.Warn("tgbot: answer callback failed", "error", tgModel.AsError(err).Error())
	}
}

// edit — заменить сообщение с кнопками итогом. Сообщение слишком старое (Telegram не прислал) — пропускаем.
func (s *Service) edit(ctx context.Context, c *tgModel.Callback, text string) {
	if c.ChatId == 0 || c.MessageId == 0 {
		return
	}
	if err := s.bot.EditMessage(ctx, c.ChatId, c.MessageId, text); err != nil {
		slog.Warn("tgbot: edit message failed", "error", tgModel.AsError(err).Error())
	}
}
