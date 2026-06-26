package cli

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Mahaveer86619/fs2/internal/compose"
	"github.com/Mahaveer86619/fs2/internal/project"
	"github.com/Mahaveer86619/fs2/internal/runtime"
)

// applyEnvFile merges variables from a .env file into every service's environment.
// Existing service-level values are NOT overridden — the file provides defaults.
// Returns the number of variables loaded.
func applyEnvFile(p *project.Project, path string) (int, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return 0, err
	}
	env, err := project.ParseDotEnv(abs)
	if err != nil {
		return 0, err
	}
	for i := range p.Services {
		if p.Services[i].Environment == nil {
			p.Services[i].Environment = make(map[string]string, len(env))
		}
		for k, v := range env {
			if _, exists := p.Services[i].Environment[k]; !exists {
				p.Services[i].Environment[k] = v
			}
		}
	}
	return len(env), nil
}

const configFile = "fs2.yaml"

// loadProject parses fs2.yaml from the current working directory.
func loadProject() (*project.Project, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("getting working directory: %w", err)
	}
	p, err := project.Parse(filepath.Join(cwd, configFile))
	if err != nil {
		return nil, fmt.Errorf("loading %s: %w", configFile, err)
	}
	return p, nil
}

// newRuntime creates a Runtime and returns it with a cleanup function.
// Used only for health-check commands (doctor). Compose commands do not use it.
func newRuntime() (*runtime.Runtime, func(), error) {
	rt, err := runtime.New()
	if err != nil {
		return nil, nil, fmt.Errorf("connecting to Docker: %w", err)
	}
	return rt, func() { rt.Close() }, nil
}

// writeComposeFile generates .fs2/compose.yml from the project and returns its path.
// Every invocation regenerates the file, so it always reflects the current fs2.yaml.
func writeComposeFile(p *project.Project) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(cwd, ".fs2")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("creating .fs2 directory: %w", err)
	}
	data, err := compose.Generate(p)
	if err != nil {
		return "", fmt.Errorf("generating compose file: %w", err)
	}
	path := filepath.Join(dir, "compose.yml")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", fmt.Errorf("writing compose file: %w", err)
	}
	return path, nil
}

// runCompose executes a docker compose command with the given project directory
// and compose file, streaming stdout/stderr directly to the terminal.
func runCompose(ctx context.Context, composePath, cwd string, args ...string) error {
	base := []string{"compose", "-f", composePath, "--project-directory", cwd}
	cmd := exec.CommandContext(ctx, "docker", append(base, args...)...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// rewriteDockerHostnames replaces localhost:<port> and 127.0.0.1:<port> with
// the actual Docker service name in every service's environment variables.
// This lets developers keep localhost-based URLs in .env for local development
// while fs2 transparently fixes them for the Docker network at run time.
func rewriteDockerHostnames(p *project.Project) {
	// container_port → service name (e.g. 5432 → "db", 6379 → "redis")
	portMap := make(map[int]string)
	for _, svc := range p.Services {
		for _, port := range svc.Ports {
			portMap[port.ContainerPort] = svc.Name
		}
	}
	if len(portMap) == 0 {
		return
	}
	for i := range p.Services {
		for k, v := range p.Services[i].Environment {
			p.Services[i].Environment[k] = rewriteValue(v, portMap)
		}
	}
}

func rewriteValue(v string, portMap map[int]string) string {
	for port, name := range portMap {
		ps := strconv.Itoa(port)
		v = strings.ReplaceAll(v, "localhost:"+ps, name+":"+ps)
		v = strings.ReplaceAll(v, "127.0.0.1:"+ps, name+":"+ps)
	}
	return v
}
