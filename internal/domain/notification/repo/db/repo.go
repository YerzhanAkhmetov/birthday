package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	commonRepo "github.com/YerzhanAkhmetov/birthday/internal/domain/common/repo/pg"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/notification/model"
)

// lockKey — номер advisory-блокировки рассылки в группы (любое постоянное число, своё у каждой задачи).
const lockKey int64 = 0x62_64_5f_67_72_70 // "bd_grp"

type Repo struct {
	*commonRepo.Base
}

func New(con *pgxpool.Pool) *Repo {
	return &Repo{Base: commonRepo.NewBase(con)}
}

// TryLock — рассылку ведёт один процесс (решение 27): блокировка на отдельном соединении,
// живёт до release. Занято другим процессом → ok=false.
func (r *Repo) TryLock(ctx context.Context) (func(), bool, error) {
	conn, err := r.Con.Acquire(ctx)
	if err != nil {
		return nil, false, fmt.Errorf("acquire: %w", err)
	}
	var ok bool
	if err = conn.QueryRow(ctx, `SELECT pg_try_advisory_lock($1)`, lockKey).Scan(&ok); err != nil {
		conn.Release()
		return nil, false, fmt.Errorf("try lock: %w", err)
	}
	if !ok {
		conn.Release()
		return nil, false, nil
	}
	release := func() {
		// ctx тика может быть уже отменён (остановка) — снимаем блокировку своим коротким
		uctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := conn.Exec(uctx, `SELECT pg_advisory_unlock($1)`, lockKey); err != nil {
			// соединение не вернём в пул с висящей блокировкой — закрываем его
			_ = conn.Conn().Close(uctx)
		}
		conn.Release()
	}
	return release, true, nil
}

func (r *Repo) Get(ctx context.Context, k model.Key) (*model.Log, bool, error) {
	l := &model.Log{Key: k}
	err := r.DB(ctx).QueryRow(ctx,
		`SELECT status, attempts, created_at FROM notification_log
		 WHERE person_id = $1 AND chat_id = $2 AND notify_date = $3 AND kind = $4`,
		k.PersonId, k.ChatId, k.NotifyDate, k.Kind).Scan(&l.Status, &l.Attempts, &l.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("get: %w", err)
	}
	return l, true, nil
}

// Claim — занять очередную попытку. prevAttempts — сколько попыток видели перед этим (0 — записи нет).
// Запись меняется, только если её никто не тронул после нашего Get, — иначе false (не шлём).
// Попытка засчитывается ДО отправки: упали посреди отправки → дальше повтор, а не бесконечный цикл.
func (r *Repo) Claim(ctx context.Context, k model.Key, prevAttempts int) (bool, error) {
	var (
		sql  string
		args = []any{k.PersonId, k.ChatId, k.NotifyDate, k.Kind}
	)
	if prevAttempts == 0 {
		sql = `INSERT INTO notification_log (person_id, chat_id, notify_date, kind, status, attempts)
		       VALUES ($1, $2, $3, $4, 'failed', 1) ON CONFLICT DO NOTHING`
	} else {
		sql = `UPDATE notification_log SET attempts = attempts + 1
		       WHERE person_id = $1 AND chat_id = $2 AND notify_date = $3 AND kind = $4
		         AND status = 'failed' AND attempts = $5`
		args = append(args, prevAttempts)
	}
	tag, err := r.DB(ctx).Exec(ctx, sql, args...)
	if err != nil {
		return false, fmt.Errorf("claim: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

func (r *Repo) MarkSent(ctx context.Context, k model.Key, at time.Time) error {
	_, err := r.DB(ctx).Exec(ctx,
		`UPDATE notification_log SET status = 'sent', sent_at = $5
		 WHERE person_id = $1 AND chat_id = $2 AND notify_date = $3 AND kind = $4`,
		k.PersonId, k.ChatId, k.NotifyDate, k.Kind, at)
	if err != nil {
		return fmt.Errorf("mark sent: %w", err)
	}
	return nil
}

// GiveUp — больше не пробовать (ошибка, которую повтор не исправит).
func (r *Repo) GiveUp(ctx context.Context, k model.Key) error {
	_, err := r.DB(ctx).Exec(ctx,
		`UPDATE notification_log SET attempts = GREATEST(attempts, $5)
		 WHERE person_id = $1 AND chat_id = $2 AND notify_date = $3 AND kind = $4 AND status = 'failed'`,
		k.PersonId, k.ChatId, k.NotifyDate, k.Kind, model.MaxAttempts)
	if err != nil {
		return fmt.Errorf("give up: %w", err)
	}
	return nil
}
