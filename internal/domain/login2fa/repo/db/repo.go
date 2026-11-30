package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	commonRepo "github.com/YerzhanAkhmetov/birthday/internal/domain/common/repo/pg"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/login2fa/model"
)

// Repo — ожидания подтверждения входа админа (таблица login_2fa, миграция 000004).
type Repo struct {
	*commonRepo.Base
}

func New(con *pgxpool.Pool) *Repo {
	return &Repo{Base: commonRepo.NewBase(con)}
}

const columns = `id::text, user_id, host(ip), status, expires_at, created_at`

func scan(row pgx.Row) (*model.Main, bool, error) {
	m := &model.Main{}
	err := row.Scan(&m.Id, &m.UserId, &m.Ip, &m.Status, &m.ExpiresAt, &m.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return m, true, nil
}

// Create — новое ожидание; id (UUID) выдаёт БД.
func (r *Repo) Create(ctx context.Context, userId int64, ip string, expiresAt time.Time) (string, error) {
	var id string
	err := r.DB(ctx).QueryRow(ctx,
		`INSERT INTO login_2fa (user_id, ip, expires_at) VALUES ($1, $2::inet, $3) RETURNING id::text`,
		userId, ip, expiresAt).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("create: %w", err)
	}
	return id, nil
}

// DeleteOlder — чистка: записи, созданные раньше before.
func (r *Repo) DeleteOlder(ctx context.Context, before time.Time) error {
	if _, err := r.DB(ctx).Exec(ctx, `DELETE FROM login_2fa WHERE created_at < $1`, before); err != nil {
		return fmt.Errorf("delete older: %w", err)
	}
	return nil
}

func (r *Repo) Get(ctx context.Context, id string) (*model.Main, bool, error) {
	m, found, err := scan(r.DB(ctx).QueryRow(ctx, `SELECT `+columns+` FROM login_2fa WHERE id = $1::uuid`, id))
	if err != nil {
		return nil, false, fmt.Errorf("get: %w", err)
	}
	return m, found, nil
}

// Decide — ответ админа одним запросом: только из pending и пока не истекло (два нажатия не перепишут друг друга).
func (r *Repo) Decide(ctx context.Context, id, status string, now time.Time) (*model.Main, bool, error) {
	m, found, err := scan(r.DB(ctx).QueryRow(ctx,
		`UPDATE login_2fa SET status = $2 WHERE id = $1::uuid AND status = 'pending' AND expires_at > $3
		 RETURNING `+columns, id, status, now))
	if err != nil {
		return nil, false, fmt.Errorf("decide: %w", err)
	}
	return m, found, nil
}

// Consume — подтверждённое ожидание с этого IP удаляем и возвращаем: cookie входа выдаётся один раз.
func (r *Repo) Consume(ctx context.Context, id, ip string) (*model.Main, bool, error) {
	m, found, err := scan(r.DB(ctx).QueryRow(ctx,
		`DELETE FROM login_2fa WHERE id = $1::uuid AND status = 'ok' AND ip = $2::inet RETURNING `+columns, id, ip))
	if err != nil {
		return nil, false, fmt.Errorf("consume: %w", err)
	}
	return m, found, nil
}
