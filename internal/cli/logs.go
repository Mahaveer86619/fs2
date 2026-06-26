package cli

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
)

var logsFollow bool

var logsCmd = &cobra.Command{
	Use:   "logs [service]",
	Short: "Stream logs from all services, or a single service",
	Long:  "Tail and interleave log output from every running container. Pass a service name to filter to one.",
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

		service := ""
		if len(args) > 0 {
			service = args[0]
		}

		ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer cancel()

		if err := rt.Logs(ctx, p, service, logsFollow); err != nil && ctx.Err() == nil {
			return err
		}
		return nil
	},
}

func init() {
	logsCmd.Flags().BoolVarP(&logsFollow, "follow", "f", true, "Follow log output")
}
