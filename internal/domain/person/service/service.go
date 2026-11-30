package service

import (
	"context"
	"fmt"
	"time"

	"github.com/YerzhanAkhmetov/birthday/internal/domain/person/model"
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

// Create — человек и его семьи одной транзакцией.
func (s *Service) Create(ctx context.Context, obj *model.Edit) (int64, error) {
	obj.UpdatedAt = nil // DB-default

	var newId int64
	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		var err error
		if newId, err = s.repoDb.Create(ctx, obj); err != nil {
			return fmt.Errorf("repoDb.Create: %w", err)
		}
		if obj.FamilyIds != nil {
			if err = s.repoDb.SetFamilies(ctx, newId, *obj.FamilyIds); err != nil {
				return fmt.Errorf("repoDb.SetFamilies: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return newId, nil
}

func (s *Service) Update(ctx context.Context, id int64, obj *model.Edit) error {
	obj.UpdatedAt = new(time.Now())

	return s.tx.WithTx(ctx, func(ctx context.Context) error {
		if err := s.repoDb.Update(ctx, id, obj); err != nil {
			return fmt.Errorf("repoDb.Update: %w", err)
		}
		if obj.FamilyIds != nil {
			if err := s.repoDb.SetFamilies(ctx, id, *obj.FamilyIds); err != nil {
				return fmt.Errorf("repoDb.SetFamilies: %w", err)
			}
		}
		return nil
	})
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if err := s.repoDb.Delete(ctx, id); err != nil {
		return fmt.Errorf("repoDb.Delete: %w", err)
	}
	return nil
}
