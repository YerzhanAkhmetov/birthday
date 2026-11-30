package template

import (
	"context"
	"fmt"

	"github.com/samber/lo"

	"github.com/YerzhanAkhmetov/birthday/internal/constant"
	auditModel "github.com/YerzhanAkhmetov/birthday/internal/domain/audit/model"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/common/session"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/template/model"
	"github.com/YerzhanAkhmetov/birthday/internal/errs"
	"github.com/YerzhanAkhmetov/birthday/internal/util"
)

const (
	maxName = 100
	maxText = 2000
)

// Шаблоны — только админ.
type Usecase struct {
	svc   ServiceI
	audit AuditI
}

func New(svc ServiceI, audit AuditI) *Usecase {
	return &Usecase{svc: svc, audit: audit}
}

func (u *Usecase) validateEdit(obj *model.Edit, forCreate bool) error {
	f := util.Fields{}
	if forCreate || obj.Name != nil {
		obj.Name = new(f.Text("name", lo.FromPtr(obj.Name), true, maxName))
	}
	if forCreate || obj.Text != nil {
		obj.Text = new(f.Text("text", lo.FromPtr(obj.Text), true, maxText))
	}
	if forCreate {
		if k := lo.FromPtr(obj.Kind); k != model.KindDay && k != model.KindBefore {
			f["kind"] = util.FieldInvalid
		}
	}
	return f.Err("Проверьте шаблон")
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

func (u *Usecase) Get(ctx context.Context, id int64) (*model.Main, error) {
	if _, err := session.Require(ctx, session.RoleAdmin); err != nil {
		return nil, err
	}
	result, _, err := u.svc.Get(ctx, id, true)
	if err != nil {
		return nil, fmt.Errorf("svc.Get: %w", err)
	}
	return result, nil
}

func (u *Usecase) Create(ctx context.Context, obj *model.Edit) (int64, error) {
	me, err := session.Require(ctx, session.RoleAdmin)
	if err != nil {
		return 0, err
	}
	if err = u.validateEdit(obj, true); err != nil {
		return 0, err
	}
	newId, err := u.svc.Create(ctx, obj)
	if err != nil {
		return 0, fmt.Errorf("svc.Create: %w", err)
	}
	u.audit.Log(ctx, me.Id, auditModel.TemplateCreate, newId)
	return newId, nil
}

func (u *Usecase) Update(ctx context.Context, id int64, obj *model.Edit) error {
	me, err := session.Require(ctx, session.RoleAdmin)
	if err != nil {
		return err
	}
	if id <= 0 {
		return errs.IdRequired
	}
	if err = u.validateEdit(obj, false); err != nil {
		return err
	}
	if err = u.svc.Update(ctx, id, obj); err != nil {
		return fmt.Errorf("svc.Update: %w", err)
	}
	u.audit.Log(ctx, me.Id, auditModel.TemplateUpdate, id)
	return nil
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
	u.audit.Log(ctx, me.Id, auditModel.TemplateDelete, id)
	return nil
}
