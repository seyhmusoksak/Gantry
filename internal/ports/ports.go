// Package ports defines the interfaces the application core expects from the outside world.
package ports

import (
	"gantry/internal/domain"
)

// Target is the cluster a Talos API call is directed to.
type Target struct {
	Cluster     domain.Cluster
	Credentials domain.Credentials
}

// ConnectionCloser releases the open connections of a cluster.
type ConnectionCloser interface {
	Forget(clusterID string)
}
