package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/google/uuid"
	token "github.com/rizalarfiyan/golang-boilerplate/internal/modules/auth/domain"
	userdomain "github.com/rizalarfiyan/golang-boilerplate/internal/modules/user/domain"
	usercase "github.com/rizalarfiyan/golang-boilerplate/internal/modules/user/usecase"
	"github.com/rizalarfiyan/golang-boilerplate/internal/shared/apperror"
)

type Accounts interface {
	Create(context.Context, usercase.CreateInput, string) (userdomain.User, error)
	Credentials(context.Context, string) (userdomain.User, string, error)
	Account(context.Context, string) (userdomain.User, error)
}
type Sessions interface {
	Create(context.Context, string, string, string, time.Time) error
	Rotate(context.Context, string, string, string, string) (bool, error)
	Revoke(context.Context, string, string) error
	Prune(context.Context, int) (int64, error)
}
type Tokens interface {
	Issue(string, string, string, time.Time) (token.Pair, error)
	Validate(string, string) (token.Claims, error)
}
type PasswordVerifier interface {
	Hash(string) (string, error)
	Verify(string, string) bool
}
type Service struct {
	accounts   Accounts
	sessions   Sessions
	tokens     Tokens
	passwords  PasswordVerifier
	refreshTTL time.Duration
	dummyHash  string
}

func NewService(accounts Accounts, sessions Sessions, tokens Tokens, passwords PasswordVerifier, ttl time.Duration) (*Service, error) {
	dummy, err := passwords.Hash("dummy authentication secret 8c385ac4")
	if err != nil {
		return nil, err
	}
	return &Service{accounts, sessions, tokens, passwords, ttl, dummy}, nil
}
func (s *Service) Register(ctx context.Context, input usercase.CreateInput) (userdomain.User, error) {
	return s.accounts.Create(ctx, input, "user")
}
func (s *Service) Login(ctx context.Context, email, password string) (token.Pair, error) {
	user, hash, err := s.accounts.Credentials(ctx, email)
	if err != nil {
		var application *apperror.Error
		if !errors.As(err, &application) || application.Kind != apperror.NotFound {
			return token.Pair{}, err
		}
		s.passwords.Verify(s.dummyHash, password)
		return token.Pair{}, apperror.Denied()
	}
	if !s.passwords.Verify(hash, password) {
		return token.Pair{}, apperror.Denied()
	}
	sessionID := uuid.NewString()
	expiry := time.Now().UTC().Add(s.refreshTTL).Truncate(time.Second)
	pair, err := s.tokens.Issue(user.ID, user.Role, sessionID, expiry)
	if err != nil {
		return token.Pair{}, err
	}
	if err = s.sessions.Create(ctx, sessionID, user.ID, tokenHash(pair.RefreshToken), expiry); err != nil {
		return token.Pair{}, err
	}
	return pair, nil
}
func (s *Service) Refresh(ctx context.Context, value string) (token.Pair, error) {
	claims, err := s.tokens.Validate(value, "refresh")
	if err != nil {
		return token.Pair{}, err
	}
	user, err := s.accounts.Account(ctx, claims.Subject)
	if err != nil {
		return token.Pair{}, accountError(err)
	}
	pair, err := s.tokens.Issue(user.ID, user.Role, claims.SessionID, claims.ExpiresAt)
	if err != nil {
		return token.Pair{}, err
	}
	rotated, err := s.sessions.Rotate(ctx, claims.SessionID, user.ID, tokenHash(value), tokenHash(pair.RefreshToken))
	if err != nil {
		return token.Pair{}, err
	}
	if !rotated {
		return token.Pair{}, apperror.Denied()
	}
	return pair, nil
}
func (s *Service) Authenticate(ctx context.Context, value string) (userdomain.Actor, token.Claims, error) {
	claims, err := s.tokens.Validate(value, "access")
	if err != nil {
		return userdomain.Actor{}, token.Claims{}, err
	}
	user, err := s.accounts.Account(ctx, claims.Subject)
	if err != nil {
		return userdomain.Actor{}, token.Claims{}, accountError(err)
	}
	return userdomain.Actor{ID: user.ID, Role: user.Role}, claims, nil
}
func (s *Service) Logout(ctx context.Context, userID, sessionID string) error {
	return s.sessions.Revoke(ctx, sessionID, userID)
}
func (s *Service) Prune(ctx context.Context, batch int) (int64, error) {
	return s.sessions.Prune(ctx, batch)
}
func tokenHash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}
func accountError(err error) error {
	var application *apperror.Error
	if errors.As(err, &application) && application.Kind == apperror.NotFound {
		return apperror.Denied()
	}
	return err
}
