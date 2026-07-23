package usecase

import (
	"context"
	"errors"

	"github.com/a-aleesshin/gophermart/internal/balance"
	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

type BalanceFinder interface {
	FindByUser(ctx context.Context, userID valueobject.UserID) (balance.Balance, error)
}

type GetBalanceResult struct {
	Balance balance.Balance
}

type GetBalanceHandler struct {
	balances BalanceFinder
}

func NewGetBalanceHandler(balances BalanceFinder) GetBalanceHandler {
	return GetBalanceHandler{balances: balances}
}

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
