package rest

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
	"github.com/a-aleesshin/gophermart/internal/order"
	"github.com/a-aleesshin/gophermart/internal/platform/httpserver"
)

var errBadRequest = errors.New("некорректный запрос")

const maxNumberBytes = 128

type orderResponse struct {
	Number     string             `json:"number"`
	Status     string             `json:"status"`
	Accrual    *valueobject.Money `json:"accrual,omitempty"`
	UploadedAt string             `json:"uploaded_at"`
}

func toResponse(source order.Order) orderResponse {
	response := orderResponse{
		Number:     source.Number().String(),
		Status:     source.Status().String(),
		UploadedAt: source.UploadedAt().Format(time.RFC3339),
	}

	if accrual, hasAccrual := source.Accrual(); hasAccrual {
		response.Accrual = &accrual
	}

	return response
}

func decodeNumber(r *http.Request) (order.Number, error) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxNumberBytes+1))
	if err != nil {
		return order.Number{}, fmt.Errorf("%w: тело не прочитано: %v", errBadRequest, err)
	}

	if len(raw) > maxNumberBytes {
		return order.Number{}, fmt.Errorf("%w: тело слишком длинное", errBadRequest)
	}

	return order.NewNumber(string(raw))
}

func statusFor(err error) int {
	switch {
	case errors.Is(err, errBadRequest), errors.Is(err, order.ErrNumberEmpty):
		return http.StatusBadRequest

	case errors.Is(err, order.ErrNumberNotDigits), errors.Is(err, order.ErrNumberLuhn):
		return http.StatusUnprocessableEntity

	case errors.Is(err, order.ErrOwnedByAnother):
		return http.StatusConflict

	default:
		return http.StatusInternalServerError
	}
}

// writeError отдаёт ошибку в JSON; статус выводится из самой ошибки.
// Для 4xx сообщение доменное, для 5xx — только текст статуса.
func writeError(w http.ResponseWriter, err error) {
	status := statusFor(err)

	message := http.StatusText(status)
	if status < http.StatusInternalServerError && err != nil {
		message = err.Error()
	}

	httpserver.WriteJSONError(w, status, message)
}

// writeStatusError — когда доменной ошибки нет (например, актора нет в контексте).
func writeStatusError(w http.ResponseWriter, status int) {
	httpserver.WriteJSONError(w, status, http.StatusText(status))
}

func writeOrders(w http.ResponseWriter, orders []order.Order) {
	responses := make([]orderResponse, 0, len(orders))
	for _, source := range orders {
		responses = append(responses, toResponse(source))
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(responses)
}
