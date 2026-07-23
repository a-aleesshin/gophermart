package usecase

import (
	"context"

	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
	"github.com/a-aleesshin/gophermart/internal/order"
)

// OrderLister — порт выборки заказов для ListOrdersHandler.
type OrderLister interface {
	ListByUser(ctx context.Context, userID valueobject.UserID) ([]order.Order, error)
}

// ListOrdersResult — заказы пользователя от новых к старым.
type ListOrdersResult struct {
	Orders []order.Order
}

// ListOrdersHandler отдаёт список заказов пользователя.
type ListOrdersHandler struct {
	orders OrderLister
}

// NewListOrdersHandler собирает обработчик списка заказов.
func NewListOrdersHandler(orders OrderLister) ListOrdersHandler {
	return ListOrdersHandler{orders: orders}
}

// Handle возвращает заказы актора; пустой список — не ошибка.
func (h ListOrdersHandler) Handle(
	ctx context.Context,
	actor valueobject.UserID,
) (ListOrdersResult, error) {
	found, err := h.orders.ListByUser(ctx, actor)
	if err != nil {
		return ListOrdersResult{}, err
	}

	return ListOrdersResult{Orders: found}, nil
}
