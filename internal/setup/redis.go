package setup

import (
	"context"
	"fmt"
	"net"
	"strconv"

	"github.com/basalam/backbone-redis-cache-go"
	"github.com/redis/go-redis/v9"
)

// Redis connects the service cache (verified with a ping) and wraps it in
// the typed rediscache layer, key-prefixed with the app name.
func Redis(ctx context.Context, cfg *Settings) (*rediscache.Cache, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     net.JoinHostPort(cfg.RedisHost, strconv.Itoa(cfg.RedisPort)),
		DB:       cfg.RedisDB,
		Password: cfg.RedisPassword,
	})
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("setup: redis ping: %w", err)
	}
	return rediscache.New(rdb, rediscache.WithPrefix(cfg.AppName+":")), nil
}
