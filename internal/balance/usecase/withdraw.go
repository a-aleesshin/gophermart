package usecase

import (
	"context"
	"time"

	"github.com/a-aleesshin/gophermart/internal/balance"
	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

type Withdrawer interface {
	Withdraw(ctx context.Context, userID valueobject.UserID, withdrawal balance.Withdrawal) error
}

type WithdrawCommand struct {
	OrderNumber balance.OrderNumber
	Sum         valueobject.Money
}

type WithdrawHandler struct {
	withdrawals Withdrawer
	now         func() time.Time
}

func NewWithdrawHandler(withdrawals Withdrawer, now func() time.Time) WithdrawHandler {
	if now == nil {
		now = time.Now
	}

	return WithdrawHandler{withdrawals: withdrawals, now: now}
}

func (h WithdrawHandler) Handle(
	ctx context.Context,
	actor valueobject.UserID,
	command WithdrawCommand,
) error {
	withdrawal, err := balance.NewWithdrawal(command.OrderNumber, command.Sum, h.now())
	if err != nil {
		return err
	}

	return h.withdrawals.Withdraw(ctx, actor, withdrawal)
}
