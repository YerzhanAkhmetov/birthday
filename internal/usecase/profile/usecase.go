// Package profile — свой профиль (PUT /api/me), все роли: имя, телефон, почта, настройки лички Telegram
// и ФИО/дата **своей** записи в календаре (если пользователь связан с человеком, раунд 5 п.8).
// Чужой профиль и чужую запись так не поменять: id берутся только из сессии.
package profile

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/YerzhanAkhmetov/birthday/internal/domain/common/session"
	personModel "github.com/YerzhanAkhmetov/birthday/internal/domain/person/model"
	userModel "github.com/YerzhanAkhmetov/birthday/internal/domain/user/model"
	"github.com/YerzhanAkhmetov/birthday/internal/util"
)

const (
	maxDisplayName = 100
	maxEmail       = 254
	maxName        = 100
)

type UserServiceI interface {
	Get(ctx context.Context, id int64, errNE bool) (*userModel.Main, bool, error)
	Update(ctx context.Context, id int64, obj *userModel.Edit) error
	NewTgLinkCode(ctx context.Context, id int64, now time.Time) (string, time.Time, error)
	UnlinkTelegram(ctx context.Context, id int64) error
}

// BotI — бот Telegram (ссылка привязки).
type BotI interface {
	Enabled() bool
	ResolveUsername(ctx context.Context) (string, error)
}

type PersonServiceI interface {
	Get(ctx context.Context, id int64, errNE bool) (*personModel.Main, bool, error)
	Update(ctx context.Context, id int64, obj *personModel.Edit) error
}

type TxI interface {
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// Edit — что меняем. Person — только ФИО и дата (связи и семьи правит редактор/админ).
type Edit struct {
	User   userModel.Edit
	Person *personModel.Edit // nil — запись в календаре не трогаем
}

type Usecase struct {
	users   UserServiceI
	persons PersonServiceI
	tx      TxI
	bot     BotI
	now     func() time.Time
}

func New(users UserServiceI, persons PersonServiceI, tx TxI, bot BotI) *Usecase {
	return &Usecase{users: users, persons: persons, tx: tx, bot: bot, now: time.Now}
}

func (u *Usecase) Update(ctx context.Context, e *Edit) (*userModel.Main, error) {
	me, err := session.Require(ctx, session.RoleViewer)
	if err != nil {
		return nil, err
	}
	cur, _, err := u.users.Get(ctx, me.Id, true)
	if err != nil {
		return nil, fmt.Errorf("users.Get: %w", err)
	}

	f := util.Fields{}
	ue := userEdit(f, &e.User)

	var pe *personModel.Edit
	if e.Person != nil && hasPersonFields(e.Person) {
		if cur.PersonId == 0 {
			// не связан с человеком в календаре — менять нечего (связь задаёт админ)
			f["person"] = "not_linked"
		} else {
			pe, err = u.personEdit(ctx, f, cur.PersonId, e.Person)
			if err != nil {
				return nil, err
			}
		}
	}
	if err = f.Err("Проверьте данные профиля"); err != nil {
		return nil, err
	}

	err = u.tx.WithTx(ctx, func(ctx context.Context) error {
		if err := u.users.Update(ctx, me.Id, ue); err != nil {
			return fmt.Errorf("users.Update: %w", err)
		}
		if pe != nil {
			if err := u.persons.Update(ctx, cur.PersonId, pe); err != nil {
				return fmt.Errorf("persons.Update: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	res, _, err := u.users.Get(ctx, me.Id, true)
	if err != nil {
		return nil, fmt.Errorf("users.Get: %w", err)
	}
	return res, nil
}

// userEdit — только поля профиля: роль, вход, логин, пароль, связь с человеком отсюда не меняются.
func userEdit(f util.Fields, in *userModel.Edit) *userModel.Edit {
	out := &userModel.Edit{}
	if in.DisplayName != nil {
		out.DisplayName = new(f.Text("display_name", *in.DisplayName, true, maxDisplayName))
	}
	if in.Phone != nil {
		out.Phone = new(f.Phone("phone", *in.Phone))
	}
	if in.Email != nil {
		out.Email = new(f.Email("email", *in.Email, maxEmail))
	}
	if in.DmTime != nil {
		out.DmTime = new(f.HHMM("dm_time", *in.DmTime))
	}
	if in.DmDaysBefore != nil {
		if !slices.Contains(userModel.DmDaysBeforeAllowed, *in.DmDaysBefore) {
			f["dm_days_before"] = util.FieldInvalid
		}
		out.DmDaysBefore = in.DmDaysBefore
	}
	out.DmFriends = in.DmFriends
	out.DmColleagues = in.DmColleagues
	out.DmRelatives = in.DmRelatives
	return out
}

// personEdit — сливаем ФИО/дату с текущей записью и проверяем целиком.
func (u *Usecase) personEdit(ctx context.Context, f util.Fields, personId int64, in *personModel.Edit) (*personModel.Edit, error) {
	cur, found, err := u.persons.Get(ctx, personId, false)
	if err != nil {
		return nil, fmt.Errorf("persons.Get: %w", err)
	}
	if !found {
		f["person"] = "not_linked"
		return nil, nil
	}
	m := *cur
	if in.LastName != nil {
		m.LastName = *in.LastName
	}
	if in.FirstName != nil {
		m.FirstName = *in.FirstName
	}
	if in.MiddleName != nil {
		m.MiddleName = *in.MiddleName
	}
	if in.BirthDate != nil {
		m.BirthDate = *in.BirthDate
	}
	if in.BirthYearKnown != nil {
		m.BirthYearKnown = *in.BirthYearKnown
	}
	m.LastName = f.Text("last_name", m.LastName, true, maxName)
	m.FirstName = f.Text("first_name", m.FirstName, true, maxName)
	m.MiddleName = f.Text("middle_name", m.MiddleName, false, maxName)
	m.BirthDate = f.BirthDate("birth_date", m.BirthDate, m.BirthYearKnown, u.now())

	return &personModel.Edit{
		LastName:       &m.LastName,
		FirstName:      &m.FirstName,
		MiddleName:     &m.MiddleName,
		BirthDate:      &m.BirthDate,
		BirthYearKnown: &m.BirthYearKnown,
	}, nil
}

func hasPersonFields(e *personModel.Edit) bool {
	return e.LastName != nil || e.FirstName != nil || e.MiddleName != nil || e.BirthDate != nil || e.BirthYearKnown != nil
}
