package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/YerzhanAkhmetov/birthday/internal/domain/user/model"
)

// fakeRepo — RepoDbI: запоминает, что пришло в методы привязки (остальное не нужно — встраиваем nil-интерфейс).
type fakeRepo struct {
	RepoDbI
	setHash    string
	setExpires time.Time
	linkHash   string
	linkCalls  int
}

func (f *fakeRepo) SetTgLinkCode(_ context.Context, _ int64, hash string, expires time.Time) error {
	f.setHash, f.setExpires = hash, expires
	return nil
}

func (f *fakeRepo) LinkTelegram(_ context.Context, hash string, _ int64, _ time.Time) (int64, string, error) {
	f.linkCalls++
	f.linkHash = hash
	if hash != f.setHash {
		return 0, "", model.ErrTgCodeInvalid
	}
	return 7, "Ерлан", nil
}

var reCode = regexp.MustCompile(`^[A-Za-z0-9_-]{22}$`)

func TestNewTgLinkCode(t *testing.T) {
	repo := &fakeRepo{}
	s := New(repo)
	now := time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC)

	code, expires, err := s.NewTgLinkCode(context.Background(), 7, now)
	require.NoError(t, err)
	assert.Regexp(t, reCode, code, "128 бит base64url — Telegram пропускает в start только A-Z a-z 0-9 _ -")
	assert.Equal(t, now.Add(15*time.Minute), expires)
	assert.Equal(t, expires, repo.setExpires)
	sum := sha256.Sum256([]byte(code))
	assert.Equal(t, hex.EncodeToString(sum[:]), repo.setHash, "в БД — только хеш")
	assert.NotContains(t, repo.setHash, code)

	code2, _, err := s.NewTgLinkCode(context.Background(), 7, now)
	require.NoError(t, err)
	assert.NotEqual(t, code, code2, "каждый раз новый код")

	// бот получил /start <код> — в БД ищем по тому же хешу
	id, name, err := s.LinkTelegram(context.Background(), code2, 555, now)
	require.NoError(t, err)
	assert.Equal(t, int64(7), id)
	assert.Equal(t, "Ерлан", name)
	assert.Equal(t, repo.setHash, repo.linkHash)

	// старый код после нового — не подходит
	_, _, err = s.LinkTelegram(context.Background(), code, 555, now)
	assert.ErrorIs(t, err, model.ErrTgCodeInvalid)
}

func TestLinkTelegram_Garbage(t *testing.T) {
	cases := []struct {
		Name string
		Code string
	}{
		{"пустой", ""},
		{"длиннее 64", string(make([]byte, 65))},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			repo := &fakeRepo{}
			_, _, err := New(repo).LinkTelegram(context.Background(), c.Code, 555, time.Now())
			assert.ErrorIs(t, err, model.ErrTgCodeInvalid)
			assert.Zero(t, repo.linkCalls, "мусор в БД не несём")
		})
	}
}
