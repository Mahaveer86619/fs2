package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var deployCmd = &cobra.Command{
	Use:   "deploy",
	Short: "Deploy the project to the target environment",
	Long:  "Build changed services, snapshot the current state, and swap containers with zero downtime where possible.",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("not implemented: deploy")
		return nil
	},
}
