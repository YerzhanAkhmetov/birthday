// Package session — кто сделал запрос: вошедший пользователь и его IP.
// Кладёт в context gRPC-перехватчик (internal/app), читают usecase-ы для проверки роли.
package session

import (
	"context"

	"github.com/YerzhanAkhmetov/birthday/internal/errs"
)

// Роли (раунд 5, п.2): каждая следующая может всё, что предыдущая.
const (
	RoleViewer = "viewer"
	RoleEditor = "editor"
	RoleAdmin  = "admin"
)

var roleLevel = map[string]int{RoleViewer: 1, RoleEditor: 2, RoleAdmin: 3}

// ValidRole — роль из списка.
func ValidRole(role string) bool {
	_, ok := roleLevel[role]
	return ok
}

// User — вошедший пользователь. Роль и флаги читаются из БД на каждый запрос, не из токена.
type User struct {
	Id                 int64
	Login              string
	Role               string
	MustChangePassword bool
	TokenVersion       int
}

type userKey struct{}
type ipKey struct{}
type deviceKey struct{}

func WithUser(ctx context.Context, u *User) context.Context {
	return context.WithValue(ctx, userKey{}, u)
}

func UserFrom(ctx context.Context) (*User, bool) {
	u, ok := ctx.Value(userKey{}).(*User)
	return u, ok && u != nil
}

func WithIP(ctx context.Context, ip string) context.Context {
	return context.WithValue(ctx, ipKey{}, ip)
}

// IP — адрес клиента; нет (вызов не через шлюз) → 0.0.0.0.
func IP(ctx context.Context) string {
	if ip, ok := ctx.Value(ipKey{}).(string); ok && ip != "" {
		return ip
	}
	return "0.0.0.0"
}

// WithDevice — токен устройства из cookie bd_device (2FA админа).
func WithDevice(ctx context.Context, tok string) context.Context {
	return context.WithValue(ctx, deviceKey{}, tok)
}

// Device — токен устройства; пусто — браузер не подтверждён.
func Device(ctx context.Context) string {
	tok, _ := ctx.Value(deviceKey{}).(string)
	return tok
}

// Require — вошёл и роль не ниже minRole. Не вошёл → 401, мало прав → 403.
// Бэк проверяет всегда сам: фронт только прячет кнопки (раунд 5, п.9).
func Require(ctx context.Context, minRole string) (*User, error) {
	u, ok := UserFrom(ctx)
	if !ok {
		return nil, errs.NotAuthorized
	}
	if roleLevel[u.Role] < roleLevel[minRole] {
		return nil, errs.NoPermission
	}
	return u, nil
}
