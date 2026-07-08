package setup

import (
	"context"
	"errors"
	"time"

	"github.com/basalam/backbone-auth-go"
	"github.com/basalam/backbone-redis-cache-go"
	"github.com/redis/go-redis/v9"
)

// Authenticator builds the whoami chain: HTTP call to the auth service,
// memoized in redis. In TEST_MODE no authenticator is needed at all.
func Authenticator(cfg *Settings, cache *rediscache.Cache) auth.Authenticator {
	httpAuth := auth.NewHTTPAuthenticator(cfg.AuthBaseURL, auth.WithPath(cfg.AuthWhoAmI))
	return auth.NewCachedAuthenticator(httpAuth, tokenCache{cache}, cfg.AuthCacheTTL)
}

// AuthMiddlewareConfig is the app-wide auth middleware setup: optional
// (parse-if-present, controllers enforce with Assure*), test-mode aware.
func AuthMiddlewareConfig(cfg *Settings, authenticator auth.Authenticator) auth.MiddlewareConfig {
	return auth.MiddlewareConfig{
		Authenticator: authenticator,
		TestMode:      cfg.TestMode,
		Optional:      true,
	}
}

// tokenCache adapts rediscache to the small auth.TokenCache interface,
// storing whoami bodies as raw bytes.
type tokenCache struct{ c *rediscache.Cache }

func (t tokenCache) Get(ctx context.Context, key string) ([]byte, bool, error) {
	data, err := t.c.Client().Get(ctx, t.c.Key(key)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return data, true, nil
}

func (t tokenCache) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	return t.c.Client().Set(ctx, t.c.Key(key), value, ttl).Err()
}
