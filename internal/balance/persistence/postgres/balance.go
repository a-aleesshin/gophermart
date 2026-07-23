// Package postgres — outbound-адаптер счёта лояльности: таблицы balances
// и withdrawals, атомарное списание без ухода в минус.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/a-aleesshin/gophermart/internal/balance"
	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

// BalanceRepo — репозиторий счёта. Удовлетворяет порты usecase.BalanceFinder,
// usecase.Withdrawer и usecase.WithdrawalLister.
type BalanceRepo struct {
	pool *pgxpool.Pool
}

// NewBalanceRepo собирает репозиторий поверх пула соединений: списание
// открывает собственную транзакцию.
func NewBalanceRepo(pool *pgxpool.Pool) BalanceRepo {
	return BalanceRepo{pool: pool}
}

// FindByUser читает счёт пользователя; отсутствие строки — balance.ErrNotFound.
func (r BalanceRepo) FindByUser(ctx context.Context, userID valueobject.UserID) (balance.Balance, error) {
	const query = `SELECT current, withdrawn FROM balances WHERE user_id = $1`

	var current, withdrawn int64

	err := r.pool.QueryRow(ctx, query, userID.String()).Scan(&current, &withdrawn)
	if errors.Is(err, pgx.ErrNoRows) {
		return balance.Balance{}, balance.ErrNotFound
	}
	if err != nil {
		return balance.Balance{}, fmt.Errorf("чтение счёта: %w", err)
	}

	return balance.Load(userID, valueobject.NewMoney(current), valueobject.NewMoney(withdrawn)), nil
}

// Withdraw атомарно списывает баллы и фиксирует факт списания.
//
// Инвариант «не в минус» держит условие current >= sum прямо в UPDATE: проверка
// и уменьшение — один запрос, поэтому гонка «списать дважды» невозможна. Ноль
// затронутых строк означает, что средств не хватило (или строки счёта нет,
// что то же самое — нулевой баланс), и превращается в balance.ErrInsufficientFunds.
func (r BalanceRepo) Withdraw(
	ctx context.Context,
	userID valueobject.UserID,
	withdrawal balance.Withdrawal,
) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("начало транзакции списания: %w", err)
	}
	// Rollback после Commit — no-op, поэтому defer безопасен на всех путях.
	defer func() { _ = tx.Rollback(ctx) }()

	const debit = `
		UPDATE balances
		SET current = current - $1, withdrawn = withdrawn + $1
		WHERE user_id = $2 AND current >= $1`

	tag, err := tx.Exec(ctx, debit, withdrawal.Sum().Minor(), userID.String())
	if err != nil {
		return fmt.Errorf("списание со счёта: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return balance.ErrInsufficientFunds
	}

	const record = `
		INSERT INTO withdrawals (user_id, order_number, sum, processed_at)
		VALUES ($1, $2, $3, $4)`

	_, err = tx.Exec(ctx, record,
		userID.String(),
		withdrawal.OrderNumber().String(),
		withdrawal.Sum().Minor(),
		withdrawal.ProcessedAt(),
	)
	if err != nil {
		return fmt.Errorf("запись списания: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("фиксация списания: %w", err)
	}

	return nil
}

// ListByUser отдаёт списания пользователя от новых к старым.
//
// Сортировка по индексу (user_id, processed_at DESC, id DESC): id — разрыв
// ничьей, когда два списания попали в одну миллисекунду.
func (r BalanceRepo) ListByUser(ctx context.Context, userID valueobject.UserID) ([]balance.Withdrawal, error) {
	const query = `
		SELECT order_number, sum, processed_at
		FROM withdrawals
		WHERE user_id = $1
		ORDER BY processed_at DESC, id DESC`

	rows, err := r.pool.Query(ctx, query, userID.String())
	if err != nil {
		return nil, fmt.Errorf("выборка списаний: %w", err)
	}
	defer rows.Close()

	var withdrawals []balance.Withdrawal

	for rows.Next() {
		withdrawal, scanErr := scanWithdrawal(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("чтение списания: %w", scanErr)
		}

		withdrawals = append(withdrawals, withdrawal)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("выборка списаний: %w", err)
	}

	return withdrawals, nil
}

func scanWithdrawal(rows pgx.Rows) (balance.Withdrawal, error) {
	var (
		orderNumber string
		sum         int64
		processedAt time.Time
	)

	if err := rows.Scan(&orderNumber, &sum, &processedAt); err != nil {
		return balance.Withdrawal{}, err
	}

	number, err := balance.NewOrderNumber(orderNumber)
	if err != nil {
		return balance.Withdrawal{}, fmt.Errorf("восстановление номера заказа: %w", err)
	}

	return balance.LoadWithdrawal(number, valueobject.NewMoney(sum), processedAt), nil
}
