package app

import (
	"context"

	"gantry/internal/ports"
)

// Access opens a cluster with external tools such as Freelens.
type Access struct {
	targets     *Targets
	kubeconfigs ports.KubeconfigStore
	launcher    ports.ToolLauncher
}

func NewAccess(targets *Targets, kubeconfigs ports.KubeconfigStore, launcher ports.ToolLauncher) *Access {
	return &Access{targets, kubeconfigs, launcher}
}

func (a *Access) Tools() []ports.Tool { return a.launcher.Available() }

// ExportKubeconfig writes the kubeconfig to a separate file and returns its path.
func (a *Access) ExportKubeconfig(ctx context.Context, clusterID string) (path, contextName string, err error) {
	target, err := a.targets.Resolve(clusterID)
	if err != nil {
		return "", "", err
	}
	ctx, cancel := context.WithTimeout(ctx, defaultProbeTimeout)
	defer cancel()
	raw, err := a.targets.Kubeconfig(ctx, target)
	if err != nil {
		return "", "", err
	}
	return a.kubeconfigs.Write(clusterID, target.Cluster.Name, raw)
}

func (a *Access) Open(ctx context.Context, clusterID string, tool ports.Tool) error {
	path, contextName, err := a.ExportKubeconfig(ctx, clusterID)
	if err != nil {
		return err
	}
	return a.launcher.Launch(tool, path, contextName)
}
