//go:build integration || e2e

package testenv

import (
	"context"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Root() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Clean(filepath.Join(filepath.Dir(file), "../.."))
}
func Database(t *testing.T) (string, *pgxpool.Pool) {
	t.Helper()
	source := os.Getenv("TEST_DATABASE_URL")
	if source == "" {
		t.Fatal("TEST_DATABASE_URL must point to an isolated test PostgreSQL service")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	admin, err := pgxpool.New(ctx, source)
	if err != nil {
		t.Fatal(err)
	}
	name := "starter_test_" + uuid.NewString()
	name = stringReplace(name)
	if _, err = admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		admin.Close()
		t.Fatal(err)
	}
	parsed, err := url.Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	parsed.Path = "/" + name
	dsn := parsed.String()
	command := exec.CommandContext(ctx, "go", "tool", "tern", "migrate", "--migrations", "migrations", "--conn-string", dsn)
	command.Dir = Root()
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("migration failed: %v %s", err, output)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		_, err := admin.Exec(context.Background(), "DROP DATABASE "+name+" WITH (FORCE)")
		admin.Close()
		if err != nil {
			t.Errorf("cleanup failed: %v", err)
		}
	})
	return dsn, pool
}
func stringReplace(value string) string {
	result := []byte(value)
	for i, c := range result {
		if c == '-' {
			result[i] = '_'
		}
	}
	return string(result)
}
