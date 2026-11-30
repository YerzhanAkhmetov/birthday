package chat

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"time"

	"github.com/samber/lo"

	"github.com/YerzhanAkhmetov/birthday/internal/constant"
	auditModel "github.com/YerzhanAkhmetov/birthday/internal/domain/audit/model"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/chat/model"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/common/session"
	templateModel "github.com/YerzhanAkhmetov/birthday/internal/domain/template/model"
	"github.com/YerzhanAkhmetov/birthday/internal/errs"
	"github.com/YerzhanAkhmetov/birthday/internal/util"
)

const maxName = 100

var notifyTimeRe = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

// Чаты — только админ.
type Usecase struct {
	svc         ServiceI
	tplSvc      TemplateServiceI
	audit       AuditI
	persons     PersonServiceI
	bot         BotI
	testLimiter LimiterI
	loc         *time.Location
	now         func() time.Time
}

func New(svc ServiceI, tplSvc TemplateServiceI, audit AuditI, persons PersonServiceI, bot BotI, testLimiter LimiterI,
	loc *time.Location) *Usecase {
	return &Usecase{svc: svc, tplSvc: tplSvc, audit: audit, persons: persons, bot: bot, testLimiter: testLimiter,
		loc: loc, now: time.Now}
}

// validate — запись целиком (после слияния с текущей при Update): шаблоны зависят от days_before.
func (u *Usecase) validate(ctx context.Context, m *model.Main) error {
	f := util.Fields{}

	m.Name = f.Text("name", m.Name, true, maxName)
	if m.ExternalId == 0 {
		f["external_id"] = util.FieldRequired
	}
	if !notifyTimeRe.MatchString(m.NotifyTime) {
		f["notify_time"] = util.FieldInvalid
	}
	if !slices.Contains(model.DaysBeforeAllowed, m.DaysBefore) {
		f["days_before"] = util.FieldInvalid
	}

	if err := u.checkTemplate(ctx, f, "template_day_id", m.TemplateDayId, templateModel.KindDay, true); err != nil {
		return err
	}
	// шаблон напоминания нужен, только если напоминаем заранее
	if err := u.checkTemplate(ctx, f, "template_before_id", m.TemplateBeforeId, templateModel.KindBefore, m.DaysBefore > 0); err != nil {
		return err
	}

	return f.Err("Проверьте настройки чата")
}

func (u *Usecase) checkTemplate(ctx context.Context, f util.Fields, key string, id int64, kind string, required bool) error {
	if id == 0 {
		if required {
			f[key] = util.FieldRequired
		}
		return nil
	}
	t, found, err := u.tplSvc.Get(ctx, id, false)
	if err != nil {
		return fmt.Errorf("tplSvc.Get: %w", err)
	}
	switch {
	case !found:
		f[key] = util.FieldNotFound
	case t.Kind != kind:
		f[key] = util.FieldInvalid
	}
	return nil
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
	m := applyEdit(&model.Main{NotifyTime: "09:00"}, obj)
	if err = u.validate(ctx, m); err != nil {
		return 0, err
	}
	newId, err := u.svc.Create(ctx, toEdit(m))
	if err != nil {
		return 0, fmt.Errorf("svc.Create: %w", err)
	}
	u.audit.Log(ctx, me.Id, auditModel.ChatCreate, newId)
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
	cur, _, err := u.svc.Get(ctx, id, true)
	if err != nil {
		return fmt.Errorf("svc.Get: %w", err)
	}
	m := applyEdit(cur, obj)
	if err = u.validate(ctx, m); err != nil {
		return err
	}
	if err = u.svc.Update(ctx, id, toEdit(m)); err != nil {
		return fmt.Errorf("svc.Update: %w", err)
	}
	u.audit.Log(ctx, me.Id, auditModel.ChatUpdate, id)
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
	u.audit.Log(ctx, me.Id, auditModel.ChatDelete, id)
	return nil
}

func (u *Usecase) SetRecipients(ctx context.Context, chatId int64, personIds []int64) error {
	me, err := session.Require(ctx, session.RoleAdmin)
	if err != nil {
		return err
	}
	if chatId <= 0 {
		return errs.IdRequired
	}
	f := util.Fields{}
	personIds = f.Ids("person_ids", personIds)
	if err = f.Err("Проверьте получателей"); err != nil {
		return err
	}
	if err = u.svc.SetRecipients(ctx, chatId, personIds); err != nil {
		return fmt.Errorf("svc.SetRecipients: %w", err)
	}
	u.audit.Log(ctx, me.Id, auditModel.ChatRecipients, chatId)
	return nil
}

func applyEdit(m *model.Main, e *model.Edit) *model.Main {
	r := *m
	if e == nil {
		return &r
	}
	r.Name = lo.FromPtrOr(e.Name, r.Name)
	r.ExternalId = lo.FromPtrOr(e.ExternalId, r.ExternalId)
	r.NotifyTime = lo.FromPtrOr(e.NotifyTime, r.NotifyTime)
	r.DaysBefore = lo.FromPtrOr(e.DaysBefore, r.DaysBefore)
	r.TemplateDayId = lo.FromPtrOr(e.TemplateDayId, r.TemplateDayId)
	r.TemplateBeforeId = lo.FromPtrOr(e.TemplateBeforeId, r.TemplateBeforeId)
	return &r
}

func toEdit(m *model.Main) *model.Edit {
	return &model.Edit{
		Name:             new(m.Name),
		ExternalId:       new(m.ExternalId),
		NotifyTime:       new(m.NotifyTime),
		DaysBefore:       new(m.DaysBefore),
		TemplateDayId:    new(m.TemplateDayId),
		TemplateBeforeId: new(m.TemplateBeforeId),
	}
}
