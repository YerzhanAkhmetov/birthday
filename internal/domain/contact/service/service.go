package service

import (
	"context"
	"fmt"
	"time"

	"github.com/YerzhanAkhmetov/birthday/internal/domain/contact/model"
	"github.com/YerzhanAkhmetov/birthday/internal/errs"
)

type RepoDbI interface {
	List(ctx context.Context, pars *model.ListReq) ([]*model.Main, int64, error)
	Get(ctx context.Context, ownerId, id int64) (*model.Main, bool, error)
	Create(ctx context.Context, ownerId int64, obj *model.Edit) (int64, error)
	Update(ctx context.Context, ownerId, id int64, obj *model.Edit) error
	Delete(ctx context.Context, ownerId, id int64) error
}

// Service — все методы требуют владельца: без него запись не найти и не изменить.
type Service struct {
	repoDb RepoDbI
}

func New(repoDb RepoDbI) *Service {
	return &Service{repoDb: repoDb}
}

func (s *Service) List(ctx context.Context, pars *model.ListReq) ([]*model.Main, int64, error) {
	if pars.OwnerUserId <= 0 {
		return nil, 0, errs.NotAuthorized
	}
	items, tCount, err := s.repoDb.List(ctx, pars)
	if err != nil {
		return nil, 0, fmt.Errorf("repoDb.List: %w", err)
	}
	return items, tCount, nil
}

func (s *Service) Get(ctx context.Context, ownerId, id int64, errNE bool) (*model.Main, bool, error) {
	m, found, err := s.repoDb.Get(ctx, ownerId, id)
	if err != nil {
		return nil, false, fmt.Errorf("repoDb.Get: %w", err)
	}
	if !found && errNE {
		return nil, false, errs.ObjectNotFound
	}
	return m, found, nil
}

func (s *Service) Create(ctx context.Context, ownerId int64, obj *model.Edit) (int64, error) {
	obj.UpdatedAt = nil
	id, err := s.repoDb.Create(ctx, ownerId, obj)
	if err != nil {
		return 0, fmt.Errorf("repoDb.Create: %w", err)
	}
	return id, nil
}

func (s *Service) Update(ctx context.Context, ownerId, id int64, obj *model.Edit) error {
	obj.UpdatedAt = new(time.Now())
	if err := s.repoDb.Update(ctx, ownerId, id, obj); err != nil {
		return fmt.Errorf("repoDb.Update: %w", err)
	}
	return nil
}

func (s *Service) Delete(ctx context.Context, ownerId, id int64) error {
	if err := s.repoDb.Delete(ctx, ownerId, id); err != nil {
		return fmt.Errorf("repoDb.Delete: %w", err)
	}
	return nil
}
