// Package password — хеш bcrypt и правила пароля (решение 26).
package password

import (
	_ "embed"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

const (
	cost     = 12
	MinRunes = 8  // 10 — много, будут забывать (решение пользователя)
	MaxBytes = 72 // больше bcrypt не учитывает
)

// Коды ошибок поля пароля — фронт показывает понятный текст.
const (
	FieldTooShort = "too_short"
	FieldTooLong  = "too_long"
	FieldCommon   = "too_common" // есть в списке частых или это логин + цифры
)

//go:embed common.txt
var commonRaw string

var common = func() map[string]struct{} {
	m := make(map[string]struct{}, 10000)
	for line := range strings.Lines(commonRaw) {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") {
			m[line] = struct{}{}
		}
	}
	return m
}()

// dummyHash — для несуществующего логина тоже считаем bcrypt: по времени ответа не понять, есть ли логин.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy-password-for-timing"), cost)

// Check — код ошибки поля или "" (пароль подходит).
func Check(pass, login string) string {
	if utf8.RuneCountInString(pass) < MinRunes {
		return FieldTooShort
	}
	if len(pass) > MaxBytes {
		return FieldTooLong
	}
	if _, ok := common[strings.ToLower(pass)]; ok {
		return FieldCommon
	}
	// «логин + цифры/знаки» (dimash123, Admin-2026!) подбирают первым делом
	if l := lettersOnly(login); l != "" && lettersOnly(pass) == l {
		return FieldCommon
	}
	return ""
}

// lettersOnly — только буквы в нижнем регистре.
func lettersOnly(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

func Hash(pass string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(pass), cost)
	if err != nil {
		return "", fmt.Errorf("bcrypt: %w", err)
	}
	return string(h), nil
}

// Verify — пароль совпал с хешем. Пустой hash → сверяем с «пустышкой» (время то же) и возвращаем false.
func Verify(hash, pass string) bool {
	if len(pass) > MaxBytes {
		pass = pass[:MaxBytes]
	}
	if hash == "" {
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(pass))
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pass)) == nil
}
