package service

import (
	"context"
	"time"

	twofaModel "github.com/YerzhanAkhmetov/birthday/internal/domain/login2fa/model"
	userModel "github.com/YerzhanAkhmetov/birthday/internal/domain/user/model"
	tgModel "github.com/YerzhanAkhmetov/birthday/internal/service/telegram/model"
)

type botI interface {
	Enabled() bool
	// ResolveUsername — имя бота (кешируется); при старте Telegram мог не ответить — тогда спросит снова
	ResolveUsername(ctx context.Context) (string, error)
	SendMessage(ctx context.Context, chatId int64, text string) error
	GetUpdates(ctx context.Context, offset int64) ([]tgModel.Update, error)
	EditMessage(ctx context.Context, chatId, messageId int64, text string) error
	AnswerCallback(ctx context.Context, callbackId, text string) error
}

type userI interface {
	// LinkTelegram — ошибки userModel.ErrTgCodeInvalid / ErrTgTaken.
	LinkTelegram(ctx context.Context, code string, chatId int64, now time.Time) (int64, string, error)
	Get(ctx context.Context, id int64, errNE bool) (*userModel.Main, bool, error)
	// TgChatId — личка Telegram активного пользователя (0 — не привязан)
	TgChatId(ctx context.Context, id int64) (int64, error)
}

// twofaI — ожидания подтверждения входа админа (2FA, решение 29).
type twofaI interface {
	Get(ctx context.Context, id string) (*twofaModel.Main, bool, error)
	Decide(ctx context.Context, id string, ok bool, now time.Time) (*twofaModel.Main, bool, error)
}

type lockI interface {
	// LockNow — закрыть пару «логин + IP» сразу; возвращает, на сколько
	LockNow(ctx context.Context, login, ip string, now time.Time) (time.Duration, error)
}

type auditI interface {
	Log(ctx context.Context, actorUserId int64, action string, targetId int64)
}

type limiterI interface {
	Allow(key string, now time.Time) bool
}
