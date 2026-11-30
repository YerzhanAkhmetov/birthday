package family

import (
	"context"

	"github.com/YerzhanAkhmetov/birthday/internal/domain/family/model"
)

type ServiceI interface {
	List(ctx context.Context, pars *model.ListReq) ([]*model.Main, int64, error)
	Create(ctx context.Context, obj *model.Edit) (int64, error)
	Delete(ctx context.Context, id int64) error
}

// AuditI — журнал действий админа (решение 26).
type AuditI interface {
	Log(ctx context.Context, actorUserId int64, action string, targetId int64)
}
