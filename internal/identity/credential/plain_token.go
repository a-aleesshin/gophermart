package credential

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"log/slog"
	"strings"
)

const (
	Prefix = "gfid_"

	separator   = "."
	secretBytes = 32
)

var (
	ErrEmptyParts     = errors.New("credential: credentialID and secret must not be empty")
	ErrMalformedToken = errors.New("credential: malformed token")
)

type PlainToken struct {
	credentialID string
	secret       string
}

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

func PlainTokenFromParts(credentialID, secret string) (PlainToken, error) {
	if credentialID == "" || secret == "" {
		return PlainToken{}, ErrEmptyParts
	}
	return PlainToken{credentialID, secret}, nil
}

func PlainTokenParse(raw string) (PlainToken, error) {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, Prefix)

	credentialID, secret, found := strings.Cut(raw, separator)
	if !found || credentialID == "" || secret == "" {
		return PlainToken{}, ErrMalformedToken
	}
	return PlainToken{credentialID, secret}, nil
}

func (t PlainToken) CredentialID() string { return t.credentialID }

func (t PlainToken) Secret() string { return t.secret }

func (t PlainToken) Reveal() string {
	return Prefix + t.credentialID + separator + t.secret
}

func (t PlainToken) String() string {
	return Prefix + t.credentialID + separator + "[REDACTED]"
}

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
