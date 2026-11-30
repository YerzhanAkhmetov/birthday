package model

import (
	"errors"
	"fmt"
	"time"
)

// ErrKind — что делать с ошибкой отправки.
type ErrKind int

const (
	// ErrTemporary — сеть, 5xx Telegram: повторить позже.
	ErrTemporary ErrKind = iota
	// ErrRateLimited — 429: повторить через RetryAfter.
	ErrRateLimited
	// ErrForbidden — 403: бота выгнали из группы / пользователь заблокировал бота. Повтор не поможет.
	ErrForbidden
	// ErrBadRequest — 400: чат не найден, неверный ID и т.п. Повтор не поможет.
	ErrBadRequest
	// ErrDisabled — токен бота не задан.
	ErrDisabled
)

// Error — ошибка отправки. В тексте нет токена бота (его вырезаем до записи в лог и в БД).
type Error struct {
	Kind       ErrKind
	Code       int           // HTTP-код Telegram, 0 — ответа не было
	RetryAfter time.Duration // для ErrRateLimited
	Desc       string        // описание от Telegram или причина сетевой ошибки
}

func (e *Error) Error() string {
	if e.Code > 0 {
		return fmt.Sprintf("telegram %d: %s", e.Code, e.Desc)
	}
	return "telegram: " + e.Desc
}

// Permanent — повтор не поможет (бот не в группе, чат не найден, бот не настроен).
func (e *Error) Permanent() bool {
	return e.Kind == ErrForbidden || e.Kind == ErrBadRequest || e.Kind == ErrDisabled
}

// AsError — ошибка отправки из цепочки; не Telegram (что-то иное) → считаем временной.
func AsError(err error) *Error {
	if e, ok := errors.AsType[*Error](err); ok {
		return e
	}
	return &Error{Kind: ErrTemporary, Desc: err.Error()}
}

// UserText — понятный админу текст (карточка чата, сообщение админу, ответ кнопки «Тест»).
func (e *Error) UserText() string {
	switch e.Kind {
	case ErrForbidden:
		return "Бот не в группе или его заблокировали — добавьте бота в чат снова"
	case ErrBadRequest:
		return "Telegram не принял сообщение (" + e.Desc + ") — проверьте ID чата"
	case ErrRateLimited:
		return "Telegram просит подождать — слишком много сообщений"
	case ErrDisabled:
		return "Бот не настроен — нет TELEGRAM_BOT_TOKEN"
	}
	return "Telegram не отвечает — попробуем ещё раз позже"
}

// ---- Входящие сообщения (getUpdates)

// Типы чатов Telegram
const (
	ChatPrivate    = "private"
	ChatGroup      = "group"
	ChatSupergroup = "supergroup"
)

// Update — одно входящее сообщение боту или нажатие кнопки (остальные виды обновлений не запрашиваем).
type Update struct {
	Id       int64     // update_id — для offset
	ChatId   int64     // 0 — в обновлении нет сообщения
	ChatType string    // private / group / supergroup / channel
	Text     string    // пусто — не текст (фото, стикер, вход в группу)
	Date     time.Time // когда отправлено
	Callback *Callback // нажали кнопку под сообщением бота (тогда ChatId = 0)
}

// Callback — нажатие inline-кнопки (callback_query).
type Callback struct {
	Id        string // для answerCallbackQuery
	FromId    int64  // кто нажал (id пользователя Telegram = id его лички с ботом)
	ChatId    int64  // где сообщение с кнопкой; 0 — сообщение слишком старое, Telegram его не прислал
	MessageId int64  // сообщение с кнопкой — его правим после нажатия
	Data      string // callback_data кнопки (до 64 байт)
}

// Button — inline-кнопка под сообщением: текст и что придёт боту при нажатии.
type Button struct {
	Text string
	Data string
}
