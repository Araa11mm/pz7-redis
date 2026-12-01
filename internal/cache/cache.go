package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// ErrNotFound означает, что ключ отсутствует или его TTL истёк.
var ErrNotFound = redis.Nil

type Cache struct {
	rdb *redis.Client
}

func New(addr string) *Cache {
	rdb := redis.NewClient(&redis.Options{
		Addr:                  addr,
		DB:                    0,
		DialTimeout:           3 * time.Second,
		ReadTimeout:           3 * time.Second,
		WriteTimeout:          3 * time.Second,
		ContextTimeoutEnabled: true,
	})

	return &Cache{rdb: rdb}
}

func (c *Cache) Ping(ctx context.Context) error {
	return c.rdb.Ping(ctx).Err()
}

func (c *Cache) Close() error {
	return c.rdb.Close()
}

func (c *Cache) Set(
	ctx context.Context,
	key string,
	value string,
	ttl time.Duration,
) error {
	return c.rdb.Set(ctx, key, value, ttl).Err()
}

func (c *Cache) Get(
	ctx context.Context,
	key string,
) (string, error) {
	return c.rdb.Get(ctx, key).Result()
}

func (c *Cache) TTL(
	ctx context.Context,
	key string,
) (time.Duration, error) {
	return c.rdb.TTL(ctx, key).Result()
}
