//go:build integration

package docker_test

import (
	"context"
	"testing"
	"time"

	"github.com/Mahaveer86619/fs2/internal/docker"
	"github.com/Mahaveer86619/fs2/internal/project"
)

// Run with: make test-integration
// Requires Docker to be running. Uses tiny images to keep pull times short.

const demoYAML = `
name: fs2inttest
services:
  cache:
    image: redis:7-alpine
    ports:
      - "16379:6379"

  cache2:
    image: redis:7-alpine
    ports:
      - "16380:6379"
    depends_on:
      - cache
`

func TestAdapter_RunAndDown(t *testing.T) {
	ctx := context.Background()

	a, err := docker.New()
	if err != nil {
		t.Fatalf("new adapter: %v", err)
	}
	defer a.Close()

	p, err := project.ParseBytes([]byte(demoYAML), t.TempDir())
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	// Always clean up, even on failure.
	t.Cleanup(func() {
		if err := a.Down(context.Background(), p); err != nil {
			t.Logf("cleanup Down: %v", err)
		}
	})

	if err := a.Run(ctx, p); err != nil {
		t.Fatalf("Run: %v", err)
	}

	// Give containers a moment to report as running.
	time.Sleep(3 * time.Second)

	// Verify via a second Run call — must be idempotent (no error on re-run).
	if err := a.Run(ctx, p); err != nil {
		t.Fatalf("second Run (idempotency check): %v", err)
	}

	if err := a.Stop(ctx, p); err != nil {
		t.Fatalf("Stop: %v", err)
	}
}
