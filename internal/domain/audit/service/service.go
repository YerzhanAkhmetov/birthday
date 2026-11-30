package service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/YerzhanAkhmetov/birthday/internal/domain/audit/model"
)

type RepoDbI interface {
	List(ctx context.Context, pars *model.ListReq) ([]*model.Main, int64, error)
	Add(ctx context.Context, actorUserId int64, action string, targetId int64) error
}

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

// Log — запись в журнал после успешного действия. Ошибка записи не отменяет действие
// (оно уже сделано) — только ERROR в лог.
func (s *Service) Log(ctx context.Context, actorUserId int64, action string, targetId int64) {
	if err := s.repoDb.Add(ctx, actorUserId, action, targetId); err != nil {
		slog.Error("audit log write failed", "error", err, "action", action, "actor_id", actorUserId, "target_id", targetId)
	}
}
