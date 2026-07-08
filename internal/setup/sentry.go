package setup

import (
	"fmt"
	"time"

	"github.com/getsentry/sentry-go"
)

// InitSentry starts Sentry in every entrypoint, mirroring the Python
// services (skipped when no DSN is configured — local development).
// The returned func flushes pending events; defer it in main.
func InitSentry(cfg *Settings) (flush func(), err error) {
	if cfg.SentryDSN == "" {
		return func() {}, nil
	}
	if err := sentry.Init(sentry.ClientOptions{
		Dsn:         cfg.SentryDSN,
		Environment: cfg.AppEnv,
		Release:     cfg.AppName,
	}); err != nil {
		return nil, fmt.Errorf("setup: sentry init: %w", err)
	}
	return func() { sentry.Flush(2 * time.Second) }, nil
}
