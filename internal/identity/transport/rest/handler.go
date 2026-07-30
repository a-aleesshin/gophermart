// Package rest — inbound-адаптер identity: HTTP-хендлеры регистрации, входа
// и ротации токенов плюс middleware аутентификации по Bearer-токену.
package rest

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/a-aleesshin/gophermart/internal/identity/orchestration"
)

type registerExecutor interface {
	Execute(ctx context.Context, command orchestration.RegisterCommand) (orchestration.RegisterResult, error)
}

type loginExecutor interface {
	Execute(ctx context.Context, command orchestration.LoginCommand) (orchestration.LoginResult, error)
}

type refreshExecutor interface {
	Execute(ctx context.Context, command orchestration.RefreshCommand) (orchestration.RefreshResult, error)
}

// CookieConfig — параметры cookie с refresh-токеном.
type CookieConfig struct {
	Name     string
	Path     string
	Secure   bool
	SameSite http.SameSite
	TTL      time.Duration
}

// DefaultCookieConfig — HttpOnly; Secure; SameSite=Lax cookie с областью
// /api/user и заданным сроком жизни.
func DefaultCookieConfig(ttl time.Duration) CookieConfig {
	return CookieConfig{
		Name:     "refresh_token",
		Path:     "/api/user",
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		TTL:      ttl,
	}
}

// Handler — HTTP-хендлеры identity.
type Handler struct {
	register registerExecutor
	login    loginExecutor
	refresh  refreshExecutor
	cookie   CookieConfig
}

// NewHandler собирает хендлер поверх процессов регистрации, входа и ротации.
func NewHandler(
	register registerExecutor,
	login loginExecutor,
	refresh refreshExecutor,
	cookie CookieConfig,
) Handler {
	return Handler{register: register, login: login, refresh: refresh, cookie: cookie}
}

// Routes регистрирует публичные маршруты identity (без аутентификации).
func (h Handler) Routes(r chi.Router) {
	r.Post("/api/user/register", h.Register)
	r.Post("/api/user/login", h.Login)
	r.Post("/api/user/refresh", h.Refresh)
}

// Register — POST /api/user/register.
func (h Handler) Register(w http.ResponseWriter, r *http.Request) {
	login, password, err := decodeCredentials(r)
	if err != nil {
		writeError(w, err)

		return
	}

	result, err := h.register.Execute(r.Context(), orchestration.RegisterCommand{
		Login:    login,
		Password: password,
	})
	if err != nil {
		writeError(w, err)

		return
	}

	h.setRefreshCookie(w, result.RefreshToken)
	writeTokens(w, result.AccessToken)
}

// Login — POST /api/user/login.
func (h Handler) Login(w http.ResponseWriter, r *http.Request) {
	login, password, err := decodeCredentials(r)
	if err != nil {
		writeError(w, err)

		return
	}

	result, err := h.login.Execute(r.Context(), orchestration.LoginCommand{
		Login:    login,
		Password: password,
	})
	if err != nil {
		writeError(w, err)

		return
	}

	h.setRefreshCookie(w, result.RefreshToken)
	writeTokens(w, result.AccessToken)
}

// Refresh — POST /api/user/refresh.
func (h Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(h.cookie.Name)

	if err != nil {
		writeStatusError(w, http.StatusUnauthorized)

		return
	}

	result, err := h.refresh.Execute(r.Context(), orchestration.RefreshCommand{
		RefreshToken: cookie.Value,
	})

	if err != nil {
		h.clearRefreshCookie(w)
		writeError(w, err)

		return
	}

	h.setRefreshCookie(w, result.RefreshToken)
	writeTokens(w, result.AccessToken)
}

func (h Handler) setRefreshCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     h.cookie.Name,
		Value:    token,
		Path:     h.cookie.Path,
		HttpOnly: true,
		Secure:   h.cookie.Secure,
		SameSite: h.cookie.SameSite,
		Expires:  time.Now().Add(h.cookie.TTL),
	})
}

func (h Handler) clearRefreshCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     h.cookie.Name,
		Value:    "",
		Path:     h.cookie.Path,
		HttpOnly: true,
		Secure:   h.cookie.Secure,
		SameSite: h.cookie.SameSite,
		MaxAge:   -1,
	})
}
