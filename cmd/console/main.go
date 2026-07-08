// The console binary hosts one-off maintenance commands — the counterpart
// of the Python Typer console.py.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/basalam/go-service-template/internal/console"
	"github.com/basalam/go-service-template/internal/setup"
	"github.com/spf13/cobra"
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

	root := &cobra.Command{
		Use:           "console",
		Short:         app.Cfg.AppName + " maintenance commands",
		SilenceUsage:  true,
		SilenceErrors: false,
	}
	console.RegisterCommands(root, app)

	if err := root.ExecuteContext(ctx); err != nil {
		os.Exit(1)
	}
}
