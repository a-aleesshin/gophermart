// Package rest — inbound-адаптер счёта лояльности: HTTP-хендлеры баланса,
// списания и истории списаний.
package rest

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/a-aleesshin/gophermart/internal/balance/usecase"
	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
	"github.com/a-aleesshin/gophermart/internal/platform/httpserver"
)

type balanceGetter interface {
	Handle(ctx context.Context, actor valueobject.UserID) (usecase.GetBalanceResult, error)
}

type withdrawer interface {
	Handle(ctx context.Context, actor valueobject.UserID, command usecase.WithdrawCommand) error
}

type withdrawalLister interface {
	Handle(ctx context.Context, actor valueobject.UserID) (usecase.ListWithdrawalsResult, error)
}

// Handler — HTTP-хендлеры счёта лояльности.
type Handler struct {
	getBalance      balanceGetter
	withdraw        withdrawer
	listWithdrawals withdrawalLister
}

// NewHandler собирает хендлер поверх юзкейсов баланса и списаний.
func NewHandler(
	getBalance balanceGetter,
	withdraw withdrawer,
	listWithdrawals withdrawalLister,
) Handler {
	return Handler{getBalance: getBalance, withdraw: withdraw, listWithdrawals: listWithdrawals}
}

// Routes регистрирует маршруты счёта под middleware аутентификации.
func (h Handler) Routes(r chi.Router, authenticate func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(authenticate)

		r.Get("/api/user/balance", h.GetBalance)
		r.Post("/api/user/balance/withdraw", h.Withdraw)
		r.Get("/api/user/withdrawals", h.ListWithdrawals)
	})
}

// GetBalance — GET /api/user/balance.
func (h Handler) GetBalance(w http.ResponseWriter, r *http.Request) {
	actor, ok := httpserver.UserIDFrom(r.Context())
	if !ok {
		writeStatusError(w, http.StatusUnauthorized)

		return
	}

	result, err := h.getBalance.Handle(r.Context(), actor)
	if err != nil {
		writeError(w, err)

		return
	}

	writeJSON(w, toBalanceResponse(result.Balance))
}

// Withdraw — POST /api/user/balance/withdraw.
func (h Handler) Withdraw(w http.ResponseWriter, r *http.Request) {
	actor, ok := httpserver.UserIDFrom(r.Context())
	if !ok {
		writeStatusError(w, http.StatusUnauthorized)

		return
	}

	number, sum, err := decodeWithdraw(r)
	if err != nil {
		writeError(w, err)

		return
	}

	err = h.withdraw.Handle(r.Context(), actor, usecase.WithdrawCommand{
		OrderNumber: number,
		Sum:         sum,
	})
	if err != nil {
		writeError(w, err)

		return
	}

	w.WriteHeader(http.StatusOK)
}

// ListWithdrawals — GET /api/user/withdrawals.
func (h Handler) ListWithdrawals(w http.ResponseWriter, r *http.Request) {
	actor, ok := httpserver.UserIDFrom(r.Context())
	if !ok {
		writeStatusError(w, http.StatusUnauthorized)

		return
	}

	result, err := h.listWithdrawals.Handle(r.Context(), actor)
	if err != nil {
		writeError(w, err)

		return
	}

	if len(result.Withdrawals) == 0 {
		w.WriteHeader(http.StatusNoContent)

		return
	}

	responses := make([]withdrawalResponse, 0, len(result.Withdrawals))
	for _, source := range result.Withdrawals {
		responses = append(responses, toWithdrawalResponse(source))
	}

	writeJSON(w, responses)
}
