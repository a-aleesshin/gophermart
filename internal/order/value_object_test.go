package order

import (
	"errors"
	"testing"
)

func TestNewNumber(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantValue string
		wantErr   error
	}{
		// Номера из примеров ТЗ — все проходят Луна.
		{name: "пример из ТЗ 12345678903", input: "12345678903", wantValue: "12345678903"},
		{name: "пример из ТЗ 9278923470", input: "9278923470", wantValue: "9278923470"},
		{name: "пример из ТЗ 346436439", input: "346436439", wantValue: "346436439"},
		{name: "пробелы по краям обрезаются", input: "  12345678903  ", wantValue: "12345678903"},

		{name: "пустая строка", input: "", wantErr: ErrNumberEmpty},
		{name: "только пробелы", input: "   ", wantErr: ErrNumberEmpty},
		{name: "буквы", input: "abc", wantErr: ErrNumberNotDigits},
		{name: "цифры вперемешку с буквами", input: "1234a5678903", wantErr: ErrNumberNotDigits},
		{name: "дефис внутри", input: "1234-5678903", wantErr: ErrNumberNotDigits},
		{name: "кириллица", input: "номер", wantErr: ErrNumberNotDigits},
		{name: "не проходит Луна", input: "12345678901", wantErr: ErrNumberLuhn},
		{name: "не проходит Луна (короткий)", input: "1", wantErr: ErrNumberLuhn},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			number, err := NewNumber(tt.input)

			// Assert
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("ошибка = %v, ожидалась %v", err, tt.wantErr)
				}
				if !number.IsZero() {
					t.Errorf("при ошибке ожидался нулевой Number, получен %q", number.String())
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

// Длинный номер не должен упираться в разрядность int64 — поэтому Number строка.
func TestNewNumber_LongNumber(t *testing.T) {
	// Arrange — 20 цифр: больше MaxInt64 (19 цифр), контрольная сумма сходится
	const long = "12345678903123456783"

	// Act
	number, err := NewNumber(long)

	// Assert
	if err != nil {
		t.Fatalf("длинный номер отвергнут: %v", err)
	}
	if number.String() != long {
		t.Errorf("String() = %q, ожидалось %q", number.String(), long)
	}
}

func TestNumber_IsZeroAndEquals(t *testing.T) {
	// Arrange
	first := mustNumber(t, "12345678903")
	same := mustNumber(t, "12345678903")
	other := mustNumber(t, "9278923470")

	// Assert
	if !(Number{}).IsZero() {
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

func TestNewStatus(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantValue string
		wantErr   error
	}{
		{name: "NEW", input: "NEW", wantValue: "NEW"},
		{name: "PROCESSING", input: "PROCESSING", wantValue: "PROCESSING"},
		{name: "INVALID", input: "INVALID", wantValue: "INVALID"},
		{name: "PROCESSED", input: "PROCESSED", wantValue: "PROCESSED"},
		{name: "нижний регистр приводится к верхнему", input: "new", wantValue: "NEW"},
		{name: "пробелы и регистр", input: "  Processing  ", wantValue: "PROCESSING"},

		{name: "пустая строка", input: "", wantErr: ErrStatusEmpty},
		{name: "только пробелы", input: "   ", wantErr: ErrStatusEmpty},
		{name: "неизвестный статус", input: "REGISTERED", wantErr: ErrStatusNotValid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			status, err := NewStatus(tt.input)

			// Assert
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("ошибка = %v, ожидалась %v", err, tt.wantErr)
				}
				if !status.IsZero() {
					t.Errorf("при ошибке ожидался нулевой Status, получен %q", status.String())
				}

				return
			}

			if err != nil {
				t.Fatalf("неожиданная ошибка: %v", err)
			}
			if status.String() != tt.wantValue {
				t.Errorf("String() = %q, ожидалось %q", status.String(), tt.wantValue)
			}
		})
	}
}

func TestStatus_Constructors(t *testing.T) {
	tests := []struct {
		name   string
		status Status
		want   string
	}{
		{name: "StatusNew", status: StatusNew(), want: "NEW"},
		{name: "StatusProcessing", status: StatusProcessing(), want: "PROCESSING"},
		{name: "StatusInvalid", status: StatusInvalid(), want: "INVALID"},
		{name: "StatusProcessed", status: StatusProcessed(), want: "PROCESSED"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Assert — конструктор и разбор строки дают одно и то же
			if tt.status.String() != tt.want {
				t.Errorf("String() = %q, ожидалось %q", tt.status.String(), tt.want)
			}
			if !tt.status.Equals(mustStatus(t, tt.want)) {
				t.Errorf("конструктор != NewStatus(%q)", tt.want)
			}
		})
	}
}

// Терминальные статусы — те, по которым воркер больше не опрашивает accrual.
func TestStatus_IsTerminal(t *testing.T) {
	tests := []struct {
		name   string
		status Status
		want   bool
	}{
		{name: "NEW", status: StatusNew(), want: false},
		{name: "PROCESSING", status: StatusProcessing(), want: false},
		{name: "INVALID", status: StatusInvalid(), want: true},
		{name: "PROCESSED", status: StatusProcessed(), want: true},
		{name: "нулевое значение", status: Status{}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			got := tt.status.IsTerminal()

			// Assert
			if got != tt.want {
				t.Errorf("IsTerminal() = %v, ожидалось %v", got, tt.want)
			}
		})
	}
}

func TestStatus_IsZero(t *testing.T) {
	if !(Status{}).IsZero() {
		t.Error("нулевое значение должно быть IsZero")
	}
	if StatusNew().IsZero() {
		t.Error("NEW не должен быть IsZero")
	}
}

// --- хелперы ---

func mustNumber(t *testing.T, value string) Number {
	t.Helper()

	number, err := NewNumber(value)
	if err != nil {
		t.Fatalf("подготовка Number из %q: %v", value, err)
	}

	return number
}

func mustStatus(t *testing.T, value string) Status {
	t.Helper()

	status, err := NewStatus(value)
	if err != nil {
		t.Fatalf("подготовка Status из %q: %v", value, err)
	}

	return status
}
