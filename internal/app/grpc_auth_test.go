package app

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	"github.com/YerzhanAkhmetov/birthday/internal/constant"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/common/session"
	"github.com/YerzhanAkhmetov/birthday/internal/errs"
	proto "github.com/YerzhanAkhmetov/birthday/pkg/proto/birthday_v1"
)

const goodToken = "good-token"

// fakeAuth — как usecase auth: живой токен → пользователь, иначе 401. mustChange — флаг «пароль задал админ».
func fakeAuth(mustChange bool, calls *int) Authenticator {
	return func(_ context.Context, tok string) (*session.User, error) {
		*calls++
		if tok != goodToken {
			return nil, errs.NotAuthorized
		}
		return &session.User{Id: 7, Login: "erlan", Role: session.RoleEditor, MustChangePassword: mustChange}, nil
	}
}

// TestGrpcInterceptorAuth — кто доходит до ручки: публичные методы — без входа; остальное — только с живой cookie;
// пока пароль задан админом — только me, смена пароля и «выйти везде» (решение 26).
func TestGrpcInterceptorAuth(t *testing.T) {
	const personList = "/birthday_v1.Person/List" // любая обычная ручка

	cases := []struct {
		Name       string
		Method     string
		Token      string // "" — без cookie
		MustChange bool
		WantErr    error // nil — дошли до ручки
		WantUser   bool  // в context есть пользователь
		WantAuth   int   // сколько раз спросили «кто это»
	}{
		// ---- публичные: без входа ----
		{"вход — без cookie", proto.Auth_Login_FullMethodName, "", false, nil, false, 0},
		{"выход — без cookie", proto.Auth_Logout_FullMethodName, "", false, nil, false, 0},
		{"2FA — без cookie", proto.Auth_TwoFactor_FullMethodName, "", false, nil, false, 0},
		{"«Забыли пароль?» — без cookie", proto.Auth_PasswordReset_FullMethodName, "", false, nil, false, 0},
		{"код сброса — без cookie", proto.Auth_PasswordResetConfirm_FullMethodName, "", false, nil, false, 0},
		{"вход с чужой cookie — токен не проверяем", proto.Auth_Login_FullMethodName, "junk", false, nil, false, 0},

		// ---- закрытые: нужна живая cookie ----
		{"люди без cookie → 401", personList, "", false, errs.NotAuthorized, false, 1},
		{"люди с плохой cookie → 401", personList, "junk", false, errs.NotAuthorized, false, 1},
		{"me без cookie → 401", proto.Auth_Me_FullMethodName, "", false, errs.NotAuthorized, false, 1},
		{"люди с живой cookie — пускаем", personList, goodToken, false, nil, true, 1},

		// ---- пароль задал админ: только me / смена пароля / выйти везде ----
		{"must_change: люди → 403", personList, goodToken, true, errs.MustChangePassword, false, 1},
		{"must_change: выход везде можно", proto.Auth_LogoutAll_FullMethodName, goodToken, true, nil, true, 1},
		{"must_change: me можно", proto.Auth_Me_FullMethodName, goodToken, true, nil, true, 1},
		{"must_change: смена пароля можно", proto.Auth_ChangePassword_FullMethodName, goodToken, true, nil, true, 1},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			calls := 0
			icpt := GrpcInterceptorAuth(fakeAuth(c.MustChange, &calls))

			md := metadata.Pairs(constant.MdClientIP, "10.0.0.7", constant.MdDevice, "dev-tok")
			if c.Token != "" {
				md.Append(constant.MdSession, c.Token)
			}
			ctx := metadata.NewIncomingContext(context.Background(), md)

			reached := false
			var gotCtx context.Context
			_, err := icpt(ctx, nil, &grpc.UnaryServerInfo{FullMethod: c.Method}, func(ctx context.Context, _ any) (any, error) {
				reached, gotCtx = true, ctx
				return "ok", nil
			})

			assert.Equal(t, c.WantAuth, calls, "сколько раз проверяли cookie")
			if c.WantErr != nil {
				require.Error(t, err)
				assert.False(t, reached, "до ручки не дошли")
				code, ok := errs.AsErr(err)
				if !ok {
					full, okFull := errs.AsErrFull(err)
					require.True(t, okFull, "ошибка — из errs: %v", err)
					code, ok = errs.AsErr(full.Err)
					require.True(t, ok)
				}
				assert.Equal(t, c.WantErr, code)
				return
			}
			require.NoError(t, err)
			require.True(t, reached, "дошли до ручки")
			// IP и токен устройства из шлюза — всегда в context (нужны входу и блокировке)
			assert.Equal(t, "10.0.0.7", session.IP(gotCtx))
			assert.Equal(t, "dev-tok", session.Device(gotCtx))
			u, ok := session.UserFrom(gotCtx)
			assert.Equal(t, c.WantUser, ok)
			if c.WantUser {
				assert.Equal(t, int64(7), u.Id)
			}
		})
	}
}
