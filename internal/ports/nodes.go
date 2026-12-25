package ports

import (
	"context"

	"gantry/internal/domain"
)

// NodeIdentity is information that does not change until the node reboots.
type NodeIdentity struct {
	Hostname     string
	TalosVersion string
	Arch         string
	Role         domain.Role
}

// NodeStatus is the state of a node that can change at any time.
type NodeStatus struct {
	Stage string
	Ready bool
	Unmet []string
}

// TalosReader reads from the Talos API without changing anything.
type TalosReader interface {
	Members(ctx context.Context, t Target) ([]domain.Member, error)
	NodeIdentity(ctx context.Context, t Target, node string) (NodeIdentity, error)
	NodeStatus(ctx context.Context, t Target, node string) (NodeStatus, error)
	Etcd(ctx context.Context, t Target, controlPlanes []string) (domain.Etcd, error)
	Services(ctx context.Context, t Target, node string) ([]domain.Service, error)
	// Counters reads all counters except those of disks.
	Counters(ctx context.Context, t Target, node string) (domain.Counters, error)
	Disks(ctx context.Context, t Target, node string) ([]domain.DiskUsage, error)
	Kubeconfig(ctx context.Context, t Target) ([]byte, error)
	// Logs passes lines on until the connection closes or ctx is cancelled.
	Logs(ctx context.Context, t Target, node, service string, tail int, onLine func(string)) error
}

type ServiceAction string

const (
	ServiceStart   ServiceAction = "start"
	ServiceStop    ServiceAction = "stop"
	ServiceRestart ServiceAction = "restart"
)

// TalosOperator performs operations that change a node.
type TalosOperator interface {
	Reboot(ctx context.Context, t Target, node string) error
	Shutdown(ctx context.Context, t Target, node string) error
	// Rollback reboots the node into the previous Talos installation.
	Rollback(ctx context.Context, t Target, node string) error
	Service(ctx context.Context, t Target, node, service string, action ServiceAction) error
}

// ContainerRuntime manages the containers and images on a node.
type ContainerRuntime interface {
	PodContainers(ctx context.Context, t Target, node string) ([]domain.Container, error)
	SystemContainers(ctx context.Context, t Target, node string) ([]domain.Container, error)
	RestartContainer(ctx context.Context, t Target, node, id string) error
	Images(ctx context.Context, t Target, node string, store domain.ImageStore) ([]domain.ImageRef, error)
	// ImageUses reports who is currently using the images in the store.
	ImageUses(ctx context.Context, t Target, node string, store domain.ImageStore) ([]domain.ImageUse, error)
	PullStoreImage(ctx context.Context, t Target, node string, store domain.ImageStore, image string) error
	// RemoveImage removes a single name from the store without checking whether it is in use.
	RemoveImage(ctx context.Context, t Target, node string, store domain.ImageStore, ref string) error
}

// NodeInspector shows the inside of a node, read-only.
type NodeInspector interface {
	Processes(ctx context.Context, t Target, node string) ([]domain.Process, error)
	Network(ctx context.Context, t Target, node string) (domain.Network, error)
	BlockDevices(ctx context.Context, t Target, node string) ([]domain.BlockDevice, error)
	// ListFiles returns the path itself and, for a directory, its direct children.
	ListFiles(ctx context.Context, t Target, node, path string) (self domain.File, entries []domain.File, err error)
	// ContainerFiles returns the names found in a directory inside a running pod container.
	ContainerFiles(ctx context.Context, t Target, node, runtimeID, dir string) ([]string, error)
	// ReadFile reads at most limit bytes of the file.
	ReadFile(ctx context.Context, t Target, node, path string, limit int64) ([]byte, error)
}

// ResourceReader reads every resource Talos keeps, regardless of its type.
type ResourceReader interface {
	ResourceTypes(ctx context.Context, t Target, node string) ([]domain.ResourceType, error)
	Resources(ctx context.Context, t Target, node, kind string) ([]domain.Resource, error)
	// Resource does not return the content of sensitive types unless reveal is set.
	Resource(ctx context.Context, t Target, node, kind, namespace, id string, reveal bool) (domain.ResourceDetail, error)
}

// EventSource reports what happens on a node, first from history and then live.
type EventSource interface {
	NodeEvents(ctx context.Context, t Target, node string, onEvent func(domain.NodeEvent)) error
}
