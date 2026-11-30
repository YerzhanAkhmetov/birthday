// Package audit — журнал действий админа, смотрит только админ (решение 26).
package audit

import (
	"context"
	"fmt"

	"github.com/YerzhanAkhmetov/birthday/internal/constant"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/audit/model"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/common/session"
	"github.com/YerzhanAkhmetov/birthday/internal/util"
)

type ServiceI interface {
	List(ctx context.Context, pars *model.ListReq) ([]*model.Main, int64, error)
}

type Usecase struct {
	svc ServiceI
}

func New(svc ServiceI) *Usecase {
	return &Usecase{svc: svc}
}

func (u *Usecase) List(ctx context.Context, pars *model.ListReq) ([]*model.Main, int64, error) {
	if _, err := session.Require(ctx, session.RoleAdmin); err != nil {
		return nil, 0, err
	}
	if err := util.RequirePageSize(pars.ListParams, constant.MaxPageSize); err != nil {
		return nil, 0, err
	}
	items, tCount, err := u.svc.List(ctx, pars)
	if err != nil {
		return nil, 0, fmt.Errorf("svc.List: %w", err)
	}
	return items, tCount, nil
}
