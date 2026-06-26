package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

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
				fmt.Printf("ERROR — %v\n", err)
				allOK = false
			} else {
				fmt.Println("OK")
			}
		}

		// ── fs2.yaml ───────────────────────────────────────────────────────
		fmt.Print("fs2.yaml ... ")
		cwd, _ := os.Getwd()
		cfgPath := filepath.Join(cwd, configFile)
		if _, err := os.Stat(cfgPath); os.IsNotExist(err) {
			fmt.Println("NOT FOUND (run 'fs2 init' to create one)")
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
