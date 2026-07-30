// Package config — конфигурация сервиса: флаги + переменные окружения.
package config

import (
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"
)

// ErrDatabaseURIRequired — адрес БД обязателен и не задан ни флагом, ни окружением.
var ErrDatabaseURIRequired = errors.New("не задан адрес БД: флаг -d или DATABASE_URI")

// Config — конфигурация сервиса: обязательные параметры из ТЗ и расширения
// аутентификации сверх него.
type Config struct {
	// Из ТЗ.
	RunAddress           string
	DatabaseURI          string
	AccrualSystemAddress string

	// Расширения сверх ТЗ (аутентификация).
	JWTSecret          []byte
	JWTSecretGenerated bool // секрет не задан извне и сгенерирован на старте
	JWTIssuer          string
	JWTAudience        string
	AccessTTL          time.Duration
	RefreshTTL         time.Duration
	SecureCookie       bool
}

// Load читает конфигурацию из аргументов процесса и окружения.
func Load() (Config, error) {
	return parse(os.Args[1:], os.Getenv)
}

// parse — тестируемое ядро Load: и аргументы, и доступ к окружению приходят
// параметрами, глобальный flag.CommandLine не используется. Благодаря этому
// конфиг разбирается детерминированно и сколько угодно раз.
//
// Приоритет: переменная окружения перекрывает флаг.
func parse(args []string, getenv func(string) string) (Config, error) {
	var cfg Config

	flags := flag.NewFlagSet("gophermart", flag.ContinueOnError)
	flags.StringVar(&cfg.RunAddress, "a", ":8080", "адрес и порт запуска сервиса")
	flags.StringVar(&cfg.DatabaseURI, "d", "", "адрес подключения к базе данных")
	flags.StringVar(&cfg.AccrualSystemAddress, "r", "", "адрес системы расчёта начислений")

	if err := flags.Parse(args); err != nil {
		return Config{}, fmt.Errorf("разбор флагов: %w", err)
	}

	overrideFromEnv(getenv, "RUN_ADDRESS", &cfg.RunAddress)
	overrideFromEnv(getenv, "DATABASE_URI", &cfg.DatabaseURI)
	overrideFromEnv(getenv, "ACCRUAL_SYSTEM_ADDRESS", &cfg.AccrualSystemAddress)

	if cfg.DatabaseURI == "" {
		return Config{}, ErrDatabaseURIRequired
	}

	secret, generated, err := jwtSecret(getenv)
	if err != nil {
		return Config{}, err
	}

	cfg.JWTSecret = secret
	cfg.JWTSecretGenerated = generated
	cfg.JWTIssuer = envOrDefault(getenv, "JWT_ISSUER", "gophermart")
	cfg.JWTAudience = envOrDefault(getenv, "JWT_AUDIENCE", "gophermart-clients")

	cfg.AccessTTL, err = durationOrDefault(getenv, "ACCESS_TOKEN_TTL", 15*time.Minute)
	if err != nil {
		return Config{}, err
	}

	cfg.RefreshTTL, err = durationOrDefault(getenv, "REFRESH_TOKEN_TTL", 30*24*time.Hour)
	if err != nil {
		return Config{}, err
	}

	// Secure-cookie по умолчанию включена; для локальной отладки по http
	// её снимают через COOKIE_INSECURE.
	cfg.SecureCookie = getenv("COOKIE_INSECURE") == ""

	return cfg, nil
}

// jwtSecret берёт секрет из окружения, иначе генерирует случайный.
// Сгенерированный живёт только до перезапуска — все выданные токены после
// рестарта станут невалидными, поэтому в проде JWT_SECRET задавать обязательно.
func jwtSecret(getenv func(string) string) ([]byte, bool, error) {
	if value := getenv("JWT_SECRET"); value != "" {
		return []byte(value), false, nil
	}

	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return nil, false, fmt.Errorf("генерация JWT-секрета: %w", err)
	}

	return secret, true, nil
}

func overrideFromEnv(getenv func(string) string, key string, target *string) {
	if value := getenv(key); value != "" {
		*target = value
	}
}

func envOrDefault(getenv func(string) string, key, fallback string) string {
	if value := getenv(key); value != "" {
		return value
	}

	return fallback
}

func durationOrDefault(getenv func(string) string, key string, fallback time.Duration) (time.Duration, error) {
	value := getenv(key)
	if value == "" {
		return fallback, nil
	}

	parsed, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("переменная %s=%q не является длительностью (пример: 15m, 720h): %w", key, value, err)
	}

	return parsed, nil
}
