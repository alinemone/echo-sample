// Package controllers holds the unversioned system endpoints (health,
// metrics). Business endpoints live under api/v1, api/v2, ... — one package
// per version.
package controllers

import (
	"net/http"

	"github.com/basalam/go-service-template/internal/setup"
	"github.com/labstack/echo/v4"
)

// HealthController answers /health-check by pinging every registered
// database and redis — the same contract as the Python services.
type HealthController struct {
	App *setup.App
}

// Handle reports per-dependency status; any failure flips the HTTP status
// to 503 so orchestrators recycle the pod.
func (ct *HealthController) Handle(c echo.Context) error {
	ctx := c.Request().Context()
	status := http.StatusOK
	databases := map[string]string{}

	for _, name := range ct.App.DBs.Names() {
		db, _ := ct.App.DBs.Get(name)
		if err := db.Health(ctx); err != nil {
			databases[name] = "down: " + err.Error()
			status = http.StatusServiceUnavailable
		} else {
			databases[name] = "up"
		}
	}

	redisStatus := "up"
	if err := ct.App.Cache.Ping(ctx); err != nil {
		redisStatus = "down: " + err.Error()
		status = http.StatusServiceUnavailable
	}

	body := map[string]any{
		"status":    map[int]string{http.StatusOK: "ok"}[status],
		"databases": databases,
		"redis":     redisStatus,
	}
	if status != http.StatusOK {
		body["status"] = "degraded"
	}
	return c.JSON(status, body)
}
