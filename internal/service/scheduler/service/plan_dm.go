package service

import (
	"fmt"
	"time"

	contactModel "github.com/YerzhanAkhmetov/birthday/internal/domain/contact/model"
	dmModel "github.com/YerzhanAkhmetov/birthday/internal/domain/dmlog/model"
	notifModel "github.com/YerzhanAkhmetov/birthday/internal/domain/notification/model"
	personModel "github.com/YerzhanAkhmetov/birthday/internal/domain/person/model"
	templateModel "github.com/YerzhanAkhmetov/birthday/internal/domain/template/model"
	userModel "github.com/YerzhanAkhmetov/birthday/internal/domain/user/model"
	"github.com/YerzhanAkhmetov/birthday/internal/service/greeting"
	tgModel "github.com/YerzhanAkhmetov/birthday/internal/service/telegram/model"
)

// Личка (решение 22): чистые функции — кому и что написать. Текст фиксированный, без шаблонов,
// и совпадает с примером в профиле (web/src/components/ProfileDrawer.vue, tgPreview).

// circle — подпись в скобках после имени (как CIRCLE на фронте). У родственников подписи нет.
var circle = map[string]string{contactModel.KindFriend: "друг", contactModel.KindColleague: "коллега"}

// dmSubject — о ком напоминаем: личный контакт или общий родственник.
type dmSubject struct {
	Subject string // dmModel.SubjectContact / SubjectPerson
	Id      int64
	Circle  string // «друг» / «коллега» / пусто
	Note    string // заметка контакта — только владельцу
	Who     greeting.Subject
}

type dmJob struct {
	User *userModel.DmUser
	Subj dmSubject
	Kind string
	Days int
}

// dmPlan — напоминания пользователю на дату today: друзья/коллеги — по галочкам, «Родные» — все люди
// общего календаря, кроме него самого (решение 27 п.9). В день — «🎂», ровно за dm_days_before — «⏰».
func dmPlan(today time.Time, u *userModel.DmUser, contacts []*contactModel.Main, relatives []*personModel.Main) []dmJob {
	var subjects []dmSubject
	for _, c := range contacts {
		if (c.Kind == contactModel.KindFriend && !u.DmFriends) || (c.Kind == contactModel.KindColleague && !u.DmColleagues) {
			continue
		}
		subjects = append(subjects, dmSubject{
			Subject: dmModel.SubjectContact, Id: c.Id, Circle: circle[c.Kind], Note: c.Note,
			Who: greeting.Subject{LastName: c.LastName, FirstName: c.FirstName, BirthDate: c.BirthDate, NoYear: !c.BirthYearKnown},
		})
	}
	if u.DmRelatives {
		for _, p := range relatives {
			if p.Id == u.PersonId {
				continue // себя не напоминаем
			}
			subjects = append(subjects, dmSubject{
				Subject: dmModel.SubjectPerson, Id: p.Id,
				Who: greeting.Subject{LastName: p.LastName, FirstName: p.FirstName, BirthDate: p.BirthDate, NoYear: !p.BirthYearKnown},
			})
		}
	}
	var jobs []dmJob
	for _, s := range subjects {
		n := greeting.NextBirthday(s.Who.BirthDate, today)
		switch {
		case n.Days == 0:
			jobs = append(jobs, dmJob{User: u, Subj: s, Kind: templateModel.KindDay})
		case u.DmDaysBefore > 0 && n.Days == int(u.DmDaysBefore):
			jobs = append(jobs, dmJob{User: u, Subj: s, Kind: templateModel.KindBefore, Days: n.Days})
		}
	}
	return jobs
}

// dmText — «🎂 Сегодня день рождения: Иванов Пётр — 30 лет (коллега)\nЗаметка: …»
// или «⏰ Через 3 дня день рождения: Иванов Пётр — 30 лет (коллега)». Без года — без возраста.
func dmText(j dmJob, today time.Time) string {
	s := j.Subj
	who := s.Who.FullName()
	if !s.Who.NoYear {
		who += " — " + greeting.YearsText(greeting.NextBirthday(s.Who.BirthDate, today).Age)
	}
	if s.Circle != "" {
		who += " (" + s.Circle + ")"
	}
	if j.Kind == templateModel.KindBefore {
		return fmt.Sprintf("⏰ Через %d %s день рождения: %s", j.Days, greeting.Plural(j.Days, "день", "дня", "дней"), who)
	}
	text := "🎂 Сегодня день рождения: " + who
	if s.Note != "" {
		text += "\nЗаметка: " + s.Note
	}
	return text
}

// dmNextAttempt — те же правила повторов, что у групп.
func dmNextAttempt(l *dmModel.Log, now time.Time) (int, bool) {
	if l == nil {
		return nextAttempt(nil, now)
	}
	return nextAttempt(&notifModel.Log{Status: l.Status, Attempts: l.Attempts, CreatedAt: l.CreatedAt}, now)
}

// dmErrText — причина для сообщения админу о сбое лички (403 сюда не попадает: это «пользователь заблокировал бота»).
func dmErrText(te *tgModel.Error) string {
	switch te.Kind {
	case tgModel.ErrBadRequest:
		return "Telegram не принял сообщение (" + te.Desc + ")"
	case tgModel.ErrRateLimited:
		return "Telegram просит подождать — слишком много сообщений"
	case tgModel.ErrDisabled:
		return te.UserText()
	}
	return "Telegram не отвечает"
}
