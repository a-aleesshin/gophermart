// Package order — доменный контекст заказов: сущность Order, номер заказа
// с проверкой по алгоритму Луна и статусная модель обработки
// (NEW → PROCESSING → INVALID/PROCESSED).
package order

import (
	"time"

	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

// Order — заказ, загруженный пользователем для расчёта начисления.
type Order struct {
	number     Number
	userID     valueobject.UserID
	status     Status
	accrual    valueobject.Money
	hasAccrual bool
	uploadedAt time.Time
}

// Accept принимает новый заказ в обработку: статус NEW, без начисления.
func Accept(number Number, userID valueobject.UserID, now time.Time) Order {
	return Order{
		number:     number,
		userID:     userID,
		status:     StatusNew(),
		uploadedAt: now,
	}
}

// OrderLoad восстанавливает заказ из хранилища без валидации бизнес-правил.
// nil-начисление означает, что начисления у заказа нет.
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

// Number возвращает номер заказа.
func (o Order) Number() Number { return o.number }

// UserID возвращает владельца заказа.
func (o Order) UserID() valueobject.UserID { return o.userID }

// Status возвращает текущий статус обработки.
func (o Order) Status() Status { return o.status }

// Accrual возвращает начисление и признак его наличия.
func (o Order) Accrual() (valueobject.Money, bool) { return o.accrual, o.hasAccrual }

// UploadedAt возвращает время загрузки заказа.
func (o Order) UploadedAt() time.Time { return o.uploadedAt }

// BelongsTo сообщает, принадлежит ли заказ указанному пользователю.
func (o Order) BelongsTo(userID valueobject.UserID) bool {
	return o.userID.Equals(userID)
}

// IsEmpty сообщает, что заказ не инициализирован.
func (o Order) IsEmpty() bool {
	return o.number.IsZero() || o.userID.IsZero()
}

// MarkProcessing переводит заказ в PROCESSING.
// Возвращает ErrAlreadyTerminal, если заказ уже в терминальном статусе.
func (o Order) MarkProcessing() (Order, error) {
	if o.status.IsTerminal() {
		return o, ErrAlreadyTerminal
	}

	o.status = StatusProcessing()

	return o, nil
}

// MarkInvalid переводит заказ в терминальный INVALID.
// Возвращает ErrAlreadyTerminal, если заказ уже в терминальном статусе.
func (o Order) MarkInvalid() (Order, error) {
	if o.status.IsTerminal() {
		return o, ErrAlreadyTerminal
	}

	o.status = StatusInvalid()

	return o, nil
}

// MarkProcessed переводит заказ в терминальный PROCESSED без начисления.
// Возвращает ErrAlreadyTerminal, если заказ уже в терминальном статусе.
func (o Order) MarkProcessed() (Order, error) {
	if o.status.IsTerminal() {
		return o, ErrAlreadyTerminal
	}

	o.status = StatusProcessed()

	return o, nil
}

// ApplyAccrual переводит заказ в PROCESSED и фиксирует начисление.
// Возвращает ErrAlreadyTerminal для терминального заказа и
// ErrNegativeAccrual для отрицательной суммы.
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
