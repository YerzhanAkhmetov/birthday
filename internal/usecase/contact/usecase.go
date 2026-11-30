// Package contact — личные друзья и коллеги (решение 22). Все роли, только свои:
// владелец всегда из сессии, из запроса — никогда. Чужой id → 404 (как будто записи нет).
package contact

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/YerzhanAkhmetov/birthday/internal/constant"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/common/session"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/contact/model"
	"github.com/YerzhanAkhmetov/birthday/internal/errs"
	"github.com/YerzhanAkhmetov/birthday/internal/util"
)

const (
	maxName = 100
	maxNote = 500
)

type ServiceI interface {
	List(ctx context.Context, pars *model.ListReq) ([]*model.Main, int64, error)
	Get(ctx context.Context, ownerId, id int64, errNE bool) (*model.Main, bool, error)
	Create(ctx context.Context, ownerId int64, obj *model.Edit) (int64, error)
	Update(ctx context.Context, ownerId, id int64, obj *model.Edit) error
	Delete(ctx context.Context, ownerId, id int64) error
}

type Usecase struct {
	svc ServiceI
	now func() time.Time
}

func New(svc ServiceI) *Usecase {
	return &Usecase{svc: svc, now: time.Now}
}

func (u *Usecase) List(ctx context.Context, pars *model.ListReq) ([]*model.Main, int64, error) {
	me, err := session.Require(ctx, session.RoleViewer)
	if err != nil {
		return nil, 0, err
	}
	if err = util.RequirePageSize(pars.ListParams, constant.MaxPageSize); err != nil {
		return nil, 0, err
	}
	pars.OwnerUserId = me.Id
	items, tCount, err := u.svc.List(ctx, pars)
	if err != nil {
		return nil, 0, fmt.Errorf("svc.List: %w", err)
	}
	return items, tCount, nil
}

func (u *Usecase) Get(ctx context.Context, id int64) (*model.Main, error) {
	me, err := session.Require(ctx, session.RoleViewer)
	if err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, errs.IdRequired
	}
	m, _, err := u.svc.Get(ctx, me.Id, id, true)
	if err != nil {
		return nil, fmt.Errorf("svc.Get: %w", err)
	}
	return m, nil
}

func (u *Usecase) Create(ctx context.Context, obj *model.Edit) (int64, error) {
	me, err := session.Require(ctx, session.RoleViewer)
	if err != nil {
		return 0, err
	}
	m := applyEdit(&model.Main{BirthYearKnown: true}, obj)
	if err = u.validate(m); err != nil {
		return 0, err
	}
	id, err := u.svc.Create(ctx, me.Id, toEdit(m))
	if err != nil {
		return 0, fmt.Errorf("svc.Create: %w", err)
	}
	return id, nil
}

// Update — сливаем с текущей записью и проверяем целиком (год неизвестен влияет на дату).
func (u *Usecase) Update(ctx context.Context, id int64, obj *model.Edit) error {
	me, err := session.Require(ctx, session.RoleViewer)
	if err != nil {
		return err
	}
	if id <= 0 {
		return errs.IdRequired
	}
	cur, _, err := u.svc.Get(ctx, me.Id, id, true)
	if err != nil {
		return fmt.Errorf("svc.Get: %w", err)
	}
	m := applyEdit(cur, obj)
	if err = u.validate(m); err != nil {
		return err
	}
	if err = u.svc.Update(ctx, me.Id, id, toEdit(m)); err != nil {
		return fmt.Errorf("svc.Update: %w", err)
	}
	return nil
}

func (u *Usecase) Delete(ctx context.Context, id int64) error {
	me, err := session.Require(ctx, session.RoleViewer)
	if err != nil {
		return err
	}
	if id <= 0 {
		return errs.IdRequired
	}
	if err = u.svc.Delete(ctx, me.Id, id); err != nil {
		return fmt.Errorf("svc.Delete: %w", err)
	}
	return nil
}

func (u *Usecase) validate(m *model.Main) error {
	f := util.Fields{}
	if !slices.Contains(model.Kinds, m.Kind) {
		f["kind"] = util.FieldInvalid
		if m.Kind == "" {
			f["kind"] = util.FieldRequired
		}
	}
	m.LastName = f.Text("last_name", m.LastName, true, maxName)
	m.FirstName = f.Text("first_name", m.FirstName, true, maxName)
	m.MiddleName = f.Text("middle_name", m.MiddleName, false, maxName)
	m.BirthDate = f.BirthDate("birth_date", m.BirthDate, m.BirthYearKnown, u.now())
	m.Note = f.Text("note", m.Note, false, maxNote)
	return f.Err("Проверьте данные")
}

// applyEdit — копия m с применёнными переданными полями.
func applyEdit(m *model.Main, e *model.Edit) *model.Main {
	r := *m
	if e.Kind != nil {
		r.Kind = *e.Kind
	}
	if e.LastName != nil {
		r.LastName = *e.LastName
	}
	if e.FirstName != nil {
		r.FirstName = *e.FirstName
	}
	if e.MiddleName != nil {
		r.MiddleName = *e.MiddleName
	}
	if e.BirthDate != nil {
		r.BirthDate = *e.BirthDate
	}
	if e.BirthYearKnown != nil {
		r.BirthYearKnown = *e.BirthYearKnown
	}
	if e.Note != nil {
		r.Note = *e.Note
	}
	return &r
}

func toEdit(m *model.Main) *model.Edit {
	return &model.Edit{
		Kind:           &m.Kind,
		LastName:       &m.LastName,
		FirstName:      &m.FirstName,
		MiddleName:     &m.MiddleName,
		BirthDate:      &m.BirthDate,
		BirthYearKnown: &m.BirthYearKnown,
		Note:           &m.Note,
	}
}
