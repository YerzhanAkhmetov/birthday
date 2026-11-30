package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/YerzhanAkhmetov/birthday/internal/domain/chat/model"
	commonRepo "github.com/YerzhanAkhmetov/birthday/internal/domain/common/repo/pg"
	"github.com/YerzhanAkhmetov/birthday/internal/errs"
	"github.com/YerzhanAkhmetov/birthday/internal/util"
)

const tableName = "chat"

var (
	columns = []string{
		"c.id", "c.name", "c.channel", "c.external_id", "to_char(c.notify_time, 'HH24:MI')", "c.days_before",
		"c.template_day_id", "coalesce(c.template_before_id, 0)",
		"coalesce(c.last_error, '')", "c.last_error_at", "c.last_sent_at",
		"coalesce((SELECT array_agg(pc.person_id ORDER BY pc.person_id) FROM person_chat pc WHERE pc.chat_id = c.id), '{}')",
		"c.created_at", "c.updated_at",
	}
	allowedSort = map[string]string{"id": "c.id", "name": "lower(c.name)", "created_at": "c.created_at"}
	defaultSort = []string{"c.id"}
)

type Repo struct {
	*commonRepo.Base
}

func New(con *pgxpool.Pool) *Repo {
	return &Repo{Base: commonRepo.NewBase(con)}
}

func scanMain(row commonRepo.RowScanner) (*model.Main, error) {
	m := &model.Main{}
	var lastErrorAt, lastSentAt *time.Time
	err := row.Scan(&m.Id, &m.Name, &m.Channel, &m.ExternalId, &m.NotifyTime, &m.DaysBefore,
		&m.TemplateDayId, &m.TemplateBeforeId, &m.LastError, &lastErrorAt, &lastSentAt,
		&m.RecipientIds, &m.CreatedAt, &m.UpdatedAt)
	if lastErrorAt != nil {
		m.LastErrorAt = *lastErrorAt
	}
	if lastSentAt != nil {
		m.LastSentAt = *lastSentAt
	}
	return m, err
}

func (r *Repo) List(ctx context.Context, pars *model.ListReq) ([]*model.Main, int64, error) {
	items := make([]*model.Main, 0)
	tCount, err := r.Base.List(ctx, r.QB.Select().From(tableName+" c"), columns, pars.ListParams, allowedSort, defaultSort,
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
	sql, args, err := r.QB.Select(columns...).From(tableName + " c").Where(squirrel.Eq{"c.id": id}).ToSql()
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
	if obj.Name != nil {
		set["name"] = *obj.Name
	}
	if obj.ExternalId != nil {
		set["external_id"] = *obj.ExternalId
	}
	if obj.NotifyTime != nil {
		// строку HH:MM приводит к time сама БД; формат уже проверен в usecase
		set["notify_time"] = squirrel.Expr("CAST(?::text AS time)", *obj.NotifyTime)
	}
	if obj.DaysBefore != nil {
		set["days_before"] = *obj.DaysBefore
	}
	if obj.TemplateDayId != nil {
		set["template_day_id"] = *obj.TemplateDayId
	}
	if obj.TemplateBeforeId != nil {
		if *obj.TemplateBeforeId == 0 {
			set["template_before_id"] = nil
		} else {
			set["template_before_id"] = *obj.TemplateBeforeId
		}
	}
	if obj.UpdatedAt != nil {
		set["updated_at"] = *obj.UpdatedAt
	}
	return set
}

func (r *Repo) Create(ctx context.Context, obj *model.Edit) (int64, error) {
	set := setMap(obj)
	set["channel"] = model.ChannelTelegram
	sql, args, err := r.QB.Insert(tableName).SetMap(set).Suffix("RETURNING id").ToSql()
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

// Delete — получатели и журнал отправок чата чистятся каскадом.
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

// LockForUpdate — чат существует? Блокирует строку до конца транзакции (два админа не перепишут получателей наперегонки).
func (r *Repo) LockForUpdate(ctx context.Context, id int64) (bool, error) {
	var x int64
	err := r.DB(ctx).QueryRow(ctx, `SELECT id FROM chat WHERE id = $1 FOR UPDATE`, id).Scan(&x)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("lock chat: %w", err)
	}
	return true, nil
}

// SetRecipients — полностью заменяет получателей. Вызывать в транзакции.
func (r *Repo) SetRecipients(ctx context.Context, chatId int64, personIds []int64) error {
	if _, err := r.DB(ctx).Exec(ctx, `DELETE FROM person_chat WHERE chat_id = $1`, chatId); err != nil {
		return fmt.Errorf("clear recipients: %w", err)
	}
	if len(personIds) == 0 {
		return nil
	}
	_, err := r.DB(ctx).Exec(ctx,
		`INSERT INTO person_chat (chat_id, person_id) SELECT $1, unnest($2::bigint[])`, chatId, personIds)
	if err != nil {
		return mapErr(fmt.Errorf("set recipients: %w", err))
	}
	return nil
}

// MarkSent — сообщение дошло: время доставки, прошлая ошибка стирается (решение 28).
func (r *Repo) MarkSent(ctx context.Context, id int64, at time.Time) error {
	_, err := r.DB(ctx).Exec(ctx,
		`UPDATE chat SET last_sent_at = $2, last_error = NULL, last_error_at = NULL WHERE id = $1`, id, at)
	if err != nil {
		return fmt.Errorf("mark sent: %w", err)
	}
	return nil
}

// MarkError — не дошло: текст для карточки чата (обрезан до 500 — CHECK в миграции).
func (r *Repo) MarkError(ctx context.Context, id int64, msg string, at time.Time) error {
	if rs := []rune(msg); len(rs) > 500 {
		msg = string(rs[:500])
	}
	_, err := r.DB(ctx).Exec(ctx, `UPDATE chat SET last_error = $2, last_error_at = $3 WHERE id = $1`, id, msg, at)
	if err != nil {
		return fmt.Errorf("mark error: %w", err)
	}
	return nil
}

// ClearError — «Тест» прошёл: красная ошибка на карточке больше не нужна.
func (r *Repo) ClearError(ctx context.Context, id int64) error {
	_, err := r.DB(ctx).Exec(ctx, `UPDATE chat SET last_error = NULL, last_error_at = NULL WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("clear error: %w", err)
	}
	return nil
}

func mapErr(err error) error {
	if c, ok := commonRepo.UniqueViolation(err); ok && c == "chat_channel_external_id_key" {
		return errs.ChatExternalIdExists
	}
	switch c, _ := commonRepo.ForeignKeyViolation(err); c {
	case "person_chat_person_id_fkey":
		return errs.Invalid("Человек не найден", map[string]string{"person_ids": util.FieldNotFound})
	case "chat_template_day_id_fkey":
		return errs.Invalid("Шаблон не найден", map[string]string{"template_day_id": util.FieldNotFound})
	case "chat_template_before_id_fkey":
		return errs.Invalid("Шаблон не найден", map[string]string{"template_before_id": util.FieldNotFound})
	}
	return err
}
