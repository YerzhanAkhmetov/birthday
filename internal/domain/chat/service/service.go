package service

import (
	"context"
	"fmt"
	"time"

	"github.com/YerzhanAkhmetov/birthday/internal/domain/chat/model"
	"github.com/YerzhanAkhmetov/birthday/internal/errs"
)

type Service struct {
	repoDb RepoDbI
	tx     TxI
}

func New(repoDb RepoDbI, tx TxI) *Service {
	return &Service{repoDb: repoDb, tx: tx}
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
	if !found {
		if errNE {
			return nil, false, errs.ObjectNotFound
		}
		return nil, false, nil
	}
	return result, true, nil
}

func (s *Service) Create(ctx context.Context, obj *model.Edit) (int64, error) {
	obj.UpdatedAt = nil // DB-default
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

// SetRecipients — получатели чата целиком (решение 12), одной транзакцией.
func (s *Service) SetRecipients(ctx context.Context, chatId int64, personIds []int64) error {
	return s.tx.WithTx(ctx, func(ctx context.Context) error {
		found, err := s.repoDb.LockForUpdate(ctx, chatId)
		if err != nil {
			return fmt.Errorf("repoDb.LockForUpdate: %w", err)
		}
		if !found {
			return errs.ObjectNotFound
		}
		if err = s.repoDb.SetRecipients(ctx, chatId, personIds); err != nil {
			return fmt.Errorf("repoDb.SetRecipients: %w", err)
		}
		return nil
	})
}

// MarkSent — сообщение в чат дошло (планировщик).
func (s *Service) MarkSent(ctx context.Context, id int64, at time.Time) error {
	if err := s.repoDb.MarkSent(ctx, id, at); err != nil {
		return fmt.Errorf("repoDb.MarkSent: %w", err)
	}
	return nil
}

// MarkError — не дошло: текст ошибки на карточку чата.
func (s *Service) MarkError(ctx context.Context, id int64, msg string, at time.Time) error {
	if err := s.repoDb.MarkError(ctx, id, msg, at); err != nil {
		return fmt.Errorf("repoDb.MarkError: %w", err)
	}
	return nil
}

// ClearError — тестовое сообщение дошло: ошибку с карточки убираем.
func (s *Service) ClearError(ctx context.Context, id int64) error {
	if err := s.repoDb.ClearError(ctx, id); err != nil {
		return fmt.Errorf("repoDb.ClearError: %w", err)
	}
	return nil
}
