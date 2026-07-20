package valueobject

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

func TestNewUserID(t *testing.T) {
	// Act
	id, err := NewUserID()

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if id.IsZero() {
		t.Fatal("новый UserID не должен быть нулевым")
	}
	if _, err := ParseUserID(id.String()); err != nil {
		t.Errorf("новый UserID не проходит ParseUserID: %v", err)
	}
}

func TestNewUserID_Unique(t *testing.T) {
	// Arrange & Act
	first, err1 := NewUserID()
	second, err2 := NewUserID()

	// Assert
	if err1 != nil || err2 != nil {
		t.Fatalf("неожиданная ошибка: %v, %v", err1, err2)
	}
	if first.Equals(second) {
		t.Errorf("два вызова NewUserID дали одинаковый id: %q", first.String())
	}
}

func TestParseUserID(t *testing.T) {
	// Arrange
	validV7 := uuid.Must(uuid.NewV7()).String()
	v4 := uuid.Must(uuid.NewRandom()).String()

	tests := []struct {
		name    string
		input   string
		wantErr error
	}{
		{name: "валидный uuid v7", input: validV7, wantErr: nil},
		{name: "пустая строка", input: "", wantErr: ErrUserIDEmpty},
		{name: "нулевой uuid", input: "00000000-0000-0000-0000-000000000000", wantErr: ErrUserIDEmpty},
		{name: "некорректный формат", input: "not-a-uuid", wantErr: ErrUserIDBadFormat},
		{name: "uuid не v7 (v4)", input: v4, wantErr: ErrUserIDNotV7},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			id, err := ParseUserID(tt.input)

			// Assert
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("ожидалась ошибка %v, получено %v", tt.wantErr, err)
				}
				if !id.IsZero() {
					t.Errorf("при ошибке ожидался нулевой UserID, получен %q", id.String())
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

func TestUserID_IsZero(t *testing.T) {
	// Arrange
	parsed, err := ParseUserID(uuid.Must(uuid.NewV7()).String())
	if err != nil {
		t.Fatalf("подготовка: %v", err)
	}

	tests := []struct {
		name string
		id   UserID
		want bool
	}{
		{name: "нулевое значение", id: UserID{}, want: true},
		{name: "распарсенный валидный", id: parsed, want: false},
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

func TestUserID_Equals(t *testing.T) {
	// Arrange
	idA := uuid.Must(uuid.NewV7()).String()
	idB := uuid.Must(uuid.NewV7()).String()

	a := mustParse(t, idA)
	aCopy := mustParse(t, idA)
	b := mustParse(t, idB)

	tests := []struct {
		name     string
		lhs, rhs UserID
		want     bool
	}{
		{name: "одинаковые значения", lhs: a, rhs: aCopy, want: true},
		{name: "разные значения", lhs: a, rhs: b, want: false},
		{name: "оба нулевые", lhs: UserID{}, rhs: UserID{}, want: true},
		{name: "нулевой и заполненный", lhs: UserID{}, rhs: a, want: false},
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

func mustParse(t *testing.T, value string) UserID {
	t.Helper()

	id, err := ParseUserID(value)
	if err != nil {
		t.Fatalf("подготовка UserID из %q: %v", value, err)
	}

	return id
}
