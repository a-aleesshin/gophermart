package auth_test

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/a-aleesshin/gophermart/internal/identity/auth"
	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

const (
	testIssuer   = "gophermart"
	testAudience = "gophermart-clients"
	testTTL      = 15 * time.Minute
)

var testSecret = []byte("super-secret-key-for-tests")

func fixedAt(at time.Time) func() time.Time {
	return func() time.Time { return at }
}

func TestAccessTokenIssuer_GenerateVerifyRoundTrip(t *testing.T) {
	// Arrange
	fixed := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)
	userID := mustUserID(t)
	issuer := auth.NewAccessTokenIssuer(testSecret, testIssuer, testAudience, testTTL, fixedAt(fixed))

	// Act
	token, err := issuer.Generate(userID)

	// Assert — выпущенный токен
	if err != nil {
		t.Fatalf("Generate вернул ошибку: %v", err)
	}
	if token.Token() == "" {
		t.Fatal("подписанный токен пустой")
	}
	if token.Issuer() != testIssuer {
		t.Errorf("Issuer() = %q, ожидался %q", token.Issuer(), testIssuer)
	}
	if token.Audience() != testAudience {
		t.Errorf("Audience() = %q, ожидался %q", token.Audience(), testAudience)
	}
	if !token.UserID().Equals(userID) {
		t.Errorf("UserID() = %q, ожидался %q", token.UserID().String(), userID.String())
	}
	if !token.IssuedAt().Equal(fixed) {
		t.Errorf("IssuedAt() = %v, ожидалось %v", token.IssuedAt(), fixed)
	}
	if !token.ExpiresAt().Equal(fixed.Add(testTTL)) {
		t.Errorf("ExpiresAt() = %v, ожидалось %v", token.ExpiresAt(), fixed.Add(testTTL))
	}

	// Act — разбор обратно
	verified, err := issuer.Verify(token.Token())

	// Assert — round-trip
	if err != nil {
		t.Fatalf("Verify вернул ошибку: %v", err)
	}
	if !verified.UserID().Equals(userID) {
		t.Errorf("после Verify UserID = %q, ожидался %q", verified.UserID().String(), userID.String())
	}
	if verified.Issuer() != testIssuer || verified.Audience() != testAudience {
		t.Errorf("после Verify iss/aud = %q/%q", verified.Issuer(), verified.Audience())
	}
	if !verified.IssuedAt().Equal(fixed) {
		t.Errorf("после Verify IssuedAt = %v, ожидалось %v", verified.IssuedAt(), fixed)
	}
	if !verified.ExpiresAt().Equal(fixed.Add(testTTL)) {
		t.Errorf("после Verify ExpiresAt = %v, ожидалось %v", verified.ExpiresAt(), fixed.Add(testTTL))
	}
	if verified.Token() != token.Token() {
		t.Error("после Verify сырой токен не совпал с исходным")
	}
}

func TestAccessTokenIssuer_Verify_Errors(t *testing.T) {
	// Arrange
	fixed := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)

	generate := func(t *testing.T) (string, valueobject.UserID) {
		t.Helper()

		userID := mustUserID(t)
		issuer := auth.NewAccessTokenIssuer(testSecret, testIssuer, testAudience, testTTL, fixedAt(fixed))

		token, err := issuer.Generate(userID)
		if err != nil {
			t.Fatalf("подготовка токена: %v", err)
		}

		return token.Token(), userID
	}

	tests := []struct {
		name  string
		setup func(t *testing.T) (token string, verifier auth.AccessTokenIssuer)
	}{
		{
			name: "чужой секрет",
			setup: func(t *testing.T) (string, auth.AccessTokenIssuer) {
				token, _ := generate(t)
				return token, auth.NewAccessTokenIssuer([]byte("another-secret"), testIssuer, testAudience, testTTL, fixedAt(fixed))
			},
		},
		{
			name: "протухший",
			setup: func(t *testing.T) (string, auth.AccessTokenIssuer) {
				token, _ := generate(t)
				// часы верификатора ушли за пределы TTL
				later := fixed.Add(testTTL + time.Minute)
				return token, auth.NewAccessTokenIssuer(testSecret, testIssuer, testAudience, testTTL, fixedAt(later))
			},
		},
		{
			name: "чужой issuer",
			setup: func(t *testing.T) (string, auth.AccessTokenIssuer) {
				token, _ := generate(t)
				return token, auth.NewAccessTokenIssuer(testSecret, "other-service", testAudience, testTTL, fixedAt(fixed))
			},
		},
		{
			name: "чужая audience",
			setup: func(t *testing.T) (string, auth.AccessTokenIssuer) {
				token, _ := generate(t)
				return token, auth.NewAccessTokenIssuer(testSecret, testIssuer, "other-clients", testTTL, fixedAt(fixed))
			},
		},
		{
			name: "мусор вместо токена",
			setup: func(t *testing.T) (string, auth.AccessTokenIssuer) {
				return "not-a-jwt", auth.NewAccessTokenIssuer(testSecret, testIssuer, testAudience, testTTL, fixedAt(fixed))
			},
		},
		{
			name: "подмена alg на none",
			setup: func(t *testing.T) (string, auth.AccessTokenIssuer) {
				userID := mustUserID(t)
				return craftNoneToken(t, userID, fixed),
					auth.NewAccessTokenIssuer(testSecret, testIssuer, testAudience, testTTL, fixedAt(fixed))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			token, verifier := tt.setup(t)

			// Act
			result, err := verifier.Verify(token)

			// Assert
			if !errors.Is(err, auth.ErrAccessTokenInvalid) {
				t.Fatalf("ошибка = %v, ожидалась ErrAccessTokenInvalid", err)
			}
			if !result.UserID().IsZero() {
				t.Errorf("при ошибке ожидался нулевой токен, получен UserID %q", result.UserID().String())
			}
		})
	}
}

func craftNoneToken(t *testing.T, userID valueobject.UserID, now time.Time) string {
	t.Helper()

	encode := func(v any) string {
		raw, err := json.Marshal(v)
		if err != nil {
			t.Fatalf("сериализация части токена: %v", err)
		}

		return base64.RawURLEncoding.EncodeToString(raw)
	}

	header := encode(map[string]string{"alg": "none", "typ": "JWT"})
	payload := encode(map[string]any{
		"iss": testIssuer,
		"aud": testAudience,
		"sub": userID.String(),
		"iat": now.Unix(),
		"exp": now.Add(testTTL).Unix(),
	})

	return header + "." + payload + "."
}
