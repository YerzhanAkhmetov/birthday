package model

import (
	"time"

	commonModel "github.com/YerzhanAkhmetov/birthday/internal/domain/common/model"
)

// Вид шаблона (решение 13)
const (
	KindDay    = "day"    // в день рождения
	KindBefore = "before" // напоминание заранее
)

// Main — шаблон сообщения для групп Telegram
type Main struct {
	Id        int64
	Name      string
	Kind      string
	Text      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Edit struct {
	Name      *string
	Kind      *string
	Text      *string
	UpdatedAt *time.Time
}

type ListReq struct {
	commonModel.ListParams

	Kind *string
}
