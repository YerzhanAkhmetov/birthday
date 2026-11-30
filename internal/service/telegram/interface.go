// Package telegram — клиент Telegram Bot API (HTTP без SDK). Порт отправителя: позже рядом может появиться WhatsApp.
package telegram

import (
	"context"

	tgModel "github.com/YerzhanAkhmetov/birthday/internal/service/telegram/model"
)

type Bot interface {
	// Enabled — токен задан (пустой TELEGRAM_BOT_TOKEN → рассылки нет).
	Enabled() bool
	// Username — имя бота для ссылки t.me/<бот> (узнаём getMe при старте).
	Username() string
	// ResolveUsername — то же, но если при старте Telegram не ответил, спрашивает getMe ещё раз.
	ResolveUsername(ctx context.Context) (string, error)
	// SendMessage — текст в чат. Ошибка — *model.Error (вид: повторять или нет).
	SendMessage(ctx context.Context, chatId int64, text string) error
	// SendButtons — текст с кнопками в один ряд → id сообщения.
	SendButtons(ctx context.Context, chatId int64, text string, buttons []tgModel.Button) (int64, error)
	// EditMessage — заменить текст сообщения бота (кнопки под ним пропадают).
	EditMessage(ctx context.Context, chatId, messageId int64, text string) error
	// AnswerCallback — ответ на нажатие кнопки (всплывашка).
	AnswerCallback(ctx context.Context, callbackId, text string) error
	// GetUpdates — новые сообщения боту (long polling до 30 с). offset — id последнего обработанного + 1.
	GetUpdates(ctx context.Context, offset int64) ([]tgModel.Update, error)
}
