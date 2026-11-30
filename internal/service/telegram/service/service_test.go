package service

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	tgModel "github.com/YerzhanAkhmetov/birthday/internal/service/telegram/model"
)

const testToken = "123456:SECRET-token_value"

func TestSendMessage(t *testing.T) {
	cases := []struct {
		Name       string
		Status     int
		Body       string
		WantErr    bool
		Kind       tgModel.ErrKind
		RetryAfter time.Duration
		Permanent  bool
	}{
		// ---- успех ----
		{Name: "ok", Status: 200, Body: `{"ok":true,"result":{"message_id":1}}`},
		// ---- ошибки, которые повтор не исправит ----
		{Name: "403 бота выгнали", Status: 403, Body: `{"ok":false,"error_code":403,"description":"Forbidden: bot was kicked from the group chat"}`,
			WantErr: true, Kind: tgModel.ErrForbidden, Permanent: true},
		{Name: "400 чат не найден", Status: 400, Body: `{"ok":false,"error_code":400,"description":"Bad Request: chat not found"}`,
			WantErr: true, Kind: tgModel.ErrBadRequest, Permanent: true},
		{Name: "401 неверный токен", Status: 401, Body: `{"ok":false,"error_code":401,"description":"Unauthorized"}`,
			WantErr: true, Kind: tgModel.ErrBadRequest, Permanent: true},
		// ---- временные ----
		{Name: "429 с retry_after", Status: 429, Body: `{"ok":false,"error_code":429,"description":"Too Many Requests: retry after 7","parameters":{"retry_after":7}}`,
			WantErr: true, Kind: tgModel.ErrRateLimited, RetryAfter: 7 * time.Second},
		{Name: "429 без retry_after → 1 с", Status: 429, Body: `{"ok":false,"error_code":429,"description":"Too Many Requests"}`,
			WantErr: true, Kind: tgModel.ErrRateLimited, RetryAfter: time.Second},
		{Name: "502 не JSON", Status: 502, Body: `<html>Bad Gateway</html>`, WantErr: true, Kind: tgModel.ErrTemporary},
		{Name: "500 JSON", Status: 500, Body: `{"ok":false,"error_code":500,"description":"Internal Server Error"}`,
			WantErr: true, Kind: tgModel.ErrTemporary},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			var got struct {
				Path string
				Body map[string]any
			}
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got.Path = r.URL.Path
				raw, _ := io.ReadAll(r.Body)
				_ = json.Unmarshal(raw, &got.Body)
				w.WriteHeader(c.Status)
				_, _ = w.Write([]byte(c.Body))
			}))
			defer srv.Close()

			err := New(testToken, srv.URL).SendMessage(context.Background(), -1001234567890, "привет")
			assert.Equal(t, "/bot"+testToken+"/sendMessage", got.Path)
			assert.Equal(t, "привет", got.Body["text"])
			assert.EqualValues(t, -1001234567890, got.Body["chat_id"])
			assert.NotContains(t, got.Body, "parse_mode", "без разметки — «_» в имени не ломает сообщение")
			if !c.WantErr {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			e := tgModel.AsError(err)
			assert.Equal(t, c.Kind, e.Kind)
			assert.Equal(t, c.RetryAfter, e.RetryAfter)
			assert.Equal(t, c.Permanent, e.Permanent())
			assert.NotContains(t, err.Error(), "SECRET", "токен не должен попасть в ошибку")
		})
	}
}

// Сетевые ошибки содержат адрес запроса (с токеном) — в нашей ошибке его быть не должно.
func TestSendMessage_NetworkErrorHidesToken(t *testing.T) {
	cases := []struct {
		Name string
		Url  func() string
	}{
		{"сервер закрыт", func() string {
			srv := httptest.NewServer(http.NotFoundHandler())
			srv.Close()
			return srv.URL
		}},
		{"неизвестный хост", func() string { return "http://telegram.invalid" }},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			err := New(testToken, c.Url()).SendMessage(context.Background(), 1, "x")
			require.Error(t, err)
			e := tgModel.AsError(err)
			assert.Equal(t, tgModel.ErrTemporary, e.Kind)
			assert.False(t, e.Permanent())
			assert.NotContains(t, err.Error(), "SECRET")
			assert.NotContains(t, err.Error(), "/bot")
		})
	}
}

func TestSendMessage_Timeout(t *testing.T) {
	done := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select { // «Telegram завис»: отвечаем, только когда тест закончился
		case <-r.Context().Done():
		case <-done:
		}
	}))
	defer srv.Close()
	defer close(done)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	err := New(testToken, srv.URL).SendMessage(ctx, 1, "x")
	require.Error(t, err)
	assert.Equal(t, tgModel.ErrTemporary, tgModel.AsError(err).Kind)
	assert.Contains(t, err.Error(), "timeout")
	assert.NotContains(t, err.Error(), "SECRET")
}

// Telegram вернул описание с токеном (так не бывает, но лог от этого защищён).
func TestSendMessage_ScrubsTokenInDescription(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(400)
		_, _ = w.Write([]byte(`{"ok":false,"error_code":400,"description":"bad ` + testToken + `"}`))
	}))
	defer srv.Close()
	err := New(testToken, srv.URL).SendMessage(context.Background(), 1, "x")
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "SECRET")
}

func TestSendMessage_Disabled(t *testing.T) {
	s := New("", "http://127.0.0.1:1")
	assert.False(t, s.Enabled())
	err := s.SendMessage(context.Background(), 1, "x")
	require.Error(t, err)
	assert.Equal(t, tgModel.ErrDisabled, tgModel.AsError(err).Kind)
}

func TestSendMessage_LongTextCut(t *testing.T) {
	var text string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b map[string]any
		_ = json.NewDecoder(r.Body).Decode(&b)
		text, _ = b["text"].(string)
		_, _ = w.Write([]byte(`{"ok":true,"result":{}}`))
	}))
	defer srv.Close()
	require.NoError(t, New(testToken, srv.URL).SendMessage(context.Background(), 1, strings.Repeat("я", 5000)))
	assert.Equal(t, 4096, len([]rune(text)))
}

func TestInit_Username(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.True(t, strings.HasSuffix(r.URL.Path, "/getMe"))
		_, _ = w.Write([]byte(`{"ok":true,"result":{"id":1,"username":"family_bd_bot"}}`))
	}))
	defer srv.Close()
	s := New(testToken, srv.URL)
	s.Init(context.Background())
	assert.Equal(t, "family_bd_bot", s.Username())
}

func TestGetUpdates(t *testing.T) {
	var body map[string]any
	var path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		_, _ = w.Write([]byte(`{"ok":true,"result":[
			{"update_id":10,"message":{"date":1700000000,"chat":{"id":-1001,"type":"supergroup"},"text":"/id"}},
			{"update_id":11,"message":{"date":1700000001,"chat":{"id":555,"type":"private"},"text":"/start abc"}},
			{"update_id":12,"my_chat_member":{}},
			{"update_id":13,"callback_query":{"id":"cb1","from":{"id":555},"data":"2fa:ok:x",
				"message":{"message_id":77,"date":1700000002,"chat":{"id":555,"type":"private"}}}}
		]}`))
	}))
	defer srv.Close()

	got, err := New(testToken, srv.URL).GetUpdates(context.Background(), 10)
	require.NoError(t, err)
	assert.Equal(t, "/bot"+testToken+"/getUpdates", path)
	assert.EqualValues(t, 10, body["offset"])
	assert.EqualValues(t, 30, body["timeout"], "long polling 30 с")
	assert.Equal(t, []any{"message", "callback_query"}, body["allowed_updates"])
	assert.Equal(t, []tgModel.Update{
		{Id: 10, ChatId: -1001, ChatType: tgModel.ChatSupergroup, Text: "/id", Date: time.Unix(1700000000, 0)},
		{Id: 11, ChatId: 555, ChatType: tgModel.ChatPrivate, Text: "/start abc", Date: time.Unix(1700000001, 0)},
		{Id: 12}, // не сообщение — ChatId 0, обработчик пропустит
		{Id: 13, Callback: &tgModel.Callback{Id: "cb1", FromId: 555, ChatId: 555, MessageId: 77, Data: "2fa:ok:x"}},
	}, got)
}

func TestSendButtons(t *testing.T) {
	var body map[string]any
	var path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		_, _ = w.Write([]byte(`{"ok":true,"result":{"message_id":42,"date":1,"chat":{"id":555,"type":"private"}}}`))
	}))
	defer srv.Close()

	id, err := New(testToken, srv.URL).SendButtons(context.Background(), 555, "Вход?",
		[]tgModel.Button{{Text: "Это я", Data: "2fa:ok:1"}, {Text: "Это не я", Data: "2fa:no:1"}})
	require.NoError(t, err)
	assert.EqualValues(t, 42, id)
	assert.Equal(t, "/bot"+testToken+"/sendMessage", path)
	assert.Equal(t, map[string]any{"inline_keyboard": []any{[]any{
		map[string]any{"text": "Это я", "callback_data": "2fa:ok:1"},
		map[string]any{"text": "Это не я", "callback_data": "2fa:no:1"},
	}}}, body["reply_markup"], "кнопки в один ряд")
}

func TestEditMessageAndAnswerCallback(t *testing.T) {
	bodies := map[string]map[string]any{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var b map[string]any
		_ = json.Unmarshal(raw, &b)
		bodies[r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]] = b
		_, _ = w.Write([]byte(`{"ok":true,"result":true}`))
	}))
	defer srv.Close()

	bot := New(testToken, srv.URL)
	require.NoError(t, bot.EditMessage(context.Background(), 555, 42, "✅ Вход подтверждён"))
	require.NoError(t, bot.AnswerCallback(context.Background(), "cb1", "Готово"))
	assert.Equal(t, map[string]any{"chat_id": 555.0, "message_id": 42.0, "text": "✅ Вход подтверждён"},
		bodies["editMessageText"], "без reply_markup — кнопки пропадают")
	assert.Equal(t, map[string]any{"callback_query_id": "cb1", "text": "Готово"}, bodies["answerCallbackQuery"])
}

func TestButtons_Disabled(t *testing.T) {
	bot := New("", "http://127.0.0.1:1")
	_, err := bot.SendButtons(context.Background(), 1, "x", nil)
	assert.Equal(t, tgModel.ErrDisabled, tgModel.AsError(err).Kind)
	assert.Equal(t, tgModel.ErrDisabled, tgModel.AsError(bot.EditMessage(context.Background(), 1, 1, "x")).Kind)
	assert.Equal(t, tgModel.ErrDisabled, tgModel.AsError(bot.AnswerCallback(context.Background(), "x", "")).Kind)
}

func TestGetUpdates_Conflict409(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(409)
		_, _ = w.Write([]byte(`{"ok":false,"error_code":409,"description":"Conflict: terminated by other getUpdates request"}`))
	}))
	defer srv.Close()
	_, err := New(testToken, srv.URL).GetUpdates(context.Background(), 0)
	te := tgModel.AsError(err)
	assert.Equal(t, tgModel.ErrTemporary, te.Kind, "второй процесс с тем же токеном — ждём и пробуем снова")
	assert.Equal(t, 409, te.Code)
}

func TestDisabled_NoRequests(t *testing.T) {
	s := New("", "http://127.0.0.1:1")
	_, err := s.GetUpdates(context.Background(), 0)
	assert.Equal(t, tgModel.ErrDisabled, tgModel.AsError(err).Kind)
	_, err = s.ResolveUsername(context.Background())
	assert.Equal(t, tgModel.ErrDisabled, tgModel.AsError(err).Kind)
}

func TestResolveUsername_RetriesGetMe(t *testing.T) {
	calls := 0
	fail := true
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if fail {
			w.WriteHeader(502)
			return
		}
		_, _ = w.Write([]byte(`{"ok":true,"result":{"id":1,"username":"my_bd_bot"}}`))
	}))
	defer srv.Close()

	s := New(testToken, srv.URL)
	s.Init(context.Background()) // при старте Telegram не ответил
	assert.Empty(t, s.Username())

	fail = false
	name, err := s.ResolveUsername(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "my_bd_bot", name)
	_, _ = s.ResolveUsername(context.Background())
	assert.Equal(t, 2, calls, "имя запомнили — третий getMe не нужен")
}
