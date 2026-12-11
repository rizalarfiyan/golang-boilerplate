package auth

import (
	"github.com/rizalarfiyan/golang-boilerplate/internal/config"
	repository "github.com/rizalarfiyan/golang-boilerplate/internal/modules/auth/repository/postgres"
	"github.com/rizalarfiyan/golang-boilerplate/internal/modules/auth/usecase"
	user "github.com/rizalarfiyan/golang-boilerplate/internal/modules/user/usecase"
	database "github.com/rizalarfiyan/golang-boilerplate/internal/platform/database/postgres"
	token "github.com/rizalarfiyan/golang-boilerplate/internal/platform/security/jwt"
	"github.com/rizalarfiyan/golang-boilerplate/internal/platform/security/password"
	"github.com/samber/do/v2"
)

var Package = do.Package(
	do.Lazy(func(i do.Injector) (*token.Manager, error) { return token.New(do.MustInvoke[*config.Config](i)), nil }),
	do.Lazy(func(i do.Injector) (usecase.Sessions, error) {
		return repository.NewRepository(do.MustInvoke[*database.Database](i).Pool), nil
	}),
	do.Lazy(func(i do.Injector) (*usecase.Service, error) {
		return usecase.NewService(do.MustInvoke[*user.Service](i), do.MustInvoke[usecase.Sessions](i), do.MustInvoke[*token.Manager](i), do.MustInvoke[*password.Hasher](i), do.MustInvoke[*config.Config](i).RefreshTTL)
	}),
)
