package cached

import (
	"context"

	"github.com/rizalarfiyan/golang-boilerplate/internal/modules/user/domain"
	"github.com/rizalarfiyan/golang-boilerplate/internal/modules/user/usecase"
	cache "github.com/rizalarfiyan/golang-boilerplate/internal/platform/cache/redis"
)

type Repository struct {
	usecase.Repository
	cache *cache.Cache
}

func NewRepository(repo usecase.Repository, cache *cache.Cache) *Repository {
	return &Repository{repo, cache}
}
func (r *Repository) Get(ctx context.Context, id string) (domain.User, error) {
	var user domain.User
	if r.cache.Get(ctx, "user:v1:"+id, &user) {
		return user, nil
	}
	user, err := r.Repository.Get(ctx, id)
	if err == nil {
		r.cache.Set(ctx, "user:v1:"+id, user)
	}
	return user, err
}

type Profiles struct{ repo *Repository }

func NewProfiles(repo *Repository) *Profiles { return &Profiles{repo} }
func (p *Profiles) Get(ctx context.Context, id string) (domain.User, bool) {
	user, err := p.repo.Get(ctx, id)
	return user, err == nil
}
func (p *Profiles) Invalidate(ctx context.Context, id string) {
	p.repo.cache.Delete(ctx, "user:v1:"+id)
}
