// Package valueobject — shared kernel: стабильные value-типы, общие для всех
// фич (UserID, Money). Пакет не зависит ни от одной фичи; фичи общаются между
// собой только через типы этого пакета.
package valueobject

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
)

// Ошибки валидации UserID.
var (
	ErrUserIDEmpty     = errors.New("user id не может быть пустым")
	ErrUserIDBadFormat = errors.New("user id имеет не валидный формат")
	ErrUserIDNotV7     = errors.New("user id должен быть uuid v7")
)

// UserID — типизированный идентификатор пользователя (uuid v7).
type UserID struct {
	value string
}

// NewUserID генерирует новый идентификатор пользователя.
func NewUserID() (UserID, error) {
	value, err := uuid.NewV7()

	if err != nil {
		return UserID{}, fmt.Errorf("генерация user id: %w", err)
	}

	return UserID{value: value.String()}, nil
}

// ParseUserID восстанавливает идентификатор из строкового представления,
// например прочитанного из БД или JWT. Возвращает ErrUserIDEmpty,
// ErrUserIDBadFormat или ErrUserIDNotV7, если строка не является uuid v7.
func ParseUserID(value string) (UserID, error) {
	if value == "" {
		return UserID{}, ErrUserIDEmpty
	}

	uuidValue, err := uuid.Parse(value)

	if err != nil {
		return UserID{}, ErrUserIDBadFormat
	}

	if uuidValue == uuid.Nil {
		return UserID{}, ErrUserIDEmpty
	}

	if uuidValue.Version() != 7 {
		return UserID{}, fmt.Errorf("%w: got v%d", ErrUserIDNotV7, uuidValue.Version())
	}

	return UserID{value: value}, nil
}

// String возвращает строковое представление идентификатора.
func (id UserID) String() string { return id.value }

// IsZero сообщает, что идентификатор не инициализирован.
func (id UserID) IsZero() bool { return id.value == "" }

// Equals сравнивает два идентификатора по значению.
func (id UserID) Equals(other UserID) bool { return id.value == other.value }
