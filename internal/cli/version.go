package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// Version is set at build time: go build -ldflags "-X github.com/Mahaveer86619/fs2/internal/cli.Version=1.0.0"
var Version = "dev"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the fs2 version",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("fs2 %s\n", Version)
	},
}
