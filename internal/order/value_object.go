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

// Number — номер заказа: непустая последовательность цифр, прошедшая
// проверку по алгоритму Луна.
type Number struct {
	value string
}

// NewNumber валидирует и создаёт номер заказа. Возвращает ErrNumberEmpty,
// ErrNumberNotDigits или ErrNumberLuhn.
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

// String возвращает номер как строку цифр.
func (n Number) String() string { return n.value }

// IsZero сообщает, что номер не инициализирован.
func (n Number) IsZero() bool { return n.value == "" }

// Equals сравнивает два номера по значению.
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

// Status — статус обработки заказа: NEW, PROCESSING или терминальные
// INVALID и PROCESSED.
type Status struct {
	value string
}

// NewStatus валидирует и создаёт статус из строкового представления.
// Возвращает ErrStatusEmpty или ErrStatusNotValid.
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

// StatusNew — заказ загружен, но ещё не попал в обработку.
func StatusNew() Status { return Status{value: statusNew} }

// StatusProcessing — вознаграждение за заказ рассчитывается.
func StatusProcessing() Status { return Status{value: statusProcessing} }

// StatusInvalid — система расчёта отказала в начислении (терминальный).
func StatusInvalid() Status { return Status{value: statusInvalid} }

// StatusProcessed — расчёт завершён успешно (терминальный).
func StatusProcessed() Status { return Status{value: statusProcessed} }

// String возвращает статус в том виде, в каком он уходит в БД и API.
func (s Status) String() string { return s.value }

// IsZero сообщает, что статус не инициализирован.
func (s Status) IsZero() bool { return s.value == "" }

// Equals сравнивает два статуса по значению.
func (s Status) Equals(other Status) bool { return s.value == other.value }

// IsTerminal сообщает, что статус окончательный и заказ больше не обрабатывается.
func (s Status) IsTerminal() bool {
	return s.value == statusInvalid || s.value == statusProcessed
}
