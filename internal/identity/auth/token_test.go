package auth_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/a-aleesshin/gophermart/internal/identity/auth"
	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

func TestNewAccessToken(t *testing.T) {
	// Arrange
	userID := mustUserID(t)
	iat := time.Now()
	exp := iat.Add(15 * time.Minute)

	// Act
	token := auth.NewAccessToken("gophermart", "gophermart-clients", userID, iat, exp, "signed.jwt.string")

	// Assert
	if token.Issuer() != "gophermart" {
		t.Errorf("Issuer() = %q, ожидался %q", token.Issuer(), "gophermart")
	}
	if token.Audience() != "gophermart-clients" {
		t.Errorf("Audience() = %q, ожидался %q", token.Audience(), "gophermart-clients")
	}
	if !token.IssuedAt().Equal(iat) {
		t.Errorf("IssuedAt() = %v, ожидалось %v", token.IssuedAt(), iat)
	}
	if !token.ExpiresAt().Equal(exp) {
		t.Errorf("ExpiresAt() = %v, ожидалось %v", token.ExpiresAt(), exp)
	}
	if !token.UserID().Equals(userID) {
		t.Errorf("UserID() = %q, ожидался %q", token.UserID().String(), userID.String())
	}
	if token.Token() != "signed.jwt.string" {
		t.Errorf("Token() = %q, ожидался %q", token.Token(), "signed.jwt.string")
	}
}

func TestAccessToken_IsExpired(t *testing.T) {
	// Arrange
	userID := mustUserID(t)
	now := time.Now()
	iat := now.Add(-time.Hour)

	tests := []struct {
		name string
		exp  time.Time
		want bool
	}{
		{name: "истёк в прошлом", exp: now.Add(-time.Minute), want: true},
		{name: "валиден в будущем", exp: now.Add(time.Minute), want: false},
		{name: "ровно now — ещё не истёк", exp: now, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			token := auth.NewAccessToken("gophermart", "gophermart-clients", userID, iat, tt.exp, "signed.jwt.string")

			// Act
			got := token.IsExpired(now)

			// Assert
			if got != tt.want {
				t.Errorf("IsExpired() = %v, ожидалось %v", got, tt.want)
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
