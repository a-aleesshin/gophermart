package accrual

import (
	"errors"
	"fmt"

	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

var ErrUnknownStatus = errors.New("accrual: неизвестный статус расчёта")

// Внешние статусы системы расчёта.
const (
	externalRegistered = "REGISTERED"
	externalProcessing = "PROCESSING"
	externalInvalid    = "INVALID"
	externalProcessed  = "PROCESSED"
)

type Status int

const (
	// StatusProcessing расчёт не завершён, заказ надо опросить позже.
	StatusProcessing Status = iota
	// StatusInvalid в расчёте отказано.
	StatusInvalid
	// StatusProcessed расчёт завершён.
	StatusProcessed
)

// Result итог опроса одного заказа
type Result struct {
	status     Status
	accrual    valueobject.Money
	hasAccrual bool
}

func (r Result) Status() Status { return r.status }

func (r Result) Accrual() (valueobject.Money, bool) { return r.accrual, r.hasAccrual }

func ResultProcessing() Result { return Result{status: StatusProcessing} }

func ResultInvalid() Result { return Result{status: StatusInvalid} }

func ResultProcessed(accrual valueobject.Money) Result {
	return Result{status: StatusProcessed, accrual: accrual, hasAccrual: true}
}

func ResultProcessedNoAccrual() Result { return Result{status: StatusProcessed} }

func newResult(externalStatus string, accrual *valueobject.Money) (Result, error) {
	switch externalStatus {
	case externalRegistered, externalProcessing:
		return Result{status: StatusProcessing}, nil

	case externalInvalid:
		return Result{status: StatusInvalid}, nil

	case externalProcessed:
		result := Result{status: StatusProcessed}
		if accrual != nil {
			result.accrual = *accrual
			result.hasAccrual = true
		}

		return result, nil

	default:
		return Result{}, fmt.Errorf("%w: %q", ErrUnknownStatus, externalStatus)
	}
}
