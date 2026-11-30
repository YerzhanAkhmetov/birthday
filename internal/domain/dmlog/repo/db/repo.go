package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	commonRepo "github.com/YerzhanAkhmetov/birthday/internal/domain/common/repo/pg"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/dmlog/model"
)

// Repo — журнал лички dm_log. Рассылку ведёт один процесс: блокировка — общая с группами (notification).
type Repo struct {
	*commonRepo.Base
}

func New(con *pgxpool.Pool) *Repo {
	return &Repo{Base: commonRepo.NewBase(con)}
}

const where = `user_id = $1 AND subject = $2 AND subject_id = $3 AND notify_date = $4 AND kind = $5`

func args(k model.Key, more ...any) []any {
	return append([]any{k.UserId, k.Subject, k.SubjectId, k.NotifyDate, k.Kind}, more...)
}

func (r *Repo) Get(ctx context.Context, k model.Key) (*model.Log, bool, error) {
	l := &model.Log{Key: k}
	err := r.DB(ctx).QueryRow(ctx, `SELECT status, attempts, created_at FROM dm_log WHERE `+where, args(k)...).
		Scan(&l.Status, &l.Attempts, &l.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("get: %w", err)
	}
	return l, true, nil
}

// Claim — занять очередную попытку (как notification.Claim): запись не трогали после Get → true.
func (r *Repo) Claim(ctx context.Context, k model.Key, prevAttempts int) (bool, error) {
	var (
		sql string
		a   = args(k)
	)
	if prevAttempts == 0 {
		sql = `INSERT INTO dm_log (user_id, subject, subject_id, notify_date, kind, status, attempts)
		       VALUES ($1, $2, $3, $4, $5, 'failed', 1) ON CONFLICT DO NOTHING`
	} else {
		sql = `UPDATE dm_log SET attempts = attempts + 1 WHERE ` + where + ` AND status = 'failed' AND attempts = $6`
		a = args(k, prevAttempts)
	}
	tag, err := r.DB(ctx).Exec(ctx, sql, a...)
	if err != nil {
		return false, fmt.Errorf("claim: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

func (r *Repo) MarkSent(ctx context.Context, k model.Key, at time.Time) error {
	if _, err := r.DB(ctx).Exec(ctx, `UPDATE dm_log SET status = 'sent', sent_at = $6 WHERE `+where, args(k, at)...); err != nil {
		return fmt.Errorf("mark sent: %w", err)
	}
	return nil
}

// GiveUp — больше не пробовать.
func (r *Repo) GiveUp(ctx context.Context, k model.Key) error {
	_, err := r.DB(ctx).Exec(ctx,
		`UPDATE dm_log SET attempts = GREATEST(attempts, $6) WHERE `+where+` AND status = 'failed'`,
		args(k, model.MaxAttempts)...)
	if err != nil {
		return fmt.Errorf("give up: %w", err)
	}
	return nil
}
