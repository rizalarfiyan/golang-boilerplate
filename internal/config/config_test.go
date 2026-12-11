package config_test

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"

	"github.com/rizalarfiyan/golang-boilerplate/internal/config"
)

func TestConfigurationPrecedence(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("JWT_SECRET", base64.StdEncoding.EncodeToString(make([]byte, 32)))
	t.Setenv("DATABASE_URL", "postgres://example")
	directory := t.TempDir()
	yaml := filepath.Join(directory, "config.yaml")
	dotenv := filepath.Join(directory, ".env")
	os.WriteFile(yaml, []byte("APP_PORT: 9000\n"), 0600)
	os.WriteFile(dotenv, []byte("APP_PORT=9001\n"), 0600)
	cfg, err := config.Load(yaml, dotenv)
	if err != nil || cfg.Port != 9001 {
		t.Fatalf("dotenv precedence %v %+v", err, cfg)
	}
	t.Setenv("APP_PORT", "9002")
	cfg, err = config.Load(yaml, dotenv)
	if err != nil || cfg.Port != 9002 {
		t.Fatalf("OS precedence %v", err)
	}
	t.Setenv("APP_ENV", "production")
	if _, err = config.Load(yaml, dotenv); err == nil {
		t.Fatal("production dotenv accepted")
	}
	t.Setenv("JWT_SECRET", "short")
	if _, err = config.Load("", ""); err == nil {
		t.Fatal("invalid secret accepted")
	}
}
