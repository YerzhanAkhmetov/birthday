package auth

import (
	"context"
	"time"

	twofaModel "github.com/YerzhanAkhmetov/birthday/internal/domain/login2fa/model"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/user/model"
	tgModel "github.com/YerzhanAkhmetov/birthday/internal/service/telegram/model"
)

type UserServiceI interface {
	Get(ctx context.Context, id int64, errNE bool) (*model.Main, bool, error)
	GetAuthByLogin(ctx context.Context, login string) (*model.Auth, bool, error)
	GetPasswordHash(ctx context.Context, id int64) (string, error)
	CountActiveAdmins(ctx context.Context) (int64, error)
	Create(ctx context.Context, obj *model.Edit) (int64, error)
	Update(ctx context.Context, id int64, obj *model.Edit) error
	// TgChatId — личка Telegram активного пользователя (0 — не привязан)
	TgChatId(ctx context.Context, id int64) (int64, error)
	// AdminTgChatIds — личка всех активных админов с привязанным Telegram
	AdminTgChatIds(ctx context.Context) ([]int64, error)
	// BlockTelegram — пользователь заблокировал бота (403): отвязать
	BlockTelegram(ctx context.Context, id int64, at time.Time) error
	// NewPwdResetCode / ResetPassword — сброс пароля админа кодом из Telegram (шаг 12а-1)
	NewPwdResetCode(ctx context.Context, id int64, now time.Time) (string, error)
	ResetPassword(ctx context.Context, id int64, code, passwordHash string, now time.Time) error
}

// TwofaServiceI — ожидания подтверждения входа админа (решение 29).
type TwofaServiceI interface {
	Create(ctx context.Context, userId int64, ip string, now time.Time) (string, error)
	Get(ctx context.Context, id string) (*twofaModel.Main, bool, error)
	Consume(ctx context.Context, id, ip string) (*twofaModel.Main, bool, error)
}

type LockServiceI interface {
	LockedFor(ctx context.Context, login, ip string, now time.Time) (time.Duration, error)
	Fail(ctx context.Context, login, ip string, now time.Time) (time.Duration, error)
	Reset(ctx context.Context, login, ip string) error
	// ResetLogin — снять блокировку логина со всех IP (после сброса пароля)
	ResetLogin(ctx context.Context, login string) error
}

// AuditI — журнал действий (сброс пароля через Telegram).
type AuditI interface {
	Log(ctx context.Context, actorUserId int64, action string, targetId int64)
}

// BotI — бот: настроен ли (AuthMe.bot_enabled), кнопки 2FA, сообщения админам.
type BotI interface {
	Enabled() bool
	SendMessage(ctx context.Context, chatId int64, text string) error
	SendButtons(ctx context.Context, chatId int64, text string, buttons []tgModel.Button) (int64, error)
}

type TokenI interface {
	Issue(userId int64, version int, now time.Time) (string, error)
	Parse(str string) (int64, int, error)
	IssueDevice(userId int64, version int, now time.Time, ttl time.Duration) (string, error)
	ParseDevice(str string) (int64, int, error)
}

type LimiterI interface {
	Allow(key string, now time.Time) bool
}
