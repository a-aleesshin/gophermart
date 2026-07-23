package identity

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
)

// Ошибки валидации value-типов identity: логина, хеша пароля,
// идентификатора и статуса сессии.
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

// Login — нормализованный логин пользователя: нижний регистр,
// латиница/цифры/._-, от 3 до 32 символов, первый символ — буква.
type Login struct {
	value string
}

// NewLogin нормализует и валидирует логин. Возвращает ErrLoginEmpty,
// ErrLoginTooShort, ErrLoginTooLong или ErrLoginBadFormat.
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

// String возвращает нормализованный логин.
func (l Login) String() string {
	return l.value
}

// IsZero сообщает, что логин не инициализирован.
func (l Login) IsZero() bool { return l.value == "" }

// Equals сравнивает два логина по значению.
func (l Login) Equals(other Login) bool {
	return l.value == other.value
}

// PasswordHash — закодированный хеш пароля в PHC-формате (argon2id).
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

// String возвращает хеш в PHC-формате.
func (h PasswordHash) String() string { return h.value }

// IsZero сообщает, что хеш не инициализирован.
func (h PasswordHash) IsZero() bool { return h.value == "" }

// SessionID — типизированный идентификатор refresh-сессии (uuid v7).
type SessionID struct {
	value string
}

// NewSessionID генерирует новый идентификатор сессии.
func NewSessionID() (SessionID, error) {
	value, err := uuid.NewV7()

	if err != nil {
		return SessionID{}, fmt.Errorf("генерация token id: %w", err)
	}

	return SessionID{value: value.String()}, nil
}

// ParseSessionID восстанавливает идентификатор из строкового представления.
// Возвращает ErrSessionIDEmpty, ErrSessionIDBadFormat или ErrSessionIDNotV7.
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

// String возвращает строковое представление идентификатора.
func (id SessionID) String() string { return id.value }

// IsZero сообщает, что идентификатор не инициализирован.
func (id SessionID) IsZero() bool { return id.value == "" }

// Equals сравнивает два идентификатора по значению.
func (id SessionID) Equals(other SessionID) bool { return id.value == other.value }

const (
	sessionActive = "active"
	sessionUsed   = "used"
	sessionInvoke = "invoke"
)

// SessionStatus — статус refresh-сессии: active (действует), used (погашена
// ротацией) или invoke (отозвана).
type SessionStatus struct {
	value string
}

// NewSessionStatus валидирует и создаёт статус из строкового представления.
// Возвращает ErrSessionStatusEmpty или ErrSessionStatusNotValid.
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

// ActiveSessionStatus — сессия действует.
func ActiveSessionStatus() SessionStatus { return SessionStatus{sessionActive} }

// UsedSessionStatus — сессия погашена ротацией refresh-токена.
func UsedSessionStatus() SessionStatus { return SessionStatus{sessionUsed} }

// InvokeSessionStatus — сессия отозвана.
func InvokeSessionStatus() SessionStatus { return SessionStatus{sessionInvoke} }

// String возвращает статус в том виде, в каком он уходит в БД.
func (s SessionStatus) String() string {
	return s.value
}

// IsZero сообщает, что статус не инициализирован.
func (s SessionStatus) IsZero() bool { return s.value == "" }

// Equals сравнивает два статуса по значению.
func (s SessionStatus) Equals(other SessionStatus) bool {
	return s == other && s.value == other.value
}

// IsActive сообщает, что сессия действует.
func (s SessionStatus) IsActive() bool {
	return s.value == sessionActive
}
