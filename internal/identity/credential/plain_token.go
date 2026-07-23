// Package credential — формат refresh-токена: непрозрачная строка
// gfid_<credentialID>.<secret>, где секрет показывается клиенту один раз
// и нигде не логируется.
package credential

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"log/slog"
	"strings"
)

// Константы формата токена.
const (
	// Prefix — префикс полного токена, по нему токен опознаётся в логах и трафике.
	Prefix = "gfid_"

	separator   = "."
	secretBytes = 32
)

// Ошибки сборки и разбора токена.
var (
	ErrEmptyParts     = errors.New("credential: credentialID and secret must not be empty")
	ErrMalformedToken = errors.New("credential: malformed token")
)

// PlainToken — refresh-токен в открытом виде: идентификатор сессии плюс секрет.
type PlainToken struct {
	credentialID string
	secret       string
}

// PlainTokenIssue выпускает токен с новым случайным секретом (32 байта CSPRNG).
func PlainTokenIssue(credentialID string) (PlainToken, error) {
	if credentialID == "" {
		return PlainToken{}, ErrEmptyParts
	}
	secret, err := randomSecret()
	if err != nil {
		return PlainToken{}, err
	}
	return PlainToken{credentialID, secret}, nil
}

// PlainTokenFromParts собирает токен из готовых частей.
func PlainTokenFromParts(credentialID, secret string) (PlainToken, error) {
	if credentialID == "" || secret == "" {
		return PlainToken{}, ErrEmptyParts
	}
	return PlainToken{credentialID, secret}, nil
}

// PlainTokenParse разбирает предъявленный клиентом токен.
// Возвращает ErrMalformedToken, если строка не соответствует формату.
func PlainTokenParse(raw string) (PlainToken, error) {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, Prefix)

	credentialID, secret, found := strings.Cut(raw, separator)
	if !found || credentialID == "" || secret == "" {
		return PlainToken{}, ErrMalformedToken
	}
	return PlainToken{credentialID, secret}, nil
}

// CredentialID возвращает идентификатор сессии.
func (t PlainToken) CredentialID() string { return t.credentialID }

// Secret возвращает секрет в открытом виде.
func (t PlainToken) Secret() string { return t.secret }

// Reveal — единственный способ получить полный токен для передачи клиенту.
func (t PlainToken) Reveal() string {
	return Prefix + t.credentialID + separator + t.secret
}

// String подменяет секрет на [REDACTED] — случайный вывод его не раскрывает.
func (t PlainToken) String() string {
	return Prefix + t.credentialID + separator + "[REDACTED]"
}

// LogValue отдаёт в slog редактированное представление без секрета.
func (t PlainToken) LogValue() slog.Value {
	return slog.StringValue(t.String())
}

func randomSecret() (string, error) {
	buf := make([]byte, secretBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(buf), nil
}
