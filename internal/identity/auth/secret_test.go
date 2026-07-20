package auth_test

import (
	"crypto/sha256"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/a-aleesshin/gophermart/internal/identity/auth"
	"github.com/a-aleesshin/gophermart/internal/identity/usecase"
)

var _ usecase.TokenHasher = auth.SecretHasher{}

func TestSecretHasher_Deterministic(t *testing.T) {
	// Arrange
	hasher := auth.NewSecretHasher()
	const secret = "high-entropy-secret"

	// Act
	first, err1 := hasher.Hash(secret)
	second, err2 := hasher.Hash(secret)

	// Assert
	if err1 != nil || err2 != nil {
		t.Fatalf("неожиданная ошибка: %v, %v", err1, err2)
	}
	if first != second {
		t.Errorf("хеш недетерминирован: %q != %q", first, second)
	}
}

func TestSecretHasher_DifferentInputs(t *testing.T) {
	// Arrange
	hasher := auth.NewSecretHasher()

	tests := []struct {
		name string
		a, b string
	}{
		{name: "разные строки", a: "secret-one", b: "secret-two"},
		{name: "отличие в одном символе", a: "secret", b: "secreu"},
		{name: "регистр значим", a: "Secret", b: "secret"},
		{name: "пустая против непустой", a: "", b: "x"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			hashA, errA := hasher.Hash(tt.a)
			hashB, errB := hasher.Hash(tt.b)

			// Assert
			if errA != nil || errB != nil {
				t.Fatalf("неожиданная ошибка: %v, %v", errA, errB)
			}
			if hashA == hashB {
				t.Errorf("разные входы (%q, %q) дали одинаковый хеш %q", tt.a, tt.b, hashA)
			}
		})
	}
}

func TestSecretHasher_Format(t *testing.T) {
	// Arrange
	hasher := auth.NewSecretHasher()

	// Act
	hash, err := hasher.Hash("any-secret")

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	// base64url без padding от 32 байт SHA-256 → ровно 43 символа
	if len(hash) != 43 {
		t.Errorf("длина хеша %d, ожидалось 43: %q", len(hash), hash)
	}
	// URL-safe алфавит: ни '+', ни '/', ни padding '='
	if strings.ContainsAny(hash, "+/=") {
		t.Errorf("хеш не URL-safe или содержит padding: %q", hash)
	}

	raw, err := base64.RawURLEncoding.DecodeString(hash)
	if err != nil {
		t.Fatalf("хеш не декодируется как base64url: %v", err)
	}
	if len(raw) != sha256.Size {
		t.Errorf("декодировано %d байт, ожидалось %d", len(raw), sha256.Size)
	}
}

func TestSecretHasher_KnownVector(t *testing.T) {
	// Arrange — SHA-256("") в base64url без padding.
	const wantEmptyHash = "47DEQpj8HBSa-_TImW-5JCeuQeRkm5NMpJWZG3hSuFU"

	// Act
	got, err := auth.NewSecretHasher().Hash("")

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if got != wantEmptyHash {
		t.Errorf("Hash(%q) = %q, ожидалось %q", "", got, wantEmptyHash)
	}
}
