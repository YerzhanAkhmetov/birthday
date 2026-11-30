package greeting

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNextBirthday(t *testing.T) {
	cases := []struct {
		Name  string
		Birth time.Time
		Today time.Time
		Want  time.Time
		Days  int
		Age   int
	}{
		// ---- обычные даты ----
		{"сегодня", Date(1974, 3, 21), Date(2026, 3, 21), Date(2026, 3, 21), 0, 52},
		{"завтра", Date(1974, 3, 21), Date(2026, 3, 20), Date(2026, 3, 21), 1, 52},
		{"уже прошёл — следующий год", Date(1974, 3, 21), Date(2026, 3, 22), Date(2027, 3, 21), 364, 53},
		{"через Новый год", Date(1990, 1, 2), Date(2026, 12, 31), Date(2027, 1, 2), 2, 37},
		// ---- 29 февраля ----
		{"29.02 в невисокосный → 28.02", Date(2000, 2, 29), Date(2026, 2, 28), Date(2026, 2, 28), 0, 26},
		{"29.02 в високосный — 29-е", Date(2000, 2, 29), Date(2028, 2, 28), Date(2028, 2, 29), 1, 28},
		{"29.02: 1 марта невисокосного → следующий год", Date(2000, 2, 29), Date(2026, 3, 1), Date(2027, 2, 28), 364, 27},
		{"28.02 не путается с 29.02", Date(1999, 2, 28), Date(2028, 2, 28), Date(2028, 2, 28), 0, 29},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			n := NextBirthday(c.Birth, c.Today)
			assert.Equal(t, c.Want, n.Date)
			assert.Equal(t, c.Days, n.Days)
			assert.Equal(t, c.Age, n.Age)
		})
	}
}

func TestToday(t *testing.T) {
	almaty, err := time.LoadLocation("Asia/Almaty")
	assert.NoError(t, err)
	// 20:30 UTC 31 декабря — в Алматы (UTC+5) уже 1 января
	now := time.Date(2026, 12, 31, 20, 30, 0, 0, time.UTC)
	assert.Equal(t, Date(2027, 1, 1), Today(now, almaty))
	assert.Equal(t, Date(2026, 12, 31), Today(now, time.UTC))
}

func TestFill(t *testing.T) {
	kulyash := Subject{LastName: "Байсеитова", FirstName: "Куляш", BirthDate: Date(1974, 3, 21)}
	noYear := Subject{LastName: "Иванов", FirstName: "Пётр", BirthDate: Date(2000, 7, 1), NoYear: true}
	leap := Subject{LastName: "Ли", FirstName: "Ан", BirthDate: Date(2000, 2, 29)}
	const def = "🎉 Сегодня день рождения: {фио}!\nОт всей семьи поздравляем — здоровья, счастья и тепла! 🎂"
	const before = "⏰ Через {дней} день рождения:\n{фио} — {возраст} ({дата})"

	cases := []struct {
		Name    string
		Text    string
		Subject Subject
		Today   time.Time
		Days    int
		Want    string
	}{
		// ---- шаблоны по умолчанию (миграция 000003) ----
		{"в день", def, kulyash, Date(2026, 3, 21), 0,
			"🎉 Сегодня день рождения: Байсеитова Куляш!\nОт всей семьи поздравляем — здоровья, счастья и тепла! 🎂"},
		{"напоминание за 3 дня", before, kulyash, Date(2026, 3, 18), 3,
			"⏰ Через 3 дня день рождения:\nБайсеитова Куляш — 52 года (21 марта)"},
		{"напоминание за 1 день", before, kulyash, Date(2026, 3, 20), 1,
			"⏰ Через 1 день день рождения:\nБайсеитова Куляш — 52 года (21 марта)"},
		{"напоминание за 7 дней", before, kulyash, Date(2026, 3, 14), 7,
			"⏰ Через 7 дней день рождения:\nБайсеитова Куляш — 52 года (21 марта)"},
		// ---- без года рождения ----
		{"висящее « — » в конце строки убирается", "{фио} — {возраст}\nура", noYear, Date(2026, 7, 1), 0, "Иванов Пётр\nура"},
		{"висящее « — » в конце текста убирается", "{фио} — {возраст}", noYear, Date(2026, 7, 1), 0, "Иванов Пётр"},
		{"«, !» → «!»", "{имя}, {возраст}, !", noYear, Date(2026, 7, 1), 0, "Пётр, !"},
		{"« — » перед « (дата)» убирается (шаблон напоминания по умолчанию)", before, noYear, Date(2026, 6, 28), 3,
			"⏰ Через 3 дня день рождения:\nИванов Пётр (1 июля)"},
		{"тире внутри текста не трогаем", "Поздравляем — здоровья!", noYear, Date(2026, 7, 1), 0, "Поздравляем — здоровья!"},
		{"пустые скобки убираются", "{имя} ({возраст})", noYear, Date(2026, 7, 1), 0, "Пётр "},
		// ---- подстановки ----
		{"все подстановки", "{имя}|{фио}|{возраст}|{дата}|{дней}", kulyash, Date(2026, 3, 21), 5,
			"Куляш|Байсеитова Куляш|52 года|21 марта|5 дней"},
		{"возраст 21 год", "{возраст}", Subject{BirthDate: Date(2005, 3, 21)}, Date(2026, 3, 21), 0, "21 год"},
		{"возраст 11 лет", "{возраст}", Subject{BirthDate: Date(2015, 3, 21)}, Date(2026, 3, 21), 0, "11 лет"},
		{"29.02 — дата остаётся 29 февраля", "{дата}", leap, Date(2026, 2, 28), 0, "29 февраля"},
		{"без подстановок — как есть", "Просто текст", kulyash, Date(2026, 3, 21), 0, "Просто текст"},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			assert.Equal(t, c.Want, Fill(c.Text, c.Subject, c.Today, c.Days))
		})
	}
}

func TestPlural(t *testing.T) {
	cases := []struct {
		N    int
		Want string
	}{
		{0, "дней"}, {1, "день"}, {2, "дня"}, {4, "дня"}, {5, "дней"}, {11, "дней"}, {12, "дней"},
		{14, "дней"}, {21, "день"}, {22, "дня"}, {101, "день"}, {111, "дней"}, {-1, "день"},
	}
	for _, c := range cases {
		assert.Equal(t, c.Want, Plural(c.N, "день", "дня", "дней"), "n=%d", c.N)
	}
}
