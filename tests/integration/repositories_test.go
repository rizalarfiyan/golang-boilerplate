//go:build integration

package integration_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rizalarfiyan/golang-boilerplate/internal/app"
	"github.com/rizalarfiyan/golang-boilerplate/internal/config"
	sessions "github.com/rizalarfiyan/golang-boilerplate/internal/modules/auth/repository/postgres"
	"github.com/rizalarfiyan/golang-boilerplate/internal/modules/user/domain"
	"github.com/rizalarfiyan/golang-boilerplate/internal/modules/user/repository/cached"
	users "github.com/rizalarfiyan/golang-boilerplate/internal/modules/user/repository/postgres"
	cache "github.com/rizalarfiyan/golang-boilerplate/internal/platform/cache/redis"
	"github.com/rizalarfiyan/golang-boilerplate/internal/shared/pagination"
	"github.com/rizalarfiyan/golang-boilerplate/tests/testenv"
	"github.com/rs/zerolog"
)

func TestRepositoriesAndRefreshReuse(t *testing.T) {
	_, pool := testenv.Database(t)
	ctx := context.Background()
	repo := users.NewRepository(pool)
	now := time.Now().UTC()
	user := domain.User{ID: uuid.NewString(), Name: "Ana", Email: "ana@example.com", Role: "admin", CreatedAt: now, UpdatedAt: now}
	if err := repo.Create(ctx, user, "hash"); err != nil {
		t.Fatal(err)
	}
	if err := repo.Create(ctx, user, "hash"); err == nil {
		t.Fatal("duplicate account accepted")
	}
	for _, search := range []string{"Ana", "' OR 1=1 --", "%"} {
		items, total, err := repo.List(ctx, pagination.Query{Page: 1, Limit: 10, Search: search, SortBy: "created_at", SortOrder: "desc"})
		if err != nil {
			t.Fatal(err)
		}
		expected := int64(0)
		if search == "Ana" {
			expected = 1
		}
		if total != expected || int64(len(items)) != expected {
			t.Fatalf("search %q yielded %d", search, total)
		}
	}
	if err := repo.Delete(ctx, user.ID); err == nil {
		t.Fatal("last admin deleted")
	}
	sessionRepo := sessions.NewRepository(pool)
	id := uuid.NewString()
	if err := sessionRepo.Create(ctx, id, user.ID, "old-hash", now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	results := make(chan bool, 2)
	for i := 0; i < 2; i++ {
		wg.Go(func() {
			rotated, err := sessionRepo.Rotate(ctx, id, user.ID, "old-hash", uuid.NewString())
			if err != nil {
				t.Error(err)
			}
			results <- rotated
		})
	}
	wg.Wait()
	close(results)
	success := 0
	for result := range results {
		if result {
			success++
		}
	}
	if success != 1 {
		t.Fatalf("%d rotations succeeded", success)
	}
	if ok, err := sessionRepo.Rotate(ctx, id, user.ID, "old-hash", "replacement"); err != nil || ok {
		t.Fatal("reused session accepted")
	}
	if err := sessionRepo.Create(ctx, uuid.NewString(), uuid.NewString(), "orphan", now); err == nil {
		t.Fatal("orphan session accepted")
	}
	// The failed account reference must roll back the session transaction.
	var count int
	pool.QueryRow(ctx, "SELECT count(*) FROM sessions").Scan(&count)
	if count != 1 {
		t.Fatalf("unexpected session count %d", count)
	}
	if err := sessionRepo.Revoke(ctx, id, user.ID); err != nil {
		t.Fatal(err)
	}
	expired := uuid.NewString()
	if err := sessionRepo.Create(ctx, expired, user.ID, "expired", now.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	if count, err := sessionRepo.Prune(ctx, 100); err != nil || count != 1 {
		t.Fatalf("prune %d %v", count, err)
	}
	if count, err := sessionRepo.Prune(ctx, 100); err != nil || count != 0 {
		t.Fatal("prune is not idempotent")
	}
}
func TestCachePopulationAndInvalidation(t *testing.T) {
	_, pool := testenv.Database(t)
	ctx := context.Background()
	repo := users.NewRepository(pool)
	user := domain.User{ID: uuid.NewString(), Name: "Before", Email: "cache@example.com", Role: "user", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	if err := repo.Create(ctx, user, "hash"); err != nil {
		t.Fatal(err)
	}
	address := os.Getenv("TEST_REDIS_ADDR")
	if address == "" {
		t.Fatal("TEST_REDIS_ADDR is required")
	}
	client := cache.New(&config.Config{AppName: uuid.NewString(), Environment: "test", RedisEnabled: true, RedisAddr: address, RedisTimeout: time.Second, CacheTTL: time.Minute}, zerolog.Nop())
	defer client.Shutdown()
	cachedRepo := cached.NewRepository(repo, client)
	profiles := cached.NewProfiles(cachedRepo)
	if _, err := cachedRepo.Get(ctx, user.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Update(ctx, user.ID, "After"); err != nil {
		t.Fatal(err)
	}
	value, err := cachedRepo.Get(ctx, user.ID)
	if err != nil || value.Name != "Before" {
		t.Fatal("cache miss after population")
	}
	profiles.Invalidate(ctx, user.ID)
	value, err = cachedRepo.Get(ctx, user.ID)
	if err != nil || value.Name != "After" {
		t.Fatal("cache invalidation failed")
	}
	unavailable := cache.New(&config.Config{RedisEnabled: true, RedisAddr: "127.0.0.1:1", RedisTimeout: time.Millisecond, CacheTTL: time.Minute}, zerolog.Nop())
	defer unavailable.Shutdown()
	if _, err := cached.NewRepository(repo, unavailable).Get(ctx, user.ID); err != nil {
		t.Fatal("cache failure prevented fallback")
	}
}

func TestConcurrentAdminDeletion(t *testing.T) {
	_, pool := testenv.Database(t)
	repo := users.NewRepository(pool)
	ctx := context.Background()
	ids := []string{uuid.NewString(), uuid.NewString()}
	for i, id := range ids {
		u := domain.User{ID: id, Name: "Admin", Email: fmt.Sprintf("admin%d@example.com", i), Role: "admin", CreatedAt: time.Now(), UpdatedAt: time.Now()}
		if err := repo.Create(ctx, u, "hash"); err != nil {
			t.Fatal(err)
		}
	}
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for _, id := range ids {
		wg.Go(func() { results <- repo.Delete(ctx, id) })
	}
	wg.Wait()
	close(results)
	success := 0
	for err := range results {
		if err == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatalf("deleted %d admins", success)
	}
}
func TestMigrationRoundtripAndStartupValidation(t *testing.T) {
	dsn, _ := testenv.Database(t)
	t.Setenv("DATABASE_URL", dsn)
	t.Setenv("JWT_SECRET", base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{42}, 32)))
	t.Setenv("APP_ENV", "test")
	t.Setenv("REDIS_ENABLED", "false")
	application, err := app.Bootstrap()
	if err != nil {
		t.Fatal(err)
	}
	application.Close()
	for _, destination := range []string{"-1", "last"} {
		command := exec.Command("go", "tool", "tern", "migrate", "--migrations", "migrations", "--conn-string", dsn, "--destination", destination)
		command.Dir = testenv.Root()
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("migration %v %s", err, output)
		}
		application, err = app.Bootstrap()
		if destination == "-1" {
			if err == nil {
				application.Close()
				t.Fatal("startup accepted missing schema")
			}
		} else {
			if err != nil {
				t.Fatal(err)
			}
			application.Close()
		}
	}
}
