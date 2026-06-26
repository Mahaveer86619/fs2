package project

// Project is the root domain object. Every other package receives a *Project and acts on it.
// It has no knowledge of Docker, HTTP, or AI — those are concerns of the adapter layers.
type Project struct {
	ID          string
	Name        string
	Root        string // absolute path to the project directory on disk
	Environment string // active environment profile: "development", "production", "testing"
	Services    []Service
	Networks    []Network
	Volumes     []Volume
}

// Service maps to a single managed container.
// Either Image or BuildPath must be set, not both.
type Service struct {
	Name           string
	Language       string // "go", "node", "python", ""; empty when using a pre-built image
	Image          string // pre-built image reference (e.g. "postgres:17")
	BuildPath      string // path to Dockerfile or source root for building from source
	Ports          []Port
	Volumes        []VolumeMount
	Environment    map[string]string
	Secrets        []string       // secret keys to inject from the active vault at runtime
	DependsOn      []string       // names of services this service waits for before starting
	Networks       []string       // names of networks (from Project.Networks) this service joins
	ResourceLimits ResourceLimits
	HealthCheck    *HealthCheck
	Restart        RestartPolicy
}

// Port describes a single host-to-container port binding.
type Port struct {
	HostPort      int
	ContainerPort int
	Protocol      string // "tcp" or "udp"; defaults to "tcp" when empty
}

// VolumeMount attaches a named volume or host path to a path inside the container.
type VolumeMount struct {
	Name      string // named volume from Project.Volumes, or an absolute host path for bind mounts
	MountPath string // destination path inside the container
	ReadOnly  bool
}

// Volume declares a named persistent volume owned by the project.
type Volume struct {
	Name string
}

// Network declares a named network that services can join.
type Network struct {
	Name string
}

// ResourceLimits sets per-service CPU and memory caps.
// Zero values mean no limit.
type ResourceLimits struct {
	CPUShares int64 // relative CPU weight (Docker --cpu-shares)
	MemoryMB  int64 // hard memory limit in MiB
}

// HealthCheck defines how the runtime probes service readiness.
type HealthCheck struct {
	Command     []string // command to run inside the container (e.g. ["pg_isready", "-U", "postgres"])
	IntervalSec int
	TimeoutSec  int
	Retries     int
}

// RestartPolicy controls what happens when a container exits.
type RestartPolicy string

const (
	RestartNo            RestartPolicy = "no"
	RestartAlways        RestartPolicy = "always"
	RestartOnFailure     RestartPolicy = "on-failure"
	RestartUnlessStopped RestartPolicy = "unless-stopped"
)

// ServiceStatus represents the observed runtime state of a service.
type ServiceStatus string

const (
	StatusUnknown  ServiceStatus = "unknown"
	StatusStarting ServiceStatus = "starting"
	StatusRunning  ServiceStatus = "running"
	StatusStopped  ServiceStatus = "stopped"
	StatusFailed   ServiceStatus = "failed"
)
