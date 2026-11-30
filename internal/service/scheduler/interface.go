// Package scheduler — рассылка поздравлений в группы Telegram по расписанию чатов (тик раз в минуту).
package scheduler

import "context"

type Scheduler interface {
	// Run — крутится до отмены ctx (остановка приложения). Бот не настроен — сразу выходит.
	Run(ctx context.Context)
}
