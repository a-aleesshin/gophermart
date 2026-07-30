// Package postgres — outbound-адаптер контекста заказов: хранение заказов
// в таблице orders и перевод ошибок БД в доменные.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
	"github.com/a-aleesshin/gophermart/internal/order"
	pg "github.com/a-aleesshin/gophermart/internal/platform/postgres"
)

// uniqueViolation — код нарушения UNIQUE в PostgreSQL.
const uniqueViolation = "23505"

const StatusEnumType = "order_status"

// OrderRepo — репозиторий заказов. Удовлетворяет порты usecase.OrderRepo,
// usecase.OrderLister и worker-порт ListPending.
type OrderRepo struct {
	db pg.DB
}

// NewOrderRepo собирает репозиторий поверх пула или транзакции.
func NewOrderRepo(db pg.DB) OrderRepo {
	return OrderRepo{db: db}
}

// Create вставляет новый заказ. Конфликт по номеру превращается
// в order.ErrNumberTaken.
func (r OrderRepo) Create(ctx context.Context, accepted order.Order) error {
	const query = `
		INSERT INTO orders (number, user_id, status, accrual, uploaded_at)
		VALUES ($1, $2, $3, $4, $5)`

	_, err := r.db.Exec(ctx, query,
		accepted.Number().String(),
		accepted.UserID().String(),
		accepted.Status().String(),
		accrualToDB(accepted),
		accepted.UploadedAt(),
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
			return order.ErrNumberTaken
		}

		return fmt.Errorf("создание заказа: %w", err)
	}

	return nil
}

// FindByNumber ищет заказ по номеру; отсутствие — order.ErrNotFound.
func (r OrderRepo) FindByNumber(ctx context.Context, number order.Number) (order.Order, error) {
	const query = `
		SELECT number, user_id, status, accrual, uploaded_at
		FROM orders
		WHERE number = $1`

	found, err := scanOrder(r.db.QueryRow(ctx, query, number.String()))
	if errors.Is(err, pgx.ErrNoRows) {
		return order.Order{}, order.ErrNotFound
	}
	if err != nil {
		return order.Order{}, fmt.Errorf("поиск заказа по номеру: %w", err)
	}

	return found, nil
}

// ListByUser отдаёт заказы пользователя от новых к старым; номер — разрыв
// ничьей при равном времени загрузки.
func (r OrderRepo) ListByUser(ctx context.Context, userID valueobject.UserID) ([]order.Order, error) {
	const query = `
		SELECT number, user_id, status, accrual, uploaded_at
		FROM orders
		WHERE user_id = $1
		ORDER BY uploaded_at DESC, number DESC`

	rows, err := r.db.Query(ctx, query, userID.String())
	if err != nil {
		return nil, fmt.Errorf("выборка заказов пользователя: %w", err)
	}
	defer rows.Close()

	var orders []order.Order

	for rows.Next() {
		found, scanErr := scanOrder(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("чтение заказа: %w", scanErr)
		}

		orders = append(orders, found)
	}

	// Ошибка могла возникнуть посреди итерации — Next() об этом молчит.
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("выборка заказов пользователя: %w", err)
	}

	return orders, nil
}

// ListPending отдаёт заказы в нетерминальных статусах (NEW/PROCESSING) для
// опроса воркером, самые старые первыми. Покрыто частичным индексом
// idx_orders_pending, поэтому не сканирует всю таблицу.
func (r OrderRepo) ListPending(ctx context.Context, limit int) ([]order.Order, error) {
	const query = `
		SELECT number, user_id, status, accrual, uploaded_at
		FROM orders
		WHERE status IN ('NEW', 'PROCESSING')
		ORDER BY uploaded_at
		LIMIT $1`

	rows, err := r.db.Query(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("выборка необработанных заказов: %w", err)
	}
	defer rows.Close()

	var orders []order.Order

	for rows.Next() {
		found, scanErr := scanOrder(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("чтение заказа: %w", scanErr)
		}

		orders = append(orders, found)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("выборка необработанных заказов: %w", err)
	}

	return orders, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanOrder(row rowScanner) (order.Order, error) {
	var (
		number     string
		userID     string
		status     string
		accrual    *int64
		uploadedAt time.Time
	)

	if err := row.Scan(&number, &userID, &status, &accrual, &uploadedAt); err != nil {
		return order.Order{}, err
	}

	return hydrateOrder(number, userID, status, accrual, uploadedAt)
}

func hydrateOrder(
	number, userID, status string,
	accrual *int64,
	uploadedAt time.Time,
) (order.Order, error) {
	orderNumber, err := order.NewNumber(number)
	if err != nil {
		return order.Order{}, fmt.Errorf("восстановление номера заказа: %w", err)
	}

	ownerID, err := valueobject.ParseUserID(userID)
	if err != nil {
		return order.Order{}, fmt.Errorf("восстановление UserID: %w", err)
	}

	orderStatus, err := order.NewStatus(status)
	if err != nil {
		return order.Order{}, fmt.Errorf("восстановление статуса заказа: %w", err)
	}

	return order.OrderLoad(orderNumber, ownerID, orderStatus, accrualFromDB(accrual), uploadedAt), nil
}

func accrualToDB(source order.Order) *int64 {
	accrual, hasAccrual := source.Accrual()
	if !hasAccrual {
		return nil
	}

	minor := accrual.Minor()

	return &minor
}

func accrualFromDB(minor *int64) *valueobject.Money {
	if minor == nil {
		return nil
	}

	money := valueobject.NewMoney(*minor)

	return &money
}
