package order

import (
	"errors"
	"testing"
	"time"

	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

func newOrder(t *testing.T, status Status) Order {
	t.Helper()

	return OrderLoad(mustNumber(t, "12345678903"), mustUserID(t), status, nil, time.Now())
}

func TestOrder_MarkProcessing(t *testing.T) {
	tests := []struct {
		name string
		from Status
	}{
		{name: "из NEW", from: StatusNew()},
		{name: "из PROCESSING", from: StatusProcessing()},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			source := newOrder(t, tt.from)

			// Act
			result, err := source.MarkProcessing()

			// Assert
			if err != nil {
				t.Fatalf("неожиданная ошибка: %v", err)
			}
			if !result.Status().Equals(StatusProcessing()) {
				t.Errorf("статус = %q, ожидался PROCESSING", result.Status().String())
			}
			// иммутабельность: исходный заказ не изменился
			if !source.Status().Equals(tt.from) {
				t.Errorf("исходный статус изменился на %q", source.Status().String())
			}
		})
	}
}

func TestOrder_MarkInvalid(t *testing.T) {
	// Arrange
	source := newOrder(t, StatusProcessing())

	// Act
	result, err := source.MarkInvalid()

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if !result.Status().Equals(StatusInvalid()) {
		t.Errorf("статус = %q, ожидался INVALID", result.Status().String())
	}
	if _, has := result.Accrual(); has {
		t.Error("у INVALID начисления быть не должно")
	}
}

func TestOrder_MarkProcessed_WithoutAccrual(t *testing.T) {
	// Arrange
	source := newOrder(t, StatusProcessing())

	// Act
	result, err := source.MarkProcessed()

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if !result.Status().Equals(StatusProcessed()) {
		t.Errorf("статус = %q, ожидался PROCESSED", result.Status().String())
	}
	if _, has := result.Accrual(); has {
		t.Error("MarkProcessed не должен выставлять начисление")
	}
}

func TestOrder_ApplyAccrual(t *testing.T) {
	// Arrange
	source := newOrder(t, StatusNew())
	accrual := valueobject.NewMoney(50050) // 500.5

	// Act
	result, err := source.ApplyAccrual(accrual)

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if !result.Status().Equals(StatusProcessed()) {
		t.Errorf("статус = %q, ожидался PROCESSED", result.Status().String())
	}
	got, has := result.Accrual()
	if !has {
		t.Fatal("ожидалось начисление")
	}
	if !got.Equals(accrual) {
		t.Errorf("начисление = %s, ожидалось %s", got, accrual)
	}
	// иммутабельность
	if !source.Status().Equals(StatusNew()) {
		t.Error("исходный заказ изменился")
	}
}

func TestOrder_ApplyAccrual_Zero(t *testing.T) {
	// Arrange
	source := newOrder(t, StatusProcessing())

	// Act
	result, err := source.ApplyAccrual(valueobject.NewMoney(0))

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	got, has := result.Accrual()
	if !has {
		t.Error("начисление 0 должно присутствовать")
	}
	if !got.IsZero() {
		t.Errorf("начисление = %s, ожидался 0", got)
	}
}

func TestOrder_ApplyAccrual_RejectsNegative(t *testing.T) {
	// Arrange
	source := newOrder(t, StatusProcessing())

	// Act
	result, err := source.ApplyAccrual(valueobject.NewMoney(-100))

	// Assert
	if !errors.Is(err, ErrNegativeAccrual) {
		t.Fatalf("ошибка = %v, ожидалась ErrNegativeAccrual", err)
	}
	if !result.Status().Equals(StatusProcessing()) {
		t.Errorf("статус изменился на %q", result.Status().String())
	}
	if _, has := result.Accrual(); has {
		t.Error("при отказе начисление выставляться не должно")
	}
}

func TestOrder_TransitionsFromTerminal(t *testing.T) {
	terminals := []struct {
		name   string
		status Status
	}{
		{name: "из INVALID", status: StatusInvalid()},
		{name: "из PROCESSED", status: StatusProcessed()},
	}

	transitions := []struct {
		name string
		call func(Order) (Order, error)
	}{
		{name: "MarkProcessing", call: func(o Order) (Order, error) { return o.MarkProcessing() }},
		{name: "MarkInvalid", call: func(o Order) (Order, error) { return o.MarkInvalid() }},
		{name: "MarkProcessed", call: func(o Order) (Order, error) { return o.MarkProcessed() }},
		{name: "ApplyAccrual", call: func(o Order) (Order, error) { return o.ApplyAccrual(valueobject.NewMoney(100)) }},
	}

	for _, term := range terminals {
		for _, tr := range transitions {
			t.Run(term.name+"/"+tr.name, func(t *testing.T) {
				// Arrange
				source := newOrder(t, term.status)

				// Act
				result, err := tr.call(source)

				// Assert
				if !errors.Is(err, ErrAlreadyTerminal) {
					t.Fatalf("ошибка = %v, ожидалась ErrAlreadyTerminal", err)
				}
				if !result.Status().Equals(term.status) {
					t.Errorf("статус изменился на %q, ожидался прежний %q", result.Status().String(), term.status.String())
				}
			})
		}
	}
}
