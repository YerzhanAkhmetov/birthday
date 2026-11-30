package common

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Querier — общее у пула и транзакции: repo не знает, в транзакции он или нет (решение 25).
type Querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type Base struct {
	Con *pgxpool.Pool
	QB  squirrel.StatementBuilderType
}

func NewBase(con *pgxpool.Pool) *Base {
	return &Base{
		Con: con,
		QB:  squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
	}
}

// DB — транзакция из ctx (если её открыл TxManager), иначе пул.
func (b *Base) DB(ctx context.Context) Querier {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return tx
	}
	return b.Con
}
