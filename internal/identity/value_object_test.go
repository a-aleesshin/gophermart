package identity

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestNewLogin(t *testing.T) {
	// Arrange
	maxLogin := strings.Repeat("a", loginMaxLen)
	tooLong := strings.Repeat("a", loginMaxLen+1)

	tests := []struct {
		name      string
		input     string
		wantErr   error
		wantValue string
	}{
		{name: "простой валидный", input: "vasya", wantValue: "vasya"},
		{name: "нормализация регистра", input: "Vasya", wantValue: "vasya"},
		{name: "обрезка пробелов + регистр", input: "  Vasya  ", wantValue: "vasya"},
		{name: "допустимые спецсимволы", input: "a1._-", wantValue: "a1._-"},
		{name: "граница минимума", input: "abc", wantValue: "abc"},
		{name: "граница максимума", input: maxLogin, wantValue: maxLogin},

		{name: "пустая строка", input: "", wantErr: ErrLoginEmpty},
		{name: "только пробелы", input: "   ", wantErr: ErrLoginEmpty},
		{name: "слишком короткий", input: "ab", wantErr: ErrLoginTooShort},
		{name: "слишком длинный", input: tooLong, wantErr: ErrLoginTooLong},
		{name: "начинается с цифры", input: "1abc", wantErr: ErrLoginBadFormat},
		{name: "пробел внутри", input: "ab cd", wantErr: ErrLoginBadFormat},
		{name: "недопустимый символ", input: "vasya!", wantErr: ErrLoginBadFormat},
		{name: "кириллица", input: "вася", wantErr: ErrLoginBadFormat},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			login, err := NewLogin(tt.input)

			// Assert
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("ожидалась ошибка %v, получено %v", tt.wantErr, err)
				}
				if !login.IsZero() {
					t.Errorf("при ошибке ожидался нулевой Login, получен %q", login.String())
				}
				return
			}

			if err != nil {
				t.Fatalf("неожиданная ошибка: %v", err)
			}
			if login.String() != tt.wantValue {
				t.Errorf("String() = %q, ожидалось %q", login.String(), tt.wantValue)
			}
		})
	}
}

func TestLogin_IsZero(t *testing.T) {
	// Arrange
	filled := mustLogin(t, "vasya")

	tests := []struct {
		name  string
		login Login
		want  bool
	}{
		{name: "нулевое значение", login: Login{}, want: true},
		{name: "заполненный", login: filled, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			got := tt.login.IsZero()

			// Assert
			if got != tt.want {
				t.Errorf("IsZero() = %v, ожидалось %v", got, tt.want)
			}
		})
	}
}

func TestLogin_Equals(t *testing.T) {
	// Arrange
	tests := []struct {
		name     string
		lhs, rhs Login
		want     bool
	}{
		{name: "одинаковые значения", lhs: mustLogin(t, "vasya"), rhs: mustLogin(t, "vasya"), want: true},
		{name: "равны после нормализации", lhs: mustLogin(t, "Vasya"), rhs: mustLogin(t, "  vasya "), want: true},
		{name: "разные значения", lhs: mustLogin(t, "vasya"), rhs: mustLogin(t, "petya"), want: false},
		{name: "оба нулевые", lhs: Login{}, rhs: Login{}, want: true},
		{name: "нулевой и заполненный", lhs: Login{}, rhs: mustLogin(t, "vasya"), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			got := tt.lhs.Equals(tt.rhs)

			// Assert
			if got != tt.want {
				t.Errorf("Equals() = %v, ожидалось %v", got, tt.want)
			}
		})
	}
}

func TestNewPasswordHash(t *testing.T) {
	// Arrange
	encoded := "$argon2id$v=19$m=65536,t=3,p=2$c29tZXNhbHQ$c29tZWtleQ"

	tests := []struct {
		name      string
		input     string
		wantErr   error
		wantValue string
	}{
		{name: "валидная PHC-строка", input: encoded, wantValue: encoded},
		{name: "непрозрачная непустая строка", input: "x", wantValue: "x"},
		{name: "пустая строка", input: "", wantErr: ErrPasswordHashEmpty},
		{name: "только пробелы", input: "   ", wantErr: ErrPasswordHashEmpty},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			hash, err := NewPasswordHash(tt.input)

			// Assert
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("ожидалась ошибка %v, получено %v", tt.wantErr, err)
				}
				if !hash.IsZero() {
					t.Errorf("при ошибке ожидался нулевой PasswordHash, получен %q", hash.String())
				}
				return
			}

			if err != nil {
				t.Fatalf("неожиданная ошибка: %v", err)
			}
			if hash.String() != tt.wantValue {
				t.Errorf("String() = %q, ожидалось %q", hash.String(), tt.wantValue)
			}
		})
	}
}

func TestPasswordHash_IsZero(t *testing.T) {
	// Arrange
	filled, err := NewPasswordHash("$argon2id$...")
	if err != nil {
		t.Fatalf("подготовка: %v", err)
	}

	tests := []struct {
		name string
		hash PasswordHash
		want bool
	}{
		{name: "нулевое значение", hash: PasswordHash{}, want: true},
		{name: "заполненный", hash: filled, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			got := tt.hash.IsZero()

			// Assert
			if got != tt.want {
				t.Errorf("IsZero() = %v, ожидалось %v", got, tt.want)
			}
		})
	}
}

func TestNewSessionID(t *testing.T) {
	// Arrange — генератор самодостаточен.

	// Act
	id, err := NewSessionID()

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if id.IsZero() {
		t.Fatal("новый SessionID не должен быть нулевым")
	}
	if _, err := ParseSessionID(id.String()); err != nil {
		t.Errorf("новый SessionID не проходит ParseSessionID: %v", err)
	}
}

func TestNewSessionID_Unique(t *testing.T) {
	// Arrange & Act
	first, err1 := NewSessionID()
	second, err2 := NewSessionID()

	// Assert
	if err1 != nil || err2 != nil {
		t.Fatalf("неожиданная ошибка: %v, %v", err1, err2)
	}
	if first.Equals(second) {
		t.Errorf("два вызова NewSessionID дали одинаковый id: %q", first.String())
	}
}

func TestParseSessionID(t *testing.T) {
	// Arrange
	validV7 := uuid.Must(uuid.NewV7()).String()
	v4 := uuid.Must(uuid.NewRandom()).String()

	tests := []struct {
		name    string
		input   string
		wantErr error
	}{
		{name: "валидный uuid v7", input: validV7, wantErr: nil},
		{name: "пустая строка", input: "", wantErr: ErrSessionIDEmpty},
		{name: "нулевой uuid", input: "00000000-0000-0000-0000-000000000000", wantErr: ErrSessionIDEmpty},
		{name: "некорректный формат", input: "not-a-uuid", wantErr: ErrSessionIDBadFormat},
		{name: "uuid не v7 (v4)", input: v4, wantErr: ErrSessionIDNotV7},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			id, err := ParseSessionID(tt.input)

			// Assert
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("ожидалась ошибка %v, получено %v", tt.wantErr, err)
				}
				if !id.IsZero() {
					t.Errorf("при ошибке ожидался нулевой SessionID, получен %q", id.String())
				}
				return
			}

			if err != nil {
				t.Fatalf("неожиданная ошибка: %v", err)
			}
			if id.String() != tt.input {
				t.Errorf("String() = %q, ожидалось %q", id.String(), tt.input)
			}
		})
	}
}

func TestSessionID_IsZero(t *testing.T) {
	// Arrange
	filled := mustSessionID(t, uuid.Must(uuid.NewV7()).String())

	tests := []struct {
		name string
		id   SessionID
		want bool
	}{
		{name: "нулевое значение", id: SessionID{}, want: true},
		{name: "заполненный", id: filled, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			got := tt.id.IsZero()

			// Assert
			if got != tt.want {
				t.Errorf("IsZero() = %v, ожидалось %v", got, tt.want)
			}
		})
	}
}

func TestSessionID_Equals(t *testing.T) {
	// Arrange
	idA := uuid.Must(uuid.NewV7()).String()
	idB := uuid.Must(uuid.NewV7()).String()

	a := mustSessionID(t, idA)
	aCopy := mustSessionID(t, idA)
	b := mustSessionID(t, idB)

	tests := []struct {
		name     string
		lhs, rhs SessionID
		want     bool
	}{
		{name: "одинаковые значения", lhs: a, rhs: aCopy, want: true},
		{name: "разные значения", lhs: a, rhs: b, want: false},
		{name: "оба нулевые", lhs: SessionID{}, rhs: SessionID{}, want: true},
		{name: "нулевой и заполненный", lhs: SessionID{}, rhs: a, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			got := tt.lhs.Equals(tt.rhs)

			// Assert
			if got != tt.want {
				t.Errorf("Equals() = %v, ожидалось %v", got, tt.want)
			}
		})
	}
}

func mustLogin(t *testing.T, value string) Login {
	t.Helper()

	login, err := NewLogin(value)
	if err != nil {
		t.Fatalf("подготовка Login из %q: %v", value, err)
	}

	return login
}

func mustSessionID(t *testing.T, value string) SessionID {
	t.Helper()

	id, err := ParseSessionID(value)
	if err != nil {
		t.Fatalf("подготовка SessionID из %q: %v", value, err)
	}

	return id
}

func TestNewSessionStatus(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantErr   error
		wantValue string // проверяется только при wantErr == nil
	}{
		{name: "active", input: "active", wantValue: "active"},
		{name: "used", input: "used", wantValue: "used"},
		{name: "invoke", input: "invoke", wantValue: "invoke"},
		{name: "нормализация регистра", input: "ACTIVE", wantValue: "active"},
		{name: "обрезка пробелов + регистр", input: "  Used  ", wantValue: "used"},

		{name: "неизвестный статус", input: "unknown", wantErr: ErrSessionStatusNotValid},
		{name: "пустая строка", input: "", wantErr: ErrSessionStatusEmpty},
		{name: "только пробелы", input: "   ", wantErr: ErrSessionStatusEmpty},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			status, err := NewSessionStatus(tt.input)

			// Assert
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("ожидалась ошибка %v, получено %v", tt.wantErr, err)
				}
				if !status.IsZero() {
					t.Errorf("при ошибке ожидался нулевой SessionStatus, получен %q", status.String())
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

func TestSessionStatus_Constructors(t *testing.T) {
	tests := []struct {
		name   string
		status SessionStatus
		want   string
	}{
		{name: "ActiveSessionStatus", status: ActiveSessionStatus(), want: "active"},
		{name: "UsedSessionStatus", status: UsedSessionStatus(), want: "used"},
		{name: "InvokeSessionStatus", status: InvokeSessionStatus(), want: "invoke"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Assert — конструктор и разбор строки дают эквивалентный статус.
			if tt.status.String() != tt.want {
				t.Errorf("String() = %q, ожидалось %q", tt.status.String(), tt.want)
			}
			parsed := mustSessionStatus(t, tt.want)
			if !tt.status.Equals(parsed) {
				t.Errorf("конструктор != NewSessionStatus(%q)", tt.want)
			}
		})
	}
}

func TestSessionStatus_IsActive(t *testing.T) {
	tests := []struct {
		name   string
		status SessionStatus
		want   bool
	}{
		{name: "active", status: ActiveSessionStatus(), want: true},
		{name: "used", status: UsedSessionStatus(), want: false},
		{name: "invoke", status: InvokeSessionStatus(), want: false},
		{name: "нулевое значение", status: SessionStatus{}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			got := tt.status.IsActive()

			// Assert
			if got != tt.want {
				t.Errorf("IsActive() = %v, ожидалось %v", got, tt.want)
			}
		})
	}
}

func TestSessionStatus_IsZero(t *testing.T) {
	tests := []struct {
		name   string
		status SessionStatus
		want   bool
	}{
		{name: "нулевое значение", status: SessionStatus{}, want: true},
		{name: "active", status: ActiveSessionStatus(), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			got := tt.status.IsZero()

			// Assert
			if got != tt.want {
				t.Errorf("IsZero() = %v, ожидалось %v", got, tt.want)
			}
		})
	}
}

func TestSessionStatus_Equals(t *testing.T) {
	tests := []struct {
		name     string
		lhs, rhs SessionStatus
		want     bool
	}{
		{name: "одинаковые", lhs: ActiveSessionStatus(), rhs: ActiveSessionStatus(), want: true},
		{name: "равны после нормализации", lhs: mustSessionStatus(t, "ACTIVE"), rhs: ActiveSessionStatus(), want: true},
		{name: "разные", lhs: ActiveSessionStatus(), rhs: UsedSessionStatus(), want: false},
		{name: "оба нулевые", lhs: SessionStatus{}, rhs: SessionStatus{}, want: true},
		{name: "нулевой и заполненный", lhs: SessionStatus{}, rhs: ActiveSessionStatus(), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			got := tt.lhs.Equals(tt.rhs)

			// Assert
			if got != tt.want {
				t.Errorf("Equals() = %v, ожидалось %v", got, tt.want)
			}
		})
	}
}

func mustSessionStatus(t *testing.T, value string) SessionStatus {
	t.Helper()

	status, err := NewSessionStatus(value)
	if err != nil {
		t.Fatalf("подготовка SessionStatus из %q: %v", value, err)
	}

	return status
}
