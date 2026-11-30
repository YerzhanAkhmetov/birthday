package service

import (
	"slices"
	"strconv"
	"strings"
	"time"

	chatModel "github.com/YerzhanAkhmetov/birthday/internal/domain/chat/model"
	notifModel "github.com/YerzhanAkhmetov/birthday/internal/domain/notification/model"
	personModel "github.com/YerzhanAkhmetov/birthday/internal/domain/person/model"
	templateModel "github.com/YerzhanAkhmetov/birthday/internal/domain/template/model"
	"github.com/YerzhanAkhmetov/birthday/internal/service/greeting"
)

// Чистые функции планировщика — без БД и часов, тестируются таблицами (plan_test.go).

const (
	// досылаем сегодняшнее не позже 22:00 — ночью в группу не пишем (решение 28)
	sendUntilMinute = 22 * 60
	dayMinutes      = 24 * 60
)

// Повторы (решение 27): 1-я попытка сразу, 2-я — через 10 мин, 3-я — ещё через 30 мин (от первой — 40).
var retryAfterFirst = [notifModel.MaxAttempts]time.Duration{0, 10 * time.Minute, 40 * time.Minute}

// job — одно сообщение: в чат, о человеке, вид (в день / заранее).
type job struct {
	Chat   *chatModel.Main
	Person *personModel.Main
	Kind   string
	Days   int // через сколько дней день рождения (0 — сегодня)
}

// plan — кого и в какой чат поздравлять на дату today (решения 6, 11, 12, 27).
// В день рождения — шаблон «в день»; ровно за days_before дней — напоминание (один раз).
// 29 февраля в невисокосный год — 28-го. Получатель удалён — его просто нет в persons.
func plan(today time.Time, chats []*chatModel.Main, persons map[int64]*personModel.Main) []job {
	var jobs []job
	for _, c := range chats {
		ids := slices.Sorted(slices.Values(c.RecipientIds))
		for _, id := range ids {
			p, ok := persons[id]
			if !ok {
				continue
			}
			n := greeting.NextBirthday(p.BirthDate, today)
			switch {
			case n.Days == 0:
				jobs = append(jobs, job{Chat: c, Person: p, Kind: templateModel.KindDay})
			case c.DaysBefore > 0 && n.Days == int(c.DaysBefore):
				jobs = append(jobs, job{Chat: c, Person: p, Kind: templateModel.KindBefore, Days: n.Days})
			}
		}
	}
	return jobs
}

// due — пора ли слать в чат: время чата уже наступило и ещё не поздно.
// Время чата позже 22:00 (админ сам так выбрал) — досылаем до полуночи.
func due(notifyTime string, nowLocal time.Time) bool {
	nt, ok := parseHHMM(notifyTime)
	if !ok {
		return false
	}
	now := nowLocal.Hour()*60 + nowLocal.Minute()
	until := sendUntilMinute
	if nt >= sendUntilMinute {
		until = dayMinutes
	}
	return now >= nt && now < until
}

func parseHHMM(s string) (int, bool) {
	h, m, ok := strings.Cut(s, ":")
	if !ok {
		return 0, false
	}
	hh, err1 := strconv.Atoi(h)
	mm, err2 := strconv.Atoi(m)
	if err1 != nil || err2 != nil || hh < 0 || hh > 23 || mm < 0 || mm > 59 {
		return 0, false
	}
	return hh*60 + mm, true
}

// nextAttempt — можно ли сейчас пробовать и сколько попыток уже было (для Claim).
// Нет записи → первая попытка. Ушло / попытки кончились / рано для повтора → нельзя.
func nextAttempt(l *notifModel.Log, now time.Time) (int, bool) {
	if l == nil {
		return 0, true
	}
	if l.Status == notifModel.StatusSent || l.Attempts >= notifModel.MaxAttempts {
		return 0, false
	}
	if l.Attempts < 1 { // запись есть, а попыток нет — так не бывает, но не зависаем
		return l.Attempts, true
	}
	if now.Before(l.CreatedAt.Add(retryAfterFirst[l.Attempts])) {
		return 0, false
	}
	return l.Attempts, true
}
