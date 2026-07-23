// Package usecase — атомарные способности identity: создание аккаунта,
// проверка учётных данных, выпуск сессии и ротация refresh-токена.
package usecase

import (
	"context"

	"github.com/a-aleesshin/gophermart/internal/identity"
	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

// AccountRepo — порт хранилища аккаунтов для CreateAccountHandler.
type AccountRepo interface {
	ExistsByLogin(ctx context.Context, login identity.Login) (bool, error)
	Create(ctx context.Context, account identity.Account) error
}

// PasswordHasher — порт хеширования пароля.
type PasswordHasher interface {
	Hash(password string) (identity.PasswordHash, error)
}

// CreateAccountCommand — входные данные регистрации.
type CreateAccountCommand struct {
	Login    identity.Login
	Password string
}

// CreateAccountResult — идентификатор созданного аккаунта.
type CreateAccountResult struct {
	Id valueobject.UserID
}

// CreateAccountHandler регистрирует новый аккаунт.
type CreateAccountHandler struct {
	accounts AccountRepo
	hasher   PasswordHasher
}

// NewCreateAccountHandler собирает обработчик регистрации.
func NewCreateAccountHandler(accounts AccountRepo, hasher PasswordHasher) CreateAccountHandler {
	return CreateAccountHandler{accounts: accounts, hasher: hasher}
}

// Handle создаёт аккаунт с захешированным паролем. Занятый логин —
// identity.ErrLoginTaken; гонку двух регистраций закрывает unique-констрейнт
// БД, который адаптер переводит в ту же ошибку.
func (h CreateAccountHandler) Handle(ctx context.Context, command CreateAccountCommand) (CreateAccountResult, error) {
	exists, err := h.accounts.ExistsByLogin(ctx, command.Login)
	if err != nil {
		return CreateAccountResult{}, err
	}
	if exists {
		return CreateAccountResult{}, identity.ErrLoginTaken
	}

	passwordHash, err := h.hasher.Hash(command.Password)
	if err != nil {
		return CreateAccountResult{}, err
	}

	account, err := identity.NewAccount(command.Login, passwordHash)
	if err != nil {
		return CreateAccountResult{}, err
	}

	if err := h.accounts.Create(ctx, account); err != nil {
		return CreateAccountResult{}, err
	}

	return CreateAccountResult{Id: account.ID()}, nil
}
