package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/rizalarfiyan/golang-boilerplate/internal/config"
	authmodule "github.com/rizalarfiyan/golang-boilerplate/internal/modules/auth"
	auth "github.com/rizalarfiyan/golang-boilerplate/internal/modules/auth/usecase"
	usermodule "github.com/rizalarfiyan/golang-boilerplate/internal/modules/user"
	user "github.com/rizalarfiyan/golang-boilerplate/internal/modules/user/usecase"
	database "github.com/rizalarfiyan/golang-boilerplate/internal/platform/database/postgres"
	"github.com/rizalarfiyan/golang-boilerplate/internal/platform/logger"
	transport "github.com/rizalarfiyan/golang-boilerplate/internal/transport/http"
	"github.com/rs/zerolog"
	"github.com/samber/do/v2"
)

type Application struct {
	Injector *do.RootScope
	Config   *config.Config
	HTTP     *fiber.App
	log      zerolog.Logger
	cancel   context.CancelFunc
}

func Bootstrap() (*Application, error) {
	root, cancel := context.WithCancel(context.Background())
	injector := do.New(config.Package, logger.Package, database.Package, usermodule.Package, authmodule.Package,
		do.Package(do.Lazy(func(i do.Injector) (*fiber.App, error) {
			return transport.NewServer(do.MustInvoke[*config.Config](i), transport.NewHandler(do.MustInvoke[*user.Service](i), do.MustInvoke[*auth.Service](i), do.MustInvoke[*database.Database](i)), do.MustInvoke[zerolog.Logger](i), root)
		})))
	server, err := do.Invoke[*fiber.App](injector)
	if err != nil {
		cancel()
		injector.Shutdown()
		return nil, fmt.Errorf("startup dependency initialization failed: %w", err)
	}
	return &Application{injector, do.MustInvoke[*config.Config](injector), server, do.MustInvoke[zerolog.Logger](injector), cancel}, nil
}
func (a *Application) Run(ctx context.Context) error {
	listener, err := net.Listen("tcp", net.JoinHostPort(a.Config.Host, strconv.Itoa(a.Config.Port)))
	if err != nil {
		return err
	}
	result := make(chan error, 1)
	go func() { result <- a.HTTP.Listener(listener, fiber.ListenConfig{DisableStartupMessage: true}) }()
	select {
	case err = <-result:
		return err
	case <-ctx.Done():
		// Cancel outstanding request contexts at the drain deadline. Fiber waits for handlers before resources close.
		timer := time.AfterFunc(a.Config.ShutdownTimeout, a.cancel)
		shutdownErr := a.HTTP.Shutdown()
		timer.Stop()
		a.cancel()
		if shutdownErr != nil {
			a.log.Error().Msg("HTTP shutdown failed")
		}
		return shutdownErr
	}
}
func (a *Application) Close() {
	a.cancel()
	report := a.Injector.Shutdown()
	if len(report.Errors) > 0 {
		a.log.Error().Msg("Dependency shutdown failed")
	}
}
func Main(ctx context.Context) error {
	a, err := Bootstrap()
	if err != nil {
		return err
	}
	defer a.Close()
	err = a.Run(ctx)
	if errors.Is(err, context.Canceled) {
		return nil
	}
	return err
}
