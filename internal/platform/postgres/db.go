// Package postgres — инфраструктура БД: пул соединений, применение миграций
// и интерфейс DB, позволяющий репозиториям работать и с пулом, и с транзакцией.
package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DB — общий срез API pgx, который реализуют и *pgxpool.Pool, и pgx.Tx:
// репозиторий, принимающий DB, работает и вне, и внутри транзакции.
type DB interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// NewPool создаёт пул по DATABASE_URI и проверяет соединение.
func NewPool(ctx context.Context, dsn string, enumTypes ...string) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("разбор DATABASE_URI: %w", err)
	}

	if len(enumTypes) > 0 {
		config.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
			return registerTypes(ctx, conn, enumTypes)
		}
	}

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("создание пула соединений: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()

		return nil, fmt.Errorf("проверка соединения с БД: %w", err)
	}

	return pool, nil
}

func registerTypes(ctx context.Context, conn *pgx.Conn, names []string) error {
	for _, name := range names {
		t, err := conn.LoadType(ctx, name)
		if err != nil {
			return fmt.Errorf("регистрация типа %s: %w", name, err)
		}

		conn.TypeMap().RegisterType(t)
	}

	return nil
}
