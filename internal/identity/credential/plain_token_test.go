package credential_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/a-aleesshin/gophermart/internal/identity/credential"
)

const testCredentialID = "0197f2c8-1f4b-7a10-9f3a-6b2d5c4e8a91"

func TestPlainTokenIssue(t *testing.T) {
	// Act
	token, err := credential.PlainTokenIssue(testCredentialID)

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if token.CredentialID() != testCredentialID {
		t.Errorf("CredentialID() = %q, ожидался %q", token.CredentialID(), testCredentialID)
	}
	// 32 байта в base64url без padding → 43 символа
	if len(token.Secret()) != 43 {
		t.Errorf("длина секрета %d, ожидалось 43: %q", len(token.Secret()), token.Secret())
	}
}

func TestPlainTokenIssue_SecretIsRandom(t *testing.T) {
	// Act
	first, err1 := credential.PlainTokenIssue(testCredentialID)
	second, err2 := credential.PlainTokenIssue(testCredentialID)

	// Assert
	if err1 != nil || err2 != nil {
		t.Fatalf("неожиданная ошибка: %v, %v", err1, err2)
	}
	if first.Secret() == second.Secret() {
		t.Error("два выпуска дали одинаковый секрет — генератор не случаен")
	}
}

func TestPlainTokenIssue_EmptyID(t *testing.T) {
	// Act
	token, err := credential.PlainTokenIssue("")

	// Assert
	if !errors.Is(err, credential.ErrEmptyParts) {
		t.Fatalf("ошибка = %v, ожидалась ErrEmptyParts", err)
	}
	if token.CredentialID() != "" || token.Secret() != "" {
		t.Error("при ошибке ожидался нулевой токен")
	}
}

func TestPlainTokenFromParts(t *testing.T) {
	tests := []struct {
		name         string
		credentialID string
		secret       string
		wantErr      error
	}{
		{name: "валидные части", credentialID: testCredentialID, secret: "the-secret"},
		{name: "пустой id", credentialID: "", secret: "the-secret", wantErr: credential.ErrEmptyParts},
		{name: "пустой секрет", credentialID: testCredentialID, secret: "", wantErr: credential.ErrEmptyParts},
		{name: "обе части пустые", credentialID: "", secret: "", wantErr: credential.ErrEmptyParts},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			token, err := credential.PlainTokenFromParts(tt.credentialID, tt.secret)

			// Assert
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("ошибка = %v, ожидалась %v", err, tt.wantErr)
				}

				return
			}

			if err != nil {
				t.Fatalf("неожиданная ошибка: %v", err)
			}
			if token.CredentialID() != tt.credentialID || token.Secret() != tt.secret {
				t.Errorf("части = %q/%q, ожидались %q/%q",
					token.CredentialID(), token.Secret(), tt.credentialID, tt.secret)
			}
		})
	}
}

func TestPlainTokenParse(t *testing.T) {
	tests := []struct {
		name       string
		raw        string
		wantID     string
		wantSecret string
		wantErr    error
	}{
		{
			name:       "с префиксом",
			raw:        credential.Prefix + "abc.the-secret",
			wantID:     "abc",
			wantSecret: "the-secret",
		},
		{
			name:       "без префикса — тоже принимается",
			raw:        "abc.the-secret",
			wantID:     "abc",
			wantSecret: "the-secret",
		},
		{
			name:       "пробелы по краям обрезаются",
			raw:        "  " + credential.Prefix + "abc.the-secret  ",
			wantID:     "abc",
			wantSecret: "the-secret",
		},
		{
			name:       "точка внутри секрета — режем по первой",
			raw:        credential.Prefix + "abc.sec.ret",
			wantID:     "abc",
			wantSecret: "sec.ret",
		},

		{name: "нет разделителя", raw: credential.Prefix + "abcsecret", wantErr: credential.ErrMalformedToken},
		{name: "пустой id", raw: credential.Prefix + ".the-secret", wantErr: credential.ErrMalformedToken},
		{name: "пустой секрет", raw: credential.Prefix + "abc.", wantErr: credential.ErrMalformedToken},
		{name: "пустая строка", raw: "", wantErr: credential.ErrMalformedToken},
		{name: "только префикс", raw: credential.Prefix, wantErr: credential.ErrMalformedToken},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			token, err := credential.PlainTokenParse(tt.raw)

			// Assert
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("ошибка = %v, ожидалась %v", err, tt.wantErr)
				}

				return
			}

			if err != nil {
				t.Fatalf("неожиданная ошибка: %v", err)
			}
			if token.CredentialID() != tt.wantID {
				t.Errorf("CredentialID() = %q, ожидался %q", token.CredentialID(), tt.wantID)
			}
			if token.Secret() != tt.wantSecret {
				t.Errorf("Secret() = %q, ожидался %q", token.Secret(), tt.wantSecret)
			}
		})
	}
}

// Round-trip — рабочий цикл: IssueSession делает Reveal(), ConsumeRefresh — Parse().
func TestPlainToken_RevealParseRoundTrip(t *testing.T) {
	// Arrange
	issued, err := credential.PlainTokenIssue(testCredentialID)
	if err != nil {
		t.Fatalf("подготовка: %v", err)
	}

	// Act
	parsed, err := credential.PlainTokenParse(issued.Reveal())

	// Assert
	if err != nil {
		t.Fatalf("выпущенный токен не разбирается: %v", err)
	}
	if parsed.CredentialID() != issued.CredentialID() {
		t.Errorf("CredentialID после round-trip = %q, ожидался %q", parsed.CredentialID(), issued.CredentialID())
	}
	if parsed.Secret() != issued.Secret() {
		t.Errorf("Secret после round-trip = %q, ожидался %q", parsed.Secret(), issued.Secret())
	}
}

// Главный тест безопасности: секрет не должен утечь ни через String(), ни через
// LogValue(), ни через форматирование — только через явный Reveal().
func TestPlainToken_SecretDoesNotLeak(t *testing.T) {
	// Arrange
	const secret = "super-secret-value"
	token, err := credential.PlainTokenFromParts(testCredentialID, secret)
	if err != nil {
		t.Fatalf("подготовка: %v", err)
	}

	renderings := map[string]string{
		"String()":    token.String(),
		"LogValue()":  token.LogValue().String(),
		"fmt %v":      fmt.Sprintf("%v", token),
		"fmt %s":      fmt.Sprintf("%s", token),
		"fmt %+v":     fmt.Sprintf("%+v", token),
		"внутри слайса": fmt.Sprintf("%v", []credential.PlainToken{token}),
	}

	// Assert
	for name, rendered := range renderings {
		if strings.Contains(rendered, secret) {
			t.Errorf("%s раскрывает секрет: %q", name, rendered)
		}
		if !strings.Contains(rendered, "[REDACTED]") {
			t.Errorf("%s не содержит [REDACTED]: %q", name, rendered)
		}
		if !strings.Contains(rendered, testCredentialID) {
			t.Errorf("%s потерял credentialID: %q", name, rendered)
		}
	}

	// Reveal — единственное место, где секрет виден.
	revealed := token.Reveal()
	if !strings.Contains(revealed, secret) {
		t.Errorf("Reveal() не содержит секрет: %q", revealed)
	}
	if !strings.HasPrefix(revealed, credential.Prefix) {
		t.Errorf("Reveal() без префикса %q: %q", credential.Prefix, revealed)
	}
}
