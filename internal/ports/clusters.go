package ports

import (
	"gantry/internal/domain"
)

// ClusterRepository stores the non-secret cluster records.
type ClusterRepository interface {
	List() ([]domain.Cluster, error)
	Get(id string) (domain.Cluster, error)
	Save(domain.Cluster) error
	Delete(id string) error
}

// SecretStore stores cluster credentials securely.
type SecretStore interface {
	Put(clusterID string, c domain.Credentials) error
	Get(clusterID string) (domain.Credentials, error)
	Delete(clusterID string) error
}

// ConfigSource reads talosconfig files and splits them into cluster candidates.
type ConfigSource interface {
	Read(path string) ([]domain.ClusterCandidate, error)
}
