package accrual

import (
	"errors"
	"fmt"

	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

// ErrUnknownStatus — система расчёта вернула статус, которого нет в протоколе.
var ErrUnknownStatus = errors.New("accrual: неизвестный статус расчёта")

// Внешние статусы системы расчёта.
const (
	externalRegistered = "REGISTERED"
	externalProcessing = "PROCESSING"
	externalInvalid    = "INVALID"
	externalProcessed  = "PROCESSED"
)

// Status — внутренний статус расчёта; внешние REGISTERED и PROCESSING
// схлопываются в StatusProcessing.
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

// Status возвращает статус расчёта.
func (r Result) Status() Status { return r.status }

// Accrual возвращает начисленную сумму и признак её наличия.
func (r Result) Accrual() (valueobject.Money, bool) { return r.accrual, r.hasAccrual }

// ResultProcessing — расчёт ещё не завершён.
func ResultProcessing() Result { return Result{status: StatusProcessing} }

// ResultInvalid — в расчёте отказано.
func ResultInvalid() Result { return Result{status: StatusInvalid} }

// ResultProcessed — расчёт завершён с начислением.
func ResultProcessed(accrual valueobject.Money) Result {
	return Result{status: StatusProcessed, accrual: accrual, hasAccrual: true}
}

// ResultProcessedNoAccrual — расчёт завершён, начисления нет.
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
