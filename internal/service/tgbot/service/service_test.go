package service

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	userModel "github.com/YerzhanAkhmetov/birthday/internal/domain/user/model"
	"github.com/YerzhanAkhmetov/birthday/internal/service/ratelimit"
	tgModel "github.com/YerzhanAkhmetov/birthday/internal/service/telegram/model"
)

// ---- подделки ----

type sentMsg struct {
	ChatId int64
	Text   string
}

// fakeBot — botI: GetUpdates отдаёт ошибки, потом пачки по очереди, дальше — ждёт отмены
type fakeBot struct {
	mu      sync.Mutex
	sent    []sentMsg
	batches [][]tgModel.Update
	errs    []error
	offsets []int64
	edits   []editMsg
	answers []string
}

type editMsg struct {
	ChatId    int64
	MessageId int64
	Text      string
}

func (f *fakeBot) Enabled() bool { return true }
func (f *fakeBot) ResolveUsername(context.Context) (string, error) {
	return "stand_bd_bot", nil
}
func (f *fakeBot) SendMessage(_ context.Context, chatId int64, text string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, sentMsg{chatId, text})
	return nil
}
func (f *fakeBot) EditMessage(_ context.Context, chatId, messageId int64, text string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.edits = append(f.edits, editMsg{chatId, messageId, text})
	return nil
}
func (f *fakeBot) AnswerCallback(_ context.Context, _ string, text string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.answers = append(f.answers, text)
	return nil
}
func (f *fakeBot) GetUpdates(ctx context.Context, offset int64) ([]tgModel.Update, error) {
	f.mu.Lock()
	f.offsets = append(f.offsets, offset)
	if len(f.errs) > 0 {
		err := f.errs[0]
		f.errs = f.errs[1:]
		f.mu.Unlock()
		return nil, err
	}
	if len(f.batches) > 0 {
		b := f.batches[0]
		f.batches = f.batches[1:]
		f.mu.Unlock()
		return b, nil
	}
	f.mu.Unlock()
	<-ctx.Done()
	return nil, ctx.Err()
}

// fakeUsers — userI: один живой код у пользователя 7, Telegram 999 уже у пользователя 1
type fakeUsers struct {
	codes  map[string]int64
	linked map[int64]int64 // chat → user
}

func (f *fakeUsers) LinkTelegram(_ context.Context, code string, chatId int64, _ time.Time) (int64, string, error) {
	id, ok := f.codes[code]
	if !ok {
		return 0, "", fmt.Errorf("repo: %w", userModel.ErrTgCodeInvalid)
	}
	if other, ok := f.linked[chatId]; ok && other != id {
		return 0, "", fmt.Errorf("repo: %w", userModel.ErrTgTaken)
	}
	delete(f.codes, code) // одноразовый
	f.linked[chatId] = id
	return id, "Ерлан", nil
}

func (f *fakeUsers) Get(_ context.Context, id int64, _ bool) (*userModel.Main, bool, error) {
	return &userModel.Main{Id: id, Login: fmt.Sprintf("user%d", id)}, true, nil
}

func (f *fakeUsers) TgChatId(_ context.Context, id int64) (int64, error) {
	for chat, user := range f.linked {
		if user == id {
			return chat, nil
		}
	}
	return 0, nil
}

type errUsers struct{ fakeUsers }

func (*errUsers) LinkTelegram(context.Context, string, int64, time.Time) (int64, string, error) {
	return 0, "", errors.New("db down")
}

var now = time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC)

func newSvc() (*Service, *fakeBot, *fakeUsers) {
	bot := &fakeBot{}
	users := &fakeUsers{codes: map[string]int64{"good-code": 7}, linked: map[int64]int64{999: 1}}
	s := New(bot, users, &fakeTwofa{}, &fakeLocks{}, &fakeAudit{}, ratelimit.New(100, time.Minute))
	s.now = func() time.Time { return now }
	s.sleep = func(context.Context, time.Duration) {}
	return s, bot, users
}

func msg(chatType string, chatId int64, text string) tgModel.Update {
	return tgModel.Update{Id: 1, ChatId: chatId, ChatType: chatType, Text: text, Date: now.Add(-time.Minute)}
}

// ---- сценарии ----

func TestHandle(t *testing.T) {
	const (
		priv  = tgModel.ChatPrivate
		group = tgModel.ChatSupergroup
	)
	cases := []struct {
		Name   string
		Update tgModel.Update
		Want   []sentMsg // nil — бот молчит
	}{
		// ---- привязка в личке ----
		{"живой код → подключено", msg(priv, 555, "/start good-code"), []sentMsg{{555, fmt.Sprintf(TextLinked, "Ерлан")}}},
		{"код с пробелами вокруг", msg(priv, 555, "  /start   good-code  "), []sentMsg{{555, fmt.Sprintf(TextLinked, "Ерлан")}}},
		{"чужой / старый код", msg(priv, 555, "/start bad-code"), []sentMsg{{555, TextExpired}}},
		{"/start без кода", msg(priv, 555, "/start"), []sentMsg{{555, TextExpired}}},
		{"Telegram уже у другого", msg(priv, 999, "/start good-code"), []sentMsg{{999, TextTaken}}},
		{"любой текст → подсказка", msg(priv, 555, "привет"), []sentMsg{{555, TextHelp}}},
		{"стикер (текста нет) → подсказка", msg(priv, 555, ""), []sentMsg{{555, TextHelp}}},
		{"/id в личке", msg(priv, 555, "/id"), []sentMsg{{555, "ID этого чата: 555"}}},
		// ---- группы ----
		{"/id в группе", msg(group, -1001, "/id"), []sentMsg{{-1001, "ID этого чата: -1001"}}},
		{"/id@наш_бот", msg(group, -1001, "/id@Stand_BD_bot"), []sentMsg{{-1001, "ID этого чата: -1001"}}},
		{"/ID заглавными", msg(tgModel.ChatGroup, -42, "/ID"), []sentMsg{{-42, "ID этого чата: -42"}}},
		{"/id@чужой_бот — молчим", msg(group, -1001, "/id@other_bot"), nil},
		{"текст в группе — молчим", msg(group, -1001, "С днём рождения!"), nil},
		{"/start в группе — молчим", msg(group, -1001, "/start good-code"), nil},
		{"канал — молчим", msg("channel", -100777, "/id"), nil},
		// ---- мусор ----
		{"не сообщение", tgModel.Update{Id: 5}, nil},
		{"старое (после простоя) — молчим", tgModel.Update{Id: 1, ChatId: 555, ChatType: priv, Text: "/start good-code",
			Date: now.Add(-16 * time.Minute)}, nil},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			s, bot, _ := newSvc()
			require.NoError(t, s.Handle(context.Background(), c.Update))
			assert.Equal(t, c.Want, bot.sent)
		})
	}
}

func TestHandle_CodeIsOneTime(t *testing.T) {
	s, bot, users := newSvc()
	require.NoError(t, s.Handle(context.Background(), msg(tgModel.ChatPrivate, 555, "/start good-code")))
	require.NoError(t, s.Handle(context.Background(), msg(tgModel.ChatPrivate, 556, "/start good-code")))
	assert.Equal(t, TextExpired, bot.sent[1].Text, "второй раз тот же код не работает")
	assert.Equal(t, int64(7), users.linked[555])
	_, ok := users.linked[556]
	assert.False(t, ok)
}

func TestHandle_ReplyLimit(t *testing.T) {
	s, bot, _ := newSvc()
	s.limiter = ratelimit.New(2, time.Minute)
	for range 5 {
		require.NoError(t, s.Handle(context.Background(), msg(tgModel.ChatPrivate, 555, "спам")))
	}
	assert.Len(t, bot.sent, 2, "в один чат — не больше 2 ответов в минуту")
}

func TestHandle_RepoError(t *testing.T) {
	s, bot, _ := newSvc()
	s.users = &errUsers{}
	err := s.Handle(context.Background(), msg(tgModel.ChatPrivate, 555, "/start good-code"))
	require.Error(t, err)
	assert.Empty(t, bot.sent, "сбой БД — не пишем «ссылка устарела»")
}

func TestRun_OffsetAndBackoff(t *testing.T) {
	s, bot, _ := newSvc()
	bot.errs = []error{&tgModel.Error{Kind: tgModel.ErrTemporary, Code: 409, Desc: "Conflict"}}
	bot.batches = [][]tgModel.Update{
		{{Id: 40, ChatId: 555, ChatType: tgModel.ChatPrivate, Text: "/id", Date: now}, {Id: 41}},
		{{Id: 42, ChatId: -1001, ChatType: tgModel.ChatGroup, Text: "/id", Date: now}},
	}
	var slept []time.Duration
	s.sleep = func(_ context.Context, d time.Duration) { slept = append(slept, d) }

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { s.Run(ctx); close(done) }()
	require.Eventually(t, func() bool {
		bot.mu.Lock()
		defer bot.mu.Unlock()
		return len(bot.offsets) == 4
	}, 2*time.Second, 5*time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run должен остановиться по отмене ctx")
	}
	assert.Equal(t, []int64{0, 0, 42, 43}, bot.offsets, "после ошибки — тот же offset, после пачки — последний id + 1")
	assert.Equal(t, []time.Duration{minBackoff}, slept)
	assert.Len(t, bot.sent, 2)
}
