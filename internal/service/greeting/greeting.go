// Package greeting — даты дней рождения и текст поздравления по шаблону.
// Чистые функции без БД и часов: «сегодня» всегда передаётся снаружи.
// Подстановка повторяет fill на фронте (web/src/lib/chats.ts) — пример в редакторе = то, что уйдёт в Telegram.
package greeting

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Subject — кого поздравляем.
type Subject struct {
	LastName  string
	FirstName string
	BirthDate time.Time // год 2000, если год неизвестен
	NoYear    bool
}

// FullName — «Фамилия Имя» (решение 4: в Telegram без отчества).
func (s Subject) FullName() string {
	return s.LastName + " " + s.FirstName
}

// Next — ближайший день рождения начиная с today (включительно).
type Next struct {
	Date time.Time // дата праздника (29 февраля в невисокосный год → 28-е)
	Days int       // через сколько дней (0 — сегодня)
	Age  int       // сколько исполнится
}

// Date — календарная дата без времени (полночь UTC): так её и сравниваем, и пишем в БД (тип date).
func Date(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// Today — «сегодня» по часам в нужной таймзоне.
func Today(now time.Time, loc *time.Location) time.Time {
	t := now.In(loc)
	return Date(t.Year(), t.Month(), t.Day())
}

// dayIn — какого числа праздновать в году y: 29 февраля в невисокосный год → 28-е (раунд 3, п.4).
func dayIn(m time.Month, d, y int) int {
	if m == time.February && d == 29 && !isLeap(y) {
		return 28
	}
	return d
}

func isLeap(y int) bool {
	return y%4 == 0 && (y%100 != 0 || y%400 == 0)
}

// NextBirthday — ближайший день рождения от today (today — результат Date/Today).
func NextBirthday(birth, today time.Time) Next {
	m, d := birth.Month(), birth.Day()
	y := today.Year()
	n := Date(y, m, dayIn(m, d, y))
	if n.Before(today) {
		y++
		n = Date(y, m, dayIn(m, d, y))
	}
	return Next{Date: n, Days: int(n.Sub(today).Hours() / 24), Age: y - birth.Year()}
}

// ---- Подстановка

var (
	monthsGen = [...]string{"января", "февраля", "марта", "апреля", "мая", "июня", "июля", "августа",
		"сентября", "октября", "ноября", "декабря"}

	reDanglingDash = regexp.MustCompile(` — ( |\n|$)`)
)

// Plural — 1 день / 2 дня / 5 дней.
func Plural(n int, one, few, many string) string {
	n %= 100
	if n < 0 {
		n = -n
	}
	m := n % 10
	switch {
	case n > 10 && n < 20:
		return many
	case m > 1 && m < 5:
		return few
	case m == 1:
		return one
	}
	return many
}

func YearsText(n int) string {
	return fmt.Sprintf("%d %s", n, Plural(n, "год", "года", "лет"))
}

// Fill — текст шаблона для одного человека. today — дата, от которой считаем возраст
// (для напоминания — дата отправки: возраст тот, что исполнится в ближайший день рождения).
// days — «через сколько дней» для {дней}. Без года рождения {возраст} пустой, висящие « — » (в конце строки
// и перед « (дата)»), «, !», «()» убираются.
func Fill(text string, s Subject, today time.Time, days int) string {
	n := NextBirthday(s.BirthDate, today)
	age := ""
	if !s.NoYear {
		age = YearsText(n.Age)
	}
	r := strings.NewReplacer(
		"{имя}", s.FirstName,
		"{фио}", s.FullName(),
		"{возраст}", age,
		"{дата}", fmt.Sprintf("%d %s", s.BirthDate.Day(), monthsGen[s.BirthDate.Month()-1]),
		"{дней}", fmt.Sprintf("%d %s", days, Plural(days, "день", "дня", "дней")),
	)
	out := r.Replace(text)
	out = reDanglingDash.ReplaceAllString(out, "$1")
	out = strings.ReplaceAll(out, ", !", "!")
	out = strings.ReplaceAll(out, "()", "")
	return out
}
