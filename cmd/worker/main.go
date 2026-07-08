// The worker binary runs the Kafka consumers and the sharded loop workers —
// the counterpart of the Python worker.py deployable.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	worker "github.com/basalam/backbone-worker-go"
	"github.com/basalam/go-service-template/internal/setup"
	"github.com/basalam/go-service-template/internal/workers"
	"golang.org/x/sync/errgroup"
)

func main() {
	only := flag.String("worker", "", "run a single loop worker by name (skips kafka consumers)")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	app, err := setup.Build(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, "boot failed:", err)
		os.Exit(1)
	}
	defer app.Close()

	manager := worker.NewManager(
		worker.WithLogger(app.Log),
		worker.WithSentry(app.Cfg.SentryDSN != ""),
	)
	workers.RegisterWorkers(manager, app)

	if *only != "" {
		if err := manager.RunWorker(ctx, *only); err != nil {
			app.Log.Error("worker failed", "error", err)
			os.Exit(1)
		}
		return
	}

	g, gctx := errgroup.WithContext(ctx)

	g.Go(func() error { return manager.Run(gctx) })

	g.Go(func() error {
		consumer, err := workers.NewOrderEventsConsumer(app)
		if err != nil {
			return err
		}
		app.Log.Info("kafka consumer starting", "group", app.Cfg.KafkaGroupID, "topic", app.Cfg.TopicOrderCreated)
		return consumer.Run(gctx)
	})

	if err := g.Wait(); err != nil && ctx.Err() == nil {
		app.Log.Error("worker process failed", "error", err)
		os.Exit(1)
	}
}
