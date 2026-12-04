package password

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCheck — правила пароля (решение 26): длина по символам, предел bcrypt в байтах, частые, «логин + цифры».
func TestCheck(t *testing.T) {
	cases := []struct {
		Name  string
		Pass  string
		Login string
		Want  string
	}{
		// ---- длина ----
		{"пусто", "", "", FieldTooShort},
		{"7 символов", "abcdefg", "", FieldTooShort},
		{"ровно 8 — ок", "мама-чай", "", ""},
		{"кириллица: 8 символов = 15 байт, но символов 8 — ок", "Ёжик-чай", "", ""},
		{"кириллица: 7 символов — коротко, хоть байт 14", "ёжикчай", "", FieldTooShort},
		{"ровно 72 байта — ок", strings.Repeat("ab", 36), "", ""},
		{"73 байта — длинно (bcrypt дальше не видит)", strings.Repeat("ab", 36) + "c", "", FieldTooLong},
		{"кириллица 37 символов = 74 байта — длинно", strings.Repeat("ж", 37), "", FieldTooLong},

		// ---- частые ----
		{"из списка частых", "12345678", "", FieldCommon},
		{"из списка — в другом регистре", "PassWord", "", FieldCommon},
		{"русская раскладка «пароль»", "gfhjkm123", "", FieldCommon},

		// ---- логин + цифры/знаки ----
		{"логин + цифры", "dimash123", "dimash", FieldCommon},
		{"логин в другом регистре + знаки", "Admin-2026!", "admin", FieldCommon},
		{"логин с точкой: буквы те же", "erlan2026", "er.lan", FieldCommon},
		{"логин внутри фразы — ок", "dimash-любит-чай", "dimash", ""},
		{"без логина — проверка логина не идёт", "dimash123", "", ""},
		{"логин из одних цифр — не сравниваем", "neobychnyi-1", "12345", ""},

		// ---- обычные ----
		{"фраза из слов", "мама-чай-2026", "admin", ""},
		{"латиница со знаками", "Correct-Horse-9", "kulyash", ""},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			assert.Equal(t, c.Want, Check(c.Pass, c.Login))
		})
	}
}

// TestHashVerify — bcrypt: верный пароль да, неверный нет; пустой хеш (нет логина) — false; соль разная.
func TestHashVerify(t *testing.T) {
	const pass = "мама-чай-2026"
	h, err := Hash(pass)
	require.NoError(t, err)
	h2, err := Hash(pass)
	require.NoError(t, err)

	cases := []struct {
		Name string
		Hash string
		Pass string
		Want bool
	}{
		{"верный пароль", h, pass, true},
		{"неверный пароль", h, "мама-чай-2027", false},
		{"другой регистр — неверный", h, strings.ToUpper(pass), false},
		{"пустой пароль", h, "", false},
		{"нет пользователя (пустой хеш) — false", "", pass, false},
		{"мусор вместо хеша — false", "not-a-hash", pass, false},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			assert.Equal(t, c.Want, Verify(c.Hash, c.Pass))
		})
	}
	assert.NotEqual(t, h, h2, "соль разная: одинаковые пароли — разные хеши")
	assert.NotContains(t, h, pass, "в хеше нет самого пароля")
}

// TestLongPassword — bcrypt видит только 72 байта. Хеш длиннее не делает (Check не пустит такой пароль раньше),
// а при входе длинный пароль не роняет сверку: учитываются первые 72 байта
// (Verify режет сам, bcrypt.CompareHashAndPassword режет и без этого — x/crypto v0.59).
func TestLongPassword(t *testing.T) {
	base := strings.Repeat("ab", 36) // 72 байта
	h, err := Hash(base)
	require.NoError(t, err)
	assert.True(t, Verify(h, base+"хвост"), "хвост после 72 байт не учитывается")

	_, err = Hash(base + "c")
	require.Error(t, err, "хеш из пароля > 72 байт не делаем")
}
