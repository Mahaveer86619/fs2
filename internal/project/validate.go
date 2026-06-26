package project

import (
	"fmt"
	"strings"
)

// Validate checks a Project for configuration errors.
// Parse calls this automatically; call it directly only if you build a Project manually.
func Validate(p *Project) error {
	if p.Name == "" {
		return fmt.Errorf("project name is required")
	}

	knownNetworks := make(map[string]bool, len(p.Networks))
	for _, n := range p.Networks {
		knownNetworks[n.Name] = true
	}

	knownVolumes := make(map[string]bool, len(p.Volumes))
	for _, v := range p.Volumes {
		knownVolumes[v.Name] = true
	}

	serviceNames := make(map[string]bool, len(p.Services))
	for _, svc := range p.Services {
		serviceNames[svc.Name] = true
	}

	for _, svc := range p.Services {
		if err := validateService(svc, serviceNames, knownNetworks, knownVolumes); err != nil {
			return fmt.Errorf("service %q: %w", svc.Name, err)
		}
	}

	return nil
}

func validateService(svc Service, serviceNames, knownNetworks, knownVolumes map[string]bool) error {
	if svc.Image != "" && svc.BuildPath != "" {
		return fmt.Errorf("image and build are mutually exclusive")
	}
	if svc.Image == "" && svc.BuildPath == "" && svc.Language == "" {
		return fmt.Errorf("one of image, build, or language is required")
	}

	switch svc.Restart {
	case RestartNo, RestartAlways, RestartOnFailure, RestartUnlessStopped, "":
		// valid
	default:
		return fmt.Errorf("invalid restart policy %q (valid: no, always, on-failure, unless-stopped)", svc.Restart)
	}

	for _, p := range svc.Ports {
		if p.HostPort <= 0 || p.HostPort > 65535 {
			return fmt.Errorf("invalid host port %d", p.HostPort)
		}
		if p.ContainerPort <= 0 || p.ContainerPort > 65535 {
			return fmt.Errorf("invalid container port %d", p.ContainerPort)
		}
		if p.Protocol != "tcp" && p.Protocol != "udp" {
			return fmt.Errorf("invalid protocol %q (valid: tcp, udp)", p.Protocol)
		}
	}

	for _, dep := range svc.DependsOn {
		if dep == svc.Name {
			return fmt.Errorf("service cannot depend on itself")
		}
		if !serviceNames[dep] {
			return fmt.Errorf("depends_on references unknown service %q", dep)
		}
	}

	for _, net := range svc.Networks {
		if !knownNetworks[net] {
			return fmt.Errorf("references unknown network %q", net)
		}
	}

	// Only validate named volumes; bind mounts (starting with . or /) are host paths.
	for _, vm := range svc.Volumes {
		isBindMount := strings.HasPrefix(vm.Name, ".") || strings.HasPrefix(vm.Name, "/")
		if !isBindMount && !knownVolumes[vm.Name] {
			return fmt.Errorf("volume mount references undeclared volume %q", vm.Name)
		}
	}

	return nil
}
