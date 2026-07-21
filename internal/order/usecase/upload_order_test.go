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

var errBoom = errors.New("boom")

// --- фейк порта ---

type findResult struct {
	found order.Order
	err   error
}

type fakeOrderRepo struct {
	findResults []findResult
	findCalls   int
	gotNumbers  []order.Number

	createErr   error
	createCalls int
	created     order.Order
}

func (f *fakeOrderRepo) FindByNumber(_ context.Context, number order.Number) (order.Order, error) {
	f.gotNumbers = append(f.gotNumbers, number)

	index := f.findCalls
	f.findCalls++

	if index >= len(f.findResults) {
		return order.Order{}, order.ErrNotFound
	}

	return f.findResults[index].found, f.findResults[index].err
}

func (f *fakeOrderRepo) Create(_ context.Context, accepted order.Order) error {
	f.createCalls++
	f.created = accepted

	return f.createErr
}

// --- тесты ---

func TestUploadOrderHandler_AcceptsNewOrder(t *testing.T) {
	// Arrange
	number := mustNumber(t, "12345678903")
	actor := mustUserID(t)
	fixed := time.Date(2026, 7, 20, 12, 0, 0, 0, time.UTC)

	repo := &fakeOrderRepo{findResults: []findResult{{err: order.ErrNotFound}}}
	handler := usecase.NewUploadOrderHandler(repo, func() time.Time { return fixed })

	// Act
	result, err := handler.Handle(context.Background(), actor, usecase.UploadOrderCommand{Number: number})

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if result.AlreadyUploaded {
		t.Error("новый заказ не должен помечаться как повторно загруженный")
	}

	// искали именно тот номер, что пришёл в команде
	if len(repo.gotNumbers) != 1 || !repo.gotNumbers[0].Equals(number) {
		t.Errorf("FindByNumber вызван с %v, ожидался %q", repo.gotNumbers, number.String())
	}

	if repo.createCalls != 1 {
		t.Fatalf("Create вызван %d раз, ожидался 1", repo.createCalls)
	}

	created := repo.created
	if !created.Number().Equals(number) {
		t.Errorf("сохранён номер %q, ожидался %q", created.Number().String(), number.String())
	}
	if !created.UserID().Equals(actor) {
		t.Errorf("заказ записан на %q, ожидался актор %q", created.UserID().String(), actor.String())
	}
	if !created.Status().Equals(order.StatusNew()) {
		t.Errorf("статус = %q, ожидался NEW", created.Status().String())
	}
	if !created.UploadedAt().Equal(fixed) {
		t.Errorf("UploadedAt = %v, ожидалось %v", created.UploadedAt(), fixed)
	}
	if accrual, has := created.Accrual(); has {
		t.Errorf("у принятого заказа не должно быть начисления, получено %s", accrual)
	}
}

func TestUploadOrderHandler_Branches(t *testing.T) {
	// Arrange
	number := mustNumber(t, "12345678903")
	actor := mustUserID(t)
	stranger := mustUserID(t)
	fixed := time.Date(2026, 7, 20, 12, 0, 0, 0, time.UTC)

	ownedByActor := order.OrderLoad(number, actor, order.StatusNew(), nil, fixed)
	ownedByStranger := order.OrderLoad(number, stranger, order.StatusNew(), nil, fixed)

	tests := []struct {
		name                string
		findResults         []findResult
		createErr           error
		wantErr             error
		wantAlreadyUploaded bool
		wantCreateCalled    bool
		wantFindCalls       int
	}{
		{
			name:                "свой номер уже загружен",
			findResults:         []findResult{{found: ownedByActor}},
			wantAlreadyUploaded: true,
			wantCreateCalled:    false,
			wantFindCalls:       1,
		},
		{
			name:             "номер загружен другим пользователем",
			findResults:      []findResult{{found: ownedByStranger}},
			wantErr:          order.ErrOwnedByAnother,
			wantCreateCalled: false,
			wantFindCalls:    1,
		},
		{
			name: "гонка: номер оказался своим",
			findResults: []findResult{
				{err: order.ErrNotFound},
				{found: ownedByActor},
			},
			createErr:           order.ErrNumberTaken,
			wantAlreadyUploaded: true,
			wantCreateCalled:    true,
			wantFindCalls:       2,
		},
		{
			name: "гонка: номер оказался чужим",
			findResults: []findResult{
				{err: order.ErrNotFound},
				{found: ownedByStranger},
			},
			createErr:        order.ErrNumberTaken,
			wantErr:          order.ErrOwnedByAnother,
			wantCreateCalled: true,
			wantFindCalls:    2,
		},
		{
			name:             "инфра-ошибка поиска",
			findResults:      []findResult{{err: errBoom}},
			wantErr:          errBoom,
			wantCreateCalled: false,
			wantFindCalls:    1,
		},
		{
			name:             "ошибка вставки",
			findResults:      []findResult{{err: order.ErrNotFound}},
			createErr:        errBoom,
			wantErr:          errBoom,
			wantCreateCalled: true,
			wantFindCalls:    1,
		},
		{
			name: "гонка: ошибка при перечитывании",
			findResults: []findResult{
				{err: order.ErrNotFound},
				{err: errBoom},
			},
			createErr:        order.ErrNumberTaken,
			wantErr:          errBoom,
			wantCreateCalled: true,
			wantFindCalls:    2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			repo := &fakeOrderRepo{findResults: tt.findResults, createErr: tt.createErr}
			handler := usecase.NewUploadOrderHandler(repo, func() time.Time { return fixed })

			// Act
			result, err := handler.Handle(context.Background(), actor, usecase.UploadOrderCommand{Number: number})

			// Assert
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("ошибка = %v, ожидалась %v", err, tt.wantErr)
				}
				if result.AlreadyUploaded {
					t.Error("при ошибке ожидался нулевой результат")
				}
			} else {
				if err != nil {
					t.Fatalf("неожиданная ошибка: %v", err)
				}
				if result.AlreadyUploaded != tt.wantAlreadyUploaded {
					t.Errorf("AlreadyUploaded = %v, ожидалось %v", result.AlreadyUploaded, tt.wantAlreadyUploaded)
				}
			}

			if gotCreateCalled := repo.createCalls > 0; gotCreateCalled != tt.wantCreateCalled {
				t.Errorf("вызов Create = %v, ожидалось %v", gotCreateCalled, tt.wantCreateCalled)
			}
			if repo.findCalls != tt.wantFindCalls {
				t.Errorf("FindByNumber вызван %d раз, ожидалось %d", repo.findCalls, tt.wantFindCalls)
			}
		})
	}
}

// --- хелперы ---

func mustNumber(t *testing.T, value string) order.Number {
	t.Helper()

	number, err := order.NewNumber(value)
	if err != nil {
		t.Fatalf("подготовка Number из %q: %v", value, err)
	}

	return number
}

func mustUserID(t *testing.T) valueobject.UserID {
	t.Helper()

	id, err := valueobject.NewUserID()
	if err != nil {
		t.Fatalf("подготовка UserID: %v", err)
	}

	return id
}
