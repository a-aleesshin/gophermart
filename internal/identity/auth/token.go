package auth

import (
	"time"

	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

type AccessToken struct {
	iss    string
	aud    string
	iat    time.Time
	exp    time.Time
	userID valueobject.UserID
	token  string
}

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

func (a AccessToken) IsExpired(now time.Time) bool {
	return a.exp.Before(now)
}

func (a AccessToken) Issuer() string             { return a.iss }
func (a AccessToken) Audience() string           { return a.aud }
func (a AccessToken) IssuedAt() time.Time        { return a.iat }
func (a AccessToken) ExpiresAt() time.Time       { return a.exp }
func (a AccessToken) UserID() valueobject.UserID { return a.userID }
func (a AccessToken) Token() string              { return a.token }
