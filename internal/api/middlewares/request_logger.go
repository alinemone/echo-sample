// Package middlewares holds service-local Echo middleware. App-wide
// cross-cutting middleware (auth, client secrets) comes from backbone.
package middlewares

import (
	"log/slog"
	"time"

	auth "github.com/basalam/backbone-auth-go"
	"github.com/labstack/echo/v4"
)

// RequestLogger emits one structured access-log line per request, including
// the authenticated user id when present.
func RequestLogger(log *slog.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()
			err := next(c)
			if err != nil {
				// Let the error handler set the status before logging it.
				c.Error(err)
			}

			attrs := []any{
				"method", c.Request().Method,
				"path", c.Request().URL.Path,
				"status", c.Response().Status,
				"duration_ms", time.Since(start).Milliseconds(),
				"request_id", c.Response().Header().Get(echo.HeaderXRequestID),
			}
			if u, ok := auth.CurrentUser(c.Request().Context()); ok {
				attrs = append(attrs, "user_id", u.ID)
			}
			if client, ok := auth.ClientName(c.Request().Context()); ok {
				attrs = append(attrs, "client", client)
			}
			log.Info("http request", attrs...)
			return nil
		}
	}
}
