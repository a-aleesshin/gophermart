package balance

import (
	"time"

	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

// Withdrawal — факт списания баллов в счёт оплаты заказа.
type Withdrawal struct {
	orderNumber OrderNumber
	sum         valueobject.Money
	processedAt time.Time
}

// NewWithdrawal создаёт списание; сумма должна быть строго положительной,
// иначе возвращается ErrSumNotPositive.
func NewWithdrawal(
	orderNumber OrderNumber,
	sum valueobject.Money,
	now time.Time,
) (Withdrawal, error) {
	if sum.IsZero() || sum.IsNegative() {
		return Withdrawal{}, ErrSumNotPositive
	}

	return Withdrawal{
		orderNumber: orderNumber,
		sum:         sum,
		processedAt: now,
	}, nil
}

// LoadWithdrawal восстанавливает списание из хранилища без валидации.
func LoadWithdrawal(
	orderNumber OrderNumber,
	sum valueobject.Money,
	processedAt time.Time,
) Withdrawal {
	return Withdrawal{orderNumber: orderNumber, sum: sum, processedAt: processedAt}
}

// OrderNumber возвращает номер заказа, в счёт которого списаны баллы.
func (w Withdrawal) OrderNumber() OrderNumber { return w.orderNumber }

// Sum возвращает списанную сумму.
func (w Withdrawal) Sum() valueobject.Money { return w.sum }

// ProcessedAt возвращает время списания.
func (w Withdrawal) ProcessedAt() time.Time { return w.processedAt }

// IsEmpty сообщает, что списание не инициализировано.
func (w Withdrawal) IsEmpty() bool {
	return w.orderNumber.IsZero()
}
