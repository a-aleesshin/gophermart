package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/a-aleesshin/gophermart/internal/identity"
	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
	pg "github.com/a-aleesshin/gophermart/internal/platform/postgres"
)

const StatusEnumType = "session_status"

// SessionRepo outbound-адаптер сессий.
// Удовлетворяет usecase.SessionRepo (Save) и usecase.SessionStore (FindByID, Save).
type SessionRepo struct {
	db pg.DB
}

// NewSessionRepo собирает репозиторий сессий.
func NewSessionRepo(db pg.DB) SessionRepo {
	return SessionRepo{db: db}
}

// Save вставляет сессию или обновляет существующую (upsert по id) —
// одним методом сохраняются и новые, и погашенные ротацией сессии.
func (r SessionRepo) Save(ctx context.Context, session identity.Session) error {
	const query = `
		INSERT INTO sessions (id, user_id, secret_hash, status, expires_at, used_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (id) DO UPDATE SET
			secret_hash = EXCLUDED.secret_hash,
			status      = EXCLUDED.status,
			expires_at  = EXCLUDED.expires_at,
			used_at     = EXCLUDED.used_at`

	_, err := r.db.Exec(ctx, query,
		session.Id().String(),
		session.UserID().String(),
		session.SecretHash(),
		session.Status().String(),
		session.ExpiresAt(),
		session.UsedAt(),
		session.CreatedAt(),
	)
	if err != nil {
		return fmt.Errorf("сохранение сессии: %w", err)
	}

	return nil
}

// FindByID ищет сессию по id; отсутствие — identity.ErrSessionNotFound.
func (r SessionRepo) FindByID(ctx context.Context, id identity.SessionID) (identity.Session, error) {
	const query = `
		SELECT id, user_id, secret_hash, status, expires_at, used_at, created_at
		FROM sessions
		WHERE id = $1`

	var (
		idValue    string
		userID     string
		secretHash string
		status     string
		expiresAt  time.Time
		usedAt     *time.Time
		createdAt  time.Time
	)

	err := r.db.QueryRow(ctx, query, id.String()).
		Scan(&idValue, &userID, &secretHash, &status, &expiresAt, &usedAt, &createdAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return identity.Session{}, identity.ErrSessionNotFound
	}
	if err != nil {
		return identity.Session{}, fmt.Errorf("поиск сессии по id: %w", err)
	}

	return hydrateSession(idValue, userID, secretHash, status, expiresAt, usedAt, createdAt)
}

func hydrateSession(
	id, userID, secretHash, status string,
	expiresAt time.Time,
	usedAt *time.Time,
	createdAt time.Time,
) (identity.Session, error) {
	sessionID, err := identity.ParseSessionID(id)
	if err != nil {
		return identity.Session{}, fmt.Errorf("восстановление SessionID: %w", err)
	}

	ownerID, err := valueobject.ParseUserID(userID)
	if err != nil {
		return identity.Session{}, fmt.Errorf("восстановление UserID: %w", err)
	}

	statusVO, err := identity.NewSessionStatus(status)
	if err != nil {
		return identity.Session{}, fmt.Errorf("восстановление SessionStatus: %w", err)
	}

	return identity.LoadSession(sessionID, ownerID, secretHash, statusVO, expiresAt, usedAt, createdAt), nil
}
