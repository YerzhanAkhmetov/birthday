package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	userModel "github.com/YerzhanAkhmetov/birthday/internal/domain/user/model"
	tgModel "github.com/YerzhanAkhmetov/birthday/internal/service/telegram/model"
)

const (
	// старше — не отвечаем: после простоя Telegram отдаст накопленное за сутки, а коды живут 15 минут
	maxAge     = userModel.TgLinkTTL
	minBackoff = 5 * time.Second
	maxBackoff = time.Minute
)

// Тексты ответов бота.
const (
	TextLinked  = "✅ Готово! Telegram подключён к аккаунту «%s». Сюда будут приходить напоминания о днях рождения. О ком и во сколько — настраивается в профиле на сайте."
	TextExpired = "Ссылка устарела или уже использована. Откройте профиль на сайте и нажмите «Подключить Telegram» ещё раз."
	TextTaken   = "Этот Telegram уже подключён к другому аккаунту. Сначала отключите его там: профиль → «Отключить»."
	TextHelp    = "Я присылаю напоминания о днях рождения. Чтобы подключить их, откройте профиль на сайте и нажмите «Подключить Telegram»."
	TextChatId  = "ID этого чата: %d"
)

type Service struct {
	bot     botI
	users   userI
	twofa   twofaI
	locks   lockI
	audit   auditI
	limiter limiterI // ответов в один чат — не больше N в минуту (кто-то спамит боту)
	now     func() time.Time
	sleep   func(ctx context.Context, d time.Duration)
}

func New(bot botI, users userI, twofa twofaI, locks lockI, audit auditI, limiter limiterI) *Service {
	return &Service{
		bot: bot, users: users, twofa: twofa, locks: locks, audit: audit, limiter: limiter,
		now: time.Now, sleep: sleepCtx,
	}
}

func (s *Service) Run(ctx context.Context) {
	if !s.bot.Enabled() {
		return
	}
	slog.Info("tgbot: started")
	var offset int64
	backoff := minBackoff
	for ctx.Err() == nil {
		updates, err := s.bot.GetUpdates(ctx, offset)
		if err != nil {
			if ctx.Err() != nil {
				break
			}
			// 409 — этим токеном уже читает другой процесс (выкатка, второй стенд) или задан вебхук
			te := tgModel.AsError(err)
			slog.Warn("tgbot: getUpdates", "error", te.Error(), "retry_in", backoff.String())
			s.sleep(ctx, backoff)
			backoff = min(backoff*2, maxBackoff)
			continue
		}
		backoff = minBackoff
		for _, u := range updates {
			offset = max(offset, u.Id+1)
			s.safeHandle(ctx, u)
		}
	}
	slog.Info("tgbot: stopped")
}

func (s *Service) safeHandle(ctx context.Context, u tgModel.Update) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("tgbot: panic", "panic", fmt.Sprint(r))
		}
	}()
	if err := s.Handle(ctx, u); err != nil && ctx.Err() == nil {
		slog.Error("tgbot: handle", "update_id", u.Id, "error", err)
	}
}

// Handle — одно сообщение. Экспортирован для тестов.
func (s *Service) Handle(ctx context.Context, u tgModel.Update) error {
	if u.Callback != nil {
		return s.callback(ctx, u.Callback)
	}
	if u.ChatId == 0 || s.now().Sub(u.Date) > maxAge {
		return nil
	}
	cmd, arg, ok := s.command(ctx, u.Text)
	switch u.ChatType {
	case tgModel.ChatPrivate:
		if ok && cmd == "start" && arg != "" {
			return s.link(ctx, u.ChatId, arg)
		}
		if ok && cmd == "id" {
			return s.reply(ctx, u.ChatId, fmt.Sprintf(TextChatId, u.ChatId))
		}
		if ok && cmd == "start" {
			return s.reply(ctx, u.ChatId, TextExpired) // /start без кода — открыли старую ссылку или бота напрямую
		}
		return s.reply(ctx, u.ChatId, TextHelp)
	case tgModel.ChatGroup, tgModel.ChatSupergroup:
		if ok && cmd == "id" {
			return s.reply(ctx, u.ChatId, fmt.Sprintf(TextChatId, u.ChatId))
		}
	}
	return nil // в группах на остальное молчим, каналы не обслуживаем
}

func (s *Service) link(ctx context.Context, chatId int64, code string) error {
	userId, name, err := s.users.LinkTelegram(ctx, code, chatId, s.now())
	switch {
	case errors.Is(err, userModel.ErrTgCodeInvalid):
		slog.Info("tgbot: link code invalid")
		return s.reply(ctx, chatId, TextExpired)
	case errors.Is(err, userModel.ErrTgTaken):
		slog.Info("tgbot: telegram already linked to another user")
		return s.reply(ctx, chatId, TextTaken)
	case err != nil:
		return fmt.Errorf("users.LinkTelegram: %w", err)
	}
	slog.Info("tgbot: linked", "user_id", userId)
	return s.reply(ctx, chatId, fmt.Sprintf(TextLinked, name))
}

// command — «/start abc» → start, abc. «/id@my_bot» — наша команда; «/id@other_bot» — чужая (в группе их несколько).
func (s *Service) command(ctx context.Context, text string) (string, string, bool) {
	text = strings.TrimSpace(text)
	if !strings.HasPrefix(text, "/") {
		return "", "", false
	}
	head, arg, _ := strings.Cut(text[1:], " ")
	cmd, bot, hasBot := strings.Cut(head, "@")
	if hasBot {
		name, err := s.bot.ResolveUsername(ctx)
		if err != nil || !strings.EqualFold(bot, name) {
			return "", "", false
		}
	}
	return strings.ToLower(cmd), strings.TrimSpace(arg), true
}

func (s *Service) reply(ctx context.Context, chatId int64, text string) error {
	if !s.limiter.Allow(strconv.FormatInt(chatId, 10), s.now()) {
		return nil
	}
	if err := s.bot.SendMessage(ctx, chatId, text); err != nil {
		// человек мог сразу заблокировать бота — это не сбой приложения
		slog.Warn("tgbot: reply failed", "error", tgModel.AsError(err).Error())
	}
	return nil
}

func sleepCtx(ctx context.Context, d time.Duration) {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
	case <-t.C:
	}
}
