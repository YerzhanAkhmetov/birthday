package db

import (
	"context"
	"errors"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	commonRepo "github.com/YerzhanAkhmetov/birthday/internal/domain/common/repo/pg"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/family/model"
	"github.com/YerzhanAkhmetov/birthday/internal/errs"
)

const tableName = "family"

var (
	columns     = []string{"id", "name", "created_at"}
	allowedSort = map[string]string{"id": "id", "name": "lower(name)", "created_at": "created_at"}
	defaultSort = []string{"lower(name)"}
)

type Repo struct {
	*commonRepo.Base
}

func New(con *pgxpool.Pool) *Repo {
	return &Repo{Base: commonRepo.NewBase(con)}
}

func (r *Repo) List(ctx context.Context, pars *model.ListReq) ([]*model.Main, int64, error) {
	items := make([]*model.Main, 0)
	tCount, err := r.Base.List(ctx, r.QB.Select().From(tableName), columns, pars.ListParams, allowedSort, defaultSort,
		func(row commonRepo.RowScanner) error {
			m := &model.Main{}
			if err := row.Scan(&m.Id, &m.Name, &m.CreatedAt); err != nil {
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

// Create — семья с таким названием (без учёта регистра) уже есть → её id, новую не создаём.
func (r *Repo) Create(ctx context.Context, obj *model.Edit) (int64, error) {
	var id int64
	err := r.DB(ctx).QueryRow(ctx,
		`INSERT INTO family (name) VALUES ($1) ON CONFLICT ((lower(name))) DO NOTHING RETURNING id`,
		*obj.Name,
	).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		err = r.DB(ctx).QueryRow(ctx, `SELECT id FROM family WHERE lower(name) = lower($1)`, *obj.Name).Scan(&id)
	}
	if err != nil {
		return 0, fmt.Errorf("create: %w", err)
	}
	return id, nil
}

// Delete — люди остаются (person_family чистится каскадом).
func (r *Repo) Delete(ctx context.Context, id int64) error {
	sql, args, err := r.QB.Delete(tableName).Where(squirrel.Eq{"id": id}).ToSql()
	if err != nil {
		return fmt.Errorf("build delete: %w", err)
	}
	tag, err := r.DB(ctx).Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("delete: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errs.ObjectNotFound
	}
	return nil
}
