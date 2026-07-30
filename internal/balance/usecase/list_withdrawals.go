package usecase

import (
	"context"

	"github.com/a-aleesshin/gophermart/internal/balance"
	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

// WithdrawalLister — порт выборки списаний для ListWithdrawalsHandler.
type WithdrawalLister interface {
	ListByUser(ctx context.Context, userID valueobject.UserID) ([]balance.Withdrawal, error)
}

// ListWithdrawalsResult — списания пользователя от новых к старым.
type ListWithdrawalsResult struct {
	Withdrawals []balance.Withdrawal
}

// ListWithdrawalsHandler отдаёт историю списаний пользователя.
type ListWithdrawalsHandler struct {
	withdrawals WithdrawalLister
}

// NewListWithdrawalsHandler собирает обработчик истории списаний.
func NewListWithdrawalsHandler(withdrawals WithdrawalLister) ListWithdrawalsHandler {
	return ListWithdrawalsHandler{withdrawals: withdrawals}
}

// Handle возвращает списания актора; пустой список — не ошибка.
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
