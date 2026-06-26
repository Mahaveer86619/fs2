package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
)

var stopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop all running services",
	Long:  "Gracefully stop every container belonging to the current project.",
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

		fmt.Printf("Stopping project %q...\n", p.Name)
		if err := rt.Stop(context.Background(), p); err != nil {
			return fmt.Errorf("stop: %w", err)
		}

		fmt.Printf("Project %q stopped.\n", p.Name)
		return nil
	},
}
