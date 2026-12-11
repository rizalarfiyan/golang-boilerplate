package logger

import (
	"os"

	"github.com/rizalarfiyan/golang-boilerplate/internal/config"
	"github.com/rs/zerolog"
	"github.com/samber/do/v2"
)

var Package = do.Package(do.Lazy(func(i do.Injector) (zerolog.Logger, error) {
	cfg := do.MustInvoke[*config.Config](i)
	level, err := zerolog.ParseLevel(cfg.LogLevel)
	if err != nil {
		return zerolog.Logger{}, err
	}
	var output = zerolog.New(os.Stdout)
	if cfg.LogFormat == "console" {
		output = zerolog.New(zerolog.ConsoleWriter{Out: os.Stdout})
	}
	return output.Level(level).With().Timestamp().Str("service", cfg.AppName).Str("environment", cfg.Environment).Logger(), nil
}))
