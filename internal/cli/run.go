package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
)

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Start all services in the current project",
	Long:  "Read fs2.yaml, resolve the dependency order, and start every service as a managed container.",
	RunE: func(cmd *cobra.Command, args []string) error {
		p, err := loadProject()
		if err != nil {
			return err
		}

		rt, cleanup, err := newRuntime()
		if err != nil {
			return err
		}
		defer cleanup()

		ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer cancel()

		fmt.Printf("Starting project %q (%d services)...\n", p.Name, len(p.Services))
		if err := rt.Run(ctx, p); err != nil {
			return fmt.Errorf("run: %w", err)
		}

		fmt.Printf("\nProject %q is up. Run 'fs2 logs' to follow output.\n", p.Name)
		return nil
	},
}
