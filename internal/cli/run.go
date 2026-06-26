package cli

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/Mahaveer86619/fs2/internal/project"
)

var runEnvFile string

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Start all services in the current project",
	Long: `Read fs2.yaml, generate a docker-compose.yml, and bring up every service.

Services with a 'build:' path are compiled automatically — no separate build step needed.
A .env file in the current directory is automatically detected and merged into every
service's environment. Existing service-level values take priority over .env values.
Use --env-file to specify a different path.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		p, err := loadProject()
		if err != nil {
			return err
		}

		// Resolve and apply env file.
		envPath := runEnvFile
		if envPath == "" {
			cwd, _ := os.Getwd()
			candidate := filepath.Join(cwd, ".env")
			if _, err := os.Stat(candidate); err == nil {
				envPath = candidate
			}
		}
		// Warn before .env injection so we only flag vars explicitly set in fs2.yaml,
		// not vars the env file injects into infrastructure services.
		warnCredentialMismatches(p)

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

		// Preflight: check host ports before handing off to compose so we can
		// give a clear message instead of a raw Docker daemon error.
		if err := checkPortConflicts(p); err != nil {
			return err
		}

		// Rewrite localhost:<port> → <service-name>:<port> for Docker networking.
		rewriteDockerHostnames(p)

		cwd, _ := os.Getwd()
		composePath, err := writeComposeFile(p)
		if err != nil {
			return err
		}

		ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer cancel()

		fmt.Printf("Starting project %q (%d services)...\n", p.Name, len(p.Services))
		if err := runComposeUp(ctx, composePath, cwd); err != nil && ctx.Err() == nil {
			return fmt.Errorf("run: %w", err)
		}
		if ctx.Err() != nil {
			fmt.Println("\nInterrupted — containers that were already started are still running.")
			fmt.Println("Run 'fs2 logs' to check their status or 'fs2 stop' to shut them down.")
			return nil
		}

		fmt.Printf("\nProject %q is up. Run 'fs2 logs' to follow output.\n", p.Name)
		return nil
	},
}

// checkPortConflicts tries to bind each host port before launching compose.
// This gives a clear, targeted error instead of a raw Docker daemon message.
func checkPortConflicts(p *project.Project) error {
	for _, svc := range p.Services {
		for _, pt := range svc.Ports {
			addr := fmt.Sprintf(":%d", pt.HostPort)
			ln, err := net.Listen("tcp", addr)
			if err != nil {
				return fmt.Errorf(
					"port %d is already in use on your host (service %q wants %d:%d).\n"+
						"Edit fs2.yaml and change the host port for %q:\n\n"+
						"  services:\n"+
						"    %s:\n"+
						"      ports:\n"+
						"        - <free-port>:%d",
					pt.HostPort, svc.Name, pt.HostPort, pt.ContainerPort,
					svc.Name, svc.Name, pt.ContainerPort,
				)
			}
			ln.Close()
		}
	}
	return nil
}

// runComposeUp runs 'docker compose up --build -d', streaming stdout/stderr
// directly to the terminal so Ctrl+C is properly forwarded.
// WaitDelay ensures the process is force-killed if it ignores the cancel signal.
func runComposeUp(ctx context.Context, composePath, cwd string) error {
	base := []string{"compose", "-f", composePath, "--project-directory", cwd}
	cmd := exec.CommandContext(ctx, "docker", append(base, "up", "--build", "-d")...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.WaitDelay = 10 * time.Second
	return cmd.Run()
}

// warnCredentialMismatches checks for the common mistake where a postgres DSN
// in one service uses different credentials than the POSTGRES_USER/PASSWORD set
// in the postgres service itself. Prints a warning but does not block the run.
func warnCredentialMismatches(p *project.Project) {
	// Find a postgres service and its credentials.
	for _, pgSvc := range p.Services {
		user := pgSvc.Environment["POSTGRES_USER"]
		pass := pgSvc.Environment["POSTGRES_PASSWORD"]
		db := pgSvc.Environment["POSTGRES_DB"]
		if user == "" || pass == "" {
			continue
		}
		// Check all other services for DSN vars that use different credentials.
		for _, svc := range p.Services {
			if svc.Name == pgSvc.Name {
				continue
			}
			for k, v := range svc.Environment {
				if !strings.Contains(strings.ToUpper(k), "DSN") &&
					!strings.Contains(strings.ToUpper(k), "DATABASE_URL") &&
					!strings.Contains(strings.ToUpper(k), "POSTGRES") {
					continue
				}
				// The DSN should contain user:pass@host/db matching the postgres service.
				expectedFragment := user + ":" + pass
				if strings.Contains(v, "@") && !strings.Contains(v, expectedFragment) {
					fmt.Printf("Warning: %s.%s credentials may not match %s (expects user=%s).\n",
						svc.Name, k, pgSvc.Name, user)
					fmt.Printf("         Update %s.%s in fs2.yaml to: postgres://%s:%s@%s:5432/%s?sslmode=disable\n",
						svc.Name, k, user, pass, pgSvc.Name, db)
				}
			}
		}
	}
}

func init() {
	runCmd.Flags().StringVar(&runEnvFile, "env-file", "", "Path to a .env file (auto-detected if omitted)")
}
