package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	chatModel "github.com/YerzhanAkhmetov/birthday/internal/domain/chat/model"
	notifModel "github.com/YerzhanAkhmetov/birthday/internal/domain/notification/model"
	personModel "github.com/YerzhanAkhmetov/birthday/internal/domain/person/model"
	"github.com/YerzhanAkhmetov/birthday/internal/service/greeting"
)

func person(id int64, y int, m time.Month, d int) *personModel.Main {
	return &personModel.Main{Id: id, LastName: "Фам", FirstName: "Имя", BirthDate: greeting.Date(y, m, d), BirthYearKnown: true}
}

type planned struct {
	ChatId, PersonId int64
	Kind             string
	Days             int
}

func TestPlan(t *testing.T) {
	persons := map[int64]*personModel.Main{
		1: person(1, 1974, 3, 21), // 21 марта
		2: person(2, 1990, 3, 24), // 24 марта
		3: person(3, 2000, 2, 29), // 29 февраля
		4: person(4, 1985, 3, 21), // тоже 21 марта
		5: person(5, 1980, 1, 1),  // 1 января
	}
	chat := func(id int64, before int32, recips ...int64) *chatModel.Main {
		return &chatModel.Main{Id: id, DaysBefore: before, RecipientIds: recips}
	}

	cases := []struct {
		Name  string
		Today time.Time
		Chats []*chatModel.Main
		Want  []planned
	}{
		// ---- в день рождения ----
		{"сегодня ДР — поздравление", greeting.Date(2026, 3, 21), []*chatModel.Main{chat(10, 0, 1)},
			[]planned{{10, 1, "day", 0}}},
		{"два именинника — по сообщению на каждого, по порядку id", greeting.Date(2026, 3, 21), []*chatModel.Main{chat(10, 0, 4, 1)},
			[]planned{{10, 1, "day", 0}, {10, 4, "day", 0}}},
		{"человек в двух чатах — в оба", greeting.Date(2026, 3, 21), []*chatModel.Main{chat(10, 0, 1), chat(11, 0, 1)},
			[]planned{{10, 1, "day", 0}, {11, 1, "day", 0}}},
		{"не получатель — ничего", greeting.Date(2026, 3, 21), []*chatModel.Main{chat(10, 0, 2)}, nil},
		{"получателей нет — ничего", greeting.Date(2026, 3, 21), []*chatModel.Main{chat(10, 3)}, nil},
		{"удалённый человек (нет в persons) — пропуск", greeting.Date(2026, 3, 21), []*chatModel.Main{chat(10, 0, 99, 1)},
			[]planned{{10, 1, "day", 0}}},
		{"через Новый год", greeting.Date(2027, 1, 1), []*chatModel.Main{chat(10, 0, 5)}, []planned{{10, 5, "day", 0}}},
		// ---- заранее ----
		{"ровно за 3 дня — напоминание", greeting.Date(2026, 3, 21), []*chatModel.Main{chat(10, 3, 2)},
			[]planned{{10, 2, "before", 3}}},
		{"за 2 дня при «за 3» — ничего (напоминаем один раз)", greeting.Date(2026, 3, 22), []*chatModel.Main{chat(10, 3, 2)}, nil},
		{"за 1 день при «за 3» — ничего", greeting.Date(2026, 3, 23), []*chatModel.Main{chat(10, 3, 2)}, nil},
		{"в сам день при «за 3» — поздравление", greeting.Date(2026, 3, 24), []*chatModel.Main{chat(10, 3, 2)},
			[]planned{{10, 2, "day", 0}}},
		{"«заранее = нет» — только в день", greeting.Date(2026, 3, 21), []*chatModel.Main{chat(10, 0, 2)}, nil},
		{"за неделю через Новый год", greeting.Date(2026, 12, 25), []*chatModel.Main{chat(10, 7, 5)},
			[]planned{{10, 5, "before", 7}}},
		{"один ДР сегодня, другой через 3 дня", greeting.Date(2026, 3, 21), []*chatModel.Main{chat(10, 3, 1, 2)},
			[]planned{{10, 1, "day", 0}, {10, 2, "before", 3}}},
		// ---- 29 февраля ----
		{"29.02 в невисокосный — 28-го", greeting.Date(2026, 2, 28), []*chatModel.Main{chat(10, 0, 3)},
			[]planned{{10, 3, "day", 0}}},
		{"29.02 в невисокосный — 1 марта ничего", greeting.Date(2026, 3, 1), []*chatModel.Main{chat(10, 0, 3)}, nil},
		{"29.02 в високосный — 29-го, а 28-го нет", greeting.Date(2028, 2, 28), []*chatModel.Main{chat(10, 0, 3)}, nil},
		{"29.02 в високосный — 29-го", greeting.Date(2028, 2, 29), []*chatModel.Main{chat(10, 0, 3)},
			[]planned{{10, 3, "day", 0}}},
		{"29.02 за 3 дня в невисокосный — 25.02", greeting.Date(2026, 2, 25), []*chatModel.Main{chat(10, 3, 3)},
			[]planned{{10, 3, "before", 3}}},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			var got []planned
			for _, j := range plan(c.Today, c.Chats, persons) {
				got = append(got, planned{j.Chat.Id, j.Person.Id, j.Kind, j.Days})
			}
			assert.Equal(t, c.Want, got)
		})
	}
}

func TestDue(t *testing.T) {
	at := func(h, m int) time.Time { return time.Date(2026, 3, 21, h, m, 0, 0, time.UTC) }
	cases := []struct {
		Name   string
		Notify string
		Now    time.Time
		Want   bool
	}{
		// ---- обычное время ----
		{"ещё рано", "09:00", at(8, 59), false},
		{"ровно в 09:00", "09:00", at(9, 0), true},
		{"досылка днём (сервер лежал утром)", "09:00", at(15, 30), true},
		{"досылка в 21:59", "09:00", at(21, 59), true},
		{"в 22:00 уже нет", "09:00", at(22, 0), false},
		{"ночью нет", "09:00", at(23, 30), false},
		{"полночь", "00:00", at(0, 0), true},
		// ---- время чата позже 22:00 ----
		{"чат на 22:30 — в 22:30 шлём", "22:30", at(22, 30), true},
		{"чат на 22:30 — в 23:59 ещё досылаем", "22:30", at(23, 59), true},
		{"чат на 22:30 — в 22:00 рано", "22:30", at(22, 0), false},
		// ---- кривое время ----
		{"пустое", "", at(12, 0), false},
		{"мусор", "9ч", at(12, 0), false},
		{"25:00", "25:00", at(12, 0), false},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			assert.Equal(t, c.Want, due(c.Notify, c.Now))
		})
	}
}

func TestNextAttempt(t *testing.T) {
	first := time.Date(2026, 3, 21, 9, 0, 0, 0, time.UTC)
	log := func(status string, attempts int) *notifModel.Log {
		return &notifModel.Log{Status: status, Attempts: attempts, CreatedAt: first}
	}
	cases := []struct {
		Name     string
		Log      *notifModel.Log
		Now      time.Time
		WantPrev int
		WantOk   bool
	}{
		// ---- первая попытка ----
		{"записи нет — первая попытка", nil, first, 0, true},
		// ---- уже ушло / кончились попытки ----
		{"уже отправлено", log("sent", 1), first.Add(time.Hour), 0, false},
		{"3 попытки — всё", log("failed", 3), first.Add(time.Hour), 0, false},
		// ---- повторы 0 → 10 → 40 мин ----
		{"после 1-й рано (9 мин)", log("failed", 1), first.Add(9 * time.Minute), 0, false},
		{"после 1-й через 10 мин — 2-я", log("failed", 1), first.Add(10 * time.Minute), 1, true},
		{"после 2-й рано (39 мин)", log("failed", 2), first.Add(39 * time.Minute), 0, false},
		{"после 2-й через 40 мин — 3-я", log("failed", 2), first.Add(40 * time.Minute), 2, true},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			prev, ok := nextAttempt(c.Log, c.Now)
			assert.Equal(t, c.WantOk, ok)
			assert.Equal(t, c.WantPrev, prev)
		})
	}
}
