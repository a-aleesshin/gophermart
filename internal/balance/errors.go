package balance

import "errors"

// Ошибки домена счёта лояльности: валидация номера заказа и суммы,
// недостаток средств.
var (
	ErrNumberEmpty       = errors.New("номер заказа не может быть пустым")
	ErrNumberNotDigits   = errors.New("номер заказа должен состоять только из цифр")
	ErrNumberLuhn        = errors.New("номер заказа не проходит проверку Луна")
	ErrSumNotPositive    = errors.New("сумма списания должна быть положительной")
	ErrInsufficientFunds = errors.New("на счету недостаточно средств")
	ErrNotFound          = errors.New("счёт не найден")
)
