package valueobject

import (
	"encoding/json"
	"errors"
	"math"
	"strconv"
	"testing"
)

func TestParseMoney(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantMinor int64
		wantErr   error
	}{
		{name: "целое", input: "42", wantMinor: 4200},
		{name: "один знак после точки", input: "500.5", wantMinor: 50050},
		{name: "два знака после точки", input: "5.05", wantMinor: 505},
		{name: "ноль", input: "0", wantMinor: 0},
		{name: "минимальная доля", input: "0.01", wantMinor: 1},
		{name: "отрицательное", input: "-3.05", wantMinor: -305},
		{name: "явный плюс", input: "+42", wantMinor: 4200},
		{name: "пробелы по краям", input: "  500.5  ", wantMinor: 50050},

		{name: "пустая строка", input: "", wantErr: ErrMoneyBadFormat},
		{name: "не число", input: "abc", wantErr: ErrMoneyBadFormat},
		{name: "только точка", input: ".", wantErr: ErrMoneyBadFormat},
		{name: "только знак", input: "-", wantErr: ErrMoneyBadFormat},
		{name: "экспонента", input: "1e5", wantErr: ErrMoneyBadFormat},
		{name: "три знака после точки", input: "1.234", wantErr: ErrMoneyTooPrecise},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			money, err := ParseMoney(tt.input)

			// Assert
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("ошибка = %v, ожидалась %v", err, tt.wantErr)
				}
				if !money.IsZero() {
					t.Errorf("при ошибке ожидался нулевой Money, получен %s", money)
				}

				return
			}

			if err != nil {
				t.Fatalf("неожиданная ошибка: %v", err)
			}
			if money.Minor() != tt.wantMinor {
				t.Errorf("Minor() = %d, ожидалось %d", money.Minor(), tt.wantMinor)
			}
		})
	}
}

func TestParseMoney_Overflow(t *testing.T) {
	// Arrange — целая часть, которая при умножении на 100 не влезет в int64
	huge := strconv.FormatInt(math.MaxInt64, 10)

	// Act
	_, err := ParseMoney(huge)

	// Assert
	if !errors.Is(err, ErrMoneyOverflow) {
		t.Fatalf("ошибка = %v, ожидалась ErrMoneyOverflow", err)
	}
}

func TestMoney_String(t *testing.T) {
	tests := []struct {
		name  string
		minor int64
		want  string
	}{
		{name: "без дробной части", minor: 4200, want: "42"},
		{name: "один значащий знак", minor: 50050, want: "500.5"},
		{name: "два значащих знака", minor: 505, want: "5.05"},
		{name: "только сотые", minor: 1, want: "0.01"},
		{name: "ноль", minor: 0, want: "0"},
		{name: "отрицательное", minor: -50050, want: "-500.5"},
		{name: "отрицательные сотые", minor: -5, want: "-0.05"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			got := NewMoney(tt.minor).String()

			// Assert
			if got != tt.want {
				t.Errorf("String() = %q, ожидалось %q", got, tt.want)
			}
		})
	}
}

// Money обязан быть JSON-числом, а не строкой — так его ждёт клиент по ТЗ.
func TestMoney_MarshalJSON(t *testing.T) {
	tests := []struct {
		name  string
		minor int64
		want  string
	}{
		{name: "дробное", minor: 50050, want: `{"accrual":500.5}`},
		{name: "целое", minor: 4200, want: `{"accrual":42}`},
		{name: "ноль", minor: 0, want: `{"accrual":0}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			payload := struct {
				Accrual Money `json:"accrual"`
			}{Accrual: NewMoney(tt.minor)}

			// Act
			encoded, err := json.Marshal(payload)

			// Assert
			if err != nil {
				t.Fatalf("маршалинг: %v", err)
			}
			if string(encoded) != tt.want {
				t.Errorf("JSON = %s, ожидался %s", encoded, tt.want)
			}
		})
	}
}

func TestMoney_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name      string
		raw       string
		wantMinor int64
	}{
		{name: "число дробное", raw: `{"accrual":500.5}`, wantMinor: 50050},
		{name: "число целое", raw: `{"accrual":42}`, wantMinor: 4200},
		{name: "строка в кавычках", raw: `{"accrual":"500.5"}`, wantMinor: 50050},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			var payload struct {
				Accrual Money `json:"accrual"`
			}

			// Act
			err := json.Unmarshal([]byte(tt.raw), &payload)

			// Assert
			if err != nil {
				t.Fatalf("анмаршалинг: %v", err)
			}
			if payload.Accrual.Minor() != tt.wantMinor {
				t.Errorf("Minor() = %d, ожидалось %d", payload.Accrual.Minor(), tt.wantMinor)
			}
		})
	}
}

func TestMoney_JSONRoundTrip(t *testing.T) {
	for _, minor := range []int64{0, 1, 505, 4200, 50050, -305} {
		t.Run(NewMoney(minor).String(), func(t *testing.T) {
			// Arrange
			source := struct {
				Accrual Money `json:"accrual"`
			}{Accrual: NewMoney(minor)}

			// Act
			encoded, err := json.Marshal(source)
			if err != nil {
				t.Fatalf("маршалинг: %v", err)
			}

			var restored struct {
				Accrual Money `json:"accrual"`
			}
			if err := json.Unmarshal(encoded, &restored); err != nil {
				t.Fatalf("анмаршалинг %s: %v", encoded, err)
			}

			// Assert
			if !restored.Accrual.Equals(source.Accrual) {
				t.Errorf("после round-trip %d, ожидалось %d", restored.Accrual.Minor(), minor)
			}
		})
	}
}

func TestMoney_Arithmetic(t *testing.T) {
	// Arrange
	five := NewMoney(500)
	three := NewMoney(305)

	// Act & Assert
	if got := five.Add(three); got.Minor() != 805 {
		t.Errorf("Add = %d, ожидалось 805", got.Minor())
	}
	if got := five.Sub(three); got.Minor() != 195 {
		t.Errorf("Sub = %d, ожидалось 195", got.Minor())
	}
	if got := three.Sub(five); !got.IsNegative() {
		t.Errorf("Sub = %d, ожидалось отрицательное", got.Minor())
	}
	if !three.LessThan(five) {
		t.Error("3.05 должно быть меньше 5.00")
	}
	if five.LessThan(three) {
		t.Error("5.00 не должно быть меньше 3.05")
	}
	if !NewMoney(0).IsZero() {
		t.Error("ноль должен быть IsZero")
	}
	if NewMoney(1).IsZero() {
		t.Error("одна сотая не должна быть IsZero")
	}
	if !five.Equals(NewMoney(500)) {
		t.Error("равные суммы должны быть Equals")
	}
}
