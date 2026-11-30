package errs

import "errors"

type Err string

func (e Err) Error() string {
	return string(e)
}

// common errors
const (
	ServiceNA         = Err("service_not_available")
	NotImplemented    = Err("not_implemented")
	InvalidConfig     = Err("invalid_config")
	NoPermission      = Err("no_permission")
	ObjectNotFound    = Err("object_not_found")
	NoRows            = Err("err_no_rows")
	NotAuthorized     = Err("not_authorized")
	InvalidRequest    = Err("invalid_request")
	IncorrectPageSize = Err("incorrect_page_size")
	IdRequired        = Err("id_required")
)

// birthday: ошибки предметной области (код уходит клиенту, фронт показывает понятный текст)
const (
	TemplateInUse        = Err("template_in_use")         // шаблон выбран в чате — сначала выбрать там другой
	TemplateLastOfKind   = Err("template_last_of_kind")   // последний шаблон своего вида
	ChatExternalIdExists = Err("chat_external_id_exists") // чат с таким ID Telegram уже добавлен
	TelegramFailed       = Err("telegram_failed")         // Telegram не принял сообщение — текст причины в desc
	BotDisabled          = Err("bot_disabled")            // TELEGRAM_BOT_TOKEN не задан

	// вход и права (решение 26)
	InvalidCredentials = Err("invalid_credentials")  // «Неверный логин или пароль» — не выдаём, есть ли логин
	TooManyAttempts    = Err("too_many_attempts")    // блокировка «логин + IP» или лимит IP
	MustChangePassword = Err("must_change_password") // пароль задал админ — сначала сменить свой
	CantChangeSelf     = Err("cant_change_self")     // себе роль/вход/удаление менять нельзя
	PathNotFound       = Err("path_not_found")       // нет такой ручки
)

// HTTPStatus — HTTP-код ответа по коду ошибки (фронт смотрит и на код, и на статус).
func HTTPStatus(code string) int {
	switch Err(code) {
	case NotAuthorized, InvalidCredentials:
		return 401
	case NoPermission, MustChangePassword, CantChangeSelf:
		return 403
	case ObjectNotFound, PathNotFound:
		return 404
	case TemplateInUse, TemplateLastOfKind, ChatExternalIdExists:
		return 409
	case TooManyAttempts:
		return 429
	case BotDisabled:
		return 503
	case TelegramFailed:
		return 502
	case ServiceNA:
		return 500
	}
	return 400
}

// Invalid — ошибка проверки полей: fields — «поле → код» (required, too_long, not_found, invalid …).
func Invalid(desc string, fields map[string]string) error {
	return ErrFull{Err: InvalidRequest, Desc: desc, Fields: fields}
}

type ErrFull struct {
	Err    error
	Desc   string
	Fields map[string]string
}

func (e ErrFull) Error() string {
	return e.Err.Error() + ", desc: " + e.Desc
}

// AsErr extracts an Err from the error chain regardless of whether it was
// returned as a value (Err) or a pointer (*Err).
func AsErr(err error) (Err, bool) {
	if e, ok := errors.AsType[Err](err); ok {
		return e, true
	}
	if e, ok := errors.AsType[*Err](err); ok && e != nil {
		return *e, true
	}
	return "", false
}

// AsErrFull extracts an ErrFull from the error chain regardless of whether it
// was returned as a value (ErrFull) or a pointer (*ErrFull).
func AsErrFull(err error) (ErrFull, bool) {
	if e, ok := errors.AsType[ErrFull](err); ok {
		return e, true
	}
	if e, ok := errors.AsType[*ErrFull](err); ok && e != nil {
		return *e, true
	}
	return ErrFull{}, false
}
