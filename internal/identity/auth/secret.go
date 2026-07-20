package auth

import (
	"crypto/sha256"
	"encoding/base64"
)

type SecretHasher struct{}

func NewSecretHasher() SecretHasher { return SecretHasher{} }

func (SecretHasher) Hash(secret string) (string, error) {
	sum := sha256.Sum256([]byte(secret))

	return base64.RawURLEncoding.EncodeToString(sum[:]), nil
}
