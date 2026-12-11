package config

import (
	"encoding/base64"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
	"github.com/samber/do/v2"
)

type Config struct {
	AppName                 string        `koanf:"APP_NAME" validate:"required"`
	Environment             string        `koanf:"APP_ENV" validate:"oneof=development staging production test"`
	Host                    string        `koanf:"APP_HOST" validate:"required"`
	Port                    int           `koanf:"APP_PORT" validate:"min=1,max=65535"`
	DatabaseURL             string        `koanf:"DATABASE_URL" validate:"required"`
	DatabaseMaxConns        int32         `koanf:"DATABASE_MAX_CONNS" validate:"min=1"`
	DatabaseMinConns        int32         `koanf:"DATABASE_MIN_CONNS" validate:"min=0"`
	DatabaseMaxConnLifetime time.Duration `koanf:"DATABASE_MAX_CONN_LIFETIME" validate:"gt=0"`
	DatabaseMaxConnIdleTime time.Duration `koanf:"DATABASE_MAX_CONN_IDLE_TIME" validate:"gt=0"`
	RedisEnabled            bool          `koanf:"REDIS_ENABLED"`
	RedisAddr               string        `koanf:"REDIS_ADDR" validate:"required"`
	RedisPassword           string        `koanf:"REDIS_PASSWORD"`
	RedisDB                 int           `koanf:"REDIS_DB" validate:"min=0"`
	RedisTimeout            time.Duration `koanf:"REDIS_TIMEOUT" validate:"gt=0"`
	CacheTTL                time.Duration `koanf:"CACHE_DEFAULT_TTL" validate:"gt=0"`
	JWTSecret               string        `koanf:"JWT_SECRET" validate:"required"`
	JWTIssuer               string        `koanf:"JWT_ISSUER" validate:"required"`
	JWTAudience             string        `koanf:"JWT_AUDIENCE" validate:"required"`
	AccessTTL               time.Duration `koanf:"JWT_ACCESS_TTL" validate:"gt=0"`
	RefreshTTL              time.Duration `koanf:"JWT_REFRESH_TTL" validate:"gt=0"`
	ReadTimeout             time.Duration `koanf:"HTTP_READ_TIMEOUT" validate:"gt=0"`
	WriteTimeout            time.Duration `koanf:"HTTP_WRITE_TIMEOUT" validate:"gt=0"`
	IdleTimeout             time.Duration `koanf:"HTTP_IDLE_TIMEOUT" validate:"gt=0"`
	RequestTimeout          time.Duration `koanf:"HTTP_REQUEST_TIMEOUT" validate:"gt=0"`
	ShutdownTimeout         time.Duration `koanf:"SHUTDOWN_TIMEOUT" validate:"gt=0"`
	BodyLimit               int           `koanf:"HTTP_BODY_LIMIT" validate:"gt=0"`
	LogLevel                string        `koanf:"LOG_LEVEL" validate:"oneof=debug info warn error"`
	LogFormat               string        `koanf:"LOG_FORMAT" validate:"oneof=json console"`
	CORSOrigins             string        `koanf:"CORS_ALLOWED_ORIGINS"`
	TrustedProxies          string        `koanf:"TRUSTED_PROXIES"`
	LoginRate               int           `koanf:"RATE_LOGIN" validate:"gt=0"`
	RegisterRate            int           `koanf:"RATE_REGISTER" validate:"gt=0"`
	RefreshRate             int           `koanf:"RATE_REFRESH" validate:"gt=0"`
}

var Package = do.Package(do.Lazy(func(do.Injector) (*Config, error) { return Load(os.Getenv("CONFIG_FILE"), os.Getenv("DOTENV_FILE")) }))

func Load(configPath, dotenvPath string) (*Config, error) {
	k := koanf.New(".")
	defaults := map[string]any{"APP_NAME": "golang-starter", "APP_ENV": "development", "APP_HOST": "0.0.0.0", "APP_PORT": 8080, "DATABASE_MAX_CONNS": 20, "DATABASE_MIN_CONNS": 2, "DATABASE_MAX_CONN_LIFETIME": "1h", "DATABASE_MAX_CONN_IDLE_TIME": "15m", "REDIS_ENABLED": true, "REDIS_ADDR": "localhost:6379", "REDIS_DB": 0, "REDIS_TIMEOUT": "1s", "CACHE_DEFAULT_TTL": "5m", "JWT_ISSUER": "golang-starter", "JWT_AUDIENCE": "golang-starter-api", "JWT_ACCESS_TTL": "15m", "JWT_REFRESH_TTL": "168h", "HTTP_READ_TIMEOUT": "10s", "HTTP_WRITE_TIMEOUT": "15s", "HTTP_IDLE_TIMEOUT": "60s", "HTTP_REQUEST_TIMEOUT": "10s", "SHUTDOWN_TIMEOUT": "30s", "HTTP_BODY_LIMIT": 2097152, "LOG_LEVEL": "info", "LOG_FORMAT": "json", "RATE_LOGIN": 10, "RATE_REGISTER": 5, "RATE_REFRESH": 30}
	if err := k.Load(confmap.Provider(defaults, "."), nil); err != nil {
		return nil, err
	}
	if configPath != "" {
		if err := k.Load(file.Provider(configPath), yaml.Parser()); err != nil {
			return nil, fmt.Errorf("load configuration: %w", err)
		}
	}
	environment := k.String("APP_ENV")
	if value, ok := os.LookupEnv("APP_ENV"); ok {
		environment = value
	}
	if dotenvPath != "" {
		if environment != "development" {
			return nil, fmt.Errorf("dotenv requires development environment")
		}
		values, err := godotenv.Read(dotenvPath)
		if err != nil {
			return nil, fmt.Errorf("load dotenv: %w", err)
		}
		mapped := map[string]any{}
		for key, value := range values {
			mapped[key] = value
		}
		if err = k.Load(confmap.Provider(mapped, "."), nil); err != nil {
			return nil, err
		}
	}
	environmentValues := map[string]any{}
	for _, entry := range os.Environ() {
		key, value, _ := strings.Cut(entry, "=")
		environmentValues[key] = value
	}
	if err := k.Load(confmap.Provider(environmentValues, "."), nil); err != nil {
		return nil, err
	}
	var cfg Config
	if err := k.Unmarshal("", &cfg); err != nil {
		return nil, fmt.Errorf("invalid configuration types")
	}
	if err := validator.New().Struct(cfg); err != nil {
		return nil, fmt.Errorf("missing or invalid configuration fields")
	}
	secret, err := base64.StdEncoding.DecodeString(cfg.JWTSecret)
	if err != nil || len(secret) < 32 {
		return nil, fmt.Errorf("JWT_SECRET must encode at least 32 random bytes using base64")
	}
	if cfg.DatabaseMinConns > cfg.DatabaseMaxConns || cfg.AccessTTL >= cfg.RefreshTTL {
		return nil, fmt.Errorf("invalid configuration bounds")
	}
	if dotenvPath != "" && cfg.Environment != "development" {
		return nil, fmt.Errorf("dotenv cannot change environment")
	}
	if cfg.Environment == "production" && cfg.LogFormat != "json" {
		return nil, fmt.Errorf("production requires JSON logging")
	}
	return &cfg, nil
}
