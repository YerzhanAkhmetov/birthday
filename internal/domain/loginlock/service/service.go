// Package service — правила блокировки подбора пароля (решение 26):
// 3 неверных пароля подряд для пары «логин + IP» → 15 минут, следующие 3 → 1 час.
package service

import (
	"context"
	"fmt"
	"time"
)

const (
	MaxFails  = 3
	FirstLock = 15 * time.Minute
	NextLock  = time.Hour
)

type RepoDbI interface {
	LockedUntil(ctx context.Context, login, ip string) (time.Time, error)
	Fail(ctx context.Context, login, ip string, maxFails int, first, next time.Duration) (time.Time, error)
	Lock(ctx context.Context, login, ip string, first, next time.Duration) (time.Time, error)
	Reset(ctx context.Context, login, ip string) error
	ResetLogin(ctx context.Context, login string) error
}

type Service struct {
	repoDb RepoDbI
}

func New(repoDb RepoDbI) *Service {
	return &Service{repoDb: repoDb}
}

// LockedFor — сколько ещё ждать (0 — не заблокировано).
func (s *Service) LockedFor(ctx context.Context, login, ip string, now time.Time) (time.Duration, error) {
	until, err := s.repoDb.LockedUntil(ctx, login, ip)
	if err != nil {
		return 0, fmt.Errorf("repoDb.LockedUntil: %w", err)
	}
	if until.After(now) {
		return until.Sub(now), nil
	}
	return 0, nil
}

// Fail — засчитать неверный пароль; > 0 — эта попытка включила блокировку на столько.
func (s *Service) Fail(ctx context.Context, login, ip string, now time.Time) (time.Duration, error) {
	until, err := s.repoDb.Fail(ctx, login, ip, MaxFails, FirstLock, NextLock)
	if err != nil {
		return 0, fmt.Errorf("repoDb.Fail: %w", err)
	}
	if until.IsZero() {
		return 0, nil
	}
	return max(until.Sub(now), time.Second), nil
}

// LockNow — закрыть пару сразу («Это не я» в 2FA = +3 ошибки). Возвращает, на сколько закрыто.
func (s *Service) LockNow(ctx context.Context, login, ip string, now time.Time) (time.Duration, error) {
	until, err := s.repoDb.Lock(ctx, login, ip, FirstLock, NextLock)
	if err != nil {
		return 0, fmt.Errorf("repoDb.Lock: %w", err)
	}
	return max(until.Sub(now), time.Second), nil
}

func (s *Service) Reset(ctx context.Context, login, ip string) error {
	if err := s.repoDb.Reset(ctx, login, ip); err != nil {
		return fmt.Errorf("repoDb.Reset: %w", err)
	}
	return nil
}

func (s *Service) ResetLogin(ctx context.Context, login string) error {
	if err := s.repoDb.ResetLogin(ctx, login); err != nil {
		return fmt.Errorf("repoDb.ResetLogin: %w", err)
	}
	return nil
}
