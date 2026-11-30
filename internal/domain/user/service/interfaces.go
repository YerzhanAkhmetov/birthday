package service

import (
	"context"
	"time"

	"github.com/YerzhanAkhmetov/birthday/internal/domain/user/model"
)

type RepoDbI interface {
	List(ctx context.Context, pars *model.ListReq) ([]*model.Main, int64, error)
	Get(ctx context.Context, id int64) (*model.Main, bool, error)
	GetAuthByLogin(ctx context.Context, login string) (*model.Auth, bool, error)
	GetPasswordHash(ctx context.Context, id int64) (string, error)
	CountActiveAdmins(ctx context.Context) (int64, error)
	AdminTgChatIds(ctx context.Context) ([]int64, error)
	TgChatId(ctx context.Context, id int64) (int64, error)
	Create(ctx context.Context, obj *model.Edit) (int64, error)
	Update(ctx context.Context, id int64, obj *model.Edit) error
	Delete(ctx context.Context, id int64) error
	SetTgLinkCode(ctx context.Context, id int64, hash string, expiresAt time.Time) error
	LinkTelegram(ctx context.Context, hash string, chatId int64, now time.Time) (int64, string, error)
	UnlinkTelegram(ctx context.Context, id int64, blockedAt time.Time) error
	SetPwdResetCode(ctx context.Context, id int64, hash string, expiresAt time.Time) error
	UsePwdResetAttempt(ctx context.Context, id int64, hash string, now time.Time, maxAttempts int) error
	ApplyPwdReset(ctx context.Context, id int64, hash, passwordHash string, now time.Time) error
	DmUsers(ctx context.Context) ([]*model.DmUser, error)
	MarkDmError(ctx context.Context, id int64, at time.Time) error
}
