package db

import (
	"context"
	"errors"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	commonRepo "github.com/YerzhanAkhmetov/birthday/internal/domain/common/repo/pg"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/template/model"
	"github.com/YerzhanAkhmetov/birthday/internal/errs"
)

const tableName = "message_template"

var (
	columns     = []string{"id", "name", "kind", "text", "created_at", "updated_at"}
	allowedSort = map[string]string{"id": "id", "name": "lower(name)", "kind": "kind", "created_at": "created_at"}
	defaultSort = []string{"kind", "id"}
)

type Repo struct {
	*commonRepo.Base
}

func New(con *pgxpool.Pool) *Repo {
	return &Repo{Base: commonRepo.NewBase(con)}
}

func scanMain(row commonRepo.RowScanner) (*model.Main, error) {
	m := &model.Main{}
	err := row.Scan(&m.Id, &m.Name, &m.Kind, &m.Text, &m.CreatedAt, &m.UpdatedAt)
	return m, err
}

func (r *Repo) List(ctx context.Context, pars *model.ListReq) ([]*model.Main, int64, error) {
	qb := r.QB.Select().From(tableName)
	if pars.Kind != nil {
		qb = qb.Where(squirrel.Eq{"kind": *pars.Kind})
	}

	items := make([]*model.Main, 0)
	tCount, err := r.Base.List(ctx, qb, columns, pars.ListParams, allowedSort, defaultSort,
		func(row commonRepo.RowScanner) error {
			m, err := scanMain(row)
			if err != nil {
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

func (r *Repo) Get(ctx context.Context, id int64) (*model.Main, bool, error) {
	sql, args, err := r.QB.Select(columns...).From(tableName).Where(squirrel.Eq{"id": id}).ToSql()
	if err != nil {
		return nil, false, fmt.Errorf("build get: %w", err)
	}
	m, err := scanMain(r.DB(ctx).QueryRow(ctx, sql, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("get: %w", err)
	}
	return m, true, nil
}

func (r *Repo) Create(ctx context.Context, obj *model.Edit) (int64, error) {
	sql, args, err := r.QB.Insert(tableName).
		SetMap(map[string]any{"name": *obj.Name, "kind": *obj.Kind, "text": *obj.Text}).
		Suffix("RETURNING id").ToSql()
	if err != nil {
		return 0, fmt.Errorf("build create: %w", err)
	}
	var id int64
	if err = r.DB(ctx).QueryRow(ctx, sql, args...).Scan(&id); err != nil {
		return 0, fmt.Errorf("create: %w", err)
	}
	return id, nil
}

// Update — kind не меняется (см. proto).
func (r *Repo) Update(ctx context.Context, id int64, obj *model.Edit) error {
	set := map[string]any{}
	if obj.Name != nil {
		set["name"] = *obj.Name
	}
	if obj.Text != nil {
		set["text"] = *obj.Text
	}
	if obj.UpdatedAt != nil {
		set["updated_at"] = *obj.UpdatedAt
	}

	sql, args, err := r.QB.Update(tableName).SetMap(set).Where(squirrel.Eq{"id": id}).ToSql()
	if err != nil {
		return fmt.Errorf("build update: %w", err)
	}
	tag, err := r.DB(ctx).Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("update: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errs.ObjectNotFound
	}
	return nil
}

func (r *Repo) Delete(ctx context.Context, id int64) error {
	sql, args, err := r.QB.Delete(tableName).Where(squirrel.Eq{"id": id}).ToSql()
	if err != nil {
		return fmt.Errorf("build delete: %w", err)
	}
	tag, err := r.DB(ctx).Exec(ctx, sql, args...)
	if _, ok := commonRepo.ForeignKeyViolation(err); ok {
		return errs.TemplateInUse // шаблон успели выбрать в чате между проверкой и удалением
	}
	if err != nil {
		return fmt.Errorf("delete: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errs.ObjectNotFound
	}
	return nil
}

// LockKind — блокирует все шаблоны вида до конца транзакции и возвращает их количество:
// два админа одновременно не удалят два последних шаблона.
func (r *Repo) LockKind(ctx context.Context, kind string) (int, error) {
	rows, err := r.DB(ctx).Query(ctx, `SELECT id FROM message_template WHERE kind = $1 FOR UPDATE`, kind)
	if err != nil {
		return 0, fmt.Errorf("lock kind: %w", err)
	}
	defer rows.Close()

	n := 0
	for rows.Next() {
		n++
	}
	if err = rows.Err(); err != nil {
		return 0, fmt.Errorf("lock kind rows: %w", err)
	}
	return n, nil
}

// UsedInChats — шаблон выбран хоть в одном чате.
func (r *Repo) UsedInChats(ctx context.Context, id int64) (bool, error) {
	var used bool
	err := r.DB(ctx).QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM chat WHERE template_day_id = $1 OR template_before_id = $1)`, id,
	).Scan(&used)
	if err != nil {
		return false, fmt.Errorf("used in chats: %w", err)
	}
	return used, nil
}
