package user

import (
	"github.com/rizalarfiyan/golang-boilerplate/internal/config"
	"github.com/rizalarfiyan/golang-boilerplate/internal/modules/user/repository/cached"
	repository "github.com/rizalarfiyan/golang-boilerplate/internal/modules/user/repository/postgres"
	"github.com/rizalarfiyan/golang-boilerplate/internal/modules/user/usecase"
	cache "github.com/rizalarfiyan/golang-boilerplate/internal/platform/cache/redis"
	database "github.com/rizalarfiyan/golang-boilerplate/internal/platform/database/postgres"
	"github.com/rizalarfiyan/golang-boilerplate/internal/platform/security/password"
	"github.com/rs/zerolog"
	"github.com/samber/do/v2"
)

var Package = do.Package(
	do.Lazy(func(i do.Injector) (*cache.Cache, error) {
		return cache.New(do.MustInvoke[*config.Config](i), do.MustInvoke[zerolog.Logger](i)), nil
	}),
	do.Lazy(func(do.Injector) (*password.Hasher, error) { return password.New(), nil }),
	do.Lazy(func(i do.Injector) (usecase.Repository, error) {
		return repository.NewRepository(do.MustInvoke[*database.Database](i).Pool), nil
	}),
	do.Lazy(func(i do.Injector) (*cached.Profiles, error) {
		return cached.NewProfiles(cached.NewRepository(do.MustInvoke[usecase.Repository](i), do.MustInvoke[*cache.Cache](i))), nil
	}),
	do.Lazy(func(i do.Injector) (*usecase.Service, error) {
		return usecase.NewService(do.MustInvoke[usecase.Repository](i), do.MustInvoke[*password.Hasher](i), do.MustInvoke[*cached.Profiles](i)), nil
	}),
)
