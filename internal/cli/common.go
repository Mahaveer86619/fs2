package cli

import (
	"fmt"
	"os"
	"path/filepath"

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
// The caller must call cleanup() when done, typically via defer.
func newRuntime() (*runtime.Runtime, func(), error) {
	rt, err := runtime.New()
	if err != nil {
		return nil, nil, fmt.Errorf("connecting to Docker: %w", err)
	}
	return rt, func() { rt.Close() }, nil
}
