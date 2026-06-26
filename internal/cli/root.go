package cli

import (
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
// SilenceErrors + SilenceUsage prevent cobra from printing its own error text so
// we control the output: unknown or mistyped commands fall through to Help().
func Execute() {
	rootCmd.SilenceErrors = true
	rootCmd.SilenceUsage = true

	if err := rootCmd.Execute(); err != nil {
		_ = rootCmd.Help()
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
