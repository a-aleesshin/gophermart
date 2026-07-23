package order

import (
	"time"

	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

type Order struct {
	number     Number
	userID     valueobject.UserID
	status     Status
	accrual    valueobject.Money
	hasAccrual bool
	uploadedAt time.Time
}

func Accept(number Number, userID valueobject.UserID, now time.Time) Order {
	return Order{
		number:     number,
		userID:     userID,
		status:     StatusNew(),
		uploadedAt: now,
	}
}

func OrderLoad(
	number Number,
	userID valueobject.UserID,
	status Status,
	accrual *valueobject.Money,
	uploadedAt time.Time,
) Order {
	loaded := Order{
		number:     number,
		userID:     userID,
		status:     status,
		uploadedAt: uploadedAt,
	}

	if accrual != nil {
		loaded.accrual = *accrual
		loaded.hasAccrual = true
	}

	return loaded
}

func (o Order) Number() Number { return o.number }

func (o Order) UserID() valueobject.UserID { return o.userID }

func (o Order) Status() Status { return o.status }

func (o Order) Accrual() (valueobject.Money, bool) { return o.accrual, o.hasAccrual }

func (o Order) UploadedAt() time.Time { return o.uploadedAt }

func (o Order) BelongsTo(userID valueobject.UserID) bool {
	return o.userID.Equals(userID)
}

func (o Order) IsEmpty() bool {
	return o.number.IsZero() || o.userID.IsZero()
}

func (o Order) MarkProcessing() (Order, error) {
	if o.status.IsTerminal() {
		return o, ErrAlreadyTerminal
	}

	o.status = StatusProcessing()

	return o, nil
}

func (o Order) MarkInvalid() (Order, error) {
	if o.status.IsTerminal() {
		return o, ErrAlreadyTerminal
	}

	o.status = StatusInvalid()

	return o, nil
}

func (o Order) MarkProcessed() (Order, error) {
	if o.status.IsTerminal() {
		return o, ErrAlreadyTerminal
	}

	o.status = StatusProcessed()

	return o, nil
}

func (o Order) ApplyAccrual(accrual valueobject.Money) (Order, error) {
	if o.status.IsTerminal() {
		return o, ErrAlreadyTerminal
	}
	if accrual.IsNegative() {
		return o, ErrNegativeAccrual
	}

	o.status = StatusProcessed()
	o.accrual = accrual
	o.hasAccrual = true

	return o, nil
}
