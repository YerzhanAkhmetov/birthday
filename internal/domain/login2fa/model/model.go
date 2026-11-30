// Package model — подтверждение входа админа в Telegram (2FA, решения 26–29).
package model

import (
	"regexp"
	"strings"
	"time"
)

// TTL — сколько ждём нажатия «Это я / Это не я».
const TTL = 5 * time.Minute

// Статусы — тот же список, что CHECK в миграции 000004.
const (
	StatusPending = "pending"
	StatusOk      = "ok"
	StatusDenied  = "denied"
)

// IdRe — id ожидания: UUID в нижнем регистре (мусор отсекаем до запроса в БД).
var IdRe = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// Main — одно ожидание подтверждения.
type Main struct {
	Id        string
	UserId    int64
	Ip        string
	Status    string
	ExpiresAt time.Time
	CreatedAt time.Time
}

// Expired — время вышло, а ответа так и не было.
func (m *Main) Expired(now time.Time) bool {
	return m.Status == StatusPending && !now.Before(m.ExpiresAt)
}

// ---- Кнопки в Telegram: callback_data = «2fa:ok:<id>» / «2fa:no:<id>» (43 байта при лимите 64)

const (
	cbOk = "2fa:ok:"
	cbNo = "2fa:no:"
)

// CallbackData — что придёт боту при нажатии кнопки.
func CallbackData(id string, ok bool) string {
	if ok {
		return cbOk + id
	}
	return cbNo + id
}

// ParseCallback — «2fa:ok:<id>» → id, true; не наша кнопка → valid = false.
func ParseCallback(data string) (id string, ok, valid bool) {
	switch {
	case strings.HasPrefix(data, cbOk):
		id, ok = data[len(cbOk):], true
	case strings.HasPrefix(data, cbNo):
		id = data[len(cbNo):]
	default:
		return "", false, false
	}
	return id, ok, IdRe.MatchString(id)
}
