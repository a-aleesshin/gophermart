package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/a-aleesshin/gophermart/internal/accrual"
	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
	"github.com/a-aleesshin/gophermart/internal/order"
	"github.com/a-aleesshin/gophermart/internal/processing/usecase"
)

var errBoom = errors.New("boom")

// --- фейки портов ---

type fakeAccrualSource struct {
	result    accrual.Result
	err       error
	calls     int
	gotNumber string
}

func (f *fakeAccrualSource) Fetch(_ context.Context, number string) (accrual.Result, error) {
	f.calls++
	f.gotNumber = number

	return f.result, f.err
}

type fakeApplier struct {
	err        error
	calls      int
	gotOrder   order.Order
	gotAccrual *valueobject.Money
}

func (f *fakeApplier) Apply(_ context.Context, o order.Order, accrual *valueobject.Money) error {
	f.calls++
	f.gotOrder = o
	f.gotAccrual = accrual

	return f.err
}

// --- хелпер ---

func newOrder(t *testing.T, status order.Status) order.Order {
	t.Helper()

	number, err := order.NewNumber("12345678903")
	if err != nil {
		t.Fatalf("подготовка номера: %v", err)
	}

	userID, err := valueobject.NewUserID()
	if err != nil {
		t.Fatalf("подготовка UserID: %v", err)
	}

	return order.OrderLoad(number, userID, status, nil, time.Now())
}

func TestProcessOrderHandler_Processing(t *testing.T) {
	// Arrange
	source := &fakeAccrualSource{result: accrual.ResultProcessing()}
	applier := &fakeApplier{}
	handler := usecase.NewProcessOrderHandler(source, applier)

	// Act
	err := handler.Handle(context.Background(), newOrder(t, order.StatusNew()))

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	// опросили нужный номер
	if source.gotNumber != "12345678903" {
		t.Errorf("опрошен номер %q, ожидался 12345678903", source.gotNumber)
	}
	// заказ переведён в PROCESSING, начисления нет
	if applier.calls != 1 {
		t.Fatalf("Apply вызван %d раз, ожидался 1", applier.calls)
	}
	if !applier.gotOrder.Status().Equals(order.StatusProcessing()) {
		t.Errorf("статус = %q, ожидался PROCESSING", applier.gotOrder.Status().String())
	}
	if applier.gotAccrual != nil {
		t.Errorf("начисление должно быть nil, получено %v", applier.gotAccrual)
	}
}

func TestProcessOrderHandler_ProcessingUnchangedSkipsApply(t *testing.T) {
	// Arrange
	source := &fakeAccrualSource{result: accrual.ResultProcessing()}
	applier := &fakeApplier{}
	handler := usecase.NewProcessOrderHandler(source, applier)

	// Act
	err := handler.Handle(context.Background(), newOrder(t, order.StatusProcessing()))

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if applier.calls != 0 {
		t.Errorf("Apply вызван %d раз, ожидалось 0 (статус не изменился)", applier.calls)
	}
}

func TestProcessOrderHandler_Invalid(t *testing.T) {
	// Arrange
	source := &fakeAccrualSource{result: accrual.ResultInvalid()}
	applier := &fakeApplier{}
	handler := usecase.NewProcessOrderHandler(source, applier)

	// Act
	err := handler.Handle(context.Background(), newOrder(t, order.StatusProcessing()))

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if !applier.gotOrder.Status().Equals(order.StatusInvalid()) {
		t.Errorf("статус = %q, ожидался INVALID", applier.gotOrder.Status().String())
	}
	if applier.gotAccrual != nil {
		t.Error("у INVALID начисления быть не должно")
	}
}

func TestProcessOrderHandler_ProcessedWithAccrual(t *testing.T) {
	// Arrange
	source := &fakeAccrualSource{result: accrual.ResultProcessed(valueobject.NewMoney(50000))}
	applier := &fakeApplier{}
	handler := usecase.NewProcessOrderHandler(source, applier)

	// Act
	err := handler.Handle(context.Background(), newOrder(t, order.StatusProcessing()))

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if !applier.gotOrder.Status().Equals(order.StatusProcessed()) {
		t.Errorf("статус = %q, ожидался PROCESSED", applier.gotOrder.Status().String())
	}
	// начисление отдано отдельным аргументом для счёта
	if applier.gotAccrual == nil {
		t.Fatal("ожидалось начисление для счёта")
	}
	if applier.gotAccrual.Minor() != 50000 {
		t.Errorf("начисление = %d минорных, ожидалось 50000", applier.gotAccrual.Minor())
	}
	// и то же начисление проставлено в самом заказе
	orderAccrual, has := applier.gotOrder.Accrual()
	if !has || orderAccrual.Minor() != 50000 {
		t.Errorf("в заказе начисление = %v (has=%v), ожидалось 50000", orderAccrual, has)
	}
}

func TestProcessOrderHandler_ProcessedWithoutAccrual(t *testing.T) {
	// Arrange
	source := &fakeAccrualSource{result: accrual.ResultProcessedNoAccrual()}
	applier := &fakeApplier{}
	handler := usecase.NewProcessOrderHandler(source, applier)

	// Act
	err := handler.Handle(context.Background(), newOrder(t, order.StatusProcessing()))

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if !applier.gotOrder.Status().Equals(order.StatusProcessed()) {
		t.Errorf("статус = %q, ожидался PROCESSED", applier.gotOrder.Status().String())
	}
	if applier.gotAccrual != nil {
		t.Error("начисления быть не должно, счёт не трогаем")
	}
}

func TestProcessOrderHandler_NotRegistered(t *testing.T) {
	// Arrange
	source := &fakeAccrualSource{err: accrual.ErrOrderNotRegistered}
	applier := &fakeApplier{}
	handler := usecase.NewProcessOrderHandler(source, applier)

	// Act
	err := handler.Handle(context.Background(), newOrder(t, order.StatusNew()))

	// Assert
	if err != nil {
		t.Fatalf("204 не должен быть ошибкой: %v", err)
	}
	if applier.calls != 0 {
		t.Errorf("Apply вызван %d раз, ожидалось 0", applier.calls)
	}
}

func TestProcessOrderHandler_TooManyRequests(t *testing.T) {
	// Arrange
	source := &fakeAccrualSource{err: &accrual.TooManyRequestsError{RetryAfter: time.Minute}}
	applier := &fakeApplier{}
	handler := usecase.NewProcessOrderHandler(source, applier)

	// Act
	err := handler.Handle(context.Background(), newOrder(t, order.StatusNew()))

	// Assert
	var tooMany *accrual.TooManyRequestsError
	if !errors.As(err, &tooMany) {
		t.Fatalf("ошибка = %v, ожидалась *TooManyRequestsError", err)
	}
	if applier.calls != 0 {
		t.Errorf("Apply вызван %d раз, ожидалось 0", applier.calls)
	}
}

func TestProcessOrderHandler_PropagatesErrors(t *testing.T) {
	tests := []struct {
		name        string
		fetchErr    error
		applyErr    error
		wantApplied bool
	}{
		{name: "ошибка опроса", fetchErr: errBoom, wantApplied: false},
		{name: "ошибка применения", applyErr: errBoom, wantApplied: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			source := &fakeAccrualSource{
				result: accrual.ResultProcessed(valueobject.NewMoney(50000)),
				err:    tt.fetchErr,
			}
			applier := &fakeApplier{err: tt.applyErr}
			handler := usecase.NewProcessOrderHandler(source, applier)

			// Act
			err := handler.Handle(context.Background(), newOrder(t, order.StatusProcessing()))

			// Assert
			if !errors.Is(err, errBoom) {
				t.Fatalf("ошибка = %v, ожидалась errBoom", err)
			}
			if gotApplied := applier.calls > 0; gotApplied != tt.wantApplied {
				t.Errorf("вызов Apply = %v, ожидалось %v", gotApplied, tt.wantApplied)
			}
		})
	}
}
