package person

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/samber/lo"

	"github.com/YerzhanAkhmetov/birthday/internal/constant"
	auditModel "github.com/YerzhanAkhmetov/birthday/internal/domain/audit/model"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/common/session"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/person/model"
	"github.com/YerzhanAkhmetov/birthday/internal/errs"
	"github.com/YerzhanAkhmetov/birthday/internal/util"
)

const maxName = 100

// Смотреть — все роли; добавить и исправить — редактор, админ; удалить — админ (раунд 5, п.2).
type Usecase struct {
	svc   ServiceI
	audit AuditI
	now   func() time.Time // в тестах подменяется
}

func New(svc ServiceI, audit AuditI) *Usecase {
	return &Usecase{svc: svc, audit: audit, now: time.Now}
}

// validate — проверяет и нормализует запись целиком (после слияния с текущей при Update).
func (u *Usecase) validate(ctx context.Context, id int64, m *model.Main) error {
	f := util.Fields{}

	m.LastName = f.Text("last_name", m.LastName, true, maxName)
	m.FirstName = f.Text("first_name", m.FirstName, true, maxName)
	m.MiddleName = f.Text("middle_name", m.MiddleName, false, maxName)

	m.BirthDate = f.BirthDate("birth_date", m.BirthDate, m.BirthYearKnown, u.now())

	// связь «сын · Нуржамал»: вид и к кому — только вместе
	switch {
	case m.LinkKind == "":
		m.LinkPersonId = 0
	case !slices.Contains(model.LinkKinds, m.LinkKind):
		f["link_kind"] = util.FieldInvalid
	case m.LinkPersonId <= 0:
		f["link_person_id"] = util.FieldRequired
	case m.LinkPersonId == id:
		f["link_person_id"] = util.FieldInvalid
	default:
		_, found, err := u.svc.Get(ctx, m.LinkPersonId, false)
		if err != nil {
			return fmt.Errorf("svc.Get link: %w", err)
		}
		if !found {
			f["link_person_id"] = util.FieldNotFound
		}
	}

	m.FamilyIds = f.Ids("family_ids", m.FamilyIds)

	return f.Err("Проверьте данные человека")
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

func (u *Usecase) Get(ctx context.Context, id int64) (*model.Main, error) {
	if _, err := session.Require(ctx, session.RoleViewer); err != nil {
		return nil, err
	}
	result, _, err := u.svc.Get(ctx, id, true)
	if err != nil {
		return nil, fmt.Errorf("svc.Get: %w", err)
	}
	return result, nil
}

func (u *Usecase) Create(ctx context.Context, obj *model.Edit) (int64, error) {
	if _, err := session.Require(ctx, session.RoleEditor); err != nil {
		return 0, err
	}
	m := applyEdit(&model.Main{BirthYearKnown: true}, obj)
	if err := u.validate(ctx, 0, m); err != nil {
		return 0, err
	}
	newId, err := u.svc.Create(ctx, toEdit(m, true))
	if err != nil {
		return 0, fmt.Errorf("svc.Create: %w", err)
	}
	return newId, nil
}

// Update — сливаем изменения с текущей записью и проверяем результат целиком
// (например, «год неизвестен» влияет на дату, связь — на два поля сразу).
func (u *Usecase) Update(ctx context.Context, id int64, obj *model.Edit) error {
	if _, err := session.Require(ctx, session.RoleEditor); err != nil {
		return err
	}
	if id <= 0 {
		return errs.IdRequired
	}
	cur, _, err := u.svc.Get(ctx, id, true)
	if err != nil {
		return fmt.Errorf("svc.Get: %w", err)
	}
	m := applyEdit(cur, obj)
	if err = u.validate(ctx, id, m); err != nil {
		return err
	}
	if err = u.svc.Update(ctx, id, toEdit(m, obj.FamilyIds != nil)); err != nil {
		return fmt.Errorf("svc.Update: %w", err)
	}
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
	u.audit.Log(ctx, me.Id, auditModel.PersonDelete, id)
	return nil
}

// applyEdit — копия m с применёнными переданными полями.
func applyEdit(m *model.Main, e *model.Edit) *model.Main {
	r := *m
	r.FamilyIds = slices.Clone(m.FamilyIds)
	if e == nil {
		return &r
	}
	r.LastName = lo.FromPtrOr(e.LastName, r.LastName)
	r.FirstName = lo.FromPtrOr(e.FirstName, r.FirstName)
	r.MiddleName = lo.FromPtrOr(e.MiddleName, r.MiddleName)
	r.BirthDate = lo.FromPtrOr(e.BirthDate, r.BirthDate)
	r.BirthYearKnown = lo.FromPtrOr(e.BirthYearKnown, r.BirthYearKnown)
	if e.LinkKind != nil {
		r.LinkKind = *e.LinkKind
		r.LinkPersonId = lo.FromPtr(e.LinkPersonId)
	} else if e.LinkPersonId != nil {
		r.LinkPersonId = *e.LinkPersonId
	}
	if e.FamilyIds != nil {
		r.FamilyIds = slices.Clone(*e.FamilyIds)
	}
	return &r
}

// toEdit — полная запись для repo; семьи — только если их меняли.
func toEdit(m *model.Main, withFamilies bool) *model.Edit {
	e := &model.Edit{
		LastName:       new(m.LastName),
		FirstName:      new(m.FirstName),
		MiddleName:     new(m.MiddleName),
		BirthDate:      new(m.BirthDate),
		BirthYearKnown: new(m.BirthYearKnown),
		LinkKind:       new(m.LinkKind),
		LinkPersonId:   new(m.LinkPersonId),
	}
	if withFamilies {
		e.FamilyIds = new(m.FamilyIds)
	}
	return e
}
