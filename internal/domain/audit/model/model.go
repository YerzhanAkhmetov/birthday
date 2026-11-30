package model

import (
	"time"

	commonModel "github.com/YerzhanAkhmetov/birthday/internal/domain/common/model"
)

// Действия в журнале (решение 26). Только id — без ФИО и паролей.
const (
	UserCreate        = "user.create"
	UserUpdate        = "user.update"
	UserRole          = "user.role"
	UserActive        = "user.active"
	UserPasswordReset = "user.password_reset"
	UserDelete        = "user.delete"
	UserUnlock        = "user.unlock"
	UserPasswordTg    = "user.password_reset_tg" // админ сам сбросил пароль кодом из Telegram (шаг 12а-1)
	Login2faDenied    = "login.2fa_denied"       // админ нажал «Это не я»
	PersonDelete      = "person.delete"
	FamilyDelete      = "family.delete"
	ChatCreate        = "chat.create"
	ChatUpdate        = "chat.update"
	ChatDelete        = "chat.delete"
	ChatRecipients    = "chat.recipients"
	TemplateCreate    = "template.create"
	TemplateUpdate    = "template.update"
	TemplateDelete    = "template.delete"
)

type Main struct {
	Id          int64
	ActorUserId int64 // 0 — пользователя уже удалили
	Action      string
	TargetId    int64
	CreatedAt   time.Time
}

type ListReq struct {
	commonModel.ListParams

	ActorUserId *int64
	Action      *string
}
