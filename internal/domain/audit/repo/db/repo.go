package db

import (
	"context"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/YerzhanAkhmetov/birthday/internal/domain/audit/model"
	commonRepo "github.com/YerzhanAkhmetov/birthday/internal/domain/common/repo/pg"
)

const tableName = "audit_log"

var (
	columns     = []string{"id", "coalesce(actor_user_id, 0)", "action", "coalesce(target_id, 0)", "created_at"}
	allowedSort = map[string]string{"id": "id", "created_at": "created_at"}
	defaultSort = []string{"created_at desc", "id desc"}
)

type Repo struct {
	*commonRepo.Base
}

func New(con *pgxpool.Pool) *Repo {
	return &Repo{Base: commonRepo.NewBase(con)}
}

func (r *Repo) List(ctx context.Context, pars *model.ListReq) ([]*model.Main, int64, error) {
	conds := squirrel.And{}
	if pars.ActorUserId != nil {
		conds = append(conds, squirrel.Eq{"actor_user_id": *pars.ActorUserId})
	}
	if pars.Action != nil && *pars.Action != "" {
		conds = append(conds, squirrel.Eq{"action": *pars.Action})
	}
	items := make([]*model.Main, 0)
	tCount, err := r.Base.List(ctx, r.QB.Select().From(tableName).Where(conds), columns, pars.ListParams,
		allowedSort, defaultSort,
		func(row commonRepo.RowScanner) error {
			m := &model.Main{}
			if err := row.Scan(&m.Id, &m.ActorUserId, &m.Action, &m.TargetId, &m.CreatedAt); err != nil {
				return err
			}
			items = append(items, m)
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("list: %w", err)
	}
	return items, tCount, nil
}

func (r *Repo) Add(ctx context.Context, actorUserId int64, action string, targetId int64) error {
	_, err := r.DB(ctx).Exec(ctx,
		`INSERT INTO audit_log (actor_user_id, action, target_id) VALUES ($1, $2, $3)`,
		actorUserId, action, targetId)
	if err != nil {
		return fmt.Errorf("add: %w", err)
	}
	return nil
}
