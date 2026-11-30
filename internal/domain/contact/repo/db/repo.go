package db

import (
	"context"
	"errors"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	commonRepo "github.com/YerzhanAkhmetov/birthday/internal/domain/common/repo/pg"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/contact/model"
	"github.com/YerzhanAkhmetov/birthday/internal/errs"
)

const tableName = "contact"

var (
	columns = []string{
		"id", "owner_user_id", "kind", "last_name", "first_name", "coalesce(middle_name, '')",
		"birth_date", "birth_year_known", "coalesce(note, '')", "created_at", "updated_at",
	}
	allowedSort = map[string]string{
		"id": "id", "last_name": "lower(last_name)", "first_name": "lower(first_name)",
		"birth_date": "birth_date", "created_at": "created_at",
	}
	defaultSort = []string{"lower(last_name)", "lower(first_name)", "id"}
)

// Repo — каждый запрос с условием owner_user_id: чужая запись для repo «не существует» (→ 404).
type Repo struct {
	*commonRepo.Base
}

func New(con *pgxpool.Pool) *Repo {
	return &Repo{Base: commonRepo.NewBase(con)}
}

func scanMain(row commonRepo.RowScanner) (*model.Main, error) {
	m := &model.Main{}
	err := row.Scan(&m.Id, &m.OwnerUserId, &m.Kind, &m.LastName, &m.FirstName, &m.MiddleName,
		&m.BirthDate, &m.BirthYearKnown, &m.Note, &m.CreatedAt, &m.UpdatedAt)
	return m, err
}

func (r *Repo) getConditions(pars *model.ListReq) squirrel.Sqlizer {
	conds := squirrel.And{squirrel.Eq{"owner_user_id": pars.OwnerUserId}}
	if pars.Kind != nil && *pars.Kind != "" {
		conds = append(conds, squirrel.Eq{"kind": *pars.Kind})
	}
	if pars.Q != nil && *pars.Q != "" {
		like := commonRepo.LikePattern(*pars.Q)
		conds = append(conds, squirrel.Or{
			squirrel.ILike{"last_name": like},
			squirrel.ILike{"first_name": like},
			squirrel.ILike{"middle_name": like},
		})
	}
	return conds
}

func (r *Repo) List(ctx context.Context, pars *model.ListReq) ([]*model.Main, int64, error) {
	qb := r.QB.Select().From(tableName).Where(r.getConditions(pars))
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

func (r *Repo) Get(ctx context.Context, ownerId, id int64) (*model.Main, bool, error) {
	sql, args, err := r.QB.Select(columns...).From(tableName).
		Where(squirrel.Eq{"id": id, "owner_user_id": ownerId}).ToSql()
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

func setMap(obj *model.Edit) map[string]any {
	set := map[string]any{}
	if obj.Kind != nil {
		set["kind"] = *obj.Kind
	}
	if obj.LastName != nil {
		set["last_name"] = *obj.LastName
	}
	if obj.FirstName != nil {
		set["first_name"] = *obj.FirstName
	}
	if obj.MiddleName != nil {
		set["middle_name"] = nullIfEmpty(*obj.MiddleName)
	}
	if obj.BirthDate != nil {
		set["birth_date"] = *obj.BirthDate
	}
	if obj.BirthYearKnown != nil {
		set["birth_year_known"] = *obj.BirthYearKnown
	}
	if obj.Note != nil {
		set["note"] = nullIfEmpty(*obj.Note)
	}
	if obj.UpdatedAt != nil {
		set["updated_at"] = *obj.UpdatedAt
	}
	return set
}

func (r *Repo) Create(ctx context.Context, ownerId int64, obj *model.Edit) (int64, error) {
	set := setMap(obj)
	set["owner_user_id"] = ownerId
	sql, args, err := r.QB.Insert(tableName).SetMap(set).Suffix("RETURNING id").ToSql()
	if err != nil {
		return 0, fmt.Errorf("build create: %w", err)
	}
	var id int64
	if err = r.DB(ctx).QueryRow(ctx, sql, args...).Scan(&id); err != nil {
		return 0, fmt.Errorf("create: %w", err)
	}
	return id, nil
}

func (r *Repo) Update(ctx context.Context, ownerId, id int64, obj *model.Edit) error {
	set := setMap(obj)
	if len(set) == 0 {
		return nil
	}
	sql, args, err := r.QB.Update(tableName).SetMap(set).
		Where(squirrel.Eq{"id": id, "owner_user_id": ownerId}).ToSql()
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

func (r *Repo) Delete(ctx context.Context, ownerId, id int64) error {
	tag, err := r.DB(ctx).Exec(ctx, `DELETE FROM contact WHERE id = $1 AND owner_user_id = $2`, id, ownerId)
	if err != nil {
		return fmt.Errorf("delete: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errs.ObjectNotFound
	}
	return nil
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}
