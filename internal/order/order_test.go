package order

import (
	"testing"
	"time"

	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

func TestAccept(t *testing.T) {
	// Arrange
	number := mustNumber(t, "12345678903")
	userID := mustUserID(t)
	now := time.Now()

	// Act
	accepted := Accept(number, userID, now)

	// Assert
	if !accepted.Number().Equals(number) {
		t.Errorf("Number() = %q, ожидался %q", accepted.Number().String(), number.String())
	}
	if !accepted.UserID().Equals(userID) {
		t.Errorf("UserID() = %q, ожидался %q", accepted.UserID().String(), userID.String())
	}
	if !accepted.Status().Equals(StatusNew()) {
		t.Errorf("Status() = %q, ожидался NEW", accepted.Status().String())
	}
	if !accepted.UploadedAt().Equal(now) {
		t.Errorf("UploadedAt() = %v, ожидалось %v", accepted.UploadedAt(), now)
	}

	// у только что принятого заказа начисления ещё нет — это не то же самое,
	// что начисление равное нулю
	accrual, hasAccrual := accepted.Accrual()
	if hasAccrual {
		t.Errorf("у нового заказа не должно быть начисления, получено %s", accrual)
	}
}

func TestLoad_WithAccrual(t *testing.T) {
	// Arrange
	number := mustNumber(t, "9278923470")
	userID := mustUserID(t)
	uploadedAt := time.Now().Add(-time.Hour)
	amount := valueobject.NewMoney(50050)

	// Act
	loaded := OrderLoad(number, userID, StatusProcessed(), &amount, uploadedAt)

	// Assert
	accrual, hasAccrual := loaded.Accrual()
	if !hasAccrual {
		t.Fatal("ожидалось наличие начисления")
	}
	if !accrual.Equals(amount) {
		t.Errorf("Accrual() = %s, ожидалось %s", accrual, amount)
	}
	if !loaded.Status().Equals(StatusProcessed()) {
		t.Errorf("Status() = %q, ожидался PROCESSED", loaded.Status().String())
	}
	if !loaded.UploadedAt().Equal(uploadedAt) {
		t.Errorf("UploadedAt() = %v, ожидалось %v", loaded.UploadedAt(), uploadedAt)
	}
}

func TestLoad_WithoutAccrual(t *testing.T) {
	// Arrange
	number := mustNumber(t, "12345678903")

	// Act — nil соответствует NULL в БД
	loaded := OrderLoad(number, mustUserID(t), StatusProcessing(), nil, time.Now())

	// Assert
	accrual, hasAccrual := loaded.Accrual()
	if hasAccrual {
		t.Errorf("начисления быть не должно, получено %s", accrual)
	}
	if !accrual.IsZero() {
		t.Errorf("при отсутствии начисления ожидался нулевой Money, получен %s", accrual)
	}
}

// Нулевое начисление и отсутствие начисления должны различаться.
func TestLoad_ZeroAccrualIsNotAbsent(t *testing.T) {
	// Arrange
	zero := valueobject.NewMoney(0)

	// Act
	loaded := OrderLoad(mustNumber(t, "12345678903"), mustUserID(t), StatusProcessed(), &zero, time.Now())

	// Assert
	accrual, hasAccrual := loaded.Accrual()
	if !hasAccrual {
		t.Error("начисление 0 — это начисление, а не его отсутствие")
	}
	if !accrual.IsZero() {
		t.Errorf("Accrual() = %s, ожидался 0", accrual)
	}
}

// BelongsTo решает развилку 200 против 409 при повторной загрузке номера.
func TestOrder_BelongsTo(t *testing.T) {
	// Arrange
	owner := mustUserID(t)
	stranger := mustUserID(t)
	accepted := Accept(mustNumber(t, "12345678903"), owner, time.Now())

	// Assert
	if !accepted.BelongsTo(owner) {
		t.Error("заказ должен принадлежать своему владельцу")
	}
	if accepted.BelongsTo(stranger) {
		t.Error("заказ не должен принадлежать чужому пользователю")
	}
}

func TestOrder_IsEmpty(t *testing.T) {
	// Arrange
	number := mustNumber(t, "12345678903")
	userID := mustUserID(t)

	tests := []struct {
		name  string
		order Order
		want  bool
	}{
		{name: "нулевой заказ", order: Order{}, want: true},
		{name: "заполненный", order: Accept(number, userID, time.Now()), want: false},
		{name: "без номера", order: OrderLoad(Number{}, userID, StatusNew(), nil, time.Now()), want: true},
		{name: "без пользователя", order: OrderLoad(number, valueobject.UserID{}, StatusNew(), nil, time.Now()), want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			got := tt.order.IsEmpty()

			// Assert
			if got != tt.want {
				t.Errorf("IsEmpty() = %v, ожидалось %v", got, tt.want)
			}
		})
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
