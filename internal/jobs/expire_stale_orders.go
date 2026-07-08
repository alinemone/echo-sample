// Package jobs holds the cron jobs run by cmd/scheduler.
package jobs

import (
	"context"

	scheduler "github.com/basalam/backbone-scheduler-go"
	"github.com/basalam/go-service-template/internal/setup"
)

// ExpireStaleOrders returns the cron job that expires unpaid orders.
func ExpireStaleOrders(app *setup.App) scheduler.Job {
	return func(ctx context.Context) error {
		n, err := app.Services.Orders.ExpireStale(ctx)
		if err != nil {
			return err
		}
		app.Log.Info("expire-stale-orders finished", "expired", n)
		return nil
	}
}
