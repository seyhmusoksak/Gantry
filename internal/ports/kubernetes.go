package ports

import (
	"context"

	"gantry/internal/domain"
)

// KubernetesReader reads only summary information from Kubernetes.
type KubernetesReader interface {
	// Summary bypasses the cache and asks the API directly when fresh is set.
	Summary(ctx context.Context, clusterID string, kubeconfig []byte, fresh bool) (domain.Kubernetes, error)
}

// NodeScheduler controls whether pods can be scheduled on a node.
type NodeScheduler interface {
	SetSchedulable(ctx context.Context, clusterID string, kubeconfig []byte, node string, schedulable bool) error
	// DrainBlockers reports the pods that would not come back if the node were drained.
	DrainBlockers(ctx context.Context, clusterID string, kubeconfig []byte, node string) ([]string, error)
	Drain(ctx context.Context, clusterID string, kubeconfig []byte, node string, onLine func(string)) error
}

// PodManager manages pods through Kubernetes.
type PodManager interface {
	// DeletePod requires acknowledged for a pod that will not come back once deleted.
	DeletePod(ctx context.Context, clusterID string, kubeconfig []byte, namespace, name string, acknowledged bool) error
	PodIP(ctx context.Context, clusterID string, kubeconfig []byte, namespace, name string) (string, error)
}
