package workers

import (
	"time"

	worker "github.com/basalam/backbone-worker-go"
	"github.com/basalam/go-service-template/internal/setup"
)

// RegisterWorkers declares every sharded loop worker of the service.
func RegisterWorkers(m *worker.Manager, app *setup.App) {
	m.Register(NewStaleOrdersWorker(app),
		worker.WithRunners(1),
		worker.WithDelay(time.Minute),
	)
}
