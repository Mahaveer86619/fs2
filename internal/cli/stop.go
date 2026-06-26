package cli

import (
	"context"
	"fmt"
	"os"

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
		cwd, _ := os.Getwd()
		composePath, err := writeComposeFile(p)
		if err != nil {
			return err
		}

		fmt.Printf("Stopping project %q...\n", p.Name)
		if err := runCompose(context.Background(), composePath, cwd, "stop"); err != nil {
			return fmt.Errorf("stop: %w", err)
		}

		fmt.Printf("Project %q stopped.\n", p.Name)
		return nil
	},
}
