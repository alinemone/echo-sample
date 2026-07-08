package jobs

import (
	"time"

	scheduler "github.com/basalam/backbone-scheduler-go"
	"github.com/basalam/go-service-template/internal/setup"
)

// RegisterJobs declares the service's cron schedule (timezone comes from
// the scheduler: Asia/Tehran by default).
func RegisterJobs(s *scheduler.Scheduler, app *setup.App) error {
	return s.Cron("*/5 * * * *", "expire-stale-orders",
		ExpireStaleOrders(app),
		scheduler.WithSkipIfRunning(),
		scheduler.WithTimeout(4*time.Minute),
	)
}
