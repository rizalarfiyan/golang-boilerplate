package redis

import (
	"context"
	"time"

	"github.com/bytedance/sonic"
	"github.com/redis/go-redis/v9"
	"github.com/rizalarfiyan/golang-boilerplate/internal/config"
	"github.com/rs/zerolog"
)

type Cache struct {
	client       *redis.Client
	prefix       string
	ttl, timeout time.Duration
	log          zerolog.Logger
}

func New(cfg *config.Config, log zerolog.Logger) *Cache {
	cache := &Cache{prefix: cfg.AppName + ":" + cfg.Environment + ":", ttl: cfg.CacheTTL, timeout: cfg.RedisTimeout, log: log}
	if cfg.RedisEnabled {
		cache.client = redis.NewClient(&redis.Options{Addr: cfg.RedisAddr, Password: cfg.RedisPassword, DB: cfg.RedisDB, DialTimeout: cfg.RedisTimeout, ReadTimeout: cfg.RedisTimeout, WriteTimeout: cfg.RedisTimeout, ContextTimeoutEnabled: true, MaxRetries: -1})
	}
	return cache
}
func (c *Cache) Get(ctx context.Context, key string, value any) bool {
	if c.client == nil {
		return false
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	data, err := c.client.Get(ctx, c.prefix+key).Bytes()
	if err != nil {
		return false
	}
	return sonic.Unmarshal(data, value) == nil
}
func (c *Cache) Set(ctx context.Context, key string, value any) {
	if c.client == nil {
		return
	}
	data, err := sonic.Marshal(value)
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	if err = c.client.Set(ctx, c.prefix+key, data, c.ttl).Err(); err != nil {
		c.log.Warn().Msg("Cache population failed")
	}
}
func (c *Cache) Delete(ctx context.Context, key string) {
	if c.client == nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	if err := c.client.Del(ctx, c.prefix+key).Err(); err != nil {
		c.log.Warn().Msg("Cache invalidation failed")
	}
}
func (c *Cache) Shutdown() error {
	if c.client != nil {
		return c.client.Close()
	}
	return nil
}
