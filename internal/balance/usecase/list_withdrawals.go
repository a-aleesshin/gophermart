package usecase

import (
	"context"

	"github.com/a-aleesshin/gophermart/internal/balance"
	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

type WithdrawalLister interface {
	ListByUser(ctx context.Context, userID valueobject.UserID) ([]balance.Withdrawal, error)
}

type ListWithdrawalsResult struct {
	Withdrawals []balance.Withdrawal
}

type ListWithdrawalsHandler struct {
	withdrawals WithdrawalLister
}

func NewListWithdrawalsHandler(withdrawals WithdrawalLister) ListWithdrawalsHandler {
	return ListWithdrawalsHandler{withdrawals: withdrawals}
}

func (h ListWithdrawalsHandler) Handle(
	ctx context.Context,
	actor valueobject.UserID,
) (ListWithdrawalsResult, error) {
	found, err := h.withdrawals.ListByUser(ctx, actor)
	if err != nil {
		return ListWithdrawalsResult{}, err
	}

	return ListWithdrawalsResult{Withdrawals: found}, nil
}
