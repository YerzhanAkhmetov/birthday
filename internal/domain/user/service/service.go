package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/YerzhanAkhmetov/birthday/internal/domain/user/model"
	"github.com/YerzhanAkhmetov/birthday/internal/errs"
)

type Service struct {
	repoDb RepoDbI
}

func New(repoDb RepoDbI) *Service {
	return &Service{repoDb: repoDb}
}

func (s *Service) List(ctx context.Context, pars *model.ListReq) ([]*model.Main, int64, error) {
	items, tCount, err := s.repoDb.List(ctx, pars)
	if err != nil {
		return nil, 0, fmt.Errorf("repoDb.List: %w", err)
	}
	return items, tCount, nil
}

func (s *Service) Get(ctx context.Context, id int64, errNE bool) (*model.Main, bool, error) {
	result, found, err := s.repoDb.Get(ctx, id)
	if err != nil {
		return nil, false, fmt.Errorf("repoDb.Get: %w", err)
	}
	if !found && errNE {
		return nil, false, errs.ObjectNotFound
	}
	return result, found, nil
}

func (s *Service) GetAuthByLogin(ctx context.Context, login string) (*model.Auth, bool, error) {
	a, found, err := s.repoDb.GetAuthByLogin(ctx, login)
	if err != nil {
		return nil, false, fmt.Errorf("repoDb.GetAuthByLogin: %w", err)
	}
	return a, found, nil
}

func (s *Service) GetPasswordHash(ctx context.Context, id int64) (string, error) {
	h, err := s.repoDb.GetPasswordHash(ctx, id)
	if err != nil {
		return "", fmt.Errorf("repoDb.GetPasswordHash: %w", err)
	}
	return h, nil
}

func (s *Service) CountActiveAdmins(ctx context.Context) (int64, error) {
	n, err := s.repoDb.CountActiveAdmins(ctx)
	if err != nil {
		return 0, fmt.Errorf("repoDb.CountActiveAdmins: %w", err)
	}
	return n, nil
}

func (s *Service) Create(ctx context.Context, obj *model.Edit) (int64, error) {
	obj.UpdatedAt = nil
	newId, err := s.repoDb.Create(ctx, obj)
	if err != nil {
		return 0, fmt.Errorf("repoDb.Create: %w", err)
	}
	return newId, nil
}

func (s *Service) Update(ctx context.Context, id int64, obj *model.Edit) error {
	obj.UpdatedAt = new(time.Now())
	if err := s.repoDb.Update(ctx, id, obj); err != nil {
		return fmt.Errorf("repoDb.Update: %w", err)
	}
	return nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if err := s.repoDb.Delete(ctx, id); err != nil {
		return fmt.Errorf("repoDb.Delete: %w", err)
	}
	return nil
}

// AdminTgChatIds — куда писать админам о сбоях (только с привязанным Telegram).
func (s *Service) AdminTgChatIds(ctx context.Context) ([]int64, error) {
	ids, err := s.repoDb.AdminTgChatIds(ctx)
	if err != nil {
		return nil, fmt.Errorf("repoDb.AdminTgChatIds: %w", err)
	}
	return ids, nil
}

// TgChatId — личка Telegram активного пользователя (0 — не привязан). Для 2FA админа.
func (s *Service) TgChatId(ctx context.Context, id int64) (int64, error) {
	chatId, err := s.repoDb.TgChatId(ctx, id)
	if err != nil {
		return 0, fmt.Errorf("repoDb.TgChatId: %w", err)
	}
	return chatId, nil
}

// ---- Привязка Telegram (решение 22): код 128 бит, в БД только его хеш, живёт 15 минут.

// NewTgLinkCode — новый одноразовый код для ссылки t.me/<бот>?start=<код>; прежний код перестаёт работать.
// Код — 22 символа base64url: Telegram пропускает в start только A-Z a-z 0-9 _ - (до 64).
func (s *Service) NewTgLinkCode(ctx context.Context, id int64, now time.Time) (string, time.Time, error) {
	b := make([]byte, 16)
	_, _ = rand.Read(b) // crypto/rand.Read не возвращает ошибку (Go 1.24+)
	code := base64.RawURLEncoding.EncodeToString(b)
	expires := now.Add(model.TgLinkTTL)
	if err := s.repoDb.SetTgLinkCode(ctx, id, hashCode(code), expires); err != nil {
		return "", time.Time{}, fmt.Errorf("repoDb.SetTgLinkCode: %w", err)
	}
	return code, expires, nil
}

// LinkTelegram — бот получил /start <код> из лички chatId. Ошибки: model.ErrTgCodeInvalid, model.ErrTgTaken.
func (s *Service) LinkTelegram(ctx context.Context, code string, chatId int64, now time.Time) (int64, string, error) {
	if code == "" || len(code) > 64 {
		return 0, "", model.ErrTgCodeInvalid
	}
	id, name, err := s.repoDb.LinkTelegram(ctx, hashCode(code), chatId, now)
	if err != nil {
		return 0, "", fmt.Errorf("repoDb.LinkTelegram: %w", err)
	}
	return id, name, nil
}

// UnlinkTelegram — «Отключить» в профиле.
func (s *Service) UnlinkTelegram(ctx context.Context, id int64) error {
	if err := s.repoDb.UnlinkTelegram(ctx, id, time.Time{}); err != nil {
		return fmt.Errorf("repoDb.UnlinkTelegram: %w", err)
	}
	return nil
}

// BlockTelegram — пользователь заблокировал бота (403): отвязываем и помечаем, профиль покажет «Telegram отключён».
func (s *Service) BlockTelegram(ctx context.Context, id int64, at time.Time) error {
	if err := s.repoDb.UnlinkTelegram(ctx, id, at); err != nil {
		return fmt.Errorf("repoDb.UnlinkTelegram: %w", err)
	}
	return nil
}

func (s *Service) DmUsers(ctx context.Context) ([]*model.DmUser, error) {
	res, err := s.repoDb.DmUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("repoDb.DmUsers: %w", err)
	}
	return res, nil
}

func (s *Service) MarkDmError(ctx context.Context, id int64, at time.Time) error {
	if err := s.repoDb.MarkDmError(ctx, id, at); err != nil {
		return fmt.Errorf("repoDb.MarkDmError: %w", err)
	}
	return nil
}

func hashCode(code string) string {
	h := sha256.Sum256([]byte(code))
	return hex.EncodeToString(h[:])
}
