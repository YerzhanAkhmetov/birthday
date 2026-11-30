package constant

import "time"

const (
	ServiceName = "birthday"

	MaxPageSize = 1000
)

// Сессия (решение 26): токен живёт в HttpOnly-cookie, JS его не видит.
const (
	SessionCookie = "bd_session"
	SessionTTL    = 30 * 24 * time.Hour

	// metadata между шлюзом и gRPC (снаружи их задать нельзя — шлюз не пропускает заголовки клиента)
	MdSession      = "bd-session"       // токен из cookie
	MdClientIP     = "bd-client-ip"     // IP клиента
	MdSetSession   = "bd-set-session"   // ответ: выдать cookie с этим токеном
	MdClearSession = "bd-clear-session" // ответ: стереть cookie

	// 2FA админа (решение 29): браузер, подтверждённый в Telegram, 30 дней не спрашиваем
	DeviceCookie = "bd_device"
	DeviceTTL    = 30 * 24 * time.Hour
	MdDevice     = "bd-device"     // токен устройства из cookie
	MdSetDevice  = "bd-set-device" // ответ: выдать cookie устройства

	MaxBodyBytes = 64 << 10 // тело запроса ≤ 64 КБ
	// AvatarPath / MaxAvatarBodyBytes — своё фото: JSON с картинкой в base64, тело ≤ 1 МБ
	AvatarPath         = "/api/me/avatar"
	MaxAvatarBodyBytes = 1 << 20
)
