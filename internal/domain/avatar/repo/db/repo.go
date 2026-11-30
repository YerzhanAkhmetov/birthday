package db

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/YerzhanAkhmetov/birthday/internal/domain/avatar/model"
	commonRepo "github.com/YerzhanAkhmetov/birthday/internal/domain/common/repo/pg"
)

// Repo — фото пользователей (таблица user_avatar).
type Repo struct {
	*commonRepo.Base
}

func New(con *pgxpool.Pool) *Repo {
	return &Repo{Base: commonRepo.NewBase(con)}
}

// Get — фото пользователя; found = false, если фото нет.
func (r *Repo) Get(ctx context.Context, userId int64) (*model.Main, bool, error) {
	m := &model.Main{UserId: userId}
	err := r.DB(ctx).QueryRow(ctx, `SELECT data, updated_at FROM user_avatar WHERE user_id = $1`, userId).Scan(&m.Data, &m.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("get: %w", err)
	}
	return m, true, nil
}

// Set — записать фото (заменяет прежнее). Возвращает новое время изменения — из него версия для адреса картинки.
func (r *Repo) Set(ctx context.Context, userId int64, data []byte) (*model.Main, error) {
	m := &model.Main{UserId: userId, Data: data}
	err := r.DB(ctx).QueryRow(ctx, `
		INSERT INTO user_avatar (user_id, data, updated_at) VALUES ($1, $2, now())
		ON CONFLICT (user_id) DO UPDATE SET data = EXCLUDED.data, updated_at = now()
		RETURNING updated_at`, userId, data).Scan(&m.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("set: %w", err)
	}
	return m, nil
}

// Delete — удалить фото (нет фото — не ошибка).
func (r *Repo) Delete(ctx context.Context, userId int64) error {
	if _, err := r.DB(ctx).Exec(ctx, `DELETE FROM user_avatar WHERE user_id = $1`, userId); err != nil {
		return fmt.Errorf("delete: %w", err)
	}
	return nil
}
