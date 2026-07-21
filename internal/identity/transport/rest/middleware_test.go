package rest_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/a-aleesshin/gophermart/internal/identity/auth"
	"github.com/a-aleesshin/gophermart/internal/identity/transport/rest"
	"github.com/a-aleesshin/gophermart/internal/platform/httpserver"
	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

type stubVerifier struct {
	token  auth.AccessToken
	err    error
	calls  int
	gotRaw string
}

func (s *stubVerifier) Verify(raw string) (auth.AccessToken, error) {
	s.calls++
	s.gotRaw = raw

	return s.token, s.err
}

func mustUserID(t *testing.T) valueobject.UserID {
	t.Helper()

	id, err := valueobject.NewUserID()
	if err != nil {
		t.Fatalf("подготовка UserID: %v", err)
	}

	return id
}

func TestAuthenticator_ValidToken(t *testing.T) {
	// Arrange
	userID := mustUserID(t)
	now := time.Now()
	verifier := &stubVerifier{
		token: auth.NewAccessToken("gophermart", "clients", userID, now, now.Add(time.Minute), "access.jwt"),
	}

	var (
		nextCalled bool
		gotUserID  valueobject.UserID
		gotOK      bool
	)

	next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		nextCalled = true
		gotUserID, gotOK = httpserver.UserIDFrom(r.Context())
	})

	request := httptest.NewRequest(http.MethodGet, "/api/user/orders", nil)
	request.Header.Set("Authorization", "Bearer access.jwt")
	recorder := httptest.NewRecorder()

	// Act
	rest.Authenticator(verifier)(next).ServeHTTP(recorder, request)

	// Assert
	if !nextCalled {
		t.Fatal("следующий обработчик не вызван")
	}
	if recorder.Code != http.StatusOK {
		t.Errorf("статус = %d, ожидался 200", recorder.Code)
	}
	if verifier.gotRaw != "access.jwt" {
		t.Errorf("верификатор получил %q, ожидался %q", verifier.gotRaw, "access.jwt")
	}
	if !gotOK {
		t.Fatal("UserIDFrom не нашёл пользователя в контексте")
	}
	if !gotUserID.Equals(userID) {
		t.Errorf("UserID = %q, ожидался %q", gotUserID.String(), userID.String())
	}
}

func TestAuthenticator_Rejects(t *testing.T) {
	tests := []struct {
		name         string
		header       string
		verifierErr  error
		wantVerified bool // дошло ли дело до проверки токена
	}{
		{name: "нет заголовка", header: ""},
		{name: "чужая схема", header: "Basic dXNlcjpwYXNz"},
		{name: "только схема без токена", header: "Bearer "},
		{name: "невалидный токен", header: "Bearer bad.jwt", verifierErr: auth.ErrAccessTokenInvalid, wantVerified: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			verifier := &stubVerifier{err: tt.verifierErr}

			nextCalled := false
			next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { nextCalled = true })

			request := httptest.NewRequest(http.MethodGet, "/api/user/orders", nil)
			if tt.header != "" {
				request.Header.Set("Authorization", tt.header)
			}
			recorder := httptest.NewRecorder()

			// Act
			rest.Authenticator(verifier)(next).ServeHTTP(recorder, request)

			// Assert
			if recorder.Code != http.StatusUnauthorized {
				t.Fatalf("статус = %d, ожидался 401", recorder.Code)
			}
			if nextCalled {
				t.Error("защищённый обработчик не должен вызываться")
			}
			if got := recorder.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, ожидался application/json", got)
			}
			if decodeError(t, recorder) == "" {
				t.Error("ожидалось непустое поле error")
			}
			if gotVerified := verifier.calls > 0; gotVerified != tt.wantVerified {
				t.Errorf("вызов верификатора = %v, ожидалось %v", gotVerified, tt.wantVerified)
			}
		})
	}
}

func TestAuthenticator_SchemeIsCaseInsensitive(t *testing.T) {
	// Arrange
	userID := mustUserID(t)
	now := time.Now()
	verifier := &stubVerifier{
		token: auth.NewAccessToken("gophermart", "clients", userID, now, now.Add(time.Minute), "access.jwt"),
	}

	nextCalled := false
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { nextCalled = true })

	request := httptest.NewRequest(http.MethodGet, "/api/user/orders", nil)
	request.Header.Set("Authorization", "bEaReR access.jwt")
	recorder := httptest.NewRecorder()

	// Act
	rest.Authenticator(verifier)(next).ServeHTTP(recorder, request)

	// Assert
	if !nextCalled {
		t.Fatalf("следующий обработчик не вызван, статус = %d", recorder.Code)
	}
	if verifier.gotRaw != "access.jwt" {
		t.Errorf("верификатор получил %q", verifier.gotRaw)
	}
}

func TestUserIDFrom_Missing(t *testing.T) {
	// Act
	userID, ok := httpserver.UserIDFrom(httptest.NewRequest(http.MethodGet, "/", nil).Context())

	// Assert
	if ok {
		t.Error("ожидалось ok=false для контекста без пользователя")
	}
	if !userID.IsZero() {
		t.Errorf("ожидался нулевой UserID, получен %q", userID.String())
	}
}
