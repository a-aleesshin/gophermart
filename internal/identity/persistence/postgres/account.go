// Package postgres — outbound-адаптер identity: таблицы accounts и sessions,
// перевод ошибок БД в доменные.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/a-aleesshin/gophermart/internal/identity"
	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
	pg "github.com/a-aleesshin/gophermart/internal/platform/postgres"
)

// uniqueViolation код нарушения UNIQUE в PostgreSQL.
const uniqueViolation = "23505"

// AccountRepo — outbound-адаптер аккаунтов.
// Удовлетворяет usecase.AccountRepo (ExistsByLogin, Create) и
// usecase.AccountFinder (FindByLogin).
type AccountRepo struct {
	db pg.DB
}

// NewAccountRepo собирает репозиторий аккаунтов.
func NewAccountRepo(db pg.DB) AccountRepo {
	return AccountRepo{db: db}
}

// ExistsByLogin сообщает, занят ли логин.
func (r AccountRepo) ExistsByLogin(ctx context.Context, login identity.Login) (bool, error) {
	const query = `SELECT EXISTS (SELECT 1 FROM accounts WHERE login = $1)`

	var exists bool
	if err := r.db.QueryRow(ctx, query, login.String()).Scan(&exists); err != nil {
		return false, fmt.Errorf("проверка занятости логина: %w", err)
	}

	return exists, nil
}

// Create вставляет аккаунт. Конфликт по логину превращается
// в identity.ErrLoginTaken.
func (r AccountRepo) Create(ctx context.Context, account identity.Account) error {
	const query = `INSERT INTO accounts (id, login, password_hash) VALUES ($1, $2, $3)`

	_, err := r.db.Exec(ctx, query,
		account.ID().String(),
		account.Login().String(),
		account.PasswordHash().String(),
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
			return identity.ErrLoginTaken
		}

		return fmt.Errorf("создание аккаунта: %w", err)
	}

	return nil
}

// FindByLogin ищет аккаунт по логину; отсутствие — identity.ErrAccountNotFound.
func (r AccountRepo) FindByLogin(ctx context.Context, login identity.Login) (identity.Account, error) {
	const query = `SELECT id, login, password_hash FROM accounts WHERE login = $1`

	var id, loginValue, passwordHash string

	err := r.db.QueryRow(ctx, query, login.String()).Scan(&id, &loginValue, &passwordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return identity.Account{}, identity.ErrAccountNotFound
	}
	if err != nil {
		return identity.Account{}, fmt.Errorf("поиск аккаунта по логину: %w", err)
	}

	return hydrateAccount(id, loginValue, passwordHash)
}

func hydrateAccount(id, login, passwordHash string) (identity.Account, error) {
	userID, err := valueobject.ParseUserID(id)
	if err != nil {
		return identity.Account{}, fmt.Errorf("восстановление UserID: %w", err)
	}

	loginVO, err := identity.NewLogin(login)
	if err != nil {
		return identity.Account{}, fmt.Errorf("восстановление Login: %w", err)
	}

	passwordHashVO, err := identity.NewPasswordHash(passwordHash)
	if err != nil {
		return identity.Account{}, fmt.Errorf("восстановление PasswordHash: %w", err)
	}

	return identity.Load(userID, loginVO, passwordHashVO), nil
}
