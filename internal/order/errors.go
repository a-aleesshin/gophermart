package order

import "errors"

// Ошибки домена заказов: валидация номера и статуса, конфликты владения
// и нарушения статусной модели.
var (
	ErrNumberEmpty     = errors.New("номер заказа не может быть пустым")
	ErrNumberNotDigits = errors.New("номер заказа должен состоять только из цифр")
	ErrNumberLuhn      = errors.New("номер заказа не проходит проверку Луна")
	ErrStatusEmpty     = errors.New("статус заказа не может быть пустым")
	ErrStatusNotValid  = errors.New("статус заказа имеет не валидное значение")
	ErrNotFound        = errors.New("заказ не найден")
	ErrNumberTaken     = errors.New("номер заказа уже загружен")
	ErrOwnedByAnother  = errors.New("номер заказа уже загружен другим пользователем")
	ErrAlreadyTerminal = errors.New("заказ уже в терминальном статусе")

	ErrNegativeAccrual = errors.New("начисление не может быть отрицательным")
)
