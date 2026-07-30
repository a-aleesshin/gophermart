package rest

import (
	"net/http"
	"strings"

	"github.com/a-aleesshin/gophermart/internal/identity/auth"
	"github.com/a-aleesshin/gophermart/internal/platform/httpserver"
)

// accessTokenVerifier — порт проверки access-токена.
type accessTokenVerifier interface {
	Verify(token string) (auth.AccessToken, error)
}

// Authenticator проверяет Bearer-токен и кладёт UserID в контекст запроса.
func Authenticator(verifier accessTokenVerifier) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw, ok := bearerToken(r)
			if !ok {
				writeStatusError(w, http.StatusUnauthorized)

				return
			}

			token, err := verifier.Verify(raw)
			if err != nil {
				writeStatusError(w, http.StatusUnauthorized)

				return
			}

			// Носитель актора живёт в platform, чтобы order и balance могли его
			// прочитать, не импортируя identity.
			next.ServeHTTP(w, r.WithContext(httpserver.WithUserID(r.Context(), token.UserID())))
		})
	}
}

func bearerToken(r *http.Request) (string, bool) {
	header := r.Header.Get("Authorization")
	if header == "" {
		return "", false
	}

	const prefix = "bearer "
	if len(header) <= len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return "", false
	}

	token := strings.TrimSpace(header[len(prefix):])

	return token, token != ""
}
