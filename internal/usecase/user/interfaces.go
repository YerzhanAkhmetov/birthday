package user

import (
	"context"

	"github.com/YerzhanAkhmetov/birthday/internal/domain/user/model"
)

type ServiceI interface {
	List(ctx context.Context, pars *model.ListReq) ([]*model.Main, int64, error)
	Get(ctx context.Context, id int64, errNE bool) (*model.Main, bool, error)
	Create(ctx context.Context, obj *model.Edit) (int64, error)
	Update(ctx context.Context, id int64, obj *model.Edit) error
	Delete(ctx context.Context, id int64) error
}

type LockServiceI interface {
	ResetLogin(ctx context.Context, login string) error
}

// AuditI — журнал действий админа (решение 26).
type AuditI interface {
	Log(ctx context.Context, actorUserId int64, action string, targetId int64)
}
