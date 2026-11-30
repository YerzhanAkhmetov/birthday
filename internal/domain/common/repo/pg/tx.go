package common

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type txKey struct{}

// TxManager — несколько запросов одним махом: «человек + его семьи», «получатели чата».
// Транзакция кладётся в ctx, Base.DB(ctx) достаёт её оттуда.
type TxManager struct {
	con *pgxpool.Pool
}

func NewTxManager(con *pgxpool.Pool) *TxManager {
	return &TxManager{con: con}
}

// WithTx выполняет fn в транзакции: ошибка → откат, иначе коммит.
// Уже внутри транзакции — просто вызывает fn (вложенных транзакций нет).
func (m *TxManager) WithTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return fn(ctx)
	}

	tx, err := m.con.Begin(ctx)
	if err != nil {
		return fmt.Errorf("tx begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }() // после Commit — no-op

	if err = fn(context.WithValue(ctx, txKey{}, tx)); err != nil {
		return err
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("tx commit: %w", err)
	}
	return nil
}
