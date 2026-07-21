package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
	"github.com/a-aleesshin/gophermart/internal/order"
	"github.com/a-aleesshin/gophermart/internal/order/usecase"
)

type fakeOrderLister struct {
	orders    []order.Order
	err       error
	calls     int
	gotUserID valueobject.UserID
}

func (f *fakeOrderLister) ListByUser(_ context.Context, userID valueobject.UserID) ([]order.Order, error) {
	f.calls++
	f.gotUserID = userID

	return f.orders, f.err
}

func TestListOrdersHandler_ReturnsOrdersOfActor(t *testing.T) {
	// Arrange
	actor := mustUserID(t)
	newest := time.Date(2026, 7, 20, 12, 0, 0, 0, time.UTC)
	oldest := newest.Add(-24 * time.Hour)
	accrual := valueobject.NewMoney(50050)

	stored := []order.Order{
		order.OrderLoad(mustNumber(t, "9278923470"), actor, order.StatusProcessed(), &accrual, newest),
		order.OrderLoad(mustNumber(t, "12345678903"), actor, order.StatusNew(), nil, oldest),
	}

	lister := &fakeOrderLister{orders: stored}
	handler := usecase.NewListOrdersHandler(lister)

	// Act
	result, err := handler.Handle(context.Background(), actor)

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if lister.calls != 1 {
		t.Fatalf("ListByUser вызван %d раз, ожидался 1", lister.calls)
	}
	// запрошены заказы именно актора
	if !lister.gotUserID.Equals(actor) {
		t.Errorf("ListByUser вызван с %q, ожидался актор %q", lister.gotUserID.String(), actor.String())
	}

	if len(result.Orders) != len(stored) {
		t.Fatalf("получено %d заказов, ожидалось %d", len(result.Orders), len(stored))
	}

	// Порядок хранилища сохраняется как есть: сортировка — обязанность адаптера,
	// юзкейс не должен её дублировать и уж тем более менять.
	for i, want := range stored {
		if !result.Orders[i].Number().Equals(want.Number()) {
			t.Errorf("заказ №%d = %q, ожидался %q",
				i, result.Orders[i].Number().String(), want.Number().String())
		}
	}
}

func TestListOrdersHandler_EmptyIsNotAnError(t *testing.T) {
	// Arrange
	lister := &fakeOrderLister{orders: nil}
	handler := usecase.NewListOrdersHandler(lister)

	// Act
	result, err := handler.Handle(context.Background(), mustUserID(t))

	// Assert
	if err != nil {
		t.Fatalf("пустой список не должен быть ошибкой: %v", err)
	}
	if len(result.Orders) != 0 {
		t.Errorf("получено %d заказов, ожидалось 0", len(result.Orders))
	}
}

func TestListOrdersHandler_PropagatesError(t *testing.T) {
	// Arrange
	lister := &fakeOrderLister{err: errBoom}
	handler := usecase.NewListOrdersHandler(lister)

	// Act
	result, err := handler.Handle(context.Background(), mustUserID(t))

	// Assert
	if !errors.Is(err, errBoom) {
		t.Fatalf("ошибка = %v, ожидалась errBoom", err)
	}
	if result.Orders != nil {
		t.Errorf("при ошибке ожидался пустой результат, получено %d заказов", len(result.Orders))
	}
}
