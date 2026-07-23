package balance

import (
	"time"

	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

type Withdrawal struct {
	orderNumber OrderNumber
	sum         valueobject.Money
	processedAt time.Time
}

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

func LoadWithdrawal(
	orderNumber OrderNumber,
	sum valueobject.Money,
	processedAt time.Time,
) Withdrawal {
	return Withdrawal{orderNumber: orderNumber, sum: sum, processedAt: processedAt}
}

func (w Withdrawal) OrderNumber() OrderNumber { return w.orderNumber }

func (w Withdrawal) Sum() valueobject.Money { return w.sum }

func (w Withdrawal) ProcessedAt() time.Time { return w.processedAt }

func (w Withdrawal) IsEmpty() bool {
	return w.orderNumber.IsZero()
}
