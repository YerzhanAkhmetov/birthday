package profile

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/YerzhanAkhmetov/birthday/internal/domain/common/session"
	userModel "github.com/YerzhanAkhmetov/birthday/internal/domain/user/model"
	"github.com/YerzhanAkhmetov/birthday/internal/errs"
)

type fakeUsers struct {
	UserServiceI
	codeFor  int64
	unlinked int64
}

func (f *fakeUsers) NewTgLinkCode(_ context.Context, id int64, now time.Time) (string, time.Time, error) {
	f.codeFor = id
	return "AbC-_123", now.Add(userModel.TgLinkTTL), nil
}

func (f *fakeUsers) UnlinkTelegram(_ context.Context, id int64) error {
	f.unlinked = id
	return nil
}

type fakeBot struct {
	enabled bool
	name    string
	err     error
}

func (f fakeBot) Enabled() bool                                   { return f.enabled }
func (f fakeBot) ResolveUsername(context.Context) (string, error) { return f.name, f.err }

var now = time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC)

func asUser(id int64, role string) context.Context {
	return session.WithUser(context.Background(), &session.User{Id: id, Role: role})
}

func TestTelegramLink(t *testing.T) {
	cases := []struct {
		Name    string
		Ctx     context.Context
		Bot     fakeBot
		WantErr error
		WantUrl string
	}{
		{"просмотр — можно, ссылка на своего бота", asUser(7, session.RoleViewer), fakeBot{enabled: true, name: "my_bd_bot"},
			nil, "https://t.me/my_bd_bot?start=AbC-_123"},
		{"без входа", context.Background(), fakeBot{enabled: true, name: "my_bd_bot"}, errs.NotAuthorized, ""},
		{"бот не настроен → 503", asUser(7, session.RoleAdmin), fakeBot{}, errs.BotDisabled, ""},
		{"getMe не ответил → 502", asUser(7, session.RoleAdmin), fakeBot{enabled: true, err: errors.New("timeout")},
			errs.TelegramFailed, ""},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			users := &fakeUsers{}
			u := New(users, nil, nil, c.Bot)
			u.now = func() time.Time { return now }
			rep, err := u.TelegramLink(c.Ctx)
			if c.WantErr != nil {
				require.Equal(t, c.WantErr, errCode(err))
				assert.Zero(t, users.codeFor, "код не выдаём")
				return
			}
			require.NoError(t, err)
			assert.Equal(t, c.WantUrl, rep.Url)
			assert.Equal(t, now.Add(15*time.Minute), rep.ExpiresAt)
			assert.Equal(t, int64(7), users.codeFor, "код — только себе (id из сессии)")
		})
	}
}

func TestTelegramUnlink(t *testing.T) {
	users := &fakeUsers{}
	u := New(users, nil, nil, fakeBot{})
	require.NoError(t, u.TelegramUnlink(asUser(9, session.RoleViewer)))
	assert.Equal(t, int64(9), users.unlinked)

	assert.Equal(t, errs.NotAuthorized, errCode(u.TelegramUnlink(context.Background())))
}

// errCode — код ошибки (errs.Err) из простой ошибки или из ErrFull.
func errCode(err error) error {
	if f, ok := errs.AsErrFull(err); ok {
		return f.Err
	}
	if e, ok := errs.AsErr(err); ok {
		return e
	}
	return err
}
