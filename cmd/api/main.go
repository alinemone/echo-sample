// The api binary serves the HTTP API with graceful shutdown.
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/basalam/go-service-template/internal/api"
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

	e := api.NewServer(app)
	go func() {
		addr := fmt.Sprintf(":%d", app.Cfg.HTTPPort)
		app.Log.Info("http server listening", "addr", addr)
		if err := e.Start(addr); err != nil && !errors.Is(err, http.ErrServerClosed) {
			app.Log.Error("http server stopped", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	app.Log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := e.Shutdown(shutdownCtx); err != nil {
		app.Log.Error("graceful shutdown failed", "error", err)
	}
}
