package rest

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/a-aleesshin/gophermart/internal/balance"
	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
	"github.com/a-aleesshin/gophermart/internal/platform/httpserver"
)

var errBadRequest = errors.New("некорректный запрос")

type balanceResponse struct {
	Current   valueobject.Money `json:"current"`
	Withdrawn valueobject.Money `json:"withdrawn"`
}

func toBalanceResponse(source balance.Balance) balanceResponse {
	return balanceResponse{
		Current:   source.Current(),
		Withdrawn: source.Withdrawn(),
	}
}

type withdrawRequest struct {
	Order string             `json:"order"`
	Sum   *valueobject.Money `json:"sum"`
}

func decodeWithdraw(r *http.Request) (balance.OrderNumber, valueobject.Money, error) {
	var request withdrawRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		return balance.OrderNumber{}, valueobject.Money{}, fmt.Errorf("%w: тело не разобрано: %v", errBadRequest, err)
	}

	if request.Sum == nil {
		return balance.OrderNumber{}, valueobject.Money{}, fmt.Errorf("%w: не передана сумма", errBadRequest)
	}

	number, err := balance.NewOrderNumber(request.Order)
	if err != nil {
		return balance.OrderNumber{}, valueobject.Money{}, err
	}

	return number, *request.Sum, nil
}

type withdrawalResponse struct {
	Order       string            `json:"order"`
	Sum         valueobject.Money `json:"sum"`
	ProcessedAt string            `json:"processed_at"`
}

func toWithdrawalResponse(source balance.Withdrawal) withdrawalResponse {
	return withdrawalResponse{
		Order:       source.OrderNumber().String(),
		Sum:         source.Sum(),
		ProcessedAt: source.ProcessedAt().Format(time.RFC3339),
	}
}

func statusFor(err error) int {
	switch {
	case errors.Is(err, errBadRequest):
		return http.StatusBadRequest

	// Номер прислали, но он не может быть номером заказа.
	case errors.Is(err, balance.ErrNumberEmpty),
		errors.Is(err, balance.ErrNumberNotDigits),
		errors.Is(err, balance.ErrNumberLuhn),
		errors.Is(err, balance.ErrSumNotPositive):
		return http.StatusUnprocessableEntity

	case errors.Is(err, balance.ErrInsufficientFunds):
		return http.StatusPaymentRequired

	default:
		return http.StatusInternalServerError
	}
}

func writeError(w http.ResponseWriter, err error) {
	status := statusFor(err)

	message := http.StatusText(status)
	if status < http.StatusInternalServerError && err != nil {
		message = err.Error()
	}

	httpserver.WriteJSONError(w, status, message)
}

func writeStatusError(w http.ResponseWriter, status int) {
	httpserver.WriteJSONError(w, status, http.StatusText(status))
}

func writeJSON(w http.ResponseWriter, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(payload)
}
