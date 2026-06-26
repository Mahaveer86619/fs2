package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/spf13/cobra"
)

var runEnvFile string

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Start all services in the current project",
	Long: `Read fs2.yaml, resolve the dependency order, and start every service as a managed container.

A .env file in the current directory is automatically detected and merged into every
service's environment. Existing service-level values take priority over .env values.
Use --env-file to specify a different path.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		p, err := loadProject()
		if err != nil {
			return err
		}

		// Resolve env file: explicit flag overrides auto-detect.
		envPath := runEnvFile
		if envPath == "" {
			cwd, _ := os.Getwd()
			candidate := filepath.Join(cwd, ".env")
			if _, err := os.Stat(candidate); err == nil {
				envPath = candidate
			}
		}
		if envPath != "" {
			n, err := applyEnvFile(p, envPath)
			if err != nil {
				return fmt.Errorf("loading env file: %w", err)
			}
			if runEnvFile == "" {
				fmt.Printf("Auto-loaded .env (%d variable(s)).\n", n)
			} else {
				fmt.Printf("Loaded %s (%d variable(s)).\n", filepath.Base(envPath), n)
			}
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

func init() {
	runCmd.Flags().StringVar(&runEnvFile, "env-file", "", "Path to a .env file (auto-detected if omitted)")
}
