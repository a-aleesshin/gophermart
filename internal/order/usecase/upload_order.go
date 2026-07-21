package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
	"github.com/a-aleesshin/gophermart/internal/order"
)

type OrderRepo interface {
	FindByNumber(ctx context.Context, number order.Number) (order.Order, error)
	Create(ctx context.Context, accepted order.Order) error
}

type UploadOrderCommand struct {
	Number order.Number
}

type UploadOrderResult struct {
	AlreadyUploaded bool
}

type UploadOrderHandler struct {
	orders OrderRepo
	now    func() time.Time
}

func NewUploadOrderHandler(orders OrderRepo, now func() time.Time) UploadOrderHandler {
	if now == nil {
		now = time.Now
	}

	return UploadOrderHandler{orders: orders, now: now}
}

func (h UploadOrderHandler) Handle(
	ctx context.Context,
	actor valueobject.UserID,
	command UploadOrderCommand,
) (UploadOrderResult, error) {
	existing, err := h.orders.FindByNumber(ctx, command.Number)

	switch {
	case err == nil:
		return resolveOwnership(existing, actor)
	case errors.Is(err, order.ErrNotFound):
	default:
		return UploadOrderResult{}, err
	}

	accepted := order.Accept(command.Number, actor, h.now())

	err = h.orders.Create(ctx, accepted)

	switch {
	case err == nil:
		return UploadOrderResult{AlreadyUploaded: false}, nil

	case errors.Is(err, order.ErrNumberTaken):
		raced, findErr := h.orders.FindByNumber(ctx, command.Number)
		if findErr != nil {
			return UploadOrderResult{}, findErr
		}

		return resolveOwnership(raced, actor)

	default:
		return UploadOrderResult{}, err
	}
}

// resolveOwnership решает развилку по владельцу уже существующего заказа.
func resolveOwnership(existing order.Order, actor valueobject.UserID) (UploadOrderResult, error) {
	if existing.BelongsTo(actor) {
		return UploadOrderResult{AlreadyUploaded: true}, nil
	}

	return UploadOrderResult{}, order.ErrOwnedByAnother
}
