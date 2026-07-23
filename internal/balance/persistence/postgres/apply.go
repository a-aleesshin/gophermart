package postgres

import (
	"context"
	"fmt"

	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
	pg "github.com/a-aleesshin/gophermart/internal/platform/postgres"
)

// ApplyAccrual зачисляет начисление на счёт пользователя, создавая строку
// счёта при первом начислении. Вызывается из транзакции processing вместе
// с обновлением статуса заказа (ADR 0006).
func ApplyAccrual(
	ctx context.Context,
	db pg.DB,
	userID valueobject.UserID,
	amount valueobject.Money,
) error {
	const query = `
		INSERT INTO balances (user_id, current) VALUES ($1, $2)
		ON CONFLICT (user_id) DO UPDATE SET current = balances.current + EXCLUDED.current`

	if _, err := db.Exec(ctx, query, userID.String(), amount.Minor()); err != nil {
		return fmt.Errorf("зачисление начисления на счёт: %w", err)
	}

	return nil
}
