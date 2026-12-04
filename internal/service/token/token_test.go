package token

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testTTL = time.Hour

// Тестовые ключи собираем в коде, а не пишем строкой: gitleaks (generic-api-key) принимает «secret = 32 символа» за ключ.
var (
	testSecret  = strings.Repeat("k", 32) // ровно 32 символа
	otherSecret = strings.Repeat("z", 32)
)

var now = time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

// sign — токен с произвольными claims и алгоритмом (так подделывает токен злоумышленник).
func sign(t *testing.T, m jwt.SigningMethod, key any, c jwt.Claims) string {
	t.Helper()
	s, err := jwt.NewWithClaims(m, c).SignedString(key)
	require.NoError(t, err)
	return s
}

func session(sub string, exp *jwt.NumericDate, aud ...string) claims {
	return claims{Ver: 3, RegisteredClaims: jwt.RegisteredClaims{Subject: sub, ExpiresAt: exp, Audience: aud}}
}

func TestNew(t *testing.T) {
	cases := []struct {
		Name    string
		Secret  string
		WantErr bool
	}{
		{"пустой ключ — не стартуем", "", true},
		{"31 символ — не стартуем", testSecret[:31], true},
		{"ровно 32 символа — ок", testSecret, false},
		{"длиннее — ок", testSecret + "x", false},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			s, err := New(c.Secret, testTTL)
			if c.WantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "JWT_SECRET")
				return
			}
			require.NoError(t, err)
			assert.Equal(t, testTTL, s.TTL())
		})
	}
}

// TestParse — сессия: что пускаем и что отвергаем (подделка, чужой ключ, срок, токен устройства).
func TestParse(t *testing.T) {
	s, err := New(testSecret, testTTL)
	require.NoError(t, err)
	future := jwt.NewNumericDate(time.Now().Add(time.Hour))

	cases := []struct {
		Name     string
		Token    func(t *testing.T) string
		WantId   int64
		WantVer  int
		WantFail bool
	}{
		// ---- свои токены ----
		{"выдали → прочитали id и версию", func(t *testing.T) string {
			tok, err := s.Issue(42, 7, time.Now())
			require.NoError(t, err)
			return tok
		}, 42, 7, false},

		// ---- подделки ----
		{"подписан чужим ключом", func(t *testing.T) string {
			return sign(t, jwt.SigningMethodHS256, []byte(otherSecret), session("42", future))
		}, 0, 0, true},
		{"alg: none (без подписи)", func(t *testing.T) string {
			return sign(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, session("1", future))
		}, 0, 0, true},
		{"другой алгоритм HS512 с тем же ключом", func(t *testing.T) string {
			return sign(t, jwt.SigningMethodHS512, []byte(testSecret), session("42", future))
		}, 0, 0, true},
		{"испорчена подпись", func(t *testing.T) string {
			tok, err := s.Issue(42, 7, time.Now())
			require.NoError(t, err)
			// меняем символ в середине подписи: последний символ base64 может нести только биты-заполнители
			i := len(tok) - 10
			repl := byte('A')
			if tok[i] == 'A' {
				repl = 'B'
			}
			return tok[:i] + string(repl) + tok[i+1:]
		}, 0, 0, true},
		{"подменён id в теле (подпись от старого)", func(t *testing.T) string {
			tok, err := s.Issue(42, 7, time.Now())
			require.NoError(t, err)
			other, err := s.Issue(1, 7, time.Now())
			require.NoError(t, err)
			p, o := strings.Split(tok, "."), strings.Split(other, ".")
			return p[0] + "." + o[1] + "." + p[2]
		}, 0, 0, true},
		{"мусор вместо токена", func(*testing.T) string { return "not-a-jwt" }, 0, 0, true},
		{"пустая строка", func(*testing.T) string { return "" }, 0, 0, true},

		// ---- срок ----
		{"срок истёк", func(t *testing.T) string {
			tok, err := s.Issue(42, 7, time.Now().Add(-testTTL-time.Second))
			require.NoError(t, err)
			return tok
		}, 0, 0, true},
		{"без срока (exp нет) — не пускаем", func(t *testing.T) string {
			return sign(t, jwt.SigningMethodHS256, []byte(testSecret), session("42", nil))
		}, 0, 0, true},

		// ---- кривой id ----
		{"id = 0", func(t *testing.T) string {
			return sign(t, jwt.SigningMethodHS256, []byte(testSecret), session("0", future))
		}, 0, 0, true},
		{"id не число", func(t *testing.T) string {
			return sign(t, jwt.SigningMethodHS256, []byte(testSecret), session("admin", future))
		}, 0, 0, true},

		// ---- токен устройства (2FA) — не сессия ----
		{"токен устройства сессией не считается", func(t *testing.T) string {
			tok, err := s.IssueDevice(42, 7, time.Now(), testTTL)
			require.NoError(t, err)
			return tok
		}, 0, 0, true},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			id, ver, err := s.Parse(c.Token(t))
			if c.WantFail {
				require.ErrorIs(t, err, ErrInvalid)
				assert.Zero(t, id)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, c.WantId, id)
			assert.Equal(t, c.WantVer, ver)
		})
	}
}

// TestParseDevice — токен устройства: только свой aud, подпись и срок.
func TestParseDevice(t *testing.T) {
	s, err := New(testSecret, testTTL)
	require.NoError(t, err)

	cases := []struct {
		Name     string
		Token    func(t *testing.T) string
		WantFail bool
	}{
		{"токен устройства — ок", func(t *testing.T) string {
			tok, err := s.IssueDevice(5, 2, time.Now(), testTTL)
			require.NoError(t, err)
			return tok
		}, false},
		{"сессия устройством не считается", func(t *testing.T) string {
			tok, err := s.Issue(5, 2, time.Now())
			require.NoError(t, err)
			return tok
		}, true},
		{"устройство: срок истёк", func(t *testing.T) string {
			tok, err := s.IssueDevice(5, 2, time.Now().Add(-2*testTTL), testTTL)
			require.NoError(t, err)
			return tok
		}, true},
		{"устройство: чужой ключ", func(t *testing.T) string {
			c := session(strconv.Itoa(5), jwt.NewNumericDate(time.Now().Add(time.Hour)), deviceAud)
			return sign(t, jwt.SigningMethodHS256, []byte(otherSecret), c)
		}, true},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			id, ver, err := s.ParseDevice(c.Token(t))
			if c.WantFail {
				require.ErrorIs(t, err, ErrInvalid)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, int64(5), id)
			assert.Equal(t, 2, ver)
		})
	}
}

// TestIssue_Claims — что лежит в токене: id, версия, срок = now + ttl (без роли — роль читаем из БД).
func TestIssue_Claims(t *testing.T) {
	s, err := New(testSecret, testTTL)
	require.NoError(t, err)
	tok, err := s.Issue(42, 7, now)
	require.NoError(t, err)

	c := &claims{}
	_, _, err = jwt.NewParser().ParseUnverified(tok, c)
	require.NoError(t, err)
	assert.Equal(t, "42", c.Subject)
	assert.Equal(t, 7, c.Ver)
	assert.True(t, now.Add(testTTL).Equal(c.ExpiresAt.Time), "срок = now + ttl: %v", c.ExpiresAt.Time)
	assert.Empty(t, c.Audience)
}
