package session

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/YerzhanAkhmetov/birthday/internal/errs"
)

// TestRequire — роль не ниже нужной (просмотр < редактор < админ). Не вошёл → 401, мало прав → 403.
func TestRequire(t *testing.T) {
	cases := []struct {
		Name    string
		User    *User // nil — не вошёл
		Min     string
		WantErr error
	}{
		// ---- не вошёл ----
		{"не вошёл → 401", nil, RoleViewer, errs.NotAuthorized},
		{"не вошёл, нужен админ → 401 (а не 403)", nil, RoleAdmin, errs.NotAuthorized},

		// ---- просмотр ----
		{"просмотр → просмотр: можно", &User{Id: 1, Role: RoleViewer}, RoleViewer, nil},
		{"просмотр → редактор: 403", &User{Id: 1, Role: RoleViewer}, RoleEditor, errs.NoPermission},
		{"просмотр → админ: 403", &User{Id: 1, Role: RoleViewer}, RoleAdmin, errs.NoPermission},

		// ---- редактор ----
		{"редактор → просмотр: можно", &User{Id: 2, Role: RoleEditor}, RoleViewer, nil},
		{"редактор → редактор: можно", &User{Id: 2, Role: RoleEditor}, RoleEditor, nil},
		{"редактор → админ: 403", &User{Id: 2, Role: RoleEditor}, RoleAdmin, errs.NoPermission},

		// ---- админ ----
		{"админ → просмотр: можно", &User{Id: 3, Role: RoleAdmin}, RoleViewer, nil},
		{"админ → редактор: можно", &User{Id: 3, Role: RoleAdmin}, RoleEditor, nil},
		{"админ → админ: можно", &User{Id: 3, Role: RoleAdmin}, RoleAdmin, nil},

		// ---- мусор ----
		{"неизвестная роль у пользователя → 403 даже на просмотр", &User{Id: 4, Role: "boss"}, RoleViewer, errs.NoPermission},
		{"пустая роль → 403", &User{Id: 4}, RoleViewer, errs.NoPermission},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			ctx := context.Background()
			if c.User != nil {
				ctx = WithUser(ctx, c.User)
			}
			u, err := Require(ctx, c.Min)
			if c.WantErr != nil {
				require.ErrorIs(t, err, c.WantErr)
				assert.Nil(t, u)
				return
			}
			require.NoError(t, err)
			assert.Same(t, c.User, u)
		})
	}
}

func TestRequire_NilUserInContext(t *testing.T) {
	ctx := WithUser(context.Background(), nil)
	_, err := Require(ctx, RoleViewer)
	require.ErrorIs(t, err, errs.NotAuthorized)
}

func TestValidRole(t *testing.T) {
	cases := []struct {
		Role string
		Want bool
	}{
		{RoleViewer, true},
		{RoleEditor, true},
		{RoleAdmin, true},
		{"", false},
		{"boss", false},
		{"Admin", false}, // регистр важен: в БД роли строчными
	}
	for _, c := range cases {
		t.Run(c.Role, func(t *testing.T) {
			assert.Equal(t, c.Want, ValidRole(c.Role))
		})
	}
}

// TestIP — нет IP (вызов не через шлюз) → 0.0.0.0, а не пустая строка (ключ блокировки не пустой).
func TestIP(t *testing.T) {
	assert.Equal(t, "0.0.0.0", IP(context.Background()))
	assert.Equal(t, "0.0.0.0", IP(WithIP(context.Background(), "")))
	assert.Equal(t, "10.0.0.7", IP(WithIP(context.Background(), "10.0.0.7")))
}
