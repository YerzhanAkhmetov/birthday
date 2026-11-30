package model

import (
	"time"

	commonModel "github.com/YerzhanAkhmetov/birthday/internal/domain/common/model"
)

const ChannelTelegram = "telegram"

// DaysBeforeAllowed — «напомнить заранее»: нет / за 1 / 3 / 7 дней (тот же список — CHECK в миграции)
var DaysBeforeAllowed = []int32{0, 1, 3, 7}

// Main — чат Telegram, куда бот шлёт поздравления
type Main struct {
	Id               int64
	Name             string
	Channel          string
	ExternalId       int64
	NotifyTime       string // HH:MM
	DaysBefore       int32
	TemplateDayId    int64
	TemplateBeforeId int64 // 0 — не выбран
	LastError        string
	LastErrorAt      time.Time // нулевое — ошибок не было
	LastSentAt       time.Time // нулевое — ещё не отправляли
	RecipientIds     []int64
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type Edit struct {
	Name             *string
	ExternalId       *int64
	NotifyTime       *string
	DaysBefore       *int32
	TemplateDayId    *int64
	TemplateBeforeId *int64
	UpdatedAt        *time.Time
}

type ListReq struct {
	commonModel.ListParams
}
