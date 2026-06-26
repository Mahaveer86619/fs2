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
		cwd, _ := os.Getwd()
		composePath, err := writeComposeFile(p)
		if err != nil {
			return err
		}

		ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer cancel()

		composeArgs := []string{"logs"}
		if logsFollow {
			composeArgs = append(composeArgs, "-f")
		}
		if len(args) > 0 {
			composeArgs = append(composeArgs, args...)
		}

		if err := runCompose(ctx, composePath, cwd, composeArgs...); err != nil && ctx.Err() == nil {
			return err
		}
		return nil
	},
}

func init() {
	logsCmd.Flags().BoolVarP(&logsFollow, "follow", "f", true, "Follow log output")
}
