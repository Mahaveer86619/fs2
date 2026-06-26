package project

import (
	"bytes"
	"fmt"

	"gopkg.in/yaml.v3"
)

// Marshal serializes a Project to fs2.yaml-format bytes with 2-space indentation.
// Runtime-only fields (ID, Root) are not written.
func Marshal(p *Project) ([]byte, error) {
	out := toOutput(p)
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(out); err != nil {
		return nil, fmt.Errorf("marshaling project: %w", err)
	}
	return buf.Bytes(), nil
}

// ── output structs ────────────────────────────────────────────────────────────
// Parallel to rawConfig/rawService in parser.go — keeps yaml format details
// out of the domain model (model.go has no yaml tags by design).

type outConfig struct {
	Name        string                `yaml:"name"`
	Environment string                `yaml:"environment,omitempty"`
	Services    map[string]outService `yaml:"services"`
	Volumes     yamlNullMap           `yaml:"volumes,omitempty"`
	Networks    yamlNullMap           `yaml:"networks,omitempty"`
}

type outService struct {
	Image       string            `yaml:"image,omitempty"`
	Language    string            `yaml:"language,omitempty"`
	Build       string            `yaml:"build,omitempty"`
	Ports       []string          `yaml:"ports,omitempty"`
	Volumes     []string          `yaml:"volumes,omitempty"`
	Environment map[string]string `yaml:"environment,omitempty"`
	Secrets     []string          `yaml:"secrets,omitempty"`
	DependsOn   []string          `yaml:"depends_on,omitempty"`
	Networks    []string          `yaml:"networks,omitempty"`
	Restart     string            `yaml:"restart,omitempty"`
	Resources   *outResources     `yaml:"resources,omitempty"`
	HealthCheck *outHealthCheck   `yaml:"health_check,omitempty"`
}

type outResources struct {
	CPUShares int64 `yaml:"cpu_shares,omitempty"`
	MemoryMB  int64 `yaml:"memory_mb,omitempty"`
}

type outHealthCheck struct {
	Command  []string `yaml:"command,omitempty"`
	Interval int      `yaml:"interval,omitempty"`
	Timeout  int      `yaml:"timeout,omitempty"`
	Retries  int      `yaml:"retries,omitempty"`
}

// yamlNullMap serializes as a YAML mapping where every value is null,
// producing the canonical Docker Compose style for volumes/networks:
//
//	pgdata:
//	redis:
type yamlNullMap []string

func (m yamlNullMap) MarshalYAML() (any, error) {
	node := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	for _, key := range m {
		node.Content = append(node.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key},
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null", Value: ""},
		)
	}
	return node, nil
}

// ── conversion ────────────────────────────────────────────────────────────────

func toOutput(p *Project) outConfig {
	cfg := outConfig{
		Name:     p.Name,
		Services: make(map[string]outService, len(p.Services)),
	}
	if p.Environment != "" && p.Environment != "development" {
		cfg.Environment = p.Environment
	}
	for _, svc := range p.Services {
		cfg.Services[svc.Name] = svcToOutput(svc)
	}
	if len(p.Volumes) > 0 {
		cfg.Volumes = make(yamlNullMap, len(p.Volumes))
		for i, v := range p.Volumes {
			cfg.Volumes[i] = v.Name
		}
	}
	if len(p.Networks) > 0 {
		cfg.Networks = make(yamlNullMap, len(p.Networks))
		for i, n := range p.Networks {
			cfg.Networks[i] = n.Name
		}
	}
	return cfg
}

func svcToOutput(svc Service) outService {
	rs := outService{
		Image:       svc.Image,
		Language:    svc.Language,
		Environment: svc.Environment,
		Secrets:     svc.Secrets,
		DependsOn:   svc.DependsOn,
		Networks:    svc.Networks,
	}
	if svc.BuildPath != "" {
		rs.Build = svc.BuildPath
	}
	if svc.Restart != "" && svc.Restart != RestartNo {
		rs.Restart = string(svc.Restart)
	}
	for _, p := range svc.Ports {
		s := fmt.Sprintf("%d:%d", p.HostPort, p.ContainerPort)
		if p.Protocol != "" && p.Protocol != "tcp" {
			s += "/" + p.Protocol
		}
		rs.Ports = append(rs.Ports, s)
	}
	for _, vm := range svc.Volumes {
		s := vm.Name + ":" + vm.MountPath
		if vm.ReadOnly {
			s += ":ro"
		}
		rs.Volumes = append(rs.Volumes, s)
	}
	if svc.ResourceLimits.CPUShares != 0 || svc.ResourceLimits.MemoryMB != 0 {
		rs.Resources = &outResources{
			CPUShares: svc.ResourceLimits.CPUShares,
			MemoryMB:  svc.ResourceLimits.MemoryMB,
		}
	}
	if hc := svc.HealthCheck; hc != nil {
		rs.HealthCheck = &outHealthCheck{
			Command:  hc.Command,
			Interval: hc.IntervalSec,
			Timeout:  hc.TimeoutSec,
			Retries:  hc.Retries,
		}
	}
	return rs
}
