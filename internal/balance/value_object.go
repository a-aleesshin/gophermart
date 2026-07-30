package balance

import (
	"fmt"
	"strings"
)

// OrderNumber — номер заказа, в счёт которого списываются баллы. Дубль
// order.Number осознанный: контексты не импортируют друг друга (ADR 0001).
type OrderNumber struct {
	value string
}

// NewOrderNumber валидирует и создаёт номер заказа. Возвращает
// ErrNumberEmpty, ErrNumberNotDigits или ErrNumberLuhn.
func NewOrderNumber(value string) (OrderNumber, error) {
	trimmed := strings.TrimSpace(value)

	if trimmed == "" {
		return OrderNumber{}, ErrNumberEmpty
	}

	if !isDigits(trimmed) {
		return OrderNumber{}, fmt.Errorf("%w: %q", ErrNumberNotDigits, trimmed)
	}

	if !luhnValid(trimmed) {
		return OrderNumber{}, fmt.Errorf("%w: %q", ErrNumberLuhn, trimmed)
	}

	return OrderNumber{value: trimmed}, nil
}

// String возвращает номер как строку цифр.
func (n OrderNumber) String() string { return n.value }

// IsZero сообщает, что номер не инициализирован.
func (n OrderNumber) IsZero() bool { return n.value == "" }

// Equals сравнивает два номера по значению.
func (n OrderNumber) Equals(other OrderNumber) bool { return n.value == other.value }

func isDigits(value string) bool {
	for _, symbol := range value {
		if symbol < '0' || symbol > '9' {
			return false
		}
	}

	return true
}

func luhnValid(number string) bool {
	sum := 0
	double := false

	for i := len(number) - 1; i >= 0; i-- {
		digit := int(number[i] - '0')

		if double {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}

		sum += digit
		double = !double
	}

	return sum%10 == 0
}
