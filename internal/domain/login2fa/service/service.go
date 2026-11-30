// Package service — ожидания подтверждения входа админа: создать, ответить «Это я / Это не я», забрать вход один раз.
package service

import (
	"context"
	"fmt"
	"time"

	"github.com/YerzhanAkhmetov/birthday/internal/domain/login2fa/model"
)

// keep — сколько храним записи (для разбора «кто входил»); старше — удаляем при создании новой.
const keep = 24 * time.Hour

type RepoDbI interface {
	Create(ctx context.Context, userId int64, ip string, expiresAt time.Time) (string, error)
	DeleteOlder(ctx context.Context, before time.Time) error
	Get(ctx context.Context, id string) (*model.Main, bool, error)
	Decide(ctx context.Context, id, status string, now time.Time) (*model.Main, bool, error)
	Consume(ctx context.Context, id, ip string) (*model.Main, bool, error)
}

type Service struct {
	repoDb RepoDbI
}

func New(repoDb RepoDbI) *Service {
	return &Service{repoDb: repoDb}
}

// Create — ждём ответа админа TTL минут → id ожидания.
func (s *Service) Create(ctx context.Context, userId int64, ip string, now time.Time) (string, error) {
	if err := s.repoDb.DeleteOlder(ctx, now.Add(-keep)); err != nil {
		return "", fmt.Errorf("repoDb.DeleteOlder: %w", err)
	}
	id, err := s.repoDb.Create(ctx, userId, ip, now.Add(model.TTL))
	if err != nil {
		return "", fmt.Errorf("repoDb.Create: %w", err)
	}
	return id, nil
}

// Get — id не UUID → «не найдено» (в БД не ходим).
func (s *Service) Get(ctx context.Context, id string) (*model.Main, bool, error) {
	if !model.IdRe.MatchString(id) {
		return nil, false, nil
	}
	m, found, err := s.repoDb.Get(ctx, id)
	if err != nil {
		return nil, false, fmt.Errorf("repoDb.Get: %w", err)
	}
	return m, found, nil
}

// Decide — ответ админа. false — ответ не принят (уже ответили, истекло, нет такого).
func (s *Service) Decide(ctx context.Context, id string, ok bool, now time.Time) (*model.Main, bool, error) {
	if !model.IdRe.MatchString(id) {
		return nil, false, nil
	}
	status := model.StatusDenied
	if ok {
		status = model.StatusOk
	}
	m, found, err := s.repoDb.Decide(ctx, id, status, now)
	if err != nil {
		return nil, false, fmt.Errorf("repoDb.Decide: %w", err)
	}
	return m, found, nil
}

// Consume — подтверждённое ожидание с этого IP: забрать один раз (дальше записи нет).
func (s *Service) Consume(ctx context.Context, id, ip string) (*model.Main, bool, error) {
	if !model.IdRe.MatchString(id) {
		return nil, false, nil
	}
	m, found, err := s.repoDb.Consume(ctx, id, ip)
	if err != nil {
		return nil, false, fmt.Errorf("repoDb.Consume: %w", err)
	}
	return m, found, nil
}
