package db

import (
	"context"
	"errors"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	commonRepo "github.com/YerzhanAkhmetov/birthday/internal/domain/common/repo/pg"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/person/model"
	"github.com/YerzhanAkhmetov/birthday/internal/errs"
	"github.com/YerzhanAkhmetov/birthday/internal/util"
)

const tableName = "person"

var (
	columns = []string{
		"p.id", "p.last_name", "p.first_name", "coalesce(p.middle_name, '')",
		"p.birth_date", "p.birth_year_known",
		// человека, на которого ссылались, удалили → link_person_id = NULL, а link_kind остался: показываем «связи нет»
		"CASE WHEN p.link_person_id IS NULL THEN '' ELSE coalesce(p.link_kind, '') END",
		"coalesce(p.link_person_id, 0)",
		"coalesce((SELECT array_agg(pf.family_id ORDER BY pf.family_id) FROM person_family pf WHERE pf.person_id = p.id), '{}')",
		"p.created_at", "p.updated_at",
	}
	allowedSort = map[string]string{
		"id": "p.id", "last_name": "lower(p.last_name)", "first_name": "lower(p.first_name)",
		"birth_date": "p.birth_date", "created_at": "p.created_at",
	}
	defaultSort = []string{"lower(p.last_name)", "lower(p.first_name)", "p.id"}
)

type Repo struct {
	*commonRepo.Base
}

func New(con *pgxpool.Pool) *Repo {
	return &Repo{Base: commonRepo.NewBase(con)}
}

func scanMain(row commonRepo.RowScanner) (*model.Main, error) {
	m := &model.Main{}
	err := row.Scan(&m.Id, &m.LastName, &m.FirstName, &m.MiddleName, &m.BirthDate, &m.BirthYearKnown,
		&m.LinkKind, &m.LinkPersonId, &m.FamilyIds, &m.CreatedAt, &m.UpdatedAt)
	return m, err
}

func (r *Repo) getConditions(pars *model.ListReq) squirrel.Sqlizer {
	conds := squirrel.And{}
	if pars.Q != nil && *pars.Q != "" {
		like := commonRepo.LikePattern(*pars.Q)
		conds = append(conds, squirrel.Or{
			squirrel.ILike{"p.last_name": like},
			squirrel.ILike{"p.first_name": like},
			squirrel.ILike{"p.middle_name": like},
		})
	}
	if pars.FamilyId != nil {
		conds = append(conds, squirrel.Expr(
			"EXISTS (SELECT 1 FROM person_family x WHERE x.person_id = p.id AND x.family_id = ?)", *pars.FamilyId))
	}
	if pars.Ids != nil {
		conds = append(conds, squirrel.Expr("p.id = ANY(?)", *pars.Ids))
	}
	return conds
}

func (r *Repo) List(ctx context.Context, pars *model.ListReq) ([]*model.Main, int64, error) {
	qb := r.QB.Select().From(tableName + " p").Where(r.getConditions(pars))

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
	sql, args, err := r.QB.Select(columns...).From(tableName + " p").Where(squirrel.Eq{"p.id": id}).ToSql()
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

// setMap — колонки из Edit (только переданные поля). Пустые middle_name и связь пишем как NULL.
func setMap(obj *model.Edit) map[string]any {
	set := map[string]any{}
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
	if obj.LinkKind != nil {
		if *obj.LinkKind == "" || obj.LinkPersonId == nil || *obj.LinkPersonId == 0 {
			set["link_kind"], set["link_person_id"] = nil, nil
		} else {
			set["link_kind"], set["link_person_id"] = *obj.LinkKind, *obj.LinkPersonId
		}
	}
	if obj.UpdatedAt != nil {
		set["updated_at"] = *obj.UpdatedAt
	}
	return set
}

func (r *Repo) Create(ctx context.Context, obj *model.Edit) (int64, error) {
	sql, args, err := r.QB.Insert(tableName).SetMap(setMap(obj)).Suffix("RETURNING id").ToSql()
	if err != nil {
		return 0, fmt.Errorf("build create: %w", err)
	}
	var id int64
	if err = r.DB(ctx).QueryRow(ctx, sql, args...).Scan(&id); err != nil {
		return 0, mapErr(fmt.Errorf("create: %w", err))
	}
	return id, nil
}

func (r *Repo) Update(ctx context.Context, id int64, obj *model.Edit) error {
	set := setMap(obj)
	if len(set) == 0 {
		return nil
	}
	sql, args, err := r.QB.Update(tableName).SetMap(set).Where(squirrel.Eq{"id": id}).ToSql()
	if err != nil {
		return fmt.Errorf("build update: %w", err)
	}
	tag, err := r.DB(ctx).Exec(ctx, sql, args...)
	if err != nil {
		return mapErr(fmt.Errorf("update: %w", err))
	}
	if tag.RowsAffected() == 0 {
		return errs.ObjectNotFound
	}
	return nil
}

// Delete — связи на человека снимаются, семьи и получатели чатов чистятся (ON DELETE в миграциях).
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

// SetFamilies — полностью заменяет семьи человека. Вызывать в транзакции (вместе с Create/Update).
func (r *Repo) SetFamilies(ctx context.Context, personId int64, familyIds []int64) error {
	if _, err := r.DB(ctx).Exec(ctx, `DELETE FROM person_family WHERE person_id = $1`, personId); err != nil {
		return fmt.Errorf("clear families: %w", err)
	}
	if len(familyIds) == 0 {
		return nil
	}
	_, err := r.DB(ctx).Exec(ctx,
		`INSERT INTO person_family (person_id, family_id) SELECT $1, unnest($2::bigint[])`, personId, familyIds)
	if err != nil {
		return mapErr(fmt.Errorf("set families: %w", err))
	}
	return nil
}

// mapErr — ссылка на несуществующую семью/человека → понятная ошибка поля, а не 500.
func mapErr(err error) error {
	switch c, _ := commonRepo.ForeignKeyViolation(err); c {
	case "person_family_family_id_fkey":
		return errs.Invalid("Семья не найдена", map[string]string{"family_ids": util.FieldNotFound})
	case "person_link_person_id_fkey":
		return errs.Invalid("Человек для связи не найден", map[string]string{"link_person_id": util.FieldNotFound})
	}
	return err
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}
