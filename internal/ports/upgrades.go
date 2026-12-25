package ports

import (
	"context"

	"gantry/internal/domain"
)

// TalosUpgrader offers the steps that change the Talos installation one by one.
type TalosUpgrader interface {
	// InstallerImage builds the name of the installer image that keeps the extensions of the node.
	InstallerImage(ctx context.Context, t Target, node, version string) (string, error)
	// PullImage downloads the image to the node and returns the name the node uses for it.
	PullImage(ctx context.Context, t Target, node, image string, onLine func(string)) (string, error)
	Install(ctx context.Context, t Target, node, image string, onLine func(string)) error
	// PowerCycle reboots the node with a full hardware reset. Upgrades use it because switching directly to
	// the new kernel (kexec) can hang on some virtual machines.
	PowerCycle(ctx context.Context, t Target, node string) error
	// BootID is an identifier that changes on every boot of the node.
	BootID(ctx context.Context, t Target, node string) (string, error)
}

// KubernetesUpgrader changes the Kubernetes version of the cluster.
type KubernetesUpgrader interface {
	// onStage reports the stage from domain.KubernetesStages that is starting.
	UpgradeKubernetes(ctx context.Context, t Target, endpoint, from, to string, onStage, onLine func(string)) error
}

// Compatibility reports whether the Talos and Kubernetes versions are supported together.
type Compatibility interface {
	Supports(talosVersion, kubernetesVersion string) error
}

// Releases finds published stable versions.
type Releases interface {
	Talos(ctx context.Context) ([]string, error)
	// Kubernetes returns the latest patches of the given version's minor and of the next one.
	Kubernetes(ctx context.Context, current domain.Version) ([]string, error)
}
