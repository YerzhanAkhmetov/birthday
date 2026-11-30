package model

import (
	"time"

	commonModel "github.com/YerzhanAkhmetov/birthday/internal/domain/common/model"
)

// Виды личного контакта (решение 22). Тот же список — CHECK в миграции.
const (
	KindFriend    = "friend"
	KindColleague = "colleague"
)

var Kinds = []string{KindFriend, KindColleague}

// Main — личный друг или коллега. Видит только владелец (решение 22).
type Main struct {
	Id             int64
	OwnerUserId    int64
	Kind           string
	LastName       string
	FirstName      string
	MiddleName     string
	BirthDate      time.Time
	BirthYearKnown bool
	Note           string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type Edit struct {
	Kind           *string
	LastName       *string
	FirstName      *string
	MiddleName     *string
	BirthDate      *time.Time
	BirthYearKnown *bool
	Note           *string
	UpdatedAt      *time.Time
}

type ListReq struct {
	commonModel.ListParams

	OwnerUserId int64 // обязателен: всегда из сессии, не из запроса
	Kind        *string
	Q           *string // поиск по ФИО
}
