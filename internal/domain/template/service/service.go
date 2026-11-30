package service

import (
	"context"
	"fmt"
	"time"

	"github.com/YerzhanAkhmetov/birthday/internal/domain/template/model"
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
	newId, err := s.repoDb.Create(ctx, obj)
	if err != nil {
		return 0, fmt.Errorf("repoDb.Create: %w", err)
	}
	return newId, nil
}

func (s *Service) Update(ctx context.Context, id int64, obj *model.Edit) error {
	obj.Kind = nil // вид после создания не меняется
	obj.UpdatedAt = new(time.Now())

	if err := s.repoDb.Update(ctx, id, obj); err != nil {
		return fmt.Errorf("repoDb.Update: %w", err)
	}
	return nil
}

// Delete — нельзя: шаблон выбран в чате, или он последний своего вида (решение 13).
func (s *Service) Delete(ctx context.Context, id int64) error {
	return s.tx.WithTx(ctx, func(ctx context.Context) error {
		t, _, err := s.Get(ctx, id, true)
		if err != nil {
			return err
		}

		n, err := s.repoDb.LockKind(ctx, t.Kind)
		if err != nil {
			return fmt.Errorf("repoDb.LockKind: %w", err)
		}
		if n < 2 {
			return errs.TemplateLastOfKind
		}

		used, err := s.repoDb.UsedInChats(ctx, id)
		if err != nil {
			return fmt.Errorf("repoDb.UsedInChats: %w", err)
		}
		if used {
			return errs.TemplateInUse
		}

		if err = s.repoDb.Delete(ctx, id); err != nil {
			return fmt.Errorf("repoDb.Delete: %w", err)
		}
		return nil
	})
}
