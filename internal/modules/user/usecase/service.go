package usecase

import (
	"context"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/rizalarfiyan/golang-boilerplate/internal/modules/user/domain"
	"github.com/rizalarfiyan/golang-boilerplate/internal/shared/apperror"
	"github.com/rizalarfiyan/golang-boilerplate/internal/shared/pagination"
	"github.com/rizalarfiyan/golang-boilerplate/internal/shared/stringutil"
)

type Repository interface {
	Create(context.Context, domain.User, string) error
	Get(context.Context, string) (domain.User, error)
	Credentials(context.Context, string) (domain.User, string, error)
	List(context.Context, pagination.Query) ([]domain.User, int64, error)
	Update(context.Context, string, string) (domain.User, error)
	Delete(context.Context, string) error
}
type ProfileCache interface {
	Get(context.Context, string) (domain.User, bool)
	Invalidate(context.Context, string)
}
type PasswordHasher interface{ Hash(string) (string, error) }
type CreateInput struct{ Name, Email, Password string }
type Service struct {
	repo   Repository
	hasher PasswordHasher
	cache  ProfileCache
}

func NewService(repo Repository, hasher PasswordHasher, cache ProfileCache) *Service {
	return &Service{repo, hasher, cache}
}
func (s *Service) Create(ctx context.Context, input CreateInput, role string) (domain.User, error) {
	name := strings.TrimSpace(input.Name)
	email := stringutil.NormalizeEmail(input.Email)
	if name == "" || utf8.RuneCountInString(name) > 100 {
		return domain.User{}, apperror.Invalid("name", "Use 1–100 characters")
	}
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || len(email) > 254 {
		return domain.User{}, apperror.Invalid("email", "Invalid email address")
	}
	for _, c := range email {
		if c > 127 {
			return domain.User{}, apperror.Invalid("email", "Use an ASCII email address")
		}
	}
	if role != "user" && role != "admin" {
		return domain.User{}, apperror.AccessDenied()
	}
	hash, err := s.hasher.Hash(input.Password)
	if err != nil {
		return domain.User{}, err
	}
	now := time.Now().UTC()
	user := domain.User{ID: uuid.NewString(), Name: name, Email: email, Role: role, CreatedAt: now, UpdatedAt: now}
	if err = s.repo.Create(ctx, user, hash); err != nil {
		return domain.User{}, err
	}
	return user, nil
}
func (s *Service) Account(ctx context.Context, id string) (domain.User, error) {
	return s.repo.Get(ctx, id)
}
func (s *Service) Credentials(ctx context.Context, email string) (domain.User, string, error) {
	return s.repo.Credentials(ctx, stringutil.NormalizeEmail(email))
}
func (s *Service) Get(ctx context.Context, actor domain.Actor, id string) (domain.User, error) {
	if !actor.CanAccess(id) {
		return domain.User{}, apperror.AccessDenied()
	}
	if actor.ID == id && s.cache != nil {
		user, ok := s.cache.Get(ctx, id)
		if ok {
			return user, nil
		}
	}
	return s.repo.Get(ctx, id)
}
func (s *Service) List(ctx context.Context, actor domain.Actor, query pagination.Query) ([]domain.User, pagination.Meta, error) {
	if actor.Role != "admin" {
		return nil, pagination.Meta{}, apperror.AccessDenied()
	}
	if err := query.Validate(); err != nil {
		return nil, pagination.Meta{}, err
	}
	users, total, err := s.repo.List(ctx, query)
	return users, pagination.NewMeta(query, total), err
}
func (s *Service) Update(ctx context.Context, actor domain.Actor, id, name string) (domain.User, error) {
	if !actor.CanAccess(id) {
		return domain.User{}, apperror.AccessDenied()
	}
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 100 {
		return domain.User{}, apperror.Invalid("name", "Use 1–100 characters")
	}
	user, err := s.repo.Update(ctx, id, name)
	if err == nil && s.cache != nil {
		s.cache.Invalidate(ctx, id)
	}
	return user, err
}
func (s *Service) Delete(ctx context.Context, actor domain.Actor, id string) error {
	if actor.Role != "admin" {
		return apperror.AccessDenied()
	}
	err := s.repo.Delete(ctx, id)
	if err == nil && s.cache != nil {
		s.cache.Invalidate(ctx, id)
	}
	return err
}
