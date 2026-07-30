package usecase

import (
	"context"
	"time"

	"github.com/a-aleesshin/gophermart/internal/balance"
	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

// Withdrawer — порт списания для WithdrawHandler.
type Withdrawer interface {
	Withdraw(ctx context.Context, userID valueobject.UserID, withdrawal balance.Withdrawal) error
}

// WithdrawCommand — входные данные списания баллов.
type WithdrawCommand struct {
	OrderNumber balance.OrderNumber
	Sum         valueobject.Money
}

// WithdrawHandler списывает баллы со счёта в счёт оплаты заказа.
type WithdrawHandler struct {
	withdrawals Withdrawer
	now         func() time.Time
}

// NewWithdrawHandler собирает обработчик; nil вместо now заменяется time.Now.
func NewWithdrawHandler(withdrawals Withdrawer, now func() time.Time) WithdrawHandler {
	if now == nil {
		now = time.Now
	}

	return WithdrawHandler{withdrawals: withdrawals, now: now}
}

// Handle списывает command.Sum со счёта актора. Возвращает
// balance.ErrSumNotPositive для неположительной суммы и
// balance.ErrInsufficientFunds, если средств не хватает.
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
