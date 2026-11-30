package service

import (
	"context"

	"github.com/YerzhanAkhmetov/birthday/internal/domain/family/model"
)

type RepoDbI interface {
	List(ctx context.Context, pars *model.ListReq) ([]*model.Main, int64, error)
	Create(ctx context.Context, obj *model.Edit) (int64, error)
	Delete(ctx context.Context, id int64) error
}
