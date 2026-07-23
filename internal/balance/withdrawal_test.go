package balance

import (
	"errors"
	"testing"
	"time"

	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

func TestNewWithdrawal(t *testing.T) {
	// Arrange
	number := mustOrderNumber(t, "2377225624")
	now := time.Date(2026, 7, 20, 16, 9, 57, 0, time.UTC)
	sum := valueobject.NewMoney(75100) // 751

	// Act
	withdrawal, err := NewWithdrawal(number, sum, now)

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if !withdrawal.OrderNumber().Equals(number) {
		t.Errorf("OrderNumber() = %q, ожидался %q", withdrawal.OrderNumber().String(), number.String())
	}
	if !withdrawal.Sum().Equals(sum) {
		t.Errorf("Sum() = %s, ожидалось %s", withdrawal.Sum(), sum)
	}
	if !withdrawal.ProcessedAt().Equal(now) {
		t.Errorf("ProcessedAt() = %v, ожидалось %v", withdrawal.ProcessedAt(), now)
	}
}

func TestNewWithdrawal_RejectsNonPositiveSum(t *testing.T) {
	// Arrange
	number := mustOrderNumber(t, "2377225624")
	now := time.Now()

	tests := []struct {
		name string
		sum  int64
	}{
		{name: "ноль", sum: 0},
		{name: "отрицательная", sum: -75100},
		{name: "минус одна сотая", sum: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			withdrawal, err := NewWithdrawal(number, valueobject.NewMoney(tt.sum), now)

			// Assert
			if !errors.Is(err, ErrSumNotPositive) {
				t.Fatalf("ошибка = %v, ожидалась ErrSumNotPositive", err)
			}
			if !withdrawal.IsEmpty() {
				t.Error("при ошибке ожидалось нулевое списание")
			}
		})
	}
}

func TestLoadWithdrawal(t *testing.T) {
	// Arrange
	number := mustOrderNumber(t, "2377225624")
	sum := valueobject.NewMoney(50000)
	processedAt := time.Date(2026, 7, 20, 16, 9, 57, 0, time.UTC)

	// Act
	withdrawal := LoadWithdrawal(number, sum, processedAt)

	// Assert
	if !withdrawal.OrderNumber().Equals(number) {
		t.Errorf("OrderNumber() = %q, ожидался %q", withdrawal.OrderNumber().String(), number.String())
	}
	if !withdrawal.Sum().Equals(sum) {
		t.Errorf("Sum() = %s, ожидалось %s", withdrawal.Sum(), sum)
	}
	if !withdrawal.ProcessedAt().Equal(processedAt) {
		t.Errorf("ProcessedAt() = %v, ожидалось %v", withdrawal.ProcessedAt(), processedAt)
	}
}

func TestWithdrawal_IsEmpty(t *testing.T) {
	// Arrange
	filled := LoadWithdrawal(mustOrderNumber(t, "2377225624"), valueobject.NewMoney(100), time.Now())

	tests := []struct {
		name       string
		withdrawal Withdrawal
		want       bool
	}{
		{name: "нулевое списание", withdrawal: Withdrawal{}, want: true},
		{name: "заполненное", withdrawal: filled, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			got := tt.withdrawal.IsEmpty()

			// Assert
			if got != tt.want {
				t.Errorf("IsEmpty() = %v, ожидалось %v", got, tt.want)
			}
		})
	}
}
