// Package postgres — транзакционный адаптер процессинга: единственное место,
// атомарно сшивающее таблицы двух контекстов — orders и balances (ADR 0006).
package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	balancepg "github.com/a-aleesshin/gophermart/internal/balance/persistence/postgres"
	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
	"github.com/a-aleesshin/gophermart/internal/order"
	orderpg "github.com/a-aleesshin/gophermart/internal/order/persistence/postgres"
)

// Applier применяет результат процессинга в одной транзакции.
// Реализует usecase.Applier.
type Applier struct {
	pool *pgxpool.Pool
}

// NewApplier собирает адаптер поверх пула соединений.
func NewApplier(pool *pgxpool.Pool) Applier {
	return Applier{pool: pool}
}

// Apply атомарно сохраняет статус заказа и, если accrual не nil, зачисляет
// баллы на счёт владельца. Если заказ уже переведён в терминальный статус
// конкурентом, транзакция ничего не меняет — повторного начисления не будет.
func (a Applier) Apply(ctx context.Context, o order.Order, accrual *valueobject.Money) error {
	tx, err := a.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("процессинг: начало транзакции: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	updated, err := orderpg.SaveStatus(ctx, tx, o)
	if err != nil {
		return err
	}
	if !updated {
		return nil
	}

	if accrual != nil {
		if err := balancepg.ApplyAccrual(ctx, tx, o.UserID(), *accrual); err != nil {
			return err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("процессинг: фиксация транзакции: %w", err)
	}

	return nil
}
