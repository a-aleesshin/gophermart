package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/a-aleesshin/gophermart/internal/accrual"
	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
	"github.com/a-aleesshin/gophermart/internal/order"
)

type AccrualSource interface {
	Fetch(ctx context.Context, number string) (accrual.Result, error)
}

type Applier interface {
	Apply(ctx context.Context, o order.Order, accrual *valueobject.Money) error
}

type ProcessOrderHandler struct {
	accrual AccrualSource
	applier Applier
}

func NewProcessOrderHandler(accrualSource AccrualSource, applier Applier) ProcessOrderHandler {
	return ProcessOrderHandler{accrual: accrualSource, applier: applier}
}

func (h ProcessOrderHandler) Handle(ctx context.Context, o order.Order) error {
	result, err := h.accrual.Fetch(ctx, o.Number().String())
	if errors.Is(err, accrual.ErrOrderNotRegistered) {
		return nil
	}
	if err != nil {
		return err
	}

	updated, applied, err := transition(o, result)
	if err != nil {
		return err
	}

	if updated.Status().Equals(o.Status()) && applied == nil {
		return nil
	}

	return h.applier.Apply(ctx, updated, applied)
}

func transition(o order.Order, result accrual.Result) (order.Order, *valueobject.Money, error) {
	switch result.Status() {
	case accrual.StatusProcessing:
		updated, err := o.MarkProcessing()

		return updated, nil, err

	case accrual.StatusInvalid:
		updated, err := o.MarkInvalid()

		return updated, nil, err

	case accrual.StatusProcessed:
		amount, has := result.Accrual()
		if !has {
			updated, err := o.MarkProcessed()

			return updated, nil, err
		}

		updated, err := o.ApplyAccrual(amount)

		return updated, &amount, err

	default:
		return o, nil, fmt.Errorf("процессинг: неизвестный статус расчёта %v", result.Status())
	}
}
