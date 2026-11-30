package family

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/samber/lo"

	"github.com/YerzhanAkhmetov/birthday/internal/constant"
	auditModel "github.com/YerzhanAkhmetov/birthday/internal/domain/audit/model"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/common/session"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/family/model"
	"github.com/YerzhanAkhmetov/birthday/internal/errs"
	"github.com/YerzhanAkhmetov/birthday/internal/util"
)

// «Семья Ахметовы» → «Ахметовы»: в интерфейсе слово «Семья» добавляется само (как в макете)
var familyPrefix = regexp.MustCompile(`(?i)^семья\s+`)

// Список — все роли; создать — редактор, админ; удалить — админ (решение 10).
type Usecase struct {
	svc   ServiceI
	audit AuditI
}

func New(svc ServiceI, audit AuditI) *Usecase {
	return &Usecase{svc: svc, audit: audit}
}

func (u *Usecase) List(ctx context.Context, pars *model.ListReq) ([]*model.Main, int64, error) {
	if _, err := session.Require(ctx, session.RoleViewer); err != nil {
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

func (u *Usecase) Create(ctx context.Context, obj *model.Edit) (int64, error) {
	if _, err := session.Require(ctx, session.RoleEditor); err != nil {
		return 0, err
	}
	f := util.Fields{}
	name := f.Text("name", familyPrefix.ReplaceAllString(strings.TrimSpace(lo.FromPtr(obj.Name)), ""), true, 100)
	if err := f.Err("Проверьте название семьи"); err != nil {
		return 0, err
	}
	obj.Name = &name

	newId, err := u.svc.Create(ctx, obj)
	if err != nil {
		return 0, fmt.Errorf("svc.Create: %w", err)
	}
	return newId, nil
}

func (u *Usecase) Delete(ctx context.Context, id int64) error {
	me, err := session.Require(ctx, session.RoleAdmin)
	if err != nil {
		return err
	}
	if id <= 0 {
		return errs.IdRequired
	}
	if err = u.svc.Delete(ctx, id); err != nil {
		return fmt.Errorf("svc.Delete: %w", err)
	}
	u.audit.Log(ctx, me.Id, auditModel.FamilyDelete, id)
	return nil
}
