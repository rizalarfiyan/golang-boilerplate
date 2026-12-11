package usecase_test

import (
	"context"
	"testing"

	"github.com/rizalarfiyan/golang-boilerplate/internal/modules/user/domain"
	"github.com/rizalarfiyan/golang-boilerplate/internal/modules/user/usecase"
	"github.com/rizalarfiyan/golang-boilerplate/internal/shared/apperror"
	"github.com/rizalarfiyan/golang-boilerplate/internal/shared/pagination"
)

type repository struct {
	users   map[string]domain.User
	failure error
}

func (r *repository) Create(_ context.Context, u domain.User, _ string) error {
	if r.failure != nil {
		return r.failure
	}
	r.users[u.ID] = u
	return nil
}
func (r *repository) Get(_ context.Context, id string) (domain.User, error) {
	if r.failure != nil {
		return domain.User{}, r.failure
	}
	u, ok := r.users[id]
	if !ok {
		return u, apperror.Missing("USER")
	}
	return u, nil
}
func (r *repository) Credentials(ctx context.Context, email string) (domain.User, string, error) {
	for _, u := range r.users {
		if u.Email == email {
			return u, "hash", nil
		}
	}
	return domain.User{}, "", apperror.Missing("USER")
}
func (r *repository) List(_ context.Context, _ pagination.Query) ([]domain.User, int64, error) {
	result := []domain.User{}
	for _, u := range r.users {
		result = append(result, u)
	}
	return result, int64(len(result)), r.failure
}
func (r *repository) Update(ctx context.Context, id, name string) (domain.User, error) {
	u, err := r.Get(ctx, id)
	if err != nil {
		return u, err
	}
	u.Name = name
	r.users[id] = u
	return u, nil
}
func (r *repository) Delete(_ context.Context, id string) error {
	delete(r.users, id)
	return r.failure
}

type hasher struct{ failure error }

func (h hasher) Hash(string) (string, error) { return "hash", h.failure }

type cache struct {
	user        domain.User
	invalidated bool
}

func (c *cache) Get(context.Context, string) (domain.User, bool) { return c.user, c.user.ID != "" }
func (c *cache) Invalidate(context.Context, string)              { c.invalidated = true }
func TestAccountLifecycleAndAuthorization(t *testing.T) {
	ctx := context.Background()
	r := &repository{users: map[string]domain.User{}}
	c := &cache{}
	s := usecase.NewService(r, hasher{}, c)
	u, err := s.Create(ctx, usecase.CreateInput{Name: " Ana ", Email: " ANA@Example.com ", Password: "secret"}, "user")
	if err != nil {
		t.Fatal(err)
	}
	if u.Name != "Ana" || u.Email != "ana@example.com" || u.ID == "" {
		t.Fatalf("unexpected account: %+v", u)
	}
	owner := domain.Actor{ID: u.ID, Role: "user"}
	admin := domain.Actor{ID: "admin", Role: "admin"}
	stranger := domain.Actor{ID: "other", Role: "user"}
	for _, actor := range []domain.Actor{owner, admin} {
		if _, err = s.Get(ctx, actor, u.ID); err != nil {
			t.Fatal(err)
		}
	}
	c.user = u
	if _, err = s.Get(ctx, owner, u.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Get(ctx, stranger, u.ID); err == nil {
		t.Fatal("foreign profile allowed")
	}
	if _, err = s.Update(ctx, stranger, u.ID, "New"); err == nil {
		t.Fatal("foreign update allowed")
	}
	updated, err := s.Update(ctx, owner, u.ID, " New ")
	if err != nil || updated.Name != "New" || !c.invalidated {
		t.Fatalf("update failed: %+v %v", updated, err)
	}
	if _, err = s.Update(ctx, owner, u.ID, ""); err == nil {
		t.Fatal("empty name accepted")
	}
	q := pagination.Query{Page: 1, Limit: 10, SortBy: "created_at", SortOrder: "desc"}
	if _, _, err = s.List(ctx, owner, q); err == nil {
		t.Fatal("non-admin list allowed")
	}
	if _, _, err = s.List(ctx, admin, pagination.Query{}); err == nil {
		t.Fatal("invalid pagination allowed")
	}
	items, meta, err := s.List(ctx, admin, q)
	if err != nil || len(items) != 1 || meta.Total != 1 {
		t.Fatalf("list failed %v", err)
	}
	if _, hash, err := s.Credentials(ctx, " ANA@EXAMPLE.COM "); err != nil || hash != "hash" {
		t.Fatal("credential normalization failed")
	}
	if _, err = s.Account(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	if err = s.Delete(ctx, owner, u.ID); err == nil {
		t.Fatal("non-admin delete allowed")
	}
	if err = s.Delete(ctx, admin, u.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Account(ctx, u.ID); err == nil {
		t.Fatal("deleted account found")
	}
}
func TestAccountValidationAndFailures(t *testing.T) {
	ctx := context.Background()
	r := &repository{users: map[string]domain.User{}}
	s := usecase.NewService(r, hasher{}, nil)
	for _, input := range []usecase.CreateInput{{Name: "", Email: "a@example.com"}, {Name: "A", Email: "invalid"}, {Name: "A", Email: "é@example.com"}} {
		if _, err := s.Create(ctx, input, "user"); err == nil {
			t.Fatalf("accepted %+v", input)
		}
	}
	valid := usecase.CreateInput{Name: "A", Email: "a@example.com"}
	if _, err := s.Create(ctx, valid, "root"); err == nil {
		t.Fatal("invalid role accepted")
	}
	failure := apperror.New(apperror.Unavailable, "TEST", "Unavailable")
	s = usecase.NewService(r, hasher{failure}, nil)
	if _, err := s.Create(ctx, valid, "user"); err == nil {
		t.Fatal("hash failure lost")
	}
	r.failure = failure
	s = usecase.NewService(r, hasher{}, nil)
	if _, err := s.Create(ctx, valid, "user"); err == nil {
		t.Fatal("storage failure lost")
	}
	if _, err := s.Update(ctx, domain.Actor{Role: "admin"}, "missing", "valid"); err == nil {
		t.Fatal("update failure lost")
	}
}
