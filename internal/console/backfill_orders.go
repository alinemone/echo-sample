// Package console holds the cobra commands run by cmd/console — the Go
// counterpart of the Typer commands in the Python services.
package console

import (
	"fmt"

	orm "github.com/basalam/backbone-orm-go"
	"github.com/basalam/go-service-template/internal/setup"
	"github.com/spf13/cobra"
)

// newBackfillOrdersCommand demonstrates a maintenance command with a
// --dry-run flag: it walks all orders page by page and reports (or would
// fix) totals that disagree with their items.
func newBackfillOrdersCommand(app *setup.App) *cobra.Command {
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "orders:backfill",
		Short: "Recalculate order amounts from their items",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			cursor := ""
			checked, fixed := 0, 0
			for {
				page, err := app.Repos.Orders.Paginate(ctx,
					app.Repos.Orders.Q(ctx),
					orm.Cursor{Sort: "id", Desc: false, Limit: 100, After: cursor})
				if err != nil {
					return err
				}
				for _, order := range page.Items {
					checked++
					var total int64
					for _, item := range order.Items {
						total += item.Price
					}
					if total == order.Amount {
						continue
					}
					fixed++
					if dryRun {
						fmt.Printf("order %d: amount %d should be %d (dry-run)\n", order.ID, order.Amount, total)
						continue
					}
					order.Amount = total
					if err := app.Repos.Orders.Update(ctx, order, "amount"); err != nil {
						return err
					}
				}
				if !page.HasMore {
					break
				}
				cursor = page.NextCursor
			}
			fmt.Printf("checked %d orders, %d mismatched\n", checked, fixed)
			return nil
		},
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", true, "report mismatches without writing")
	return cmd
}
