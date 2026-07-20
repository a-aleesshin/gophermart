package identity

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
)

var (
	ErrLoginEmpty     = errors.New("логин не может быть пустым")
	ErrLoginTooShort  = errors.New("логин слишком короткий")
	ErrLoginTooLong   = errors.New("логин слишком длинный")
	ErrLoginBadFormat = errors.New("логин содержит недопустимые символы")

	ErrPasswordHashEmpty = errors.New("хеш пароля не может быть пустым")

	ErrSessionIDEmpty     = errors.New("token id не может быть пустым")
	ErrSessionIDBadFormat = errors.New("token id имеет не валидный формат")
	ErrSessionIDNotV7     = errors.New("token id должен быть uuid v7")

	ErrSessionStatusEmpty    = errors.New("статус сессии не может быть пустым")
	ErrSessionStatusNotValid = errors.New("статус сессии имеет не валидное значение")
)

const (
	loginMinLen = 3
	loginMaxLen = 32
)

var loginRe = regexp.MustCompile(`^[a-z][a-z0-9._-]*$`)

type Login struct {
	value string
}

func NewLogin(value string) (Login, error) {
	valueFormed := strings.ToLower(strings.TrimSpace(value))

	switch {
	case valueFormed == "":
		return Login{}, ErrLoginEmpty
	case len(valueFormed) < loginMinLen:
		return Login{}, ErrLoginTooShort
	case len(valueFormed) > loginMaxLen:
		return Login{}, ErrLoginTooLong
	case !loginRe.MatchString(valueFormed):
		return Login{}, ErrLoginBadFormat
	}

	return Login{value: valueFormed}, nil
}

func (l Login) String() string {
	return l.value
}

func (l Login) IsZero() bool { return l.value == "" }

func (l Login) Equals(other Login) bool {
	return l.value == other.value
}

type PasswordHash struct {
	value string
}

// NewPasswordHash оборачивает уже закодированный хеш
func NewPasswordHash(encoded string) (PasswordHash, error) {
	if strings.TrimSpace(encoded) == "" {
		return PasswordHash{}, ErrPasswordHashEmpty
	}

	return PasswordHash{value: encoded}, nil
}

func (h PasswordHash) String() string { return h.value }

func (h PasswordHash) IsZero() bool { return h.value == "" }

type SessionID struct {
	value string
}

func NewSessionID() (SessionID, error) {
	value, err := uuid.NewV7()

	if err != nil {
		return SessionID{}, fmt.Errorf("генерация token id: %w", err)
	}

	return SessionID{value: value.String()}, nil
}

func ParseSessionID(value string) (SessionID, error) {
	if value == "" {
		return SessionID{}, ErrSessionIDEmpty
	}

	uuidValue, err := uuid.Parse(value)

	if err != nil {
		return SessionID{}, ErrSessionIDBadFormat
	}

	if uuidValue == uuid.Nil {
		return SessionID{}, ErrSessionIDEmpty
	}

	if uuidValue.Version() != 7 {
		return SessionID{}, fmt.Errorf("%w: got v%d", ErrSessionIDNotV7, uuidValue.Version())
	}

	return SessionID{value: value}, nil
}

func (id SessionID) String() string { return id.value }

func (id SessionID) IsZero() bool { return id.value == "" }

func (id SessionID) Equals(other SessionID) bool { return id.value == other.value }

const (
	sessionActive = "active"
	sessionUsed   = "used"
	sessionInvoke = "invoke"
)

type SessionStatus struct {
	value string
}

func NewSessionStatus(value string) (SessionStatus, error) {
	valueFormed := strings.ToLower(strings.TrimSpace(value))

	if valueFormed == "" {
		return SessionStatus{}, ErrSessionStatusEmpty
	}

	switch valueFormed {
	case sessionActive, sessionUsed, sessionInvoke:
		return SessionStatus{valueFormed}, nil
	default:
		return SessionStatus{}, fmt.Errorf("%w: %q", ErrSessionStatusNotValid, value)
	}
}

func ActiveSessionStatus() SessionStatus { return SessionStatus{sessionActive} }
func UsedSessionStatus() SessionStatus   { return SessionStatus{sessionUsed} }
func InvokeSessionStatus() SessionStatus { return SessionStatus{sessionInvoke} }

func (s SessionStatus) String() string {
	return s.value
}

func (s SessionStatus) IsZero() bool { return s.value == "" }

func (s SessionStatus) Equals(other SessionStatus) bool {
	return s == other && s.value == other.value
}

func (s SessionStatus) IsActive() bool {
	return s.value == sessionActive
}
