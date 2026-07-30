package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/a-aleesshin/gophermart/internal/balance"
	"github.com/a-aleesshin/gophermart/internal/balance/usecase"
	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

var errBoom = errors.New("boom")

type fakeBalanceFinder struct {
	found     balance.Balance
	err       error
	calls     int
	gotUserID valueobject.UserID
}

func (f *fakeBalanceFinder) FindByUser(_ context.Context, userID valueobject.UserID) (balance.Balance, error) {
	f.calls++
	f.gotUserID = userID

	return f.found, f.err
}

func TestGetBalanceHandler_ReturnsBalanceOfActor(t *testing.T) {
	// Arrange
	actor := mustUserID(t)
	current := valueobject.NewMoney(50050)
	withdrawn := valueobject.NewMoney(4200)

	finder := &fakeBalanceFinder{found: balance.Load(actor, current, withdrawn)}
	handler := usecase.NewGetBalanceHandler(finder)

	// Act
	result, err := handler.Handle(context.Background(), actor)

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if finder.calls != 1 {
		t.Fatalf("FindByUser вызван %d раз, ожидался 1", finder.calls)
	}
	if !finder.gotUserID.Equals(actor) {
		t.Errorf("FindByUser вызван с %q, ожидался актор %q", finder.gotUserID.String(), actor.String())
	}
	if !result.Balance.Current().Equals(current) {
		t.Errorf("Current() = %s, ожидалось %s", result.Balance.Current(), current)
	}
	if !result.Balance.Withdrawn().Equals(withdrawn) {
		t.Errorf("Withdrawn() = %s, ожидалось %s", result.Balance.Withdrawn(), withdrawn)
	}
}

func TestGetBalanceHandler_MissingRowIsZeroBalance(t *testing.T) {
	// Arrange
	actor := mustUserID(t)
	finder := &fakeBalanceFinder{err: balance.ErrNotFound}
	handler := usecase.NewGetBalanceHandler(finder)

	// Act
	result, err := handler.Handle(context.Background(), actor)

	// Assert
	if err != nil {
		t.Fatalf("отсутствие счёта не должно быть ошибкой: %v", err)
	}
	if !result.Balance.UserID().Equals(actor) {
		t.Errorf("UserID() = %q, ожидался актор %q", result.Balance.UserID().String(), actor.String())
	}
	if !result.Balance.Current().IsZero() {
		t.Errorf("Current() = %s, ожидался ноль", result.Balance.Current())
	}
	if !result.Balance.Withdrawn().IsZero() {
		t.Errorf("Withdrawn() = %s, ожидался ноль", result.Balance.Withdrawn())
	}
}

func TestGetBalanceHandler_PropagatesError(t *testing.T) {
	// Arrange
	finder := &fakeBalanceFinder{err: errBoom}
	handler := usecase.NewGetBalanceHandler(finder)

	// Act
	result, err := handler.Handle(context.Background(), mustUserID(t))

	// Assert
	if !errors.Is(err, errBoom) {
		t.Fatalf("ошибка = %v, ожидалась errBoom", err)
	}
	if !result.Balance.UserID().IsZero() {
		t.Error("при ошибке ожидался нулевой результат")
	}
}

func mustUserID(t *testing.T) valueobject.UserID {
	t.Helper()

	id, err := valueobject.NewUserID()
	if err != nil {
		t.Fatalf("подготовка UserID: %v", err)
	}

	return id
}
