package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/a-aleesshin/gophermart/internal/balance"
	"github.com/a-aleesshin/gophermart/internal/balance/usecase"
	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

type fakeWithdrawalLister struct {
	withdrawals []balance.Withdrawal
	err         error
	calls       int
	gotUserID   valueobject.UserID
}

func (f *fakeWithdrawalLister) ListByUser(_ context.Context, userID valueobject.UserID) ([]balance.Withdrawal, error) {
	f.calls++
	f.gotUserID = userID

	return f.withdrawals, f.err
}

func TestListWithdrawalsHandler_ReturnsWithdrawalsOfActor(t *testing.T) {
	// Arrange
	actor := mustUserID(t)
	newest := time.Date(2026, 7, 20, 16, 9, 57, 0, time.UTC)
	oldest := newest.Add(-24 * time.Hour)

	stored := []balance.Withdrawal{
		balance.LoadWithdrawal(mustOrderNumber(t, "2377225624"), valueobject.NewMoney(50000), newest),
		balance.LoadWithdrawal(mustOrderNumber(t, "12345678903"), valueobject.NewMoney(75100), oldest),
	}

	lister := &fakeWithdrawalLister{withdrawals: stored}
	handler := usecase.NewListWithdrawalsHandler(lister)

	// Act
	result, err := handler.Handle(context.Background(), actor)

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if lister.calls != 1 {
		t.Fatalf("ListByUser вызван %d раз, ожидался 1", lister.calls)
	}
	if !lister.gotUserID.Equals(actor) {
		t.Errorf("ListByUser вызван с %q, ожидался актор %q", lister.gotUserID.String(), actor.String())
	}

	if len(result.Withdrawals) != len(stored) {
		t.Fatalf("получено %d списаний, ожидалось %d", len(result.Withdrawals), len(stored))
	}

	for i, want := range stored {
		if !result.Withdrawals[i].OrderNumber().Equals(want.OrderNumber()) {
			t.Errorf("списание №%d = %q, ожидалось %q",
				i, result.Withdrawals[i].OrderNumber().String(), want.OrderNumber().String())
		}
	}
}

func TestListWithdrawalsHandler_EmptyIsNotAnError(t *testing.T) {
	// Arrange
	lister := &fakeWithdrawalLister{withdrawals: nil}
	handler := usecase.NewListWithdrawalsHandler(lister)

	// Act
	result, err := handler.Handle(context.Background(), mustUserID(t))

	// Assert
	if err != nil {
		t.Fatalf("пустой список не должен быть ошибкой: %v", err)
	}
	if len(result.Withdrawals) != 0 {
		t.Errorf("получено %d списаний, ожидалось 0", len(result.Withdrawals))
	}
}

func TestListWithdrawalsHandler_PropagatesError(t *testing.T) {
	// Arrange
	lister := &fakeWithdrawalLister{err: errBoom}
	handler := usecase.NewListWithdrawalsHandler(lister)

	// Act
	result, err := handler.Handle(context.Background(), mustUserID(t))

	// Assert
	if !errors.Is(err, errBoom) {
		t.Fatalf("ошибка = %v, ожидалась errBoom", err)
	}
	if result.Withdrawals != nil {
		t.Errorf("при ошибке ожидался пустой результат, получено %d", len(result.Withdrawals))
	}
}
