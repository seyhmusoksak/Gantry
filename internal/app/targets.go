// Package app contains the use cases. It knows only the domain and ports packages.
package app

import (
	"context"
	"sync"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

// Targets turns a cluster ID into a target that can be connected to and keeps the kubeconfig in memory.
type Targets struct {
	repo    ports.ClusterRepository
	secrets ports.SecretStore
	source  ports.ConfigSource
	talos   ports.TalosReader

	mu          sync.Mutex
	credentials map[string]domain.Credentials
	kubeconfigs map[string][]byte
}

func NewTargets(repo ports.ClusterRepository, secrets ports.SecretStore, source ports.ConfigSource, talos ports.TalosReader) *Targets {
	return &Targets{
		repo: repo, secrets: secrets, source: source, talos: talos,
		credentials: map[string]domain.Credentials{}, kubeconfigs: map[string][]byte{},
	}
}

func (t *Targets) Resolve(id string) (ports.Target, error) {
	cluster, err := t.repo.Get(id)
	if err != nil {
		return ports.Target{}, err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	creds, ok := t.credentials[id]
	if !ok {
		if creds, err = t.load(cluster); err != nil {
			return ports.Target{}, err
		}
		t.credentials[id] = creds
	}
	return ports.Target{Cluster: cluster, Credentials: creds}, nil
}

// load reads the talosconfig the cluster was added from again if there are no stored credentials.
func (t *Targets) load(cluster domain.Cluster) (domain.Credentials, error) {
	creds, err := t.secrets.Get(cluster.ID)
	if domain.CodeOf(err) != domain.CodeNotFound {
		return creds, err
	}
	candidates, err := t.source.Read(cluster.Source)
	for _, c := range candidates {
		if domain.ClusterID(c.Identity) == cluster.ID {
			return c.Credentials, t.secrets.Put(cluster.ID, c.Credentials)
		}
	}
	return domain.Credentials{}, domain.NewError(domain.CodeNotFound, "No credentials are stored for this cluster. Add the cluster again", err)
}

// Kubeconfig stores the result so that Talos does not issue a new administrator certificate on every request.
func (t *Targets) Kubeconfig(ctx context.Context, target ports.Target) ([]byte, error) {
	id := target.Cluster.ID
	t.mu.Lock()
	cached, ok := t.kubeconfigs[id]
	t.mu.Unlock()
	if ok {
		return cached, nil
	}
	raw, err := t.talos.Kubeconfig(ctx, target)
	if err != nil {
		return nil, err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	// Talos issues a different certificate on every request. If simultaneous requests did not share the first
	// result, the Kubernetes client would seem to have changed and its open connection would be closed.
	if first, ok := t.kubeconfigs[id]; ok {
		return first, nil
	}
	t.kubeconfigs[id] = raw
	return raw, nil
}

// Forget deletes everything kept in memory for the cluster.
func (t *Targets) Forget(id string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.credentials, id)
	delete(t.kubeconfigs, id)
}
