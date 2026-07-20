package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/a-aleesshin/gophermart/internal/identity/auth"
	"github.com/a-aleesshin/gophermart/internal/identity/orchestration"
	identitypg "github.com/a-aleesshin/gophermart/internal/identity/persistence/postgres"
	identityrest "github.com/a-aleesshin/gophermart/internal/identity/transport/rest"
	identityuc "github.com/a-aleesshin/gophermart/internal/identity/usecase"
	"github.com/a-aleesshin/gophermart/internal/platform/config"
	"github.com/a-aleesshin/gophermart/internal/platform/httpserver"
	"github.com/a-aleesshin/gophermart/internal/platform/logger"
	pg "github.com/a-aleesshin/gophermart/internal/platform/postgres"
)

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

	pool, err := pg.NewPool(ctx, cfg.DatabaseURI)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := pg.Migrate(cfg.DatabaseURI); err != nil {
		return err
	}

	log.Info("миграции применены")

	handler, err := buildIdentityHandler(cfg, pool)
	if err != nil {
		return err
	}

	router := chi.NewRouter()
	router.Use(
		httpserver.Recover(log),
		httpserver.RequestLogger(log),
		httpserver.Gzip,
	)

	handler.Routes(router)

	return httpserver.New(cfg.RunAddress, router, log).Run(ctx)
}

func buildIdentityHandler(cfg config.Config, db pg.DB) (identityrest.Handler, error) {
	accounts := identitypg.NewAccountRepo(db)
	sessions := identitypg.NewSessionRepo(db)

	passwords := auth.NewHasher(auth.DefaultArgon2idParams())
	secrets := auth.NewSecretHasher()
	accessTokens := auth.NewAccessTokenIssuer(
		cfg.JWTSecret, cfg.JWTIssuer, cfg.JWTAudience, cfg.AccessTTL, time.Now,
	)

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

func randomSecret() string {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		// Практически недостижимо, и для dummy-хеша константа тоже сгодится.
		return "gophermart-dummy-password"
	}

	return base64.RawURLEncoding.EncodeToString(buf)
}
