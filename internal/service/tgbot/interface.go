// Package tgbot — бот читает свои сообщения (long polling getUpdates, решение 22):
// /start <код> в личке — привязка Telegram к аккаунту, /id в группе — номер чата для админа,
// кнопки «Это я / Это не я» — подтверждение входа админа (2FA).
// В остальном в группах молчит (решение 27 п.6).
package tgbot

import "context"

type Listener interface {
	// Run — до отмены ctx. Бот не настроен — сразу выходит.
	Run(ctx context.Context)
}
