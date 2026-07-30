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

type fakeWithdrawer struct {
	err       error
	calls     int
	gotUserID valueobject.UserID
	got       balance.Withdrawal
}

func (f *fakeWithdrawer) Withdraw(
	_ context.Context,
	userID valueobject.UserID,
	withdrawal balance.Withdrawal,
) error {
	f.calls++
	f.gotUserID = userID
	f.got = withdrawal

	return f.err
}

func TestWithdrawHandler_Success(t *testing.T) {
	// Arrange
	actor := mustUserID(t)
	number := mustOrderNumber(t, "2377225624")
	sum := valueobject.NewMoney(75100) // 751
	fixed := time.Date(2026, 7, 20, 16, 9, 57, 0, time.UTC)

	withdrawer := &fakeWithdrawer{}
	handler := usecase.NewWithdrawHandler(withdrawer, func() time.Time { return fixed })

	// Act
	err := handler.Handle(context.Background(), actor, usecase.WithdrawCommand{
		OrderNumber: number,
		Sum:         sum,
	})

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if withdrawer.calls != 1 {
		t.Fatalf("Withdraw вызван %d раз, ожидался 1", withdrawer.calls)
	}
	if !withdrawer.gotUserID.Equals(actor) {
		t.Errorf("Withdraw вызван с %q, ожидался актор %q", withdrawer.gotUserID.String(), actor.String())
	}
	if !withdrawer.got.OrderNumber().Equals(number) {
		t.Errorf("номер = %q, ожидался %q", withdrawer.got.OrderNumber().String(), number.String())
	}
	if !withdrawer.got.Sum().Equals(sum) {
		t.Errorf("сумма = %s, ожидалась %s", withdrawer.got.Sum(), sum)
	}
	if !withdrawer.got.ProcessedAt().Equal(fixed) {
		t.Errorf("ProcessedAt = %v, ожидалось %v", withdrawer.got.ProcessedAt(), fixed)
	}
}

func TestWithdrawHandler_RejectsNonPositiveSum(t *testing.T) {
	tests := []struct {
		name string
		sum  int64
	}{
		{name: "ноль", sum: 0},
		{name: "отрицательная", sum: -75100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			withdrawer := &fakeWithdrawer{}
			handler := usecase.NewWithdrawHandler(withdrawer, time.Now)

			// Act
			err := handler.Handle(context.Background(), mustUserID(t), usecase.WithdrawCommand{
				OrderNumber: mustOrderNumber(t, "2377225624"),
				Sum:         valueobject.NewMoney(tt.sum),
			})

			// Assert
			if !errors.Is(err, balance.ErrSumNotPositive) {
				t.Fatalf("ошибка = %v, ожидалась ErrSumNotPositive", err)
			}
			if withdrawer.calls != 0 {
				t.Errorf("хранилище вызвано %d раз, ожидалось 0", withdrawer.calls)
			}
		})
	}
}

func TestWithdrawHandler_PropagatesRepoErrors(t *testing.T) {
	tests := []struct {
		name    string
		repoErr error
	}{
		{name: "недостаточно средств", repoErr: balance.ErrInsufficientFunds},
		{name: "инфра-ошибка", repoErr: errBoom},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			withdrawer := &fakeWithdrawer{err: tt.repoErr}
			handler := usecase.NewWithdrawHandler(withdrawer, time.Now)

			// Act
			err := handler.Handle(context.Background(), mustUserID(t), usecase.WithdrawCommand{
				OrderNumber: mustOrderNumber(t, "2377225624"),
				Sum:         valueobject.NewMoney(75100),
			})

			// Assert
			if !errors.Is(err, tt.repoErr) {
				t.Fatalf("ошибка = %v, ожидалась %v", err, tt.repoErr)
			}
		})
	}
}

func mustOrderNumber(t *testing.T, value string) balance.OrderNumber {
	t.Helper()

	number, err := balance.NewOrderNumber(value)
	if err != nil {
		t.Fatalf("подготовка OrderNumber из %q: %v", value, err)
	}

	return number
}
