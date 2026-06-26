package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var shareCmd = &cobra.Command{
	Use:   "share [service]",
	Short: "Expose a service via a public HTTPS tunnel",
	Long:  "Open a secure tunnel to the named service and print an https://*.fs2.live URL. No account required.",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("not implemented: share")
		return nil
	},
}
