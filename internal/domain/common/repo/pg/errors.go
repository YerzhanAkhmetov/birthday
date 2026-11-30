package common

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// Коды ошибок PostgreSQL, которые repo превращает в понятные ошибки домена.
const (
	pgUniqueViolation     = "23505"
	pgForeignKeyViolation = "23503"
)

// UniqueViolation — нарушено ограничение уникальности; возвращает имя ограничения.
func UniqueViolation(err error) (string, bool) {
	return pgCode(err, pgUniqueViolation)
}

// ForeignKeyViolation — ссылка на несуществующую запись (или удаление того, на что ссылаются).
func ForeignKeyViolation(err error) (string, bool) {
	return pgCode(err, pgForeignKeyViolation)
}

func pgCode(err error, code string) (string, bool) {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == code {
		return pgErr.ConstraintName, true
	}
	return "", false
}
