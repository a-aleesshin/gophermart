package auth_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/a-aleesshin/gophermart/internal/identity"
	"github.com/a-aleesshin/gophermart/internal/identity/auth"
)

func testParams() auth.Argon2idParams {
	return auth.Argon2idParams{
		Memory:      64,
		Iterations:  1,
		Parallelism: 1,
		SaltLength:  16,
		KeyLength:   32,
	}
}

func TestHasher_HashVerifyRoundTrip(t *testing.T) {
	// Arrange
	hasher := auth.NewHasher(testParams())

	// Act
	hash, err := hasher.Hash("secret123")

	// Assert
	if err != nil {
		t.Fatalf("Hash вернул ошибку: %v", err)
	}
	if hash.IsZero() {
		t.Fatal("хеш не должен быть пустым")
	}

	ok, err := hasher.Verify("secret123", hash)
	if err != nil {
		t.Fatalf("Verify вернул ошибку: %v", err)
	}
	if !ok {
		t.Error("верный пароль не прошёл проверку")
	}

	// Неверный пароль — это mismatch, а не ошибка.
	ok, err = hasher.Verify("wrongpass", hash)
	if err != nil {
		t.Fatalf("mismatch не должен давать ошибку: %v", err)
	}
	if ok {
		t.Error("неверный пароль прошёл проверку")
	}
}

func TestHasher_HashUsesRandomSalt(t *testing.T) {
	// Arrange
	hasher := auth.NewHasher(testParams())

	// Act
	first, err1 := hasher.Hash("secret123")
	second, err2 := hasher.Hash("secret123")

	// Assert
	if err1 != nil || err2 != nil {
		t.Fatalf("Hash вернул ошибку: %v, %v", err1, err2)
	}
	if first.String() == second.String() {
		t.Error("два хеша одного пароля совпали — соль не случайна")
	}
	if ok, _ := hasher.Verify("secret123", first); !ok {
		t.Error("первый хеш не прошёл проверку")
	}
	if ok, _ := hasher.Verify("secret123", second); !ok {
		t.Error("второй хеш не прошёл проверку")
	}
}

func TestHasher_HashFormat(t *testing.T) {
	// Arrange
	hasher := auth.NewHasher(testParams())

	// Act
	hash, err := hasher.Hash("secret123")
	if err != nil {
		t.Fatalf("Hash вернул ошибку: %v", err)
	}

	// Assert — PHC: $argon2id$v=19$m=64,t=1,p=1$<salt>$<key>
	parts := strings.Split(hash.String(), "$")
	if len(parts) != 6 {
		t.Fatalf("сегментов %d, ожидалось 6: %q", len(parts), hash.String())
	}
	if parts[1] != "argon2id" {
		t.Errorf("алгоритм = %q, ожидался argon2id", parts[1])
	}
	if parts[2] != "v=19" {
		t.Errorf("версия = %q, ожидалась v=19", parts[2])
	}
	if parts[3] != "m=64,t=1,p=1" {
		t.Errorf("параметры = %q, ожидались m=64,t=1,p=1", parts[3])
	}
}

func TestHasher_VerifyMalformed(t *testing.T) {
	// Arrange
	hasher := auth.NewHasher(testParams())

	tests := []struct {
		name    string
		encoded string
		wantErr error
	}{
		{name: "не PHC-строка", encoded: "notahash", wantErr: auth.ErrHashMalformed},
		{name: "мало сегментов", encoded: "$argon2id$v=19$m=64,t=1,p=1$c2FsdA", wantErr: auth.ErrHashMalformed},
		{name: "лишний сегмент", encoded: "$argon2id$v=19$m=64,t=1,p=1$c2FsdA$aGFzaA$extra", wantErr: auth.ErrHashMalformed},
		{name: "чужой алгоритм", encoded: "$argon2i$v=19$m=64,t=1,p=1$c2FsdA$aGFzaA", wantErr: auth.ErrHashAlgorithm},
		{name: "неподдерживаемая версия", encoded: "$argon2id$v=18$m=64,t=1,p=1$c2FsdA$aGFzaA", wantErr: auth.ErrHashVersion},
		{name: "битые параметры", encoded: "$argon2id$v=19$mem$c2FsdA$aGFzaA", wantErr: auth.ErrHashMalformed},
		{name: "битый base64 соли", encoded: "$argon2id$v=19$m=64,t=1,p=1$!!!$aGFzaA", wantErr: auth.ErrHashMalformed},
		{name: "битый base64 ключа", encoded: "$argon2id$v=19$m=64,t=1,p=1$c2FsdA$!!!", wantErr: auth.ErrHashMalformed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange — оборачиваем битую строку в непрозрачный VO.
			hash, err := identity.NewPasswordHash(tt.encoded)
			if err != nil {
				t.Fatalf("подготовка PasswordHash из %q: %v", tt.encoded, err)
			}

			// Act
			ok, err := hasher.Verify("secret123", hash)

			// Assert
			if ok {
				t.Error("битый хеш не должен проходить проверку")
			}
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ошибка = %v, ожидалась %v", err, tt.wantErr)
			}
		})
	}
}
