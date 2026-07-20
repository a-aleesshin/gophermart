package usecase

import (
	"context"
	"time"

	"github.com/a-aleesshin/gophermart/internal/identity"
	"github.com/a-aleesshin/gophermart/internal/identity/auth"
	"github.com/a-aleesshin/gophermart/internal/identity/credential"
	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

type AccessTokenGenerator interface {
	Generate(userID valueobject.UserID) (auth.AccessToken, error)
}

type TokenHasher interface {
	Hash(secret string) (string, error)
}

type SessionRepo interface {
	Save(ctx context.Context, session identity.Session) error
}

type IssueSessionCommand struct {
	UserID valueobject.UserID
}

type IssueSessionResult struct {
	RefreshToken string
	AccessToken  string
}

type IssueSessionHandler struct {
	accessTokenGenerator AccessTokenGenerator
	tokenHasher          TokenHasher
	sessionRepo          SessionRepo
	refreshTTL           time.Duration
	now                  func() time.Time
}

func NewIssueSessionHandler(
	accessTokenGenerator AccessTokenGenerator,
	tokenHasher TokenHasher,
	sessionRepo SessionRepo,
	refreshTTL time.Duration,
	now func() time.Time,
) IssueSessionHandler {
	if now == nil {
		now = time.Now
	}

	return IssueSessionHandler{
		accessTokenGenerator: accessTokenGenerator,
		tokenHasher:          tokenHasher,
		sessionRepo:          sessionRepo,
		refreshTTL:           refreshTTL,
		now:                  now,
	}
}

func (h IssueSessionHandler) Handle(ctx context.Context, command IssueSessionCommand) (IssueSessionResult, error) {
	accessToken, err := h.accessTokenGenerator.Generate(command.UserID)
	if err != nil {
		return IssueSessionResult{}, err
	}

	credentialID, err := identity.NewSessionID()
	if err != nil {
		return IssueSessionResult{}, err
	}

	plain, err := credential.PlainTokenIssue(credentialID.String())
	if err != nil {
		return IssueSessionResult{}, err
	}

	secretHash, err := h.tokenHasher.Hash(plain.Secret())
	if err != nil {
		return IssueSessionResult{}, err
	}

	now := h.now()
	expiresAt := now.Add(h.refreshTTL)

	session, err := identity.SessionIssue(credentialID, command.UserID, secretHash, expiresAt, now)
	if err != nil {
		return IssueSessionResult{}, err
	}

	if err := h.sessionRepo.Save(ctx, session); err != nil {
		return IssueSessionResult{}, err
	}

	return IssueSessionResult{
		RefreshToken: plain.Reveal(),
		AccessToken:  accessToken.Token(),
	}, nil
}
