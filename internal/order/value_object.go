package order

import (
	"fmt"
	"strings"
)

const (
	statusNew        = "NEW"
	statusProcessing = "PROCESSING"
	statusInvalid    = "INVALID"
	statusProcessed  = "PROCESSED"
)

type Number struct {
	value string
}

func NewNumber(value string) (Number, error) {
	trimmed := strings.TrimSpace(value)

	if trimmed == "" {
		return Number{}, ErrNumberEmpty
	}

	if !isDigits(trimmed) {
		return Number{}, fmt.Errorf("%w: %q", ErrNumberNotDigits, trimmed)
	}

	if !luhnValid(trimmed) {
		return Number{}, fmt.Errorf("%w: %q", ErrNumberLuhn, trimmed)
	}

	return Number{value: trimmed}, nil
}

func (n Number) String() string { return n.value }

func (n Number) IsZero() bool { return n.value == "" }

func (n Number) Equals(other Number) bool { return n.value == other.value }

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

type Status struct {
	value string
}

func NewStatus(value string) (Status, error) {
	normalized := strings.ToUpper(strings.TrimSpace(value))

	if normalized == "" {
		return Status{}, ErrStatusEmpty
	}

	switch normalized {
	case statusNew, statusProcessing, statusInvalid, statusProcessed:
		return Status{value: normalized}, nil
	default:
		return Status{}, fmt.Errorf("%w: %q", ErrStatusNotValid, value)
	}
}

func StatusNew() Status        { return Status{value: statusNew} }
func StatusProcessing() Status { return Status{value: statusProcessing} }
func StatusInvalid() Status    { return Status{value: statusInvalid} }
func StatusProcessed() Status  { return Status{value: statusProcessed} }

func (s Status) String() string { return s.value }

func (s Status) IsZero() bool { return s.value == "" }

func (s Status) Equals(other Status) bool { return s.value == other.value }

func (s Status) IsTerminal() bool {
	return s.value == statusInvalid || s.value == statusProcessed
}
