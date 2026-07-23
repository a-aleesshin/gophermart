package balance

import (
	"fmt"
	"strings"
)

type OrderNumber struct {
	value string
}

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

func (n OrderNumber) String() string { return n.value }

func (n OrderNumber) IsZero() bool { return n.value == "" }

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
