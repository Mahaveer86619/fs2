package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "fs2",
	Short: "Local-first developer platform",
	Long:  "FS2 manages your entire development environment — services, secrets, tunnels, and AI — from a single workspace.",
	// Show help when called with no subcommand.
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

// Execute is the single entry point called by cmd/fs2/main.go.
func Execute() {
	rootCmd.SilenceErrors = true
	rootCmd.SilenceUsage = true

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(
		initCmd,
		runCmd,
		stopCmd,
		logsCmd,
		deployCmd,
		shareCmd,
		destroyCmd,
		doctorCmd,
		versionCmd,
	)
}
