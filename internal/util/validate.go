package util

import (
	"net/mail"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/samber/lo"

	"github.com/YerzhanAkhmetov/birthday/internal/errs"
)

// Коды ошибок полей — фронт превращает их в понятный текст под полем.
const (
	FieldRequired = "required"
	FieldTooLong  = "too_long"
	FieldInvalid  = "invalid"
	FieldNotFound = "not_found"
	FieldTaken    = "taken" // уже занято (логин, человек у другого пользователя)
)

// Fields — накопитель ошибок проверки: «поле → код».
type Fields map[string]string

// Text — обрезает пробелы, проверяет обязательность и длину (в символах, не байтах).
func (f Fields) Text(key, v string, required bool, maxLen int) string {
	v = strings.TrimSpace(v)
	if v == "" {
		if required {
			f[key] = FieldRequired
		}
		return v
	}
	if utf8.RuneCountInString(v) > maxLen {
		f[key] = FieldTooLong
	}
	return v
}

// Err — nil, если ошибок нет; иначе errs.Invalid с полями.
func (f Fields) Err(desc string) error {
	if len(f) == 0 {
		return nil
	}
	return errs.Invalid(desc, f)
}

// Ids — без повторов; хоть один id ≤ 0 → ошибка поля.
func (f Fields) Ids(key string, ids []int64) []int64 {
	if lo.SomeBy(ids, func(id int64) bool { return id <= 0 }) {
		f[key] = FieldInvalid
	}
	return lo.Uniq(ids)
}

const (
	// UnknownBirthYear — год в дате, если год рождения неизвестен (високосный: 29 февраля допустимо, решение 17).
	// Тот же год — в CHECK миграций person и contact.
	UnknownBirthYear = 2000
	minBirthYear     = 1900
)

// BirthDate — дата рождения: обязательна; год неизвестен → год 2000; год < 1900 или дата в будущем → invalid.
// Общая проверка для родственников (person) и личных контактов (contact).
func (f Fields) BirthDate(key string, d time.Time, yearKnown bool, now time.Time) time.Time {
	switch {
	case d.IsZero():
		f[key] = FieldRequired
	case !yearKnown:
		return time.Date(UnknownBirthYear, d.Month(), d.Day(), 0, 0, 0, 0, time.UTC)
	case d.Year() < minBirthYear || d.After(now):
		f[key] = FieldInvalid
	}
	return d
}

var hhmmRe = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

// Phone — «+7 (701) 234-56-78», «87012345678» → «77012345678». Пусто — можно.
func (f Fields) Phone(key, s string) string {
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, s)
	if digits == "" {
		if strings.TrimSpace(s) != "" {
			f[key] = FieldInvalid
		}
		return ""
	}
	if len(digits) == 11 && digits[0] == '8' {
		digits = "7" + digits[1:]
	}
	if len(digits) != 11 || digits[0] != '7' {
		f[key] = FieldInvalid
	}
	return digits
}

// Email — пусто можно; иначе адрес вида a@b.c не длиннее maxLen.
func (f Fields) Email(key, s string, maxLen int) string {
	email := f.Text(key, s, false, maxLen)
	if email != "" && f[key] == "" {
		if a, err := mail.ParseAddress(email); err != nil || a.Address != email {
			f[key] = FieldInvalid
		}
	}
	return email
}

// HHMM — время «09:00».
func (f Fields) HHMM(key, s string) string {
	s = strings.TrimSpace(s)
	if !hhmmRe.MatchString(s) {
		f[key] = FieldInvalid
	}
	return s
}
