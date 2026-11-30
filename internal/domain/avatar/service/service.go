// Package service — фото пользователей (хранение; проверка и пересборка картинки — в service/image).
package service

import (
	"context"
	"fmt"

	"github.com/YerzhanAkhmetov/birthday/internal/domain/avatar/model"
)

type RepoDbI interface {
	Get(ctx context.Context, userId int64) (*model.Main, bool, error)
	Set(ctx context.Context, userId int64, data []byte) (*model.Main, error)
	Delete(ctx context.Context, userId int64) error
}

type Service struct {
	repoDb RepoDbI
}

func New(repoDb RepoDbI) *Service {
	return &Service{repoDb: repoDb}
}

func (s *Service) Get(ctx context.Context, userId int64) (*model.Main, bool, error) {
	m, found, err := s.repoDb.Get(ctx, userId)
	if err != nil {
		return nil, false, fmt.Errorf("repoDb.Get: %w", err)
	}
	return m, found, nil
}

func (s *Service) Set(ctx context.Context, userId int64, data []byte) (*model.Main, error) {
	m, err := s.repoDb.Set(ctx, userId, data)
	if err != nil {
		return nil, fmt.Errorf("repoDb.Set: %w", err)
	}
	return m, nil
}

func (s *Service) Delete(ctx context.Context, userId int64) error {
	if err := s.repoDb.Delete(ctx, userId); err != nil {
		return fmt.Errorf("repoDb.Delete: %w", err)
	}
	return nil
}
