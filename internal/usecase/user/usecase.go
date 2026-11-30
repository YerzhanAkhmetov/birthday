// Package user — пользователи и роли, только админ (раунд 5, решение 26).
package user

import (
	"context"
	"fmt"

	"github.com/YerzhanAkhmetov/birthday/internal/constant"
	auditModel "github.com/YerzhanAkhmetov/birthday/internal/domain/audit/model"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/common/session"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/user/model"
	"github.com/YerzhanAkhmetov/birthday/internal/errs"
	"github.com/YerzhanAkhmetov/birthday/internal/service/password"
	"github.com/YerzhanAkhmetov/birthday/internal/usecase/auth"
	"github.com/YerzhanAkhmetov/birthday/internal/util"
)

const (
	maxDisplayName = 100
	maxEmail       = 254
)

type Usecase struct {
	svc   ServiceI
	locks LockServiceI
	audit AuditI
}

func New(svc ServiceI, locks LockServiceI, audit AuditI) *Usecase {
	return &Usecase{svc: svc, locks: locks, audit: audit}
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
	if id <= 0 {
		return nil, errs.IdRequired
	}
	m, _, err := u.svc.Get(ctx, id, true)
	if err != nil {
		return nil, fmt.Errorf("svc.Get: %w", err)
	}
	return m, nil
}

// Create — пароль задаёт админ, поэтому после первого входа пользователь обязан сменить свой.
func (u *Usecase) Create(ctx context.Context, obj *model.Edit, pass string) (int64, error) {
	me, err := session.Require(ctx, session.RoleAdmin)
	if err != nil {
		return 0, err
	}
	if obj.Role == nil || *obj.Role == "" {
		obj.Role = new(session.RoleViewer)
	}
	if obj.Active == nil {
		obj.Active = new(true)
	}
	f := util.Fields{}
	if obj.Login == nil {
		obj.Login = new("")
	}
	if obj.DisplayName == nil {
		obj.DisplayName = new("")
	}
	validate(f, obj)
	if code := password.Check(pass, *obj.Login); code != "" {
		f["password"] = code
	}
	if err = f.Err("Проверьте данные пользователя"); err != nil {
		return 0, err
	}

	hash, err := password.Hash(pass)
	if err != nil {
		return 0, fmt.Errorf("password.Hash: %w", err)
	}
	obj.PasswordHash = &hash
	obj.MustChangePassword = new(true)

	newId, err := u.svc.Create(ctx, obj)
	if err != nil {
		return 0, fmt.Errorf("svc.Create: %w", err)
	}
	u.audit.Log(ctx, me.Id, auditModel.UserCreate, newId)
	return newId, nil
}

// Update — pass не пустой → сброс пароля (пользователь сменит при входе, старые токены не работают).
// Себе нельзя менять роль, выключать вход и сбрасывать пароль здесь (свой пароль — в профиле):
// так админ не останется без админа.
func (u *Usecase) Update(ctx context.Context, id int64, obj *model.Edit, pass string) error {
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

	roleChanged := obj.Role != nil && *obj.Role != cur.Role
	deactivated := obj.Active != nil && !*obj.Active && cur.Active
	activeChanged := obj.Active != nil && *obj.Active != cur.Active
	if id == me.Id && (roleChanged || deactivated || pass != "") {
		return errs.ErrFull{Err: errs.CantChangeSelf, Desc: "Себе нельзя менять роль, отключать вход и сбрасывать пароль"}
	}

	f := util.Fields{}
	validate(f, obj)
	login := cur.Login
	if obj.Login != nil {
		login = *obj.Login
	}
	if pass != "" {
		if code := password.Check(pass, login); code != "" {
			f["password"] = code
		}
	}
	if err = f.Err("Проверьте данные пользователя"); err != nil {
		return err
	}

	if pass != "" {
		hash, err := password.Hash(pass)
		if err != nil {
			return fmt.Errorf("password.Hash: %w", err)
		}
		obj.PasswordHash = &hash
		obj.MustChangePassword = new(true)
		obj.BumpTokenVersion = true
	}
	if deactivated {
		obj.BumpTokenVersion = true
	}

	if err = u.svc.Update(ctx, id, obj); err != nil {
		return fmt.Errorf("svc.Update: %w", err)
	}

	u.audit.Log(ctx, me.Id, auditModel.UserUpdate, id)
	if roleChanged {
		u.audit.Log(ctx, me.Id, auditModel.UserRole, id)
	}
	if activeChanged {
		u.audit.Log(ctx, me.Id, auditModel.UserActive, id)
	}
	if pass != "" {
		u.audit.Log(ctx, me.Id, auditModel.UserPasswordReset, id)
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
	if id == me.Id {
		return errs.ErrFull{Err: errs.CantChangeSelf, Desc: "Себя удалить нельзя"}
	}
	if err = u.svc.Delete(ctx, id); err != nil {
		return fmt.Errorf("svc.Delete: %w", err)
	}
	u.audit.Log(ctx, me.Id, auditModel.UserDelete, id)
	return nil
}

// Unlock — снять блокировку входа (подбор пароля) со всех IP.
func (u *Usecase) Unlock(ctx context.Context, id int64) error {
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
	if err = u.locks.ResetLogin(ctx, cur.Login); err != nil {
		return fmt.Errorf("locks.ResetLogin: %w", err)
	}
	u.audit.Log(ctx, me.Id, auditModel.UserUnlock, id)
	return nil
}

// validate — переданные поля: обрезает пробелы, нормализует логин и телефон.
func validate(f util.Fields, obj *model.Edit) {
	if obj.DisplayName != nil {
		obj.DisplayName = new(f.Text("display_name", *obj.DisplayName, true, maxDisplayName))
	}
	if obj.Login != nil {
		login := auth.NormalizeLogin(*obj.Login)
		switch {
		case login == "":
			f["login"] = util.FieldRequired
		case !auth.LoginRe.MatchString(login):
			f["login"] = util.FieldInvalid
		}
		obj.Login = &login
	}
	if obj.Role != nil && !session.ValidRole(*obj.Role) {
		f["role"] = util.FieldInvalid
	}
	if obj.PersonId != nil && *obj.PersonId < 0 {
		f["person_id"] = util.FieldInvalid
	}
	if obj.Phone != nil {
		obj.Phone = new(f.Phone("phone", *obj.Phone))
	}
	if obj.Email != nil {
		obj.Email = new(f.Email("email", *obj.Email, maxEmail))
	}
}
