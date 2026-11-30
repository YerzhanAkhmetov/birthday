package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	commonRepo "github.com/YerzhanAkhmetov/birthday/internal/domain/common/repo/pg"
)

// Repo — счётчики неверных паролей по паре «логин + IP» (таблица login_lock, решение 26).
type Repo struct {
	*commonRepo.Base
}

func New(con *pgxpool.Pool) *Repo {
	return &Repo{Base: commonRepo.NewBase(con)}
}

// LockedUntil — до какого времени пара заблокирована (нулевое время — не заблокирована).
func (r *Repo) LockedUntil(ctx context.Context, login, ip string) (time.Time, error) {
	var until *time.Time
	err := r.DB(ctx).QueryRow(ctx,
		`SELECT locked_until FROM login_lock WHERE login = $1 AND ip = $2::inet`, login, ip).Scan(&until)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, nil
	}
	if err != nil {
		return time.Time{}, fmt.Errorf("locked until: %w", err)
	}
	if until == nil {
		return time.Time{}, nil
	}
	return *until, nil
}

// Fail — +1 неверная попытка одним запросом (параллельные попытки не теряются).
// Набралось maxFails → блокировка: первый раз на first, дальше на next; счётчик с нуля.
// Возвращает время конца блокировки, если она началась этой попыткой.
func (r *Repo) Fail(ctx context.Context, login, ip string, maxFails int, first, next time.Duration) (time.Time, error) {
	var until *time.Time
	err := r.DB(ctx).QueryRow(ctx, `
		INSERT INTO login_lock AS l (login, ip, fails, level, locked_until, updated_at)
		VALUES ($1, $2::inet, 1, 0, NULL, now())
		ON CONFLICT (login, ip) DO UPDATE SET
			fails        = CASE WHEN l.fails + 1 >= $3 THEN 0 ELSE l.fails + 1 END,
			level        = CASE WHEN l.fails + 1 >= $3 THEN l.level + 1 ELSE l.level END,
			locked_until = CASE WHEN l.fails + 1 >= $3
			                    THEN now() + make_interval(secs => CASE WHEN l.level = 0 THEN $4::float8 ELSE $5::float8 END)
			                    ELSE l.locked_until END,
			updated_at   = now()
		RETURNING CASE WHEN fails = 0 THEN locked_until END`,
		login, ip, maxFails, first.Seconds(), next.Seconds(),
	).Scan(&until)
	if err != nil {
		return time.Time{}, fmt.Errorf("fail: %w", err)
	}
	if until == nil {
		return time.Time{}, nil
	}
	return *until, nil
}

// Lock — закрыть пару сразу (админ нажал «Это не я»): как будто набралось maxFails ошибок.
// Первый раз на first, дальше на next. Возвращает время конца блокировки.
func (r *Repo) Lock(ctx context.Context, login, ip string, first, next time.Duration) (time.Time, error) {
	var until time.Time
	err := r.DB(ctx).QueryRow(ctx, `
		INSERT INTO login_lock AS l (login, ip, fails, level, locked_until, updated_at)
		VALUES ($1, $2::inet, 0, 1, now() + make_interval(secs => $3::float8), now())
		ON CONFLICT (login, ip) DO UPDATE SET
			fails        = 0,
			level        = l.level + 1,
			locked_until = now() + make_interval(secs => CASE WHEN l.level = 0 THEN $3::float8 ELSE $4::float8 END),
			updated_at   = now()
		RETURNING locked_until`,
		login, ip, first.Seconds(), next.Seconds(),
	).Scan(&until)
	if err != nil {
		return time.Time{}, fmt.Errorf("lock: %w", err)
	}
	return until, nil
}

// Reset — успешный вход обнуляет пару.
func (r *Repo) Reset(ctx context.Context, login, ip string) error {
	if _, err := r.DB(ctx).Exec(ctx, `DELETE FROM login_lock WHERE login = $1 AND ip = $2::inet`, login, ip); err != nil {
		return fmt.Errorf("reset: %w", err)
	}
	return nil
}

// ResetLogin — админ снимает блокировку логина со всех IP.
func (r *Repo) ResetLogin(ctx context.Context, login string) error {
	if _, err := r.DB(ctx).Exec(ctx, `DELETE FROM login_lock WHERE login = $1`, login); err != nil {
		return fmt.Errorf("reset login: %w", err)
	}
	return nil
}
