package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Mahaveer86619/fs2/internal/project"
	"github.com/Mahaveer86619/fs2/internal/runtime"
)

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
