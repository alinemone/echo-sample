// Package api assembles the Echo server: middleware chain, error handler,
// system endpoints and versioned route trees.
package api

import (
	auth "github.com/basalam/backbone-auth-go"
	errs "github.com/basalam/backbone-errors-go"
	"github.com/basalam/go-service-template/internal/api/controllers"
	"github.com/basalam/go-service-template/internal/api/middlewares"
	v1 "github.com/basalam/go-service-template/internal/api/v1"
	"github.com/basalam/go-service-template/internal/setup"
	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
)

// NewServer builds the HTTP server. The middleware order mirrors the Python
// Boot pipeline: recover → request id → access log → auth (optional,
// parse-if-present) → client secrets → routes; all errors funnel into the
// single errs handler.
func NewServer(app *setup.App) *echo.Echo {
	e := echo.New()
	e.HideBanner = false
	e.HidePort = false

	e.HTTPErrorHandler = errs.EchoHTTPErrorHandler(errs.HandlerConfig{
		Debug:      app.Cfg.Debug,
		Sentry:     app.Cfg.SentryDSN != "",
		Translator: app.Translator,
	})
	e.Validator = errs.NewEchoValidator()

	e.Use(echomw.Recover())
	e.Use(echomw.RequestID())
	e.Use(middlewares.RequestLogger(app.Log))
	e.Use(auth.Middleware(setup.AuthMiddlewareConfig(app.Cfg, app.Auth)))
	e.Use(auth.ClientSecretMiddleware(app.Cfg.ClientSecrets))

	health := controllers.HealthController{App: app}
	metrics := controllers.MetricsController{Secret: app.Cfg.MetricsSecret}
	e.GET("/health-check", health.Handle)
	e.GET("/metrics", metrics.Handle)

	v1.RegisterRoutes(e.Group("/v1"), app)
	// v2 goes here when it exists:
	// v2.RegisterRoutes(e.Group("/v2"), app)

	return e
}
