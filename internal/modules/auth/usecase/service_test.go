package usecase_test

import (
	"context"
	"testing"
	"time"

	authdomain "github.com/rizalarfiyan/golang-boilerplate/internal/modules/auth/domain"
	"github.com/rizalarfiyan/golang-boilerplate/internal/modules/auth/usecase"
	userdomain "github.com/rizalarfiyan/golang-boilerplate/internal/modules/user/domain"
	usercase "github.com/rizalarfiyan/golang-boilerplate/internal/modules/user/usecase"
	"github.com/rizalarfiyan/golang-boilerplate/internal/shared/apperror"
)

var account = userdomain.User{ID: "550e8400-e29b-41d4-a716-446655440000", Role: "user"}

type accounts struct{ failure error }

func (a accounts) Create(context.Context, usercase.CreateInput, string) (userdomain.User, error) {
	return account, a.failure
}
func (a accounts) Credentials(context.Context, string) (userdomain.User, string, error) {
	return account, "hash", a.failure
}
func (a accounts) Account(context.Context, string) (userdomain.User, error) {
	return account, a.failure
}

type sessions struct {
	failure error
	rotated bool
}

func (s *sessions) Create(context.Context, string, string, string, time.Time) error { return s.failure }
func (s *sessions) Rotate(context.Context, string, string, string, string) (bool, error) {
	return s.rotated, s.failure
}
func (s *sessions) Revoke(context.Context, string, string) error { return s.failure }
func (s *sessions) Prune(context.Context, int) (int64, error)    { return 1, s.failure }

type tokens struct{ failure error }

func (t tokens) Issue(string, string, string, time.Time) (authdomain.Pair, error) {
	return authdomain.Pair{AccessToken: "access", RefreshToken: "refresh"}, t.failure
}
func (t tokens) Validate(string, string) (authdomain.Claims, error) {
	return authdomain.Claims{Subject: account.ID, SessionID: "session", ExpiresAt: time.Now().Add(time.Hour)}, t.failure
}

type passwords struct {
	failure error
	valid   bool
}

func (p passwords) Hash(string) (string, error) { return "dummy", p.failure }
func (p passwords) Verify(string, string) bool  { return p.valid }
func TestAuthenticationWorkflow(t *testing.T) {
	ctx := context.Background()
	repo := &sessions{rotated: true}
	s, err := usecase.NewService(accounts{}, repo, tokens{}, passwords{valid: true}, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Register(ctx, usercase.CreateInput{}); err != nil {
		t.Fatal(err)
	}
	pair, err := s.Login(ctx, "user@example.com", "password")
	if err != nil || pair.AccessToken != "access" {
		t.Fatal(err)
	}
	if _, err = s.Refresh(ctx, pair.RefreshToken); err != nil {
		t.Fatal(err)
	}
	actor, claims, err := s.Authenticate(ctx, pair.AccessToken)
	if err != nil || actor.ID != account.ID {
		t.Fatal(err)
	}
	if err = s.Logout(ctx, actor.ID, claims.SessionID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Prune(ctx, 100); err != nil {
		t.Fatal(err)
	}
	repo.rotated = false
	if _, err = s.Refresh(ctx, "refresh"); err == nil {
		t.Fatal("reused token accepted")
	}
	repo.failure = apperror.New(apperror.Unavailable, "TEST", "Unavailable")
	if _, err = s.Login(ctx, "email", "password"); err == nil {
		t.Fatal("session failure lost")
	}
	if _, err = s.Refresh(ctx, "refresh"); err == nil {
		t.Fatal("rotation failure lost")
	}
}
func TestAuthenticationFailures(t *testing.T) {
	ctx := context.Background()
	unavailable := apperror.New(apperror.Unavailable, "TEST", "Unavailable")
	missing := apperror.Missing("USER")
	for _, failure := range []error{missing, unavailable} {
		s, _ := usecase.NewService(accounts{failure}, &sessions{}, tokens{}, passwords{valid: true}, time.Hour)
		if _, err := s.Login(ctx, "email", "password"); err == nil {
			t.Fatal("login accepted")
		}
		if _, err := s.Refresh(ctx, "refresh"); err == nil {
			t.Fatal("refresh accepted")
		}
		if _, _, err := s.Authenticate(ctx, "access"); err == nil {
			t.Fatal("deleted account accepted")
		}
	}
	s, _ := usecase.NewService(accounts{}, &sessions{}, tokens{}, passwords{}, time.Hour)
	if _, err := s.Login(ctx, "email", "wrong"); err == nil {
		t.Fatal("wrong password accepted")
	}
	s, _ = usecase.NewService(accounts{}, &sessions{}, tokens{unavailable}, passwords{valid: true}, time.Hour)
	if _, err := s.Login(ctx, "email", "password"); err == nil {
		t.Fatal("issue failure lost")
	}
	if _, err := s.Refresh(ctx, "refresh"); err == nil {
		t.Fatal("bad refresh accepted")
	}
	if _, _, err := s.Authenticate(ctx, "access"); err == nil {
		t.Fatal("bad access accepted")
	}
	if _, err := usecase.NewService(accounts{}, &sessions{}, tokens{}, passwords{failure: unavailable}, time.Hour); err == nil {
		t.Fatal("initialization failure lost")
	}
}
