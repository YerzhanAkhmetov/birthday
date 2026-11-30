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

// resetRepo — RepoDbI для сброса пароля: что записали и сколько раз звали проверку.
type resetRepo struct {
	RepoDbI
	hash      string
	expires   time.Time
	attempts  int
	useCalls  int
	applied   string // passwordHash, записанный ApplyPwdReset
	applyHash string
}

func (r *resetRepo) SetPwdResetCode(_ context.Context, _ int64, hash string, expires time.Time) error {
	r.hash, r.expires, r.attempts = hash, expires, 0
	return nil
}

func (r *resetRepo) UsePwdResetAttempt(_ context.Context, _ int64, hash string, now time.Time, max int) error {
	r.useCalls++
	if r.hash == "" || !now.Before(r.expires) || r.attempts >= max {
		return model.ErrPwdResetCodeInvalid
	}
	r.attempts++
	if hash != r.hash {
		return model.ErrPwdResetCodeInvalid
	}
	return nil
}

func (r *resetRepo) ApplyPwdReset(_ context.Context, _ int64, hash, passwordHash string, _ time.Time) error {
	if hash != r.hash {
		return model.ErrPwdResetCodeInvalid
	}
	r.hash, r.applied, r.applyHash = "", passwordHash, hash
	return nil
}

var reSixDigits = regexp.MustCompile(`^[0-9]{6}$`)

func TestNewPwdResetCode(t *testing.T) {
	repo := &resetRepo{}
	s := New(repo)
	now := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)

	code, err := s.NewPwdResetCode(context.Background(), 7, now)
	require.NoError(t, err)
	assert.Regexp(t, reSixDigits, code)
	assert.Equal(t, now.Add(15*time.Minute), repo.expires)
	sum := sha256.Sum256([]byte("7:" + code))
	assert.Equal(t, hex.EncodeToString(sum[:]), repo.hash, "в БД — только хеш кода вместе с id")
	assert.NotContains(t, repo.hash, code)
}

func TestResetPassword(t *testing.T) {
	now := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	cases := []struct {
		Name      string
		Code      func(live string) string
		At        time.Duration // через сколько после выдачи кода вводят
		Tries     int           // неверных вводов до этого
		WantOk    bool
		WantCalls int // сколько раз дошли до БД с попыткой
	}{
		// ---- успех ----
		{Name: "верный код", Code: func(l string) string { return l }, WantOk: true, WantCalls: 1},
		{Name: "верный код на 4-й попытке", Code: func(l string) string { return l }, Tries: 4, WantOk: true, WantCalls: 1},

		// ---- отказ ----
		{Name: "неверный код", Code: func(string) string { return "000000" }, WantCalls: 1},
		{Name: "верный, но 5 попыток уже было", Code: func(l string) string { return l }, Tries: 5, WantCalls: 1},
		{Name: "верный, но прошло 15 минут", Code: func(l string) string { return l }, At: 15 * time.Minute, WantCalls: 1},

		// ---- мусор: в БД не идём, попытку не тратим ----
		{Name: "пусто", Code: func(string) string { return "" }},
		{Name: "5 цифр", Code: func(string) string { return "12345" }},
		{Name: "7 цифр", Code: func(string) string { return "1234567" }},
		{Name: "буквы", Code: func(string) string { return "12a456" }},
		{Name: "пробелы", Code: func(l string) string { return " " + l[1:] }},
		{Name: "арабские цифры Unicode", Code: func(string) string { return "١٢٣٤٥٦" }},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			repo := &resetRepo{}
			s := New(repo)
			live, err := s.NewPwdResetCode(context.Background(), 7, now)
			require.NoError(t, err)
			repo.attempts = c.Tries

			err = s.ResetPassword(context.Background(), 7, c.Code(live), "$2a$new", now.Add(c.At))

			assert.Equal(t, c.WantCalls, repo.useCalls)
			if c.WantOk {
				require.NoError(t, err)
				assert.Equal(t, "$2a$new", repo.applied)
				assert.Empty(t, repo.hash, "код погашен")
				return
			}
			assert.ErrorIs(t, err, model.ErrPwdResetCodeInvalid)
			assert.Empty(t, repo.applied, "пароль не меняли")
		})
	}
}
