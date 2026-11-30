package service

import (
	"context"
	"time"

	"github.com/YerzhanAkhmetov/birthday/internal/domain/chat/model"
)

type RepoDbI interface {
	List(ctx context.Context, pars *model.ListReq) ([]*model.Main, int64, error)
	Get(ctx context.Context, id int64) (*model.Main, bool, error)
	Create(ctx context.Context, obj *model.Edit) (int64, error)
	Update(ctx context.Context, id int64, obj *model.Edit) error
	Delete(ctx context.Context, id int64) error
	LockForUpdate(ctx context.Context, id int64) (bool, error)
	SetRecipients(ctx context.Context, chatId int64, personIds []int64) error
	MarkSent(ctx context.Context, id int64, at time.Time) error
	MarkError(ctx context.Context, id int64, msg string, at time.Time) error
	ClearError(ctx context.Context, id int64) error
}

type TxI interface {
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}
