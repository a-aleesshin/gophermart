package valueobject

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
)

var (
	ErrUserIDEmpty     = errors.New("user id не может быть пустым")
	ErrUserIDBadFormat = errors.New("user id имеет не валидный формат")
	ErrUserIDNotV7     = errors.New("user id должен быть uuid v7")
)

type UserID struct {
	value string
}

func NewUserID() (UserID, error) {
	value, err := uuid.NewV7()

	if err != nil {
		return UserID{}, fmt.Errorf("генерация user id: %w", err)
	}

	return UserID{value: value.String()}, nil
}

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

func (id UserID) String() string { return id.value }

func (id UserID) IsZero() bool { return id.value == "" }

func (id UserID) Equals(other UserID) bool { return id.value == other.value }
