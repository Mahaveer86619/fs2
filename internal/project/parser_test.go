package project_test

import (
	"path/filepath"
	"testing"

	"github.com/Mahaveer86619/fs2/internal/project"
)

// svc looks up a service by name and fails the test if not found.
func svc(t *testing.T, p *project.Project, name string) project.Service {
	t.Helper()
	for _, s := range p.Services {
		if s.Name == name {
			return s
		}
	}
	t.Fatalf("service %q not found in project", name)
	return project.Service{}
}

// --- happy path ---

func TestParseBytes_minimal(t *testing.T) {
	yaml := `
name: demo
services:
  db:
    image: postgres:17
`
	p, err := project.ParseBytes([]byte(yaml), "/tmp/demo")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if p.Name != "demo" {
		t.Errorf("Name = %q, want %q", p.Name, "demo")
	}
	if p.Environment != "development" {
		t.Errorf("Environment = %q, want %q", p.Environment, "development")
	}

	db := svc(t, p, "db")
	if db.Image != "postgres:17" {
		t.Errorf("db.Image = %q, want %q", db.Image, "postgres:17")
	}
}

func TestParseBytes_environmentDefault(t *testing.T) {
	yaml := `
name: app
services:
  api:
    language: go
`
	p, err := project.ParseBytes([]byte(yaml), "/tmp")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Environment != "development" {
		t.Errorf("Environment = %q, want %q", p.Environment, "development")
	}
}

func TestParseBytes_explicitEnvironment(t *testing.T) {
	yaml := `
name: app
environment: production
services:
  api:
    language: go
`
	p, err := project.ParseBytes([]byte(yaml), "/tmp")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Environment != "production" {
		t.Errorf("Environment = %q, want %q", p.Environment, "production")
	}
}

func TestParseBytes_ports(t *testing.T) {
	yaml := `
name: app
services:
  api:
    language: go
    ports:
      - "8080:8080"
      - "5353:5353/udp"
`
	p, err := project.ParseBytes([]byte(yaml), "/tmp")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	api := svc(t, p, "api")
	if len(api.Ports) != 2 {
		t.Fatalf("len(Ports) = %d, want 2", len(api.Ports))
	}

	if api.Ports[0].HostPort != 8080 || api.Ports[0].ContainerPort != 8080 || api.Ports[0].Protocol != "tcp" {
		t.Errorf("Ports[0] = %+v, want {8080 8080 tcp}", api.Ports[0])
	}
	if api.Ports[1].HostPort != 5353 || api.Ports[1].ContainerPort != 5353 || api.Ports[1].Protocol != "udp" {
		t.Errorf("Ports[1] = %+v, want {5353 5353 udp}", api.Ports[1])
	}
}

func TestParseBytes_volumes(t *testing.T) {
	yaml := `
name: app
volumes:
  pg_data:
services:
  db:
    image: postgres:17
    volumes:
      - "pg_data:/var/lib/postgresql/data"
      - "./backups:/backups:ro"
`
	p, err := project.ParseBytes([]byte(yaml), "/tmp")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	db := svc(t, p, "db")
	if len(db.Volumes) != 2 {
		t.Fatalf("len(Volumes) = %d, want 2", len(db.Volumes))
	}

	named := db.Volumes[0]
	if named.Name != "pg_data" || named.MountPath != "/var/lib/postgresql/data" || named.ReadOnly {
		t.Errorf("Volumes[0] = %+v, want {pg_data /var/lib/postgresql/data false}", named)
	}

	bind := db.Volumes[1]
	if bind.Name != "./backups" || bind.MountPath != "/backups" || !bind.ReadOnly {
		t.Errorf("Volumes[1] = %+v, want {./backups /backups true}", bind)
	}
}

func TestParseBytes_dependsOn(t *testing.T) {
	yaml := `
name: app
services:
  api:
    language: go
    depends_on:
      - db
  db:
    image: postgres:17
`
	p, err := project.ParseBytes([]byte(yaml), "/tmp")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	api := svc(t, p, "api")
	if len(api.DependsOn) != 1 || api.DependsOn[0] != "db" {
		t.Errorf("DependsOn = %v, want [db]", api.DependsOn)
	}
}

func TestParseBytes_healthCheck(t *testing.T) {
	yaml := `
name: app
services:
  db:
    image: postgres:17
    health_check:
      command: ["pg_isready", "-U", "postgres"]
      interval: 10
      timeout: 5
      retries: 3
`
	p, err := project.ParseBytes([]byte(yaml), "/tmp")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	db := svc(t, p, "db")
	if db.HealthCheck == nil {
		t.Fatal("HealthCheck is nil")
	}
	if db.HealthCheck.IntervalSec != 10 || db.HealthCheck.Retries != 3 {
		t.Errorf("HealthCheck = %+v", db.HealthCheck)
	}
}

func TestParseBytes_resourceLimits(t *testing.T) {
	yaml := `
name: app
services:
  api:
    language: go
    resources:
      cpu_shares: 512
      memory_mb: 256
`
	p, err := project.ParseBytes([]byte(yaml), "/tmp")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	api := svc(t, p, "api")
	if api.ResourceLimits.CPUShares != 512 || api.ResourceLimits.MemoryMB != 256 {
		t.Errorf("ResourceLimits = %+v, want {512 256}", api.ResourceLimits)
	}
}

func TestParseBytes_buildPathResolved(t *testing.T) {
	root := filepath.Join("/projects", "demo")
	yaml := `
name: app
services:
  api:
    build: ./api
`
	p, err := project.ParseBytes([]byte(yaml), root)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	api := svc(t, p, "api")
	want := filepath.Join(root, "api")
	if api.BuildPath != want {
		t.Errorf("BuildPath = %q, want %q", api.BuildPath, want)
	}
}

// --- validation errors ---

func TestValidate_missingName(t *testing.T) {
	yaml := `
services:
  api:
    language: go
`
	_, err := project.ParseBytes([]byte(yaml), "/tmp")
	if err == nil {
		t.Fatal("expected error for missing project name")
	}
}

func TestValidate_imageAndBuildMutuallyExclusive(t *testing.T) {
	yaml := `
name: app
services:
  api:
    image: myapp:latest
    build: ./api
`
	_, err := project.ParseBytes([]byte(yaml), "/tmp")
	if err == nil {
		t.Fatal("expected error for both image and build set")
	}
}

func TestValidate_noImageNoBuildNoLanguage(t *testing.T) {
	yaml := `
name: app
services:
  api:
    ports:
      - "8080:8080"
`
	_, err := project.ParseBytes([]byte(yaml), "/tmp")
	if err == nil {
		t.Fatal("expected error for service with no image, build, or language")
	}
}

func TestValidate_unknownDependsOn(t *testing.T) {
	yaml := `
name: app
services:
  api:
    language: go
    depends_on:
      - nonexistent
`
	_, err := project.ParseBytes([]byte(yaml), "/tmp")
	if err == nil {
		t.Fatal("expected error for unknown depends_on target")
	}
}

func TestValidate_selfDependency(t *testing.T) {
	yaml := `
name: app
services:
  api:
    language: go
    depends_on:
      - api
`
	_, err := project.ParseBytes([]byte(yaml), "/tmp")
	if err == nil {
		t.Fatal("expected error for self-referential depends_on")
	}
}

func TestValidate_undeclaredVolume(t *testing.T) {
	yaml := `
name: app
services:
  db:
    image: postgres:17
    volumes:
      - "pg_data:/var/lib/postgresql/data"
`
	_, err := project.ParseBytes([]byte(yaml), "/tmp")
	if err == nil {
		t.Fatal("expected error for undeclared named volume")
	}
}

func TestValidate_unknownNetwork(t *testing.T) {
	yaml := `
name: app
services:
  api:
    language: go
    networks:
      - backend
`
	_, err := project.ParseBytes([]byte(yaml), "/tmp")
	if err == nil {
		t.Fatal("expected error for unknown network reference")
	}
}

func TestValidate_invalidRestartPolicy(t *testing.T) {
	yaml := `
name: app
services:
  api:
    language: go
    restart: whenever
`
	_, err := project.ParseBytes([]byte(yaml), "/tmp")
	if err == nil {
		t.Fatal("expected error for invalid restart policy")
	}
}

func TestValidate_bindMountDoesNotRequireDeclaration(t *testing.T) {
	yaml := `
name: app
services:
  api:
    language: go
    volumes:
      - "./data:/app/data"
`
	_, err := project.ParseBytes([]byte(yaml), "/tmp")
	if err != nil {
		t.Fatalf("bind mounts should not require top-level volume declaration: %v", err)
	}
}
