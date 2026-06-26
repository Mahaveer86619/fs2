package cli

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var destroyYes bool

var destroyCmd = &cobra.Command{
	Use:   "destroy",
	Short: "Tear down all project resources",
	Long:  "Stop and remove every container, network, and volume created for the current project. This is irreversible.",
	RunE: func(cmd *cobra.Command, args []string) error {
		p, err := loadProject()
		if err != nil {
			return err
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

		rt, cleanup, err := newRuntime()
		if err != nil {
			return err
		}
		defer cleanup()

		fmt.Printf("Destroying project %q...\n", p.Name)
		if err := rt.Down(context.Background(), p); err != nil {
			return fmt.Errorf("destroy: %w", err)
		}

		fmt.Printf("Project %q destroyed.\n", p.Name)
		return nil
	},
}

func init() {
	destroyCmd.Flags().BoolVarP(&destroyYes, "yes", "y", false, "Skip confirmation prompt")
}
