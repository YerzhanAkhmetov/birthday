package service

import (
	"context"

	"github.com/YerzhanAkhmetov/birthday/internal/domain/template/model"
)

type RepoDbI interface {
	List(ctx context.Context, pars *model.ListReq) ([]*model.Main, int64, error)
	Get(ctx context.Context, id int64) (*model.Main, bool, error)
	Create(ctx context.Context, obj *model.Edit) (int64, error)
	Update(ctx context.Context, id int64, obj *model.Edit) error
	Delete(ctx context.Context, id int64) error
	LockKind(ctx context.Context, kind string) (int, error)
	UsedInChats(ctx context.Context, id int64) (bool, error)
}

type TxI interface {
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}
