package usecase

import (
	"context"

	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
	"github.com/a-aleesshin/gophermart/internal/order"
)

type OrderLister interface {
	ListByUser(ctx context.Context, userID valueobject.UserID) ([]order.Order, error)
}

type ListOrdersResult struct {
	Orders []order.Order
}

type ListOrdersHandler struct {
	orders OrderLister
}

func NewListOrdersHandler(orders OrderLister) ListOrdersHandler {
	return ListOrdersHandler{orders: orders}
}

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
