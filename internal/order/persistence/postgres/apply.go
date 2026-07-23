package postgres

import (
	"context"
	"fmt"

	"github.com/a-aleesshin/gophermart/internal/order"
	pg "github.com/a-aleesshin/gophermart/internal/platform/postgres"
)

func SaveStatus(ctx context.Context, db pg.DB, o order.Order) error {
	const query = `UPDATE orders SET status = $1, accrual = $2 WHERE number = $3`

	if _, err := db.Exec(ctx, query,
		o.Status().String(),
		accrualToDB(o),
		o.Number().String(),
	); err != nil {
		return fmt.Errorf("сохранение статуса заказа: %w", err)
	}

	return nil
}
