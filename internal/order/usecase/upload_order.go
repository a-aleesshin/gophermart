// Package usecase — способности контекста заказов: загрузка номера заказа
// и получение списка заказов пользователя.
package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
	"github.com/a-aleesshin/gophermart/internal/order"
)

// OrderRepo — порт хранилища заказов для UploadOrderHandler.
type OrderRepo interface {
	FindByNumber(ctx context.Context, number order.Number) (order.Order, error)
	Create(ctx context.Context, accepted order.Order) error
}

// UploadOrderCommand — входные данные загрузки номера заказа.
type UploadOrderCommand struct {
	Number order.Number
}

// UploadOrderResult — итог загрузки: AlreadyUploaded означает, что этот же
// пользователь уже загружал этот номер (идемпотентный повтор, HTTP 200).
type UploadOrderResult struct {
	AlreadyUploaded bool
}

// UploadOrderHandler принимает номер заказа в обработку.
type UploadOrderHandler struct {
	orders OrderRepo
	now    func() time.Time
}

// NewUploadOrderHandler собирает обработчик; nil вместо now заменяется time.Now.
func NewUploadOrderHandler(orders OrderRepo, now func() time.Time) UploadOrderHandler {
	if now == nil {
		now = time.Now
	}

	return UploadOrderHandler{orders: orders, now: now}
}

// Handle регистрирует номер заказа за актором. Повтор от того же пользователя —
// успех с AlreadyUploaded; чужой номер — order.ErrOwnedByAnother. Гонка
// одновременной вставки разрешается через unique-конфликт БД и повторный поиск.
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
