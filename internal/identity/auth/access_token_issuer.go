package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

// ErrAccessTokenInvalid — токен не прошёл проверку подписи, claims или срока.
var ErrAccessTokenInvalid = errors.New("невалидный access-токен")

// AccessTokenIssuer выпускает и проверяет access-токены (JWT, HS256).
type AccessTokenIssuer struct {
	secret   []byte
	issuer   string
	audience string
	ttl      time.Duration
	now      func() time.Time
}

// NewAccessTokenIssuer собирает издателя; nil вместо now заменяется time.Now.
func NewAccessTokenIssuer(
	secret []byte,
	issuer, audience string,
	ttl time.Duration,
	now func() time.Time,
) AccessTokenIssuer {
	if now == nil {
		now = time.Now
	}

	return AccessTokenIssuer{
		secret:   secret,
		issuer:   issuer,
		audience: audience,
		ttl:      ttl,
		now:      now,
	}
}

// Generate выпускает подписанный JWT для пользователя со сроком ttl.
func (i AccessTokenIssuer) Generate(userID valueobject.UserID) (AccessToken, error) {
	issuedAt := i.now()
	expiresAt := issuedAt.Add(i.ttl)

	claims := jwt.RegisteredClaims{
		Issuer:    i.issuer,
		Audience:  jwt.ClaimStrings{i.audience},
		Subject:   userID.String(),
		IssuedAt:  jwt.NewNumericDate(issuedAt),
		ExpiresAt: jwt.NewNumericDate(expiresAt),
	}

	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(i.secret)
	if err != nil {
		return AccessToken{}, fmt.Errorf("подпись access-токена: %w", err)
	}

	return NewAccessToken(i.issuer, i.audience, userID, issuedAt, expiresAt, signed), nil
}

// Verify разбирает и проверяет подпись, issuer, audience и срок.
func (i AccessTokenIssuer) Verify(raw string) (AccessToken, error) {
	claims := &jwt.RegisteredClaims{}

	_, err := jwt.ParseWithClaims(raw, claims,
		func(*jwt.Token) (any, error) { return i.secret, nil },
		// Явно фиксируем алгоритм: защита от alg-confusion и подмены на "none".
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(i.issuer),
		jwt.WithAudience(i.audience),
		jwt.WithExpirationRequired(),
		// Срок сверяем по тем же инжектнутым часам, что и при выпуске.
		jwt.WithTimeFunc(i.now),
	)
	if err != nil {
		return AccessToken{}, fmt.Errorf("%w: %v", ErrAccessTokenInvalid, err)
	}

	if claims.IssuedAt == nil || claims.ExpiresAt == nil {
		return AccessToken{}, fmt.Errorf("%w: отсутствует iat или exp", ErrAccessTokenInvalid)
	}

	userID, err := valueobject.ParseUserID(claims.Subject)
	if err != nil {
		return AccessToken{}, fmt.Errorf("%w: некорректный subject", ErrAccessTokenInvalid)
	}

	return NewAccessToken(i.issuer, i.audience, userID, claims.IssuedAt.Time, claims.ExpiresAt.Time, raw), nil
}
