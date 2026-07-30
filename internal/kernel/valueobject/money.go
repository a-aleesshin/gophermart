package valueobject

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Ошибки разбора денежной суммы.
var (
	ErrMoneyBadFormat  = errors.New("сумма имеет не валидный формат")
	ErrMoneyTooPrecise = errors.New("сумма имеет больше двух знаков после запятой")
	ErrMoneyOverflow   = errors.New("сумма выходит за допустимый диапазон")
)

const minorUnits = 100

// Money — баллы лояльности в целых минорных единицах (сотых долях балла).
// Float не используется: 500.5 балла хранится как 50050, арифметика идёт над
// целыми, поэтому ошибок округления нет. Дробное представление появляется
// только на границе JSON.
type Money struct {
	amount int64
}

// NewMoney собирает сумму из минорных единиц — так значение приходит из БД.
func NewMoney(minor int64) Money {
	return Money{amount: minor}
}

// ParseMoney разбирает десятичную запись («500.5», «42», «-3.05»).
// Возвращает ErrMoneyBadFormat, ErrMoneyTooPrecise или ErrMoneyOverflow.
func ParseMoney(text string) (Money, error) {
	amount, err := parseDecimal(strings.TrimSpace(text))
	if err != nil {
		return Money{}, err
	}

	return Money{amount: amount}, nil
}

// Minor возвращает значение в минорных единицах — так оно уходит в БД.
func (m Money) Minor() int64 { return m.amount }

// IsZero сообщает, что сумма равна нулю.
func (m Money) IsZero() bool { return m.amount == 0 }

// IsNegative сообщает, что сумма отрицательная.
func (m Money) IsNegative() bool { return m.amount < 0 }

// Add возвращает сумму двух значений.
func (m Money) Add(other Money) Money { return Money{amount: m.amount + other.amount} }

// Sub возвращает разность двух значений.
func (m Money) Sub(other Money) Money { return Money{amount: m.amount - other.amount} }

// LessThan сообщает, что сумма строго меньше other.
func (m Money) LessThan(other Money) bool { return m.amount < other.amount }

// Equals сравнивает две суммы по значению.
func (m Money) Equals(other Money) bool { return m.amount == other.amount }

// String — десятичная запись без лишних нулей: 50050 → «500.5», 4200 → «42».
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

// MarshalJSON отдаёт число (не строку): 50050 → 500.5.
func (m Money) MarshalJSON() ([]byte, error) {
	return []byte(m.String()), nil
}

// UnmarshalJSON принимает и число, и строку в кавычках.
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
