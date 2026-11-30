package model

import "time"

// Кого поздравляем (CHECK в миграции 000003): личный контакт или общий родственник.
const (
	SubjectContact = "contact"
	SubjectPerson  = "person"
)

// Статусы и число попыток — как у групп (notification_log).
const (
	StatusSent   = "sent"
	StatusFailed = "failed"
	MaxAttempts  = 3
)

// Key — одно сообщение в личку: кому (пользователь), о ком, за какой день, какое (в день / заранее).
type Key struct {
	UserId     int64
	Subject    string
	SubjectId  int64
	NotifyDate time.Time // полночь UTC — тип date
	Kind       string    // day / before
}

// Log — запись журнала dm_log (защита от повторов, решение 22).
type Log struct {
	Key
	Status    string
	Attempts  int
	CreatedAt time.Time // время первой попытки
}
