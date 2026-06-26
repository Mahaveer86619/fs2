package project

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// ── raw YAML types ────────────────────────────────────────────────────────────
// These mirror the on-disk format and are kept separate from the domain model
// so the file format can evolve independently.

// rawConfig accepts both fs2.yaml and Docker Compose files.
// The `version` field is parsed and silently ignored for Compose compatibility.
type rawConfig struct {
	Version     string                `yaml:"version"`
	Name        string                `yaml:"name"`
	Environment string                `yaml:"environment"`
	Services    map[string]rawService `yaml:"services"`
	Volumes     map[string]any        `yaml:"volumes"`
	Networks    map[string]any        `yaml:"networks"`
}

type rawService struct {
	// source
	Language string   `yaml:"language"`
	Image    string   `yaml:"image"`
	Build    rawBuild `yaml:"build"`

	// runtime
	Ports     []string     `yaml:"ports"`
	Volumes   []string     `yaml:"volumes"`
	Env       rawEnv       `yaml:"environment"`
	Secrets   []string     `yaml:"secrets"`
	DependsOn rawDependsOn `yaml:"depends_on"`
	Networks  []string     `yaml:"networks"`

	// resource limits — fs2 extended syntax
	Resources rawResources `yaml:"resources"`
	// resource limits — Compose syntax (parsed alongside Resources)
	MemLimit string `yaml:"mem_limit"` // "256m", "1g"
	CPUs     string `yaml:"cpus"`      // "0.5"

	// health check — accepts both Compose key and fs2 key
	Healthcheck    *rawHealthCheck `yaml:"healthcheck"` // Compose
	HealthCheckAlt *rawHealthCheck `yaml:"health_check"` // fs2

	Restart string `yaml:"restart"`
}

// rawBuild handles both string and object forms:
//
//	build: ./api
//	build: {context: ./api, dockerfile: Dockerfile.prod}
type rawBuild struct {
	Context    string
	Dockerfile string
}

func (b *rawBuild) UnmarshalYAML(value *yaml.Node) error {
	switch value.Kind {
	case yaml.ScalarNode:
		b.Context = value.Value
	case yaml.MappingNode:
		type buildObj struct {
			Context    string `yaml:"context"`
			Dockerfile string `yaml:"dockerfile"`
		}
		var obj buildObj
		if err := value.Decode(&obj); err != nil {
			return err
		}
		b.Context = obj.Context
		b.Dockerfile = obj.Dockerfile
	}
	return nil
}

func (b rawBuild) isEmpty() bool { return b.Context == "" }

// rawEnv handles both map and list environment formats:
//
//	environment: {KEY: VALUE}
//	environment: ["KEY=VALUE"]
type rawEnv map[string]string

func (e *rawEnv) UnmarshalYAML(value *yaml.Node) error {
	*e = make(rawEnv)
	switch value.Kind {
	case yaml.MappingNode:
		var m map[string]string
		if err := value.Decode(&m); err != nil {
			return err
		}
		*e = m
	case yaml.SequenceNode:
		var list []string
		if err := value.Decode(&list); err != nil {
			return err
		}
		for _, item := range list {
			k, v, _ := strings.Cut(item, "=")
			(*e)[k] = v
		}
	}
	return nil
}

// rawDependsOn handles both list and object depends_on forms:
//
//	depends_on: [db, redis]
//	depends_on: {db: {condition: service_healthy}}
type rawDependsOn []string

func (d *rawDependsOn) UnmarshalYAML(value *yaml.Node) error {
	switch value.Kind {
	case yaml.SequenceNode:
		return value.Decode((*[]string)(d))
	case yaml.MappingNode:
		var m map[string]any
		if err := value.Decode(&m); err != nil {
			return err
		}
		for name := range m {
			*d = append(*d, name)
		}
	}
	return nil
}

// rawDuration accepts both plain integers ("30") and Go/Compose duration strings ("30s", "1m").
type rawDuration string

func (d *rawDuration) UnmarshalYAML(value *yaml.Node) error {
	*d = rawDuration(value.Value)
	return nil
}

// rawHealthCheck merges Compose (test/interval-as-string) and fs2 (command/interval-as-int) formats.
type rawHealthCheck struct {
	Test     []string    `yaml:"test"`    // Compose: ["CMD", "pg_isready"]
	Command  []string    `yaml:"command"` // fs2:    ["pg_isready"]
	Interval rawDuration `yaml:"interval"`
	Timeout  rawDuration `yaml:"timeout"`
	Retries  int         `yaml:"retries"`
}

type rawResources struct {
	CPUShares int64 `yaml:"cpu_shares"`
	MemoryMB  int64 `yaml:"memory_mb"`
}

// ── public API ────────────────────────────────────────────────────────────────

// Parse reads an fs2.yaml file and returns a validated Project.
func Parse(path string) (*Project, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	return ParseBytes(data, filepath.Dir(path))
}

// ParseBytes parses YAML content with root as the project directory.
// Useful for tests and in-memory configs.
func ParseBytes(data []byte, root string) (*Project, error) {
	var raw rawConfig
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parsing yaml: %w", err)
	}

	p, err := toProject(raw, root)
	if err != nil {
		return nil, err
	}

	return p, Validate(p)
}

// ── conversion ────────────────────────────────────────────────────────────────

func toProject(raw rawConfig, root string) (*Project, error) {
	env := raw.Environment
	if env == "" {
		env = "development"
	}

	p := &Project{Name: raw.Name, Root: root, Environment: env}

	for name := range raw.Volumes {
		p.Volumes = append(p.Volumes, Volume{Name: name})
	}
	for name := range raw.Networks {
		p.Networks = append(p.Networks, Network{Name: name})
	}
	for name, rs := range raw.Services {
		svc, err := toService(name, rs, root)
		if err != nil {
			return nil, fmt.Errorf("service %q: %w", name, err)
		}
		p.Services = append(p.Services, svc)
	}

	return p, nil
}

func toService(name string, rs rawService, root string) (Service, error) {
	buildPath := ""
	if !rs.Build.isEmpty() {
		buildPath = rs.Build.Context
		if !filepath.IsAbs(buildPath) {
			buildPath = filepath.Join(root, buildPath)
		}
	}

	// Merge resource limits from both syntaxes; fs2 `resources` block takes priority.
	limits := ResourceLimits{
		CPUShares: rs.Resources.CPUShares,
		MemoryMB:  rs.Resources.MemoryMB,
	}
	if limits.MemoryMB == 0 && rs.MemLimit != "" {
		limits.MemoryMB = parseMemMB(rs.MemLimit)
	}
	if limits.CPUShares == 0 && rs.CPUs != "" {
		limits.CPUShares = parseCPUShares(rs.CPUs)
	}

	svc := Service{
		Name:           name,
		Language:       rs.Language,
		Image:          rs.Image,
		BuildPath:      buildPath,
		Environment:    rs.Env,
		Secrets:        rs.Secrets,
		DependsOn:      rs.DependsOn,
		Networks:       rs.Networks,
		Restart:        RestartPolicy(rs.Restart),
		ResourceLimits: limits,
	}

	for _, ps := range rs.Ports {
		port, err := parsePort(ps)
		if err != nil {
			return Service{}, fmt.Errorf("port %q: %w", ps, err)
		}
		svc.Ports = append(svc.Ports, port)
	}

	for _, vs := range rs.Volumes {
		vm, err := parseVolumeMount(vs)
		if err != nil {
			return Service{}, fmt.Errorf("volume %q: %w", vs, err)
		}
		svc.Volumes = append(svc.Volumes, vm)
	}

	// Accept healthcheck (Compose) or health_check (fs2); Compose key takes priority.
	hcRaw := rs.Healthcheck
	if hcRaw == nil {
		hcRaw = rs.HealthCheckAlt
	}
	if hcRaw != nil {
		cmd := hcRaw.Command
		if len(cmd) == 0 {
			// Compose format: strip CMD / CMD-SHELL prefix
			cmd = hcRaw.Test
			if len(cmd) > 0 && (cmd[0] == "CMD" || cmd[0] == "CMD-SHELL") {
				cmd = cmd[1:]
			}
		}
		svc.HealthCheck = &HealthCheck{
			Command:     cmd,
			IntervalSec: parseDurationSec(string(hcRaw.Interval)),
			TimeoutSec:  parseDurationSec(string(hcRaw.Timeout)),
			Retries:     hcRaw.Retries,
		}
	}

	return svc, nil
}

// ── string parsers ────────────────────────────────────────────────────────────

// ParsePort is the exported form of parsePort, for use by packages that
// build Port values from user input (e.g. the interactive init wizard).
func ParsePort(s string) (Port, error) { return parsePort(s) }

// ParseVolumeMount is the exported form of parseVolumeMount.
func ParseVolumeMount(s string) (VolumeMount, error) { return parseVolumeMount(s) }

// parsePort parses "8080:8080" or "8080:8080/udp".
func parsePort(s string) (Port, error) {
	proto := "tcp"
	if idx := strings.LastIndex(s, "/"); idx != -1 {
		proto = s[idx+1:]
		s = s[:idx]
	}
	parts := strings.SplitN(s, ":", 2)
	if len(parts) != 2 {
		return Port{}, fmt.Errorf("expected host:container format")
	}
	host, err := strconv.Atoi(parts[0])
	if err != nil {
		return Port{}, fmt.Errorf("invalid host port %q", parts[0])
	}
	ctr, err := strconv.Atoi(parts[1])
	if err != nil {
		return Port{}, fmt.Errorf("invalid container port %q", parts[1])
	}
	return Port{HostPort: host, ContainerPort: ctr, Protocol: proto}, nil
}

// parseVolumeMount parses "name:/path", "./host:/path", or "name:/path:ro".
func parseVolumeMount(s string) (VolumeMount, error) {
	parts := strings.SplitN(s, ":", 3)
	if len(parts) < 2 {
		return VolumeMount{}, fmt.Errorf("expected name:/mount or host:/mount format")
	}
	vm := VolumeMount{Name: parts[0], MountPath: parts[1]}
	if len(parts) == 3 && parts[2] == "ro" {
		vm.ReadOnly = true
	}
	return vm, nil
}

// parseDurationSec converts "30s", "1m", or plain "30" to seconds.
func parseDurationSec(s string) int {
	if s == "" {
		return 0
	}
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return 0
	}
	return int(d.Seconds())
}

// parseMemMB converts Compose mem_limit strings ("256m", "1g") to MiB.
func parseMemMB(s string) int64 {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return 0
	}
	suffix := s[len(s)-1]
	if suffix == 'g' || suffix == 'm' || suffix == 'k' || suffix == 'b' {
		s = s[:len(s)-1]
	} else {
		suffix = 0
	}
	n, _ := strconv.ParseInt(s, 10, 64)
	switch suffix {
	case 'g':
		return n * 1024
	case 'k':
		return n / 1024
	case 'b', 0:
		return n / (1024 * 1024)
	default:
		return n // 'm'
	}
}

// parseCPUShares converts Compose cpus strings ("0.5", "2") to Docker cpu-shares (1 CPU = 1024).
func parseCPUShares(s string) int64 {
	f, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return int64(f * 1024)
}
