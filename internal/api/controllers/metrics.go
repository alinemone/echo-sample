package controllers

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// MetricsController exposes Prometheus metrics behind a shared secret —
// the X-Metrics-Secret guard used across Basalam services.
type MetricsController struct {
	Secret string
}

// Handle serves /metrics when the secret matches.
func (ct *MetricsController) Handle(c echo.Context) error {
	if ct.Secret == "" || c.Request().Header.Get("X-Metrics-Secret") != ct.Secret {
		return echo.NewHTTPError(http.StatusForbidden, "invalid metrics secret")
	}
	promhttp.Handler().ServeHTTP(c.Response(), c.Request())
	return nil
}
