package workers

import (
	"context"

	worker "github.com/basalam/backbone-worker-go"
	"github.com/basalam/go-service-template/internal/setup"
)

// StaleOrdersWorker is the template's example of a sharded polling worker:
// each runner owns the ids where id % runners == index (shard.Owns), so N
// runners split the table without coordination. One Work call = one
// iteration; the manager owns the loop, delay and panic recovery.
type StaleOrdersWorker struct {
	app *setup.App
}

// NewStaleOrdersWorker builds the worker.
func NewStaleOrdersWorker(app *setup.App) *StaleOrdersWorker {
	return &StaleOrdersWorker{app: app}
}

// Name identifies the worker for logs and `console worker:run`.
func (w *StaleOrdersWorker) Name() string { return "stale-orders" }

// Work performs one sweep. This example delegates to the service (which
// expires in bulk); a per-row worker would page ids and filter with
// shard.Owns(id).
func (w *StaleOrdersWorker) Work(ctx context.Context, shard worker.Shard) error {
	if !shard.Owns(0) {
		return nil // bulk sweep only needs one shard; others idle
	}
	n, err := w.app.Services.Orders.ExpireStale(ctx)
	if err != nil {
		return err
	}
	if n > 0 {
		w.app.Log.Info("stale orders expired", "count", n, "shard", shard.Index)
	}
	return nil
}
