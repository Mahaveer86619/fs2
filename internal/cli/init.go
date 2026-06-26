package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Scaffold a new fs2 project",
	Long:  "Generate an fs2.yaml for the current directory.",
	RunE: func(cmd *cobra.Command, args []string) error {
		cwd, err := os.Getwd()
		if err != nil {
			return err
		}

		path := filepath.Join(cwd, configFile)
		if _, err := os.Stat(path); err == nil {
			return fmt.Errorf("%s already exists — edit it directly or delete it first", configFile)
		}

		name := filepath.Base(cwd)
		template := fmt.Sprintf(`name: %s

services:
  api:
    image: nginx:alpine
    ports:
      - "8080:80"

  db:
    image: postgres:17
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
      POSTGRES_DB: %s
    volumes:
      - pgdata:/var/lib/postgresql/data

volumes:
  pgdata:
`, name, name)

		if err := os.WriteFile(path, []byte(template), 0o644); err != nil {
			return fmt.Errorf("writing %s: %w", configFile, err)
		}

		fmt.Printf("Created %s for project %q.\n", configFile, name)
		fmt.Println("Edit it to configure your services, then run 'fs2 run'.")
		return nil
	},
}
