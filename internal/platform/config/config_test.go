package config

import (
	"bytes"
	"errors"
	"testing"
	"time"
)

const testDSN = "postgres://user:pass@localhost:5432/db?sslmode=disable"

// env превращает карту в getenv-функцию: тесты не трогают реальное окружение
// и потому не мешают друг другу.
func env(pairs map[string]string) func(string) string {
	return func(key string) string { return pairs[key] }
}

func TestParse_FlagsApplied(t *testing.T) {
	// Arrange
	args := []string{"-a", ":9090", "-d", testDSN, "-r", "http://accrual:8081"}

	// Act
	cfg, err := parse(args, env(nil))

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if cfg.RunAddress != ":9090" {
		t.Errorf("RunAddress = %q, ожидался %q", cfg.RunAddress, ":9090")
	}
	if cfg.DatabaseURI != testDSN {
		t.Errorf("DatabaseURI = %q, ожидался %q", cfg.DatabaseURI, testDSN)
	}
	if cfg.AccrualSystemAddress != "http://accrual:8081" {
		t.Errorf("AccrualSystemAddress = %q, ожидался %q", cfg.AccrualSystemAddress, "http://accrual:8081")
	}
}

func TestParse_Defaults(t *testing.T) {
	// Arrange — задан только обязательный DSN.
	// Act
	cfg, err := parse([]string{"-d", testDSN}, env(nil))

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if cfg.RunAddress != ":8080" {
		t.Errorf("RunAddress = %q, ожидался дефолт %q", cfg.RunAddress, ":8080")
	}
	if cfg.AccrualSystemAddress != "" {
		t.Errorf("AccrualSystemAddress = %q, ожидалась пустая строка", cfg.AccrualSystemAddress)
	}
	if cfg.JWTIssuer != "gophermart" {
		t.Errorf("JWTIssuer = %q, ожидался дефолт %q", cfg.JWTIssuer, "gophermart")
	}
	if cfg.JWTAudience != "gophermart-clients" {
		t.Errorf("JWTAudience = %q, ожидался дефолт %q", cfg.JWTAudience, "gophermart-clients")
	}
	if cfg.AccessTTL != 15*time.Minute {
		t.Errorf("AccessTTL = %v, ожидалось 15m", cfg.AccessTTL)
	}
	if cfg.RefreshTTL != 30*24*time.Hour {
		t.Errorf("RefreshTTL = %v, ожидалось 720h", cfg.RefreshTTL)
	}
	if !cfg.SecureCookie {
		t.Error("SecureCookie по умолчанию должна быть включена")
	}
}

// Ключевое правило приоритета: окружение перекрывает флаг.
func TestParse_EnvOverridesFlags(t *testing.T) {
	// Arrange
	args := []string{"-a", ":9090", "-d", "postgres://from-flag", "-r", "http://from-flag"}
	environment := env(map[string]string{
		"RUN_ADDRESS":            ":7070",
		"DATABASE_URI":           "postgres://from-env",
		"ACCRUAL_SYSTEM_ADDRESS": "http://from-env",
	})

	// Act
	cfg, err := parse(args, environment)

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	tests := []struct {
		name string
		got  string
		want string
	}{
		{name: "RUN_ADDRESS", got: cfg.RunAddress, want: ":7070"},
		{name: "DATABASE_URI", got: cfg.DatabaseURI, want: "postgres://from-env"},
		{name: "ACCRUAL_SYSTEM_ADDRESS", got: cfg.AccrualSystemAddress, want: "http://from-env"},
	}

	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s = %q, ожидалось значение из окружения %q", tt.name, tt.got, tt.want)
		}
	}
}

func TestParse_DatabaseURI(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		environ map[string]string
		wantDSN string
		wantErr error
	}{
		{
			name:    "из флага",
			args:    []string{"-d", testDSN},
			wantDSN: testDSN,
		},
		{
			name:    "только из окружения",
			args:    nil,
			environ: map[string]string{"DATABASE_URI": testDSN},
			wantDSN: testDSN,
		},
		{
			name:    "не задан нигде",
			args:    nil,
			wantErr: ErrDatabaseURIRequired,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			cfg, err := parse(tt.args, env(tt.environ))

			// Assert
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("ошибка = %v, ожидалась %v", err, tt.wantErr)
				}

				return
			}

			if err != nil {
				t.Fatalf("неожиданная ошибка: %v", err)
			}
			if cfg.DatabaseURI != tt.wantDSN {
				t.Errorf("DatabaseURI = %q, ожидался %q", cfg.DatabaseURI, tt.wantDSN)
			}
		})
	}
}

func TestParse_JWTSecretFromEnv(t *testing.T) {
	// Arrange
	environment := env(map[string]string{
		"DATABASE_URI": testDSN,
		"JWT_SECRET":   "secret-from-env",
	})

	// Act
	cfg, err := parse(nil, environment)

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if !bytes.Equal(cfg.JWTSecret, []byte("secret-from-env")) {
		t.Errorf("JWTSecret = %q, ожидался %q", cfg.JWTSecret, "secret-from-env")
	}
	if cfg.JWTSecretGenerated {
		t.Error("JWTSecretGenerated должен быть false, когда секрет задан извне")
	}
}

func TestParse_JWTSecretGenerated(t *testing.T) {
	// Arrange
	environment := env(map[string]string{"DATABASE_URI": testDSN})

	// Act
	first, err1 := parse(nil, environment)
	second, err2 := parse(nil, environment)

	// Assert
	if err1 != nil || err2 != nil {
		t.Fatalf("неожиданная ошибка: %v, %v", err1, err2)
	}
	if !first.JWTSecretGenerated {
		t.Error("JWTSecretGenerated должен быть true, когда JWT_SECRET не задан")
	}
	if len(first.JWTSecret) != 32 {
		t.Errorf("длина сгенерированного секрета %d, ожидалось 32", len(first.JWTSecret))
	}
	if bytes.Equal(first.JWTSecret, second.JWTSecret) {
		t.Error("два запуска дали одинаковый секрет — генератор не случаен")
	}
}

func TestParse_Durations(t *testing.T) {
	tests := []struct {
		name           string
		environ        map[string]string
		wantAccessTTL  time.Duration
		wantRefreshTTL time.Duration
	}{
		{
			name:           "дефолты",
			environ:        map[string]string{},
			wantAccessTTL:  15 * time.Minute,
			wantRefreshTTL: 30 * 24 * time.Hour,
		},
		{
			name:           "валидные значения",
			environ:        map[string]string{"ACCESS_TOKEN_TTL": "1h", "REFRESH_TOKEN_TTL": "48h"},
			wantAccessTTL:  time.Hour,
			wantRefreshTTL: 48 * time.Hour,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			tt.environ["DATABASE_URI"] = testDSN

			// Act
			cfg, err := parse(nil, env(tt.environ))

			// Assert
			if err != nil {
				t.Fatalf("неожиданная ошибка: %v", err)
			}
			if cfg.AccessTTL != tt.wantAccessTTL {
				t.Errorf("AccessTTL = %v, ожидалось %v", cfg.AccessTTL, tt.wantAccessTTL)
			}
			if cfg.RefreshTTL != tt.wantRefreshTTL {
				t.Errorf("RefreshTTL = %v, ожидалось %v", cfg.RefreshTTL, tt.wantRefreshTTL)
			}
		})
	}
}

func TestParse_InvalidDurationFailsFast(t *testing.T) {
	tests := []struct {
		name    string
		environ map[string]string
	}{
		{name: "битый ACCESS_TOKEN_TTL", environ: map[string]string{"ACCESS_TOKEN_TTL": "15minutes"}},
		{name: "битый REFRESH_TOKEN_TTL", environ: map[string]string{"REFRESH_TOKEN_TTL": "42"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			tt.environ["DATABASE_URI"] = testDSN

			// Act
			_, err := parse(nil, env(tt.environ))

			// Assert
			if err == nil {
				t.Fatal("ожидалась ошибка на неразбираемой длительности")
			}
		})
	}
}

func TestParse_SecureCookie(t *testing.T) {
	tests := []struct {
		name     string
		insecure string
		want     bool
	}{
		{name: "по умолчанию включена", insecure: "", want: true},
		{name: "COOKIE_INSECURE=1 выключает", insecure: "1", want: false},
		{name: "любое непустое значение выключает", insecure: "yes", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			environment := env(map[string]string{
				"DATABASE_URI":    testDSN,
				"COOKIE_INSECURE": tt.insecure,
			})

			// Act
			cfg, err := parse(nil, environment)

			// Assert
			if err != nil {
				t.Fatalf("неожиданная ошибка: %v", err)
			}
			if cfg.SecureCookie != tt.want {
				t.Errorf("SecureCookie = %v, ожидалось %v", cfg.SecureCookie, tt.want)
			}
		})
	}
}

func TestParse_IssuerAudienceOverride(t *testing.T) {
	// Arrange
	environment := env(map[string]string{
		"DATABASE_URI": testDSN,
		"JWT_ISSUER":   "my-service",
		"JWT_AUDIENCE": "my-clients",
	})

	// Act
	cfg, err := parse(nil, environment)

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if cfg.JWTIssuer != "my-service" {
		t.Errorf("JWTIssuer = %q, ожидался %q", cfg.JWTIssuer, "my-service")
	}
	if cfg.JWTAudience != "my-clients" {
		t.Errorf("JWTAudience = %q, ожидался %q", cfg.JWTAudience, "my-clients")
	}
}
