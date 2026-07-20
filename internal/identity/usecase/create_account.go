package usecase

import (
	"context"

	"github.com/a-aleesshin/gophermart/internal/identity"
	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

type AccountRepo interface {
	ExistsByLogin(ctx context.Context, login identity.Login) (bool, error)
	Create(ctx context.Context, account identity.Account) error
}

type PasswordHasher interface {
	Hash(password string) (identity.PasswordHash, error)
}

type CreateAccountCommand struct {
	Login    identity.Login
	Password string
}

type CreateAccountResult struct {
	Id valueobject.UserID
}

type CreateAccountHandler struct {
	accounts AccountRepo
	hasher   PasswordHasher
}

func NewCreateAccountHandler(accounts AccountRepo, hasher PasswordHasher) CreateAccountHandler {
	return CreateAccountHandler{accounts: accounts, hasher: hasher}
}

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
