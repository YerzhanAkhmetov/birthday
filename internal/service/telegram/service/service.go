package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/samber/lo"

	tgModel "github.com/YerzhanAkhmetov/birthday/internal/service/telegram/model"
	localModel "github.com/YerzhanAkhmetov/birthday/internal/service/telegram/service/model"
)

const (
	sendTimeout  = 10 * time.Second // sendMessage, getMe (решение 27)
	pollSeconds  = 30               // getUpdates: Telegram держит запрос до 30 с, пока нет сообщений
	pollTimeout  = 40 * time.Second // …а мы ждём ответа не дольше 40 с (решение 27)
	maxRepBytes  = 1 << 20          // ответ Telegram больше 1 МБ не читаем
	maxTextRunes = 4096             // лимит Telegram на длину сообщения
)

type Service struct {
	token    string
	baseUrl  string
	client   *http.Client
	mu       sync.RWMutex
	username string
}

// New — пустой token → бот выключен: SendMessage сразу отвечает ErrDisabled, в Telegram не ходим.
func New(token, baseUrl string) *Service {
	return &Service{
		token:   token,
		baseUrl: strings.TrimRight(baseUrl, "/"),
		client: &http.Client{
			// общий потолок; у каждого запроса ещё свой context.WithTimeout
			Timeout: 60 * time.Second,
			Transport: &http.Transport{
				Proxy:               http.ProxyFromEnvironment,
				DialContext:         (&net.Dialer{Timeout: 5 * time.Second}).DialContext,
				TLSHandshakeTimeout: 5 * time.Second,
				MaxIdleConnsPerHost: 4,
			},
		},
	}
}

func (s *Service) Enabled() bool {
	return s.token != ""
}

func (s *Service) Username() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.username
}

// ResolveUsername — имя бота; при старте Telegram не ответил → спрашиваем getMe сейчас.
func (s *Service) ResolveUsername(ctx context.Context) (string, error) {
	if !s.Enabled() {
		return "", &tgModel.Error{Kind: tgModel.ErrDisabled, Desc: "bot token is empty"}
	}
	if u := s.Username(); u != "" {
		return u, nil
	}
	var me localModel.GetMeRep
	if err := s.sendRequest(ctx, "getMe", nil, &me, sendTimeout); err != nil {
		return "", err
	}
	s.mu.Lock()
	s.username = me.Username
	s.mu.Unlock()
	return me.Username, nil
}

// Init — проверяет токен (getMe) и запоминает имя бота. Telegram недоступен — не падаем:
// рассылка всё равно попробует позже, а имя понадобится только для ссылки привязки (шаг 5б).
func (s *Service) Init(ctx context.Context) {
	if !s.Enabled() {
		slog.Warn("telegram: TELEGRAM_BOT_TOKEN не задан — рассылка выключена")
		return
	}
	var me localModel.GetMeRep
	if err := s.sendRequest(ctx, "getMe", nil, &me, sendTimeout); err != nil {
		slog.Error("telegram: getMe", "error", err)
		return
	}
	s.mu.Lock()
	s.username = me.Username
	s.mu.Unlock()
	slog.Info("telegram: бот подключён", "bot", me.Username)
}

func (s *Service) SendMessage(ctx context.Context, chatId int64, text string) error {
	if !s.Enabled() {
		return &tgModel.Error{Kind: tgModel.ErrDisabled, Desc: "bot token is empty"}
	}
	req := localModel.SendMessageReq{ChatId: chatId, Text: cut(text), DisableWebPagePreview: true}
	return s.sendRequest(ctx, "sendMessage", req, nil, sendTimeout)
}

// SendButtons — текст с кнопками в один ряд → id сообщения (чтобы потом убрать кнопки).
func (s *Service) SendButtons(ctx context.Context, chatId int64, text string, buttons []tgModel.Button) (int64, error) {
	if !s.Enabled() {
		return 0, &tgModel.Error{Kind: tgModel.ErrDisabled, Desc: "bot token is empty"}
	}
	req := localModel.SendMessageReq{
		ChatId: chatId, Text: cut(text), DisableWebPagePreview: true,
		ReplyMarkup: localModel.EncodeButtons(buttons),
	}
	var rep localModel.MessageIdRep
	if err := s.sendRequest(ctx, "sendMessage", req, &rep, sendTimeout); err != nil {
		return 0, err
	}
	return rep.MessageId, nil
}

// EditMessage — заменить текст сообщения бота; кнопки под ним пропадают.
func (s *Service) EditMessage(ctx context.Context, chatId, messageId int64, text string) error {
	if !s.Enabled() {
		return &tgModel.Error{Kind: tgModel.ErrDisabled, Desc: "bot token is empty"}
	}
	req := localModel.EditMessageTextReq{ChatId: chatId, MessageId: messageId, Text: cut(text)}
	return s.sendRequest(ctx, "editMessageText", req, nil, sendTimeout)
}

// AnswerCallback — ответ на нажатие кнопки (короткая всплывашка; без ответа кнопка «крутится»).
func (s *Service) AnswerCallback(ctx context.Context, callbackId, text string) error {
	if !s.Enabled() {
		return &tgModel.Error{Kind: tgModel.ErrDisabled, Desc: "bot token is empty"}
	}
	req := localModel.AnswerCallbackQueryReq{CallbackQueryId: callbackId, Text: text}
	return s.sendRequest(ctx, "answerCallbackQuery", req, nil, sendTimeout)
}

func cut(text string) string {
	if r := []rune(text); len(r) > maxTextRunes {
		return string(r[:maxTextRunes])
	}
	return text
}

// GetUpdates — long polling: ответ приходит сразу, как только боту написали, или пустой через 30 с.
func (s *Service) GetUpdates(ctx context.Context, offset int64) ([]tgModel.Update, error) {
	if !s.Enabled() {
		return nil, &tgModel.Error{Kind: tgModel.ErrDisabled, Desc: "bot token is empty"}
	}
	req := localModel.GetUpdatesReq{Offset: offset, Timeout: pollSeconds, AllowedUpdates: []string{"message", "callback_query"}}
	var rep []localModel.UpdateRep
	if err := s.sendRequest(ctx, "getUpdates", req, &rep, pollTimeout); err != nil {
		return nil, err
	}
	return lo.Map(rep, localModel.DecodeUpdate), nil
}

// sendRequest — единственная точка вызова Bot API: POST JSON → конверт {ok, result}.
// Токен есть в адресе запроса, поэтому ни адрес, ни ошибка net/http целиком наружу не уходят.
func (s *Service) sendRequest(ctx context.Context, method string, reqObj, repObj any, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var body io.Reader = http.NoBody
	if reqObj != nil {
		raw, err := json.Marshal(reqObj)
		if err != nil {
			return fmt.Errorf("marshal %s: %w", method, err)
		}
		body = bytes.NewReader(raw)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, s.baseUrl+"/bot"+s.token+"/"+method, body)
	if err != nil {
		return &tgModel.Error{Kind: tgModel.ErrTemporary, Desc: "build request " + method}
	}
	httpReq.Header.Set("Content-Type", "application/json")

	httpRep, err := s.client.Do(httpReq)
	if err != nil {
		return &tgModel.Error{Kind: tgModel.ErrTemporary, Desc: s.scrub(netErrText(err))}
	}
	defer func() { _ = httpRep.Body.Close() }()

	raw, err := io.ReadAll(io.LimitReader(httpRep.Body, maxRepBytes))
	if err != nil {
		return &tgModel.Error{Kind: tgModel.ErrTemporary, Code: httpRep.StatusCode, Desc: "read response"}
	}

	var rep localModel.Rep
	if err = json.Unmarshal(raw, &rep); err != nil {
		// не JSON (прокси, балансировщик) — по коду ответа
		return statusErr(httpRep.StatusCode, http.StatusText(httpRep.StatusCode), 0)
	}
	if !rep.Ok {
		code := rep.ErrorCode
		if code == 0 {
			code = httpRep.StatusCode
		}
		retry := 0
		if rep.Parameters != nil {
			retry = rep.Parameters.RetryAfter
		}
		return statusErr(code, s.scrub(rep.Description), retry)
	}
	if repObj != nil {
		if err = json.Unmarshal(rep.Result, repObj); err != nil {
			return &tgModel.Error{Kind: tgModel.ErrTemporary, Code: httpRep.StatusCode, Desc: "decode result " + method}
		}
	}
	return nil
}

func statusErr(code int, desc string, retryAfter int) *tgModel.Error {
	e := &tgModel.Error{Code: code, Desc: desc}
	switch {
	case code == http.StatusTooManyRequests:
		e.Kind = tgModel.ErrRateLimited
		e.RetryAfter = time.Duration(max(retryAfter, 1)) * time.Second
	case code == http.StatusForbidden:
		e.Kind = tgModel.ErrForbidden
	case code == http.StatusBadRequest, code == http.StatusNotFound:
		// 404 у Bot API — неверный токен/метод: повтор не поможет
		e.Kind = tgModel.ErrBadRequest
	case code == http.StatusUnauthorized:
		e.Kind = tgModel.ErrBadRequest
		e.Desc = "неверный токен бота"
	default:
		e.Kind = tgModel.ErrTemporary
	}
	return e
}

// netErrText — причина сетевой ошибки без адреса запроса (в *url.Error адрес целиком, вместе с токеном).
func netErrText(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return "timeout"
	}
	if ue, ok := errors.AsType[*url.Error](err); ok {
		if ue.Timeout() {
			return "timeout"
		}
		return ue.Err.Error()
	}
	return err.Error()
}

// scrub — на всякий случай вырезает токен из любого текста, который уходит в лог или БД.
func (s *Service) scrub(text string) string {
	if s.token == "" {
		return text
	}
	return strings.ReplaceAll(text, s.token, "***")
}
