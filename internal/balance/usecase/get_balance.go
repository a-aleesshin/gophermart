// Package usecase — способности контекста счёта лояльности: баланс,
// списание баллов и история списаний.
package usecase

import (
	"context"
	"errors"

	"github.com/a-aleesshin/gophermart/internal/balance"
	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

// BalanceFinder — порт чтения счёта для GetBalanceHandler.
type BalanceFinder interface {
	FindByUser(ctx context.Context, userID valueobject.UserID) (balance.Balance, error)
}

// GetBalanceResult — счёт пользователя.
type GetBalanceResult struct {
	Balance balance.Balance
}

// GetBalanceHandler отдаёт баланс пользователя.
type GetBalanceHandler struct {
	balances BalanceFinder
}

// NewGetBalanceHandler собирает обработчик баланса.
func NewGetBalanceHandler(balances BalanceFinder) GetBalanceHandler {
	return GetBalanceHandler{balances: balances}
}

// Handle возвращает счёт актора; отсутствие строки счёта — это нулевой
// баланс, а не ошибка.
func (h GetBalanceHandler) Handle(
	ctx context.Context,
	actor valueobject.UserID,
) (GetBalanceResult, error) {
	found, err := h.balances.FindByUser(ctx, actor)

	switch {
	case err == nil:
		return GetBalanceResult{Balance: found}, nil

	case errors.Is(err, balance.ErrNotFound):
		return GetBalanceResult{Balance: balance.Empty(actor)}, nil

	default:
		return GetBalanceResult{}, err
	}
}
