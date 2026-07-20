package rest

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/a-aleesshin/gophermart/internal/identity"
)

var errBadRequest = errors.New("некорректный запрос")

type credentialsRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type tokensResponse struct {
	AccessToken string `json:"access_token"`
}

// decodeCredentials разбирает и валидирует пару логин/пароль.
func decodeCredentials(r *http.Request) (identity.Login, string, error) {
	var request credentialsRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		return identity.Login{}, "", fmt.Errorf("%w: тело не разобрано: %v", errBadRequest, err)
	}

	login, err := identity.NewLogin(request.Login)
	if err != nil {
		return identity.Login{}, "", fmt.Errorf("%w: %v", errBadRequest, err)
	}

	if request.Password == "" {
		return identity.Login{}, "", fmt.Errorf("%w: пустой пароль", errBadRequest)
	}

	return login, request.Password, nil
}

// statusFor переводит доменные ошибки в HTTP-коды.
func statusFor(err error) int {
	switch {
	case errors.Is(err, errBadRequest):
		return http.StatusBadRequest

	case errors.Is(err, identity.ErrLoginTaken):
		return http.StatusConflict

	case errors.Is(err, identity.ErrInvalidCredentials),
		errors.Is(err, identity.ErrInvalidRefresh),
		errors.Is(err, identity.ErrRefreshReused):
		return http.StatusUnauthorized

	default:
		return http.StatusInternalServerError
	}
}

type errorResponse struct {
	Error string `json:"error"`
}

// writeError отдаёт ошибку в JSON; статус выводится из самой ошибки.
//
// Для 4xx сообщение доменное — клиенту полезно знать, что именно не так
// («логин слишком короткий»). Для 5xx отдаётся только стандартный текст
// статуса: внутренности (SQL, стектрейсы, адреса) наружу не утекают.
func writeError(w http.ResponseWriter, err error) {
	status := statusFor(err)

	message := http.StatusText(status)
	if status < http.StatusInternalServerError && err != nil {
		message = err.Error()
	}

	encodeError(w, status, message)
}

// writeStatusError — когда доменной ошибки нет: не пришёл заголовок, нет cookie.
func writeStatusError(w http.ResponseWriter, status int) {
	encodeError(w, status, http.StatusText(status))
}

func encodeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	// Статус уже отправлен — ошибку записи исправить нечем.
	_ = json.NewEncoder(w).Encode(errorResponse{Error: message})
}

func writeTokens(w http.ResponseWriter, accessToken string) {
	w.Header().Set("Authorization", "Bearer "+accessToken)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(tokensResponse{AccessToken: accessToken})
}
