package docker

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"sync"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/api/types/volume"
	"github.com/docker/docker/client"
	"github.com/docker/go-connections/nat"

	"github.com/Mahaveer86619/fs2/internal/logs"
	"github.com/Mahaveer86619/fs2/internal/project"
)

// Adapter translates a project.Project into Docker API calls.
// It knows nothing about YAML or the CLI — it receives a Project and acts on it.
type Adapter struct {
	cli *client.Client
}

// New creates an Adapter using the DOCKER_HOST environment variable (or the default socket).
func New() (*Adapter, error) {
	c, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, fmt.Errorf("connecting to docker: %w", err)
	}
	return &Adapter{cli: c}, nil
}

func (a *Adapter) Close() error { return a.cli.Close() }

// Run brings up all project services in dependency order.
// Calling Run on an already-running project is safe — existing containers are replaced.
func (a *Adapter) Run(ctx context.Context, p *project.Project) error {
	if err := a.ensureNetwork(ctx, netName(p)); err != nil {
		return fmt.Errorf("creating network: %w", err)
	}

	for _, vol := range p.Volumes {
		if err := a.ensureVolume(ctx, volName(p, vol.Name)); err != nil {
			return fmt.Errorf("creating volume %q: %w", vol.Name, err)
		}
	}

	ordered, err := project.TopologicalOrder(p.Services)
	if err != nil {
		return err
	}

	namedVols := make(map[string]bool, len(p.Volumes))
	for _, v := range p.Volumes {
		namedVols[v.Name] = true
	}

	for i := range ordered {
		if err := a.startService(ctx, p, &ordered[i], namedVols); err != nil {
			return fmt.Errorf("service %q: %w", ordered[i].Name, err)
		}
	}

	return nil
}

// Stop gracefully stops all project containers without removing them.
func (a *Adapter) Stop(ctx context.Context, p *project.Project) error {
	timeout := 10
	for _, svc := range p.Services {
		ctrs, err := a.findContainers(ctx, ctrName(p, svc.Name))
		if err != nil {
			return err
		}
		for _, ctr := range ctrs {
			if err := a.cli.ContainerStop(ctx, ctr.ID, container.StopOptions{Timeout: &timeout}); err != nil {
				return fmt.Errorf("stopping %s: %w", svc.Name, err)
			}
		}
	}
	return nil
}

// Down stops and removes all project containers, volumes, and the project network.
func (a *Adapter) Down(ctx context.Context, p *project.Project) error {
	for _, svc := range p.Services {
		ctrs, err := a.findContainers(ctx, ctrName(p, svc.Name))
		if err != nil {
			return err
		}
		for _, ctr := range ctrs {
			if err := a.cli.ContainerRemove(ctx, ctr.ID, container.RemoveOptions{Force: true}); err != nil {
				return fmt.Errorf("removing %s: %w", svc.Name, err)
			}
		}
	}

	nets, err := a.cli.NetworkList(ctx, network.ListOptions{
		Filters: filters.NewArgs(filters.Arg("name", netName(p))),
	})
	if err != nil {
		return err
	}
	for _, n := range nets {
		if n.Name == netName(p) {
			if err := a.cli.NetworkRemove(ctx, n.ID); err != nil {
				return fmt.Errorf("removing network: %w", err)
			}
		}
	}

	return nil
}

// ── internal helpers ──────────────────────────────────────────────────────────

func (a *Adapter) startService(ctx context.Context, p *project.Project, svc *project.Service, namedVols map[string]bool) error {
	if svc.Image == "" {
		// BuildPath / language-based builds are Phase 3.
		return fmt.Errorf("only image-based services are supported in this phase (set image:)")
	}

	fmt.Printf("  [%s] pulling %s\n", svc.Name, svc.Image)
	rc, err := a.cli.ImagePull(ctx, svc.Image, image.PullOptions{})
	if err != nil {
		return fmt.Errorf("pulling %s: %w", svc.Image, err)
	}
	io.Copy(io.Discard, rc)
	rc.Close()

	// Remove any existing container with this name so Run is idempotent.
	name := ctrName(p, svc.Name)
	existing, _ := a.findContainers(ctx, name)
	for _, c := range existing {
		a.cli.ContainerRemove(ctx, c.ID, container.RemoveOptions{Force: true})
	}

	portBindings, exposedPorts := buildPorts(svc.Ports)
	env := buildEnv(svc.Environment)
	binds := buildBinds(p.Name, svc.Volumes, namedVols)

	cfg := &container.Config{
		Image:        svc.Image,
		Env:          env,
		ExposedPorts: exposedPorts,
		Healthcheck:  buildHealthCheck(svc.HealthCheck),
	}

	hostCfg := &container.HostConfig{
		PortBindings:  portBindings,
		Binds:         binds,
		RestartPolicy: toRestartPolicy(svc.Restart),
		Resources: container.Resources{
			CPUShares: svc.ResourceLimits.CPUShares,
			Memory:    svc.ResourceLimits.MemoryMB * 1024 * 1024,
		},
	}

	netCfg := &network.NetworkingConfig{
		EndpointsConfig: map[string]*network.EndpointSettings{
			netName(p): {},
		},
	}

	fmt.Printf("  [%s] creating container %s\n", svc.Name, name)
	resp, err := a.cli.ContainerCreate(ctx, cfg, hostCfg, netCfg, nil, name)
	if err != nil {
		return fmt.Errorf("creating container: %w", err)
	}

	fmt.Printf("  [%s] starting\n", svc.Name)
	return a.cli.ContainerStart(ctx, resp.ID, container.StartOptions{})
}

func (a *Adapter) ensureNetwork(ctx context.Context, name string) error {
	nets, err := a.cli.NetworkList(ctx, network.ListOptions{
		Filters: filters.NewArgs(filters.Arg("name", name)),
	})
	if err != nil {
		return err
	}
	for _, n := range nets {
		if n.Name == name {
			return nil // already exists
		}
	}
	_, err = a.cli.NetworkCreate(ctx, name, network.CreateOptions{
		Driver: "bridge",
		Labels: map[string]string{"managed-by": "fs2"},
	})
	return err
}

func (a *Adapter) ensureVolume(ctx context.Context, name string) error {
	_, err := a.cli.VolumeCreate(ctx, volume.CreateOptions{
		Name:   name,
		Labels: map[string]string{"managed-by": "fs2"},
	})
	return err
}

func (a *Adapter) findContainers(ctx context.Context, name string) ([]struct{ ID string }, error) {
	list, err := a.cli.ContainerList(ctx, container.ListOptions{
		All:     true,
		Filters: filters.NewArgs(filters.Arg("name", "/"+name)),
	})
	if err != nil {
		return nil, err
	}
	out := make([]struct{ ID string }, len(list))
	for i, c := range list {
		out[i].ID = c.ID
	}
	return out, nil
}

// ── conversion helpers ────────────────────────────────────────────────────────

func buildPorts(ports []project.Port) (nat.PortMap, nat.PortSet) {
	bindings := nat.PortMap{}
	exposed := nat.PortSet{}
	for _, p := range ports {
		cp := nat.Port(fmt.Sprintf("%d/%s", p.ContainerPort, p.Protocol))
		exposed[cp] = struct{}{}
		bindings[cp] = []nat.PortBinding{{HostPort: strconv.Itoa(p.HostPort)}}
	}
	return bindings, exposed
}

func buildEnv(m map[string]string) []string {
	env := make([]string, 0, len(m))
	for k, v := range m {
		env = append(env, k+"="+v)
	}
	return env
}

func buildBinds(projectName string, mounts []project.VolumeMount, namedVols map[string]bool) []string {
	binds := make([]string, 0, len(mounts))
	for _, vm := range mounts {
		src := vm.Name
		if namedVols[vm.Name] {
			src = "fs2_" + projectName + "_" + vm.Name
		}
		bind := src + ":" + vm.MountPath
		if vm.ReadOnly {
			bind += ":ro"
		}
		binds = append(binds, bind)
	}
	return binds
}

func buildHealthCheck(hc *project.HealthCheck) *container.HealthConfig {
	if hc == nil {
		return nil
	}
	return &container.HealthConfig{
		Test:     append([]string{"CMD"}, hc.Command...),
		Interval: time.Duration(hc.IntervalSec) * time.Second,
		Timeout:  time.Duration(hc.TimeoutSec) * time.Second,
		Retries:  hc.Retries,
	}
}

func toRestartPolicy(r project.RestartPolicy) container.RestartPolicy {
	switch r {
	case project.RestartAlways:
		return container.RestartPolicy{Name: container.RestartPolicyAlways}
	case project.RestartOnFailure:
		return container.RestartPolicy{Name: container.RestartPolicyOnFailure}
	case project.RestartUnlessStopped:
		return container.RestartPolicy{Name: container.RestartPolicyUnlessStopped}
	default:
		return container.RestartPolicy{Name: container.RestartPolicyDisabled}
	}
}

// Ping verifies the Docker daemon is reachable.
func (a *Adapter) Ping(ctx context.Context) error {
	_, err := a.cli.Ping(ctx)
	return err
}

// Logs streams log output for the named service to w.
// Pass service="" to fan out to all services concurrently with per-service prefixes.
// With follow=true it blocks until all containers exit or ctx is cancelled.
func (a *Adapter) Logs(ctx context.Context, p *project.Project, service string, follow bool, w io.Writer) error {
	services := p.Services
	if service != "" {
		found := false
		for _, svc := range p.Services {
			if svc.Name == service {
				services = []project.Service{svc}
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("service %q not found in project", service)
		}
	}

	var wg sync.WaitGroup
	errc := make(chan error, len(services))

	for _, svc := range services {
		svc := svc
		wg.Add(1)
		go func() {
			defer wg.Done()
			rc, err := a.cli.ContainerLogs(ctx, ctrName(p, svc.Name), container.LogsOptions{
				ShowStdout: true,
				ShowStderr: true,
				Follow:     follow,
			})
			if err != nil {
				if ctx.Err() == nil {
					errc <- fmt.Errorf("[%s] %w", svc.Name, err)
				}
				return
			}
			if err := logs.Stream(rc, svc.Name, w); err != nil && ctx.Err() == nil {
				errc <- fmt.Errorf("[%s] stream: %w", svc.Name, err)
			}
		}()
	}

	wg.Wait()
	close(errc)

	// Return the first non-context error, if any.
	for err := range errc {
		return err
	}
	return nil
}

// ── naming ────────────────────────────────────────────────────────────────────
// All Docker resources are prefixed with "fs2_<project>" to avoid collisions.

func netName(p *project.Project) string  { return "fs2_" + p.Name + "_default" }
func ctrName(p *project.Project, s string) string { return "fs2_" + p.Name + "_" + s }
func volName(p *project.Project, v string) string  { return "fs2_" + p.Name + "_" + v }
