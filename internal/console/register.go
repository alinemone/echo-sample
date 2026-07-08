package console

import (
	"github.com/basalam/go-service-template/internal/setup"
	"github.com/spf13/cobra"
)

// RegisterCommands attaches every console command to the root.
func RegisterCommands(root *cobra.Command, app *setup.App) {
	root.AddCommand(newBackfillOrdersCommand(app))
}
