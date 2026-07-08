// The scheduler binary runs the cron jobs — the counterpart of the Python
// scheduler.py deployable.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	scheduler "github.com/basalam/backbone-scheduler-go"
	"github.com/basalam/go-service-template/internal/jobs"
	"github.com/basalam/go-service-template/internal/setup"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	app, err := setup.Build(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, "boot failed:", err)
		os.Exit(1)
	}
	defer app.Close()

	s := scheduler.New(
		scheduler.WithTimezone(app.Cfg.Timezone),
		scheduler.WithLogger(app.Log),
		scheduler.WithSentry(app.Cfg.SentryDSN != ""),
	)
	if err := jobs.RegisterJobs(s, app); err != nil {
		app.Log.Error("registering jobs failed", "error", err)
		os.Exit(1)
	}

	app.Log.Info("scheduler running", "jobs", s.Jobs(), "timezone", app.Cfg.Timezone)
	_ = s.Run(ctx)
}
