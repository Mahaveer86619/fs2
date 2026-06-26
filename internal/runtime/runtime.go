package runtime

import (
	"context"
	"io"
	"os"

	"github.com/Mahaveer86619/fs2/internal/docker"
	"github.com/Mahaveer86619/fs2/internal/project"
)

// Runtime orchestrates the project lifecycle between the CLI and the docker adapter.
// Future phases will emit typed events to the bus here so the dashboard, monitor,
// and AI can subscribe without coupling to the runtime directly.
type Runtime struct {
	adapter *docker.Adapter
}

// New creates a Runtime connected to the local Docker daemon.
func New() (*Runtime, error) {
	adapter, err := docker.New()
	if err != nil {
		return nil, err
	}
	return &Runtime{adapter: adapter}, nil
}

func (r *Runtime) Close() error { return r.adapter.Close() }

// Ping verifies the Docker daemon is reachable.
func (r *Runtime) Ping(ctx context.Context) error {
	return r.adapter.Ping(ctx)
}

// Run starts all project services in dependency order.
func (r *Runtime) Run(ctx context.Context, p *project.Project) error {
	return r.adapter.Run(ctx, p)
}

// Stop gracefully stops all project services without removing them.
func (r *Runtime) Stop(ctx context.Context, p *project.Project) error {
	return r.adapter.Stop(ctx, p)
}

// Down stops and removes all project containers, networks, and volumes.
func (r *Runtime) Down(ctx context.Context, p *project.Project) error {
	return r.adapter.Down(ctx, p)
}

// Logs streams log output to stdout.
// service filters to one service; pass "" for all services interleaved.
// follow blocks until all containers exit or ctx is cancelled.
func (r *Runtime) Logs(ctx context.Context, p *project.Project, service string, follow bool) error {
	return r.adapter.Logs(ctx, p, service, follow, os.Stdout)
}

// LogsTo is like Logs but writes to an arbitrary writer — useful for tests.
func (r *Runtime) LogsTo(ctx context.Context, p *project.Project, service string, follow bool, w io.Writer) error {
	return r.adapter.Logs(ctx, p, service, follow, w)
}
