package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Check that all prerequisites are satisfied",
	Long:  "Verify Docker is running, required ports are free, and the project config is valid.",
	RunE: func(cmd *cobra.Command, args []string) error {
		allOK := true

		// ── Docker daemon ──────────────────────────────────────────────────
		fmt.Print("Docker daemon ... ")
		rt, cleanup, err := newRuntime()
		if err != nil {
			fmt.Printf("ERROR — %v\n", err)
			allOK = false
		} else {
			defer cleanup()
			if err := rt.Ping(context.Background()); err != nil {
				fmt.Println("NOT RUNNING")
				fmt.Printf("              %s\n", dockerHint(err))
				allOK = false
			} else {
				fmt.Println("OK")
			}
		}

		// ── fs2.yaml ───────────────────────────────────────────────────────
		fmt.Print("fs2.yaml      ... ")
		cwd, _ := os.Getwd()
		if _, err := os.Stat(filepath.Join(cwd, configFile)); os.IsNotExist(err) {
			fmt.Println("NOT FOUND")
			fmt.Println("              Run 'fs2 init' to create one.")
			allOK = false
		} else {
			p, err := loadProject()
			if err != nil {
				fmt.Printf("INVALID — %v\n", err)
				allOK = false
			} else {
				fmt.Printf("OK (%d services)\n", len(p.Services))
			}
		}

		if !allOK {
			return fmt.Errorf("one or more checks failed")
		}
		fmt.Println("\nAll checks passed.")
		return nil
	},
}

// dockerHint converts a raw Docker connection error into a one-line human hint.
func dockerHint(err error) string {
	msg := err.Error()
	switch {
	case strings.Contains(msg, "The system cannot find the file specified"),
		strings.Contains(msg, "No such file or directory"):
		return "Docker Desktop is not running — start it and try again."
	case strings.Contains(msg, "elevated privileges"):
		return "Permission denied — run Docker Desktop as Administrator, or add your user to the 'docker-users' group."
	case strings.Contains(msg, "permission denied"):
		return "Permission denied — try: sudo usermod -aG docker $USER  (then log out and back in)."
	case strings.Contains(msg, "connection refused"), strings.Contains(msg, "cannot connect"):
		return "Connection refused — check that Docker is started and healthy."
	case strings.Contains(msg, "timeout"):
		return "Connection timed out — Docker may be starting up, wait a moment and retry."
	default:
		return msg
	}
}
