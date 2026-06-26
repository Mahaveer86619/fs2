package project

import (
	"strings"
	"testing"
)

// roundTrip marshals p and parses the result back, verifying no data is lost.
func roundTrip(t *testing.T, p *Project) *Project {
	t.Helper()
	data, err := Marshal(p)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	got, err := ParseBytes(data, p.Root)
	if err != nil {
		t.Fatalf("ParseBytes after Marshal:\n%s\nerr: %v", data, err)
	}
	return got
}

func TestMarshal_nameRoundTrip(t *testing.T) {
	p := &Project{Name: "myapp", Root: t.TempDir(), Environment: "development"}
	p.Services = []Service{{Name: "api", Image: "nginx:alpine"}}
	got := roundTrip(t, p)
	if got.Name != "myapp" {
		t.Errorf("name: got %q", got.Name)
	}
}

func TestMarshal_ports(t *testing.T) {
	p := &Project{Name: "x", Root: t.TempDir(), Environment: "development"}
	p.Services = []Service{{
		Name:  "web",
		Image: "nginx:alpine",
		Ports: []Port{
			{HostPort: 8080, ContainerPort: 80, Protocol: "tcp"},
			{HostPort: 5353, ContainerPort: 53, Protocol: "udp"},
		},
	}}
	got := roundTrip(t, p)
	if len(got.Services) != 1 || len(got.Services[0].Ports) != 2 {
		t.Fatalf("unexpected services: %+v", got.Services)
	}
	if got.Services[0].Ports[1].Protocol != "udp" {
		t.Error("udp protocol not preserved")
	}
}

func TestMarshal_volumes(t *testing.T) {
	p := &Project{
		Name:        "x",
		Root:        t.TempDir(),
		Environment: "development",
		Volumes:     []Volume{{Name: "pgdata"}},
	}
	p.Services = []Service{{
		Name:  "db",
		Image: "postgres:17",
		Volumes: []VolumeMount{
			{Name: "pgdata", MountPath: "/var/lib/postgresql/data"},
		},
	}}
	data, err := Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	// volumes section should use bare-key style, not "pgdata: null"
	if strings.Contains(string(data), "null") {
		t.Errorf("expected no 'null' in volumes output, got:\n%s", data)
	}
	if !strings.Contains(string(data), "pgdata:") {
		t.Errorf("expected 'pgdata:' in output, got:\n%s", data)
	}
	got := roundTrip(t, p)
	if len(got.Volumes) != 1 || got.Volumes[0].Name != "pgdata" {
		t.Errorf("volume not preserved: %+v", got.Volumes)
	}
}

func TestMarshal_environmentOmittedWhenDefault(t *testing.T) {
	p := &Project{Name: "x", Root: t.TempDir(), Environment: "development"}
	p.Services = []Service{{Name: "api", Image: "nginx:alpine"}}
	data, err := Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "environment: development") {
		t.Errorf("default environment should not appear in output:\n%s", data)
	}
}

func TestMarshal_healthCheck(t *testing.T) {
	p := &Project{Name: "x", Root: t.TempDir(), Environment: "development"}
	p.Services = []Service{{
		Name:  "db",
		Image: "postgres:17",
		HealthCheck: &HealthCheck{
			Command:     []string{"pg_isready", "-U", "postgres"},
			IntervalSec: 10,
			TimeoutSec:  5,
			Retries:     3,
		},
	}}
	got := roundTrip(t, p)
	hc := got.Services[0].HealthCheck
	if hc == nil {
		t.Fatal("HealthCheck not preserved")
	}
	if hc.IntervalSec != 10 || hc.Retries != 3 {
		t.Errorf("HealthCheck values wrong: %+v", hc)
	}
}

func TestMarshal_restartPolicy(t *testing.T) {
	p := &Project{Name: "x", Root: t.TempDir(), Environment: "development"}
	p.Services = []Service{{
		Name:    "db",
		Image:   "postgres:17",
		Restart: RestartUnlessStopped,
	}}
	got := roundTrip(t, p)
	if got.Services[0].Restart != RestartUnlessStopped {
		t.Errorf("restart policy: got %q", got.Services[0].Restart)
	}
}

func TestMarshal_resourceLimits(t *testing.T) {
	p := &Project{Name: "x", Root: t.TempDir(), Environment: "development"}
	p.Services = []Service{{
		Name:  "api",
		Image: "nginx:alpine",
		ResourceLimits: ResourceLimits{CPUShares: 512, MemoryMB: 256},
	}}
	got := roundTrip(t, p)
	lim := got.Services[0].ResourceLimits
	if lim.CPUShares != 512 || lim.MemoryMB != 256 {
		t.Errorf("resource limits: got %+v", lim)
	}
}
