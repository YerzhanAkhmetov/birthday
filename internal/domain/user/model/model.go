package model

import (
	"errors"
	"time"

	commonModel "github.com/YerzhanAkhmetov/birthday/internal/domain/common/model"
)

// Main — пользователь (раунд 5). Хеш пароля сюда не входит: его читает только вход (Auth).
type Main struct {
	Id                 int64
	DisplayName        string
	Login              string
	MustChangePassword bool
	TokenVersion       int
	Role               string
	Active             bool
	PersonId           int64 // 0 — не связан с человеком в календаре
	Phone              string
	Email              string
	TgLinked           bool
	TgBlocked          bool // бот не смог написать (пользователь его заблокировал) — личку отвязали
	// личка в Telegram (решение 22): во сколько, за сколько дней, о ком
	DmTime       string // HH:MM
	DmDaysBefore int32
	DmFriends    bool
	DmColleagues bool
	DmRelatives  bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
	// AvatarVersion — мс времени изменения фото (user_avatar.updated_at); 0 — фото нет
	AvatarVersion int64
}

// Auth — то, что нужно для проверки пароля.
type Auth struct {
	Id           int64
	PasswordHash string
	Active       bool
}

type Edit struct {
	DisplayName        *string
	Login              *string
	PasswordHash       *string
	MustChangePassword *bool
	BumpTokenVersion   bool // +1 к token_version → старые токены перестают работать
	Role               *string
	Active             *bool
	PersonId           *int64 // 0 — отвязать
	Phone              *string
	Email              *string
	DmTime             *string
	DmDaysBefore       *int32
	DmFriends          *bool
	DmColleagues       *bool
	DmRelatives        *bool
	UpdatedAt          *time.Time
}

// DmDaysBeforeAllowed — «напомнить заранее»: нет / за 1 / 3 / 7 дней (тот же список — CHECK в миграции).
var DmDaysBeforeAllowed = []int32{0, 1, 3, 7}

type ListReq struct {
	commonModel.ListParams

	Q    *string // логин или имя
	Role *string
}

// TgLinkTTL — сколько живёт ссылка привязки Telegram (решение 22).
const TgLinkTTL = 15 * time.Minute

// Ошибки привязки Telegram (/start <код>).
var (
	// ErrTgCodeInvalid — код не найден, просрочен, уже использован или пользователь выключен.
	ErrTgCodeInvalid = errors.New("telegram link code invalid")
	// ErrTgTaken — этот Telegram уже привязан к другому аккаунту (решение 28).
	ErrTgTaken = errors.New("telegram already linked to another user")
)

// Сброс пароля админа через Telegram (шаг 12а-1): код из 6 цифр, 15 минут, 5 попыток.
const (
	PwdResetTTL         = 15 * time.Minute
	PwdResetMaxAttempts = 5
)

// ErrPwdResetCodeInvalid — код неверный, просрочен, сгорел (5 попыток), уже использован или его нет.
var ErrPwdResetCodeInvalid = errors.New("password reset code invalid")

// DmUser — кому слать напоминания в личку: активный, Telegram привязан.
type DmUser struct {
	Id           int64
	Login        string
	TgChatId     int64
	PersonId     int64 // 0 — не связан с человеком (себя не напоминаем)
	DmTime       string
	DmDaysBefore int32
	DmFriends    bool
	DmColleagues bool
	DmRelatives  bool
	DmErrorAt    time.Time // когда последний раз писали админам о сбое; zero — не писали
}
