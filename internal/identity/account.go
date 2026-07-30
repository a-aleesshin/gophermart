// Package identity — доменный контекст аутентификации: аккаунт с логином
// и хешем пароля, refresh-сессии и их статусная модель.
package identity

import (
	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

// Account — учётная запись пользователя.
type Account struct {
	id           valueobject.UserID
	login        Login
	passwordHash PasswordHash
}

// NewAccount создаёт аккаунт с новым сгенерированным идентификатором.
func NewAccount(login Login, passwordHash PasswordHash) (Account, error) {
	id, err := valueobject.NewUserID()

	if err != nil {
		return Account{}, err
	}

	return Account{
		id:           id,
		login:        login,
		passwordHash: passwordHash,
	}, nil
}

// Load восстанавливает аккаунт из хранилища без валидации.
func Load(id valueobject.UserID, login Login, passwordHash PasswordHash) Account {
	return Account{id: id, login: login, passwordHash: passwordHash}
}

// ID возвращает идентификатор пользователя.
func (a Account) ID() valueobject.UserID { return a.id }

// Login возвращает логин.
func (a Account) Login() Login { return a.login }

// PasswordHash возвращает хеш пароля в PHC-формате.
func (a Account) PasswordHash() PasswordHash { return a.passwordHash }

// IsEmpty сообщает, что аккаунт не инициализирован.
func (a Account) IsEmpty() bool {
	if a.login.IsZero() {
		return true
	}

	return a.id.IsZero()
}
