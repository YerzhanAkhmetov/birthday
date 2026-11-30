package profile

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"time"

	"github.com/YerzhanAkhmetov/birthday/internal/domain/common/session"
	"github.com/YerzhanAkhmetov/birthday/internal/errs"
	tgModel "github.com/YerzhanAkhmetov/birthday/internal/service/telegram/model"
)

// TelegramLinkRep — ссылка на бота с одноразовым кодом.
type TelegramLinkRep struct {
	Url       string
	ExpiresAt time.Time
}

// TelegramLink — «Подключить Telegram» (решение 22): новый код (старый перестаёт работать) и ссылка
// t.me/<бот>?start=<код>. Человек жмёт Start — бот привязывает личку (service/tgbot).
func (u *Usecase) TelegramLink(ctx context.Context) (*TelegramLinkRep, error) {
	me, err := session.Require(ctx, session.RoleViewer)
	if err != nil {
		return nil, err
	}
	if u.bot == nil || !u.bot.Enabled() {
		return nil, errs.ErrFull{Err: errs.BotDisabled, Desc: "Бот не настроен: нет TELEGRAM_BOT_TOKEN на сервере"}
	}
	name, err := u.bot.ResolveUsername(ctx)
	if err != nil || name == "" {
		slog.Error("profile: bot username", "error", err)
		return nil, errs.ErrFull{Err: errs.TelegramFailed, Desc: tgModel.AsError(fmt.Errorf("getMe: %w", err)).UserText()}
	}
	code, expires, err := u.users.NewTgLinkCode(ctx, me.Id, u.now())
	if err != nil {
		return nil, fmt.Errorf("users.NewTgLinkCode: %w", err)
	}
	return &TelegramLinkRep{
		Url:       "https://t.me/" + url.PathEscape(name) + "?start=" + url.QueryEscape(code),
		ExpiresAt: expires,
	}, nil
}

// TelegramUnlink — «Отключить»: бот больше не пишет в личку. Не был привязан — не ошибка.
func (u *Usecase) TelegramUnlink(ctx context.Context) error {
	me, err := session.Require(ctx, session.RoleViewer)
	if err != nil {
		return err
	}
	if err = u.users.UnlinkTelegram(ctx, me.Id); err != nil {
		return fmt.Errorf("users.UnlinkTelegram: %w", err)
	}
	slog.Info("profile: telegram unlinked", "user_id", me.Id)
	return nil
}
