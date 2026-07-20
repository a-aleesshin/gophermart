package identity

import (
	"testing"

	"github.com/google/uuid"

	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

func TestNewAccount(t *testing.T) {
	// Arrange
	login := mustLogin(t, "vasya")
	hash := mustPasswordHash(t, "$argon2id$stub")

	// Act
	account, err := NewAccount(login, hash)

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if account.IsEmpty() {
		t.Error("новый аккаунт не должен быть пустым")
	}
	if account.ID().IsZero() {
		t.Error("NewAccount должен сгенерировать ID")
	}
	if _, err := valueobject.ParseUserID(account.ID().String()); err != nil {
		t.Errorf("сгенерированный ID невалиден: %v", err)
	}
	if !account.Login().Equals(login) {
		t.Errorf("Login() = %q, ожидалось %q", account.Login().String(), login.String())
	}
	if account.PasswordHash().String() != hash.String() {
		t.Errorf("PasswordHash() = %q, ожидалось %q", account.PasswordHash().String(), hash.String())
	}
}

func TestNewAccount_UniqueID(t *testing.T) {
	// Arrange
	login := mustLogin(t, "vasya")
	hash := mustPasswordHash(t, "$argon2id$stub")

	// Act
	first, err1 := NewAccount(login, hash)
	second, err2 := NewAccount(login, hash)

	// Assert
	if err1 != nil || err2 != nil {
		t.Fatalf("неожиданная ошибка: %v, %v", err1, err2)
	}
	if first.ID().Equals(second.ID()) {
		t.Errorf("два аккаунта получили одинаковый ID: %q", first.ID().String())
	}
}

func TestLoad(t *testing.T) {
	// Arrange
	id := mustUserID(t)
	login := mustLogin(t, "vasya")
	hash := mustPasswordHash(t, "$argon2id$stub")

	// Act
	account := Load(id, login, hash)

	// Assert — Load восстанавливает переданный ID, а не генерирует новый.
	if !account.ID().Equals(id) {
		t.Errorf("ID() = %q, ожидалось %q", account.ID().String(), id.String())
	}
	if !account.Login().Equals(login) {
		t.Errorf("Login() = %q, ожидалось %q", account.Login().String(), login.String())
	}
	if account.PasswordHash().String() != hash.String() {
		t.Errorf("PasswordHash() = %q, ожидалось %q", account.PasswordHash().String(), hash.String())
	}
	if account.IsEmpty() {
		t.Error("загруженный аккаунт не должен быть пустым")
	}
}

func TestAccount_IsEmpty(t *testing.T) {
	// Arrange
	id := mustUserID(t)
	login := mustLogin(t, "vasya")
	hash := mustPasswordHash(t, "$argon2id$stub")

	tests := []struct {
		name    string
		account Account
		want    bool
	}{
		{name: "нулевой account", account: Account{}, want: true},
		{name: "оба поля заполнены", account: Load(id, login, hash), want: false},
		{name: "нулевой login", account: Load(id, Login{}, hash), want: true},
		{name: "нулевой id", account: Load(valueobject.UserID{}, login, hash), want: true},
		{name: "нулевой только хеш", account: Load(id, login, PasswordHash{}), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			got := tt.account.IsEmpty()

			// Assert
			if got != tt.want {
				t.Errorf("IsEmpty() = %v, ожидалось %v", got, tt.want)
			}
		})
	}
}

func mustUserID(t *testing.T) valueobject.UserID {
	t.Helper()

	id, err := valueobject.ParseUserID(uuid.Must(uuid.NewV7()).String())
	if err != nil {
		t.Fatalf("подготовка UserID: %v", err)
	}

	return id
}

func mustPasswordHash(t *testing.T, encoded string) PasswordHash {
	t.Helper()

	hash, err := NewPasswordHash(encoded)
	if err != nil {
		t.Fatalf("подготовка PasswordHash из %q: %v", encoded, err)
	}

	return hash
}
