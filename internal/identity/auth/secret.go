package auth

import (
	"crypto/sha256"
	"encoding/base64"
)

// SecretHasher хеширует секрет refresh-токена детерминированным SHA-256.
// Медленный KDF и соль не нужны: секрет — 256 бит из CSPRNG, перебор
// невозможен, а детерминированность — часть контракта сверки (ADR 0007).
type SecretHasher struct{}

// NewSecretHasher собирает хешер секретов.
func NewSecretHasher() SecretHasher { return SecretHasher{} }

// Hash возвращает base64url от SHA-256 секрета.
func (SecretHasher) Hash(secret string) (string, error) {
	sum := sha256.Sum256([]byte(secret))

	return base64.RawURLEncoding.EncodeToString(sum[:]), nil
}
