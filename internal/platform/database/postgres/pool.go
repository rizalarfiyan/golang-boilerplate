package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rizalarfiyan/golang-boilerplate/internal/config"
	"github.com/rizalarfiyan/golang-boilerplate/internal/shared/apperror"
	"github.com/samber/do/v2"
)

type Database struct{ Pool *pgxpool.Pool }

func Open(ctx context.Context, cfg *config.Config) (*Database, error) {
	settings, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		return nil, errors.New("invalid database configuration")
	}
	settings.MaxConns = cfg.DatabaseMaxConns
	settings.MinConns = cfg.DatabaseMinConns
	settings.MaxConnLifetime = cfg.DatabaseMaxConnLifetime
	settings.MaxConnIdleTime = cfg.DatabaseMaxConnIdleTime
	pool, err := pgxpool.NewWithConfig(ctx, settings)
	if err != nil {
		return nil, errors.New("database initialization failed")
	}
	db := &Database{pool}
	if err = pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, errors.New("database connection failed")
	}
	var version int
	if err = pool.QueryRow(ctx, "SELECT version FROM schema_version").Scan(&version); err != nil || version < 2 {
		pool.Close()
		return nil, errors.New("database migration required")
	}
	return db, nil
}
func (d *Database) Shutdown()                             { d.Pool.Close() }
func (d *Database) HealthCheck(ctx context.Context) error { return d.Pool.Ping(ctx) }

var Package = do.Package(do.Lazy(func(i do.Injector) (*Database, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return Open(ctx, do.MustInvoke[*config.Config](i))
}))

func Translate(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return apperror.Missing("USER")
	}
	var pgerr *pgconn.PgError
	if errors.As(err, &pgerr) {
		if pgerr.Code == "23505" {
			return apperror.New(apperror.Conflict, "EMAIL_EXISTS", "Email already registered")
		}
		if pgerr.Code == "23503" {
			return apperror.Denied()
		}
	}
	// Preserve only a public infrastructure classification. Driver errors can contain query values.
	return apperror.New(apperror.Unavailable, "DATABASE_UNAVAILABLE", "Database unavailable")
}
