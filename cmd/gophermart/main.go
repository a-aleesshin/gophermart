// Сервис накопительной системы лояльности «Гофермарт»: HTTP API из ТЗ плюс
// фоновый процессинг начислений. Здесь — только конфигурация, wiring фич
// и управление жизненным циклом процесса.
package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/errgroup"

	"github.com/a-aleesshin/gophermart/internal/accrual"
	balancepg "github.com/a-aleesshin/gophermart/internal/balance/persistence/postgres"
	balancerest "github.com/a-aleesshin/gophermart/internal/balance/transport/rest"
	balanceuc "github.com/a-aleesshin/gophermart/internal/balance/usecase"
	"github.com/a-aleesshin/gophermart/internal/identity/auth"
	"github.com/a-aleesshin/gophermart/internal/identity/orchestration"
	identitypg "github.com/a-aleesshin/gophermart/internal/identity/persistence/postgres"
	identityrest "github.com/a-aleesshin/gophermart/internal/identity/transport/rest"
	identityuc "github.com/a-aleesshin/gophermart/internal/identity/usecase"
	orderpg "github.com/a-aleesshin/gophermart/internal/order/persistence/postgres"
	orderrest "github.com/a-aleesshin/gophermart/internal/order/transport/rest"
	orderuc "github.com/a-aleesshin/gophermart/internal/order/usecase"
	"github.com/a-aleesshin/gophermart/internal/platform/config"
	"github.com/a-aleesshin/gophermart/internal/platform/httpserver"
	"github.com/a-aleesshin/gophermart/internal/platform/logger"
	pg "github.com/a-aleesshin/gophermart/internal/platform/postgres"
	processingpg "github.com/a-aleesshin/gophermart/internal/processing/persistence/postgres"
	processinguc "github.com/a-aleesshin/gophermart/internal/processing/usecase"
	"github.com/a-aleesshin/gophermart/internal/processing/worker"
)

const accrualHTTPTimeout = 10 * time.Second

func main() {
	if err := run(); err != nil {
		slog.Error("фатальная ошибка", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	log := logger.New(slog.LevelInfo)

	if cfg.JWTSecretGenerated {
		log.Warn("JWT_SECRET не задан — сгенерирован случайный; " +
			"после перезапуска все выданные токены станут невалидными")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := pg.Migrate(cfg.DatabaseURI); err != nil {
		return err
	}

	log.Info("миграции применены")

	pool, err := pg.NewPool(ctx, cfg.DatabaseURI,
		identitypg.StatusEnumType,
		orderpg.StatusEnumType,
	)
	if err != nil {
		return err
	}
	defer pool.Close()

	accessTokens := auth.NewAccessTokenIssuer(
		cfg.JWTSecret, cfg.JWTIssuer, cfg.JWTAudience, cfg.AccessTTL, time.Now,
	)
	authenticate := identityrest.Authenticator(accessTokens)

	identityHandler, err := buildIdentityHandler(cfg, pool, accessTokens)
	if err != nil {
		return err
	}

	orderHandler := buildOrderHandler(pool)
	balanceHandler := buildBalanceHandler(pool)

	router := chi.NewRouter()
	router.Use(
		httpserver.Recover(log),
		httpserver.RequestLogger(log),
		httpserver.Gzip,
		httpserver.Recover(log),
	)

	identityHandler.Routes(router)
	orderHandler.Routes(router, authenticate)
	balanceHandler.Routes(router, authenticate)

	group, groupCtx := errgroup.WithContext(ctx)

	group.Go(func() error {
		return httpserver.New(cfg.RunAddress, router, log).Run(groupCtx)
	})

	if cfg.AccrualSystemAddress != "" {
		processing := buildWorkerPool(cfg, pool, log)
		group.Go(func() error {
			return processing.Run(groupCtx)
		})
	} else {
		log.Warn("ACCRUAL_SYSTEM_ADDRESS не задан — фоновый расчёт начислений отключён")
	}

	return group.Wait()
}

func buildWorkerPool(cfg config.Config, pool *pgxpool.Pool, log *slog.Logger) *worker.Pool {
	accrualClient := accrual.NewClient(cfg.AccrualSystemAddress, &http.Client{Timeout: accrualHTTPTimeout})
	applier := processingpg.NewApplier(pool)
	orders := orderpg.NewOrderRepo(pool)

	processOrder := processinguc.NewProcessOrderHandler(accrualClient, applier)

	return worker.New(orders, processOrder, worker.Config{}, log)
}

func buildIdentityHandler(
	cfg config.Config,
	db pg.DB,
	accessTokens auth.AccessTokenIssuer,
) (identityrest.Handler, error) {
	accounts := identitypg.NewAccountRepo(db)
	sessions := identitypg.NewSessionRepo(db)

	passwords := auth.NewHasher(auth.DefaultArgon2idParams())
	secrets := auth.NewSecretHasher()

	dummyHash, err := passwords.Hash(randomSecret())
	if err != nil {
		return identityrest.Handler{}, fmt.Errorf("подготовка dummy-хеша: %w", err)
	}

	createAccount := identityuc.NewCreateAccountHandler(accounts, passwords)
	verifyCredentials := identityuc.NewVerifyCredentialsHandler(accounts, passwords, dummyHash)
	issueSession := identityuc.NewIssueSessionHandler(accessTokens, secrets, sessions, cfg.RefreshTTL, time.Now)
	consumeRefresh := identityuc.NewConsumeRefreshHandler(sessions, secrets, time.Now)

	register := orchestration.NewRegisterHandler(createAccount, issueSession)
	login := orchestration.NewLoginHandler(verifyCredentials, issueSession)
	refresh := orchestration.NewRefreshHandler(consumeRefresh, issueSession)

	cookie := identityrest.DefaultCookieConfig(cfg.RefreshTTL)
	cookie.Secure = cfg.SecureCookie

	return identityrest.NewHandler(register, login, refresh, cookie), nil
}

func buildOrderHandler(db pg.DB) orderrest.Handler {
	orders := orderpg.NewOrderRepo(db)

	upload := orderuc.NewUploadOrderHandler(orders, time.Now)
	list := orderuc.NewListOrdersHandler(orders)

	return orderrest.NewHandler(upload, list)
}

func buildBalanceHandler(pool *pgxpool.Pool) balancerest.Handler {
	balances := balancepg.NewBalanceRepo(pool)

	getBalance := balanceuc.NewGetBalanceHandler(balances)
	withdraw := balanceuc.NewWithdrawHandler(balances, time.Now)
	listWithdrawals := balanceuc.NewListWithdrawalsHandler(balances)

	return balancerest.NewHandler(getBalance, withdraw, listWithdrawals)
}

func randomSecret() string {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		// Практически недостижимо, и для dummy-хеша константа тоже сгодится.
		return "gophermart-dummy-password"
	}

	return base64.RawURLEncoding.EncodeToString(buf)
}
