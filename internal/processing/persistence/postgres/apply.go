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

type Applier struct {
	pool *pgxpool.Pool
}

func NewApplier(pool *pgxpool.Pool) Applier {
	return Applier{pool: pool}
}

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
