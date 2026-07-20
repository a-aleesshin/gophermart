package identity

import (
	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

type Account struct {
	id           valueobject.UserID
	login        Login
	passwordHash PasswordHash
}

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

func Load(id valueobject.UserID, login Login, passwordHash PasswordHash) Account {
	return Account{id: id, login: login, passwordHash: passwordHash}
}

func (a Account) ID() valueobject.UserID { return a.id }

func (a Account) Login() Login { return a.login }

func (a Account) PasswordHash() PasswordHash { return a.passwordHash }

func (a Account) IsEmpty() bool {
	if a.login.IsZero() {
		return true
	}

	return a.id.IsZero()
}
