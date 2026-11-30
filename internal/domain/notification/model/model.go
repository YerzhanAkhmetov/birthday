package model

import "time"

// Статус записи журнала (CHECK в миграции 000003)
const (
	StatusSent   = "sent"
	StatusFailed = "failed" // ещё не дошло: идёт попытка или ждём повтора
)

// MaxAttempts — до 3 попыток в течение часа (раунд 2, п.5).
const MaxAttempts = 3

// Key — одно сообщение: кому (человек), куда (чат), за какой день, какое (в день / заранее).
type Key struct {
	PersonId   int64
	ChatId     int64
	NotifyDate time.Time // дата отправки (полночь UTC — тип date)
	Kind       string    // day / before
}

// Log — запись журнала отправок в группы (защита от повторов, раунд 1 п.6).
type Log struct {
	Key
	Status    string
	Attempts  int
	CreatedAt time.Time // время первой попытки — от него считаем повторы
}
