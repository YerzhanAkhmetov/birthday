package service

import (
	"context"
	"fmt"
	"time"

	"github.com/YerzhanAkhmetov/birthday/internal/domain/notification/model"
)

// Service — журнал отправок в группы (notification_log): что уже ушло, сколько было попыток.
type Service struct {
	repoDb RepoDbI
}

func New(repoDb RepoDbI) *Service {
	return &Service{repoDb: repoDb}
}

// TryLock — занять рассылку (один процесс). release снимает блокировку.
func (s *Service) TryLock(ctx context.Context) (func(), bool, error) {
	release, ok, err := s.repoDb.TryLock(ctx)
	if err != nil {
		return nil, false, fmt.Errorf("repoDb.TryLock: %w", err)
	}
	return release, ok, nil
}

func (s *Service) Get(ctx context.Context, k model.Key) (*model.Log, bool, error) {
	l, found, err := s.repoDb.Get(ctx, k)
	if err != nil {
		return nil, false, fmt.Errorf("repoDb.Get: %w", err)
	}
	return l, found, nil
}

func (s *Service) Claim(ctx context.Context, k model.Key, prevAttempts int) (bool, error) {
	ok, err := s.repoDb.Claim(ctx, k, prevAttempts)
	if err != nil {
		return false, fmt.Errorf("repoDb.Claim: %w", err)
	}
	return ok, nil
}

func (s *Service) MarkSent(ctx context.Context, k model.Key, at time.Time) error {
	if err := s.repoDb.MarkSent(ctx, k, at); err != nil {
		return fmt.Errorf("repoDb.MarkSent: %w", err)
	}
	return nil
}

func (s *Service) GiveUp(ctx context.Context, k model.Key) error {
	if err := s.repoDb.GiveUp(ctx, k); err != nil {
		return fmt.Errorf("repoDb.GiveUp: %w", err)
	}
	return nil
}
