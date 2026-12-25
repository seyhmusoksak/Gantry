package app

import (
	"errors"
	"time"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

// Clusters manages the cluster records.
type Clusters struct {
	repo        ports.ClusterRepository
	secrets     ports.SecretStore
	source      ports.ConfigSource
	kubeconfigs ports.KubeconfigStore
	targets     *Targets
	jobs        *Jobs
	conns       []ports.ConnectionCloser
	now         func() time.Time
}

func NewClusters(repo ports.ClusterRepository, secrets ports.SecretStore, source ports.ConfigSource,
	kubeconfigs ports.KubeconfigStore, targets *Targets, jobs *Jobs, conns ...ports.ConnectionCloser) *Clusters {
	return &Clusters{repo, secrets, source, kubeconfigs, targets, jobs, conns, time.Now}
}

func (c *Clusters) List() ([]domain.Cluster, error) { return c.repo.List() }

// ImportFile adds every cluster in a talosconfig file.
func (c *Clusters) ImportFile(path string) ([]domain.Cluster, error) {
	candidates, err := c.source.Read(path)
	if err != nil {
		return nil, err
	}
	if len(candidates) == 0 {
		return nil, domain.NewError(domain.CodeInvalid, "The file does not define any clusters", nil)
	}
	// Validate all of them first so that the file is never half imported.
	clusters := make([]domain.Cluster, len(candidates))
	for i, cand := range candidates {
		if clusters[i], err = domain.NewCluster(cand, path, c.now()); err != nil {
			return nil, err
		}
	}
	for i := range clusters {
		if err := c.save(&clusters[i], candidates[i].Credentials); err != nil {
			return nil, err
		}
	}
	return clusters, nil
}

func (c *Clusters) save(cluster *domain.Cluster, creds domain.Credentials) error {
	existing, err := c.repo.Get(cluster.ID)
	switch {
	case err == nil: // Adding again refreshes the credentials and creates no duplicate.
		cluster.AddedAt = existing.AddedAt
	case domain.CodeOf(err) != domain.CodeNotFound:
		return err
	}
	if err := c.jobs.EnsureIdle(cluster.ID); err != nil { // The connection of a running job is not cut.
		return err
	}
	if err := c.secrets.Put(cluster.ID, creds); err != nil {
		return err
	}
	c.forget(cluster.ID)
	return c.repo.Save(*cluster)
}

// Disconnect closes the open connections of the cluster; its record and credentials stay.
func (c *Clusters) Disconnect(id string) error {
	if err := c.jobs.EnsureIdle(id); err != nil {
		return err
	}
	c.forget(id)
	return nil
}

// Remove removes the cluster only from the application; the cluster itself is not touched.
func (c *Clusters) Remove(id string, deleteKubeconfig bool) error {
	cluster, err := c.repo.Get(id)
	if err != nil {
		return err
	}
	if err := c.jobs.EnsureIdle(id); err != nil {
		return err
	}
	c.forget(id)
	err = c.secrets.Delete(id)
	if deleteKubeconfig {
		err = errors.Join(err, c.kubeconfigs.Delete(id, cluster.Name))
	}
	if err != nil {
		return err
	}
	return c.repo.Delete(id)
}

func (c *Clusters) forget(id string) {
	c.targets.Forget(id)
	for _, conn := range c.conns {
		conn.Forget(id)
	}
}
