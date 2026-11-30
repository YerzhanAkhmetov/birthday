package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	contactModel "github.com/YerzhanAkhmetov/birthday/internal/domain/contact/model"
	userModel "github.com/YerzhanAkhmetov/birthday/internal/domain/user/model"
	"github.com/YerzhanAkhmetov/birthday/internal/service/greeting"
	tgModel "github.com/YerzhanAkhmetov/birthday/internal/service/telegram/model"
)

// Сегодня (newEnv) — 21 марта 2026, 09:00. Куляш (person 1) — именинница, Пётр (person 2) — через 3 дня, без года.

func dmEnv(t *testing.T) *env {
	t.Helper()
	e := newEnv(t)
	e.chats.items = nil // группы здесь не проверяем
	e.users.dm = []*userModel.DmUser{{
		Id: 5, Login: "erlan", TgChatId: userTg, PersonId: 1, // сам — Куляш
		DmTime: "09:00", DmDaysBefore: 3, DmFriends: true, DmColleagues: false, DmRelatives: true,
	}}
	e.contacts.items = []*contactModel.Main{
		{Id: 11, OwnerUserId: 5, Kind: "friend", LastName: "Ли", FirstName: "Ан", BirthDate: greeting.Date(1990, 3, 21),
			BirthYearKnown: true, Note: "любит кофе"},
		{Id: 12, OwnerUserId: 5, Kind: "colleague", LastName: "Ким", FirstName: "Ая", BirthDate: greeting.Date(1985, 3, 21),
			BirthYearKnown: true}, // коллеги выключены
		{Id: 13, OwnerUserId: 5, Kind: "friend", LastName: "Тен", FirstName: "Ли", BirthDate: greeting.Date(2000, 3, 24)},
		{Id: 14, OwnerUserId: 6, Kind: "friend", LastName: "Чужой", FirstName: "Друг", BirthDate: greeting.Date(1990, 3, 21),
			BirthYearKnown: true}, // чужой контакт
	}
	return e
}

var dmWant = []string{
	"🎂 Сегодня день рождения: Ли Ан — 36 лет (друг)\nЗаметка: любит кофе",
	"⏰ Через 3 дня день рождения: Тен Ли (друг)",
	"⏰ Через 3 дня день рождения: Иванов Пётр", // родственник; себя (Куляш) не напоминаем
}

func TestDm_Sends(t *testing.T) {
	e := dmEnv(t)
	e.tick(t)
	assert.Equal(t, dmWant, e.texts(userTg))
	assert.Empty(t, e.texts(adminTg))

	e.now = e.now.Add(time.Hour) // повторный тик — журнал не даёт повторить
	e.tick(t)
	assert.Len(t, e.texts(userTg), 3)
}

func TestDm_Filters(t *testing.T) {
	cases := []struct {
		Name string
		Edit func(u *userModel.DmUser)
		Want []string
	}{
		{"время ещё не наступило", func(u *userModel.DmUser) { u.DmTime = "10:00" }, nil},
		{"всё выключено", func(u *userModel.DmUser) { u.DmFriends, u.DmRelatives = false, false }, nil},
		{"только родные", func(u *userModel.DmUser) { u.DmFriends = false }, []string{dmWant[2]}},
		{"без «заранее»", func(u *userModel.DmUser) { u.DmDaysBefore = 0 }, []string{dmWant[0]}},
		{"не связан с человеком — Куляш тоже родственница", func(u *userModel.DmUser) { u.PersonId = 0; u.DmFriends = false },
			[]string{"🎂 Сегодня день рождения: Байсеитова Куляш — 52 года", dmWant[2]}},
		{"коллеги включены", func(u *userModel.DmUser) { u.DmRelatives = false; u.DmColleagues = true },
			[]string{dmWant[0], "🎂 Сегодня день рождения: Ким Ая — 41 год (коллега)", dmWant[1]}},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			e := dmEnv(t)
			c.Edit(e.users.dm[0])
			e.tick(t)
			assert.Equal(t, c.Want, e.texts(userTg))
		})
	}
}

func TestDm_BlockedByUser(t *testing.T) {
	e := dmEnv(t)
	e.bot.dmReplies = []error{&tgModel.Error{Kind: tgModel.ErrForbidden, Code: 403, Desc: "bot was blocked by the user"}}
	e.tick(t)
	assert.Len(t, e.texts(userTg), 1, "после 403 остальные сообщения этому пользователю не шлём")
	assert.Contains(t, e.users.blocked, int64(5), "Telegram отвязан")
	assert.Empty(t, e.texts(adminTg), "пользователь сам заблокировал — админу не пишем")

	e.now = e.now.Add(time.Hour)
	e.tick(t)
	assert.Len(t, e.texts(userTg), 1)
}

func TestDm_ThreeFailuresAlertAdminOnce(t *testing.T) {
	e := dmEnv(t)
	temp := &tgModel.Error{Kind: tgModel.ErrTemporary, Desc: "timeout"}
	e.bot.dmReplies = []error{temp, temp, temp, temp, temp, temp, temp, temp, temp}
	for _, add := range []time.Duration{0, 10 * time.Minute, 30 * time.Minute, 30 * time.Minute} {
		e.now = e.now.Add(add)
		e.tick(t)
	}
	assert.Len(t, e.texts(userTg), 9, "по 3 попытки на каждое из трёх сообщений")
	assert.Equal(t, []string{"⚠️ Не удалось отправить напоминание пользователю «erlan»: Telegram не отвечает."},
		e.texts(adminTg), "три сбоя за день — одно сообщение админу, без ФИО")
	assert.Empty(t, e.users.blocked)
}

func TestDm_ErrorAlertedTodayAlready(t *testing.T) {
	e := dmEnv(t)
	e.users.dm[0].DmErrorAt = e.now.Add(-time.Hour)
	e.bot.dmReplies = []error{&tgModel.Error{Kind: tgModel.ErrBadRequest, Code: 400, Desc: "chat not found"}}
	e.tick(t)
	assert.Empty(t, e.texts(adminTg))
}

func TestDmText(t *testing.T) {
	today := greeting.Date(2026, 3, 21)
	subj := func(noYear bool, circle, note string) dmSubject {
		return dmSubject{Circle: circle, Note: note,
			Who: greeting.Subject{LastName: "Иванов", FirstName: "Пётр", BirthDate: greeting.Date(1996, 3, 22), NoYear: noYear}}
	}
	cases := []struct {
		Name string
		Job  dmJob
		Want string
	}{
		{"в день, коллега, заметка", dmJob{Subj: subj(false, "коллега", "любит чай"), Kind: "day"},
			"🎂 Сегодня день рождения: Иванов Пётр — 30 лет (коллега)\nЗаметка: любит чай"},
		{"в день, без года, без заметки", dmJob{Subj: subj(true, "друг", ""), Kind: "day"},
			"🎂 Сегодня день рождения: Иванов Пётр (друг)"},
		{"родственник — без подписи", dmJob{Subj: subj(false, "", ""), Kind: "day"},
			"🎂 Сегодня день рождения: Иванов Пётр — 30 лет"},
		{"заранее за 1 день, заметки нет", dmJob{Subj: subj(false, "друг", "любит чай"), Kind: "before", Days: 1},
			"⏰ Через 1 день день рождения: Иванов Пётр — 30 лет (друг)"},
		{"заранее за 7 дней", dmJob{Subj: subj(true, "коллега", ""), Kind: "before", Days: 7},
			"⏰ Через 7 дней день рождения: Иванов Пётр (коллега)"},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			assert.Equal(t, c.Want, dmText(c.Job, today))
		})
	}
}
