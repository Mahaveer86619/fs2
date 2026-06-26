package cli

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

var destroyYes bool

var destroyCmd = &cobra.Command{
	Use:   "destroy",
	Short: "Tear down all project resources",
	Long:  "Stop and remove every container, network, and volume created for the current project. This is irreversible.",
	RunE: func(cmd *cobra.Command, args []string) error {
		cwd, _ := os.Getwd()

		// Try to load the project normally first.
		p, err := loadProject()
		if err != nil {
			// fs2.yaml missing — fall back to project-name-only destroy.
			return destroyByName(cwd, destroyYes)
		}

		if !destroyYes {
			fmt.Printf("This will remove all containers, networks, and volumes for project %q.\n", p.Name)
			fmt.Printf("Type the project name to confirm: ")
			scanner := bufio.NewScanner(os.Stdin)
			scanner.Scan()
			if strings.TrimSpace(scanner.Text()) != p.Name {
				fmt.Println("Aborted.")
				return nil
			}
		}

		composePath, err := writeComposeFile(p)
		if err != nil {
			return err
		}

		fmt.Printf("Destroying project %q...\n", p.Name)
		if err := runCompose(context.Background(), composePath, cwd, "down", "-v"); err != nil {
			return fmt.Errorf("destroy: %w", err)
		}

		fmt.Printf("Project %q destroyed.\n", p.Name)
		return nil
	},
}

// destroyByName tears down containers for the current directory's project name
// without needing fs2.yaml. Docker Compose tracks state via labels on the
// containers themselves, so -p <name> is enough.
func destroyByName(cwd string, yes bool) error {
	projectName := filepath.Base(cwd)

	if !yes {
		fmt.Printf("fs2.yaml not found. Attempt to destroy project %q by name? [y/N]: ", projectName)
		sc := bufio.NewScanner(os.Stdin)
		sc.Scan()
		if strings.ToLower(strings.TrimSpace(sc.Text())) != "y" {
			fmt.Println("Aborted.")
			return nil
		}
	}

	fmt.Printf("Destroying project %q (no fs2.yaml — using project name only)...\n", projectName)
	c := exec.CommandContext(context.Background(), "docker", "compose", "-p", projectName, "down", "-v")
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	if err := c.Run(); err != nil {
		return fmt.Errorf("destroy: %w", err)
	}
	fmt.Printf("Project %q destroyed.\n", projectName)
	return nil
}

func init() {
	destroyCmd.Flags().BoolVarP(&destroyYes, "yes", "y", false, "Skip confirmation prompt")
}
