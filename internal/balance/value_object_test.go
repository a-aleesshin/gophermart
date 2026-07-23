package balance

import (
	"errors"
	"testing"
)

func TestNewOrderNumber(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantValue string
		wantErr   error
	}{
		{name: "пример из ТЗ 2377225624", input: "2377225624", wantValue: "2377225624"},
		{name: "другой валидный номер", input: "12345678903", wantValue: "12345678903"},
		{name: "пробелы по краям обрезаются", input: "  2377225624  ", wantValue: "2377225624"},

		{name: "пустая строка", input: "", wantErr: ErrNumberEmpty},
		{name: "только пробелы", input: "   ", wantErr: ErrNumberEmpty},
		{name: "буквы", input: "abc", wantErr: ErrNumberNotDigits},
		{name: "цифры с дефисом", input: "2377-225624", wantErr: ErrNumberNotDigits},
		{name: "кириллица", input: "номер", wantErr: ErrNumberNotDigits},
		{name: "не проходит Луна", input: "2377225625", wantErr: ErrNumberLuhn},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			number, err := NewOrderNumber(tt.input)

			// Assert
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("ошибка = %v, ожидалась %v", err, tt.wantErr)
				}
				if !number.IsZero() {
					t.Errorf("при ошибке ожидался нулевой OrderNumber, получен %q", number.String())
				}

				return
			}

			if err != nil {
				t.Fatalf("неожиданная ошибка: %v", err)
			}
			if number.String() != tt.wantValue {
				t.Errorf("String() = %q, ожидалось %q", number.String(), tt.wantValue)
			}
		})
	}
}

func TestOrderNumber_IsZeroAndEquals(t *testing.T) {
	// Arrange
	first := mustOrderNumber(t, "2377225624")
	same := mustOrderNumber(t, "2377225624")
	other := mustOrderNumber(t, "12345678903")

	// Assert
	if !(OrderNumber{}).IsZero() {
		t.Error("нулевое значение должно быть IsZero")
	}
	if first.IsZero() {
		t.Error("заполненный номер не должен быть IsZero")
	}
	if !first.Equals(same) {
		t.Error("одинаковые номера должны быть Equals")
	}
	if first.Equals(other) {
		t.Error("разные номера не должны быть Equals")
	}
}

func mustOrderNumber(t *testing.T, value string) OrderNumber {
	t.Helper()

	number, err := NewOrderNumber(value)
	if err != nil {
		t.Fatalf("подготовка OrderNumber из %q: %v", value, err)
	}

	return number
}
