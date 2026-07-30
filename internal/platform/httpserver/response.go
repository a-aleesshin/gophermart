package httpserver

import (
	"encoding/json"
	"net/http"
)

// errorResponse — единый для всего API конверт ошибки.
type errorResponse struct {
	Error string `json:"error"`
}

// WriteJSONError отдаёт ошибку в этом конверте.
//
// Формат живёт в platform, чтобы у всех фич он был один: сообщение подбирает
// транспорт фичи (доменное для 4xx, обобщённое для 5xx), а как оно
// заворачивается — решается здесь, в одном месте.
func WriteJSONError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	// Статус уже отправлен — ошибку записи исправить нечем.
	_ = json.NewEncoder(w).Encode(errorResponse{Error: message})
}
