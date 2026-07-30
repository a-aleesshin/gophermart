// Package auth — криптографические примитивы identity: выпуск и проверка
// JWT access-токенов, argon2id-хеширование паролей и SHA-256-хеширование
// секретов refresh-токенов.
package auth

import (
	"time"

	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

// AccessToken — проверенный access-токен вместе с разобранными claims.
type AccessToken struct {
	iss    string
	aud    string
	iat    time.Time
	exp    time.Time
	userID valueobject.UserID
	token  string
}

// NewAccessToken собирает access-токен из готовых claims и подписанной строки.
func NewAccessToken(iss, aud string, userID valueobject.UserID, iat, exp time.Time, token string) AccessToken {
	return AccessToken{
		iss:    iss,
		aud:    aud,
		iat:    iat,
		exp:    exp,
		userID: userID,
		token:  token,
	}
}

// IsExpired сообщает, что срок действия токена истёк.
func (a AccessToken) IsExpired(now time.Time) bool {
	return a.exp.Before(now)
}

// Issuer возвращает издателя токена (iss).
func (a AccessToken) Issuer() string { return a.iss }

// Audience возвращает аудиторию токена (aud).
func (a AccessToken) Audience() string { return a.aud }

// IssuedAt возвращает время выпуска (iat).
func (a AccessToken) IssuedAt() time.Time { return a.iat }

// ExpiresAt возвращает срок действия (exp).
func (a AccessToken) ExpiresAt() time.Time { return a.exp }

// UserID возвращает пользователя из subject-claim.
func (a AccessToken) UserID() valueobject.UserID { return a.userID }

// Token возвращает подписанную строку JWT.
func (a AccessToken) Token() string { return a.token }
