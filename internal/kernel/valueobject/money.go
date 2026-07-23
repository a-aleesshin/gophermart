package valueobject

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

var (
	ErrMoneyBadFormat  = errors.New("сумма имеет не валидный формат")
	ErrMoneyTooPrecise = errors.New("сумма имеет больше двух знаков после запятой")
	ErrMoneyOverflow   = errors.New("сумма выходит за допустимый диапазон")
)

const minorUnits = 100

type Money struct {
	amount int64
}

func NewMoney(minor int64) Money {
	return Money{amount: minor}
}

func ParseMoney(text string) (Money, error) {
	amount, err := parseDecimal(strings.TrimSpace(text))
	if err != nil {
		return Money{}, err
	}

	return Money{amount: amount}, nil
}

func (m Money) Minor() int64 { return m.amount }

func (m Money) IsZero() bool { return m.amount == 0 }

func (m Money) IsNegative() bool { return m.amount < 0 }

func (m Money) Add(other Money) Money { return Money{amount: m.amount + other.amount} }

func (m Money) Sub(other Money) Money { return Money{amount: m.amount - other.amount} }

func (m Money) LessThan(other Money) bool { return m.amount < other.amount }

func (m Money) Equals(other Money) bool { return m.amount == other.amount }

func (m Money) String() string {
	sign := ""
	amount := m.amount

	if amount < 0 {
		sign = "-"
		amount = -amount
	}

	whole := amount / minorUnits
	frac := amount % minorUnits

	switch {
	case frac == 0:
		return fmt.Sprintf("%s%d", sign, whole)
	case frac%10 == 0:
		return fmt.Sprintf("%s%d.%d", sign, whole, frac/10)
	default:
		return fmt.Sprintf("%s%d.%02d", sign, whole, frac)
	}
}

func (m Money) MarshalJSON() ([]byte, error) {
	return []byte(m.String()), nil
}

func (m *Money) UnmarshalJSON(data []byte) error {
	text := strings.Trim(strings.TrimSpace(string(data)), `"`)

	amount, err := parseDecimal(text)
	if err != nil {
		return err
	}

	m.amount = amount

	return nil
}

func parseDecimal(text string) (int64, error) {
	if text == "" {
		return 0, ErrMoneyBadFormat
	}

	negative := false

	switch text[0] {
	case '-':
		negative = true
		text = text[1:]
	case '+':
		text = text[1:]
	}

	whole, frac, hasFrac := strings.Cut(text, ".")
	if whole == "" && frac == "" {
		return 0, ErrMoneyBadFormat
	}

	wholeValue := int64(0)

	if whole != "" {
		parsed, err := strconv.ParseInt(whole, 10, 64)
		if err != nil || parsed < 0 {
			return 0, ErrMoneyBadFormat
		}

		wholeValue = parsed
	}

	fracValue := int64(0)

	if hasFrac {
		if len(frac) > 2 {
			return 0, fmt.Errorf("%w: %q", ErrMoneyTooPrecise, text)
		}

		padded := frac + strings.Repeat("0", 2-len(frac))

		parsed, err := strconv.ParseInt(padded, 10, 64)
		if err != nil || parsed < 0 {
			return 0, ErrMoneyBadFormat
		}

		fracValue = parsed
	}

	if wholeValue > math.MaxInt64/minorUnits {
		return 0, ErrMoneyOverflow
	}

	amount := wholeValue*minorUnits + fracValue
	if negative {
		amount = -amount
	}

	return amount, nil
}
