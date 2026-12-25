package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"
)

// Cluster is a registered Talos cluster. It contains no secret values.
type Cluster struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Context   string   `json:"context"`
	Endpoints []string `json:"endpoints"`
	Nodes     []string `json:"nodes"`
	// Source is the talosconfig file the cluster was added from.
	Source  string    `json:"source"`
	AddedAt time.Time `json:"addedAt"`
}

// Credentials is the talosconfig content of a single cluster.
type Credentials struct {
	Talosconfig []byte
}

// ClusterCandidate is a cluster found in a talosconfig file that can be added.
type ClusterCandidate struct {
	Context     string
	ClusterName string
	Endpoints   []string
	Nodes       []string
	// Identity is derived from the CA of the cluster; the same cluster always gives the same value.
	Identity    string
	Credentials Credentials
}

// ClusterID produces the permanent ID of the cluster. It is based on the CA, so the same cluster is
// recognized even if the context is renamed or the file is moved.
func ClusterID(identity string) string {
	sum := sha256.Sum256([]byte(identity))
	return hex.EncodeToString(sum[:8])
}

// NewCluster creates a record from a candidate.
func NewCluster(c ClusterCandidate, source string, now time.Time) (Cluster, error) {
	if len(c.Endpoints) == 0 {
		return Cluster{}, NewError(CodeInvalid, "Context \""+c.Context+"\" does not define any endpoints", nil)
	}
	name := strings.TrimSpace(c.ClusterName)
	if name == "" {
		name = c.Context
	}
	return Cluster{
		ID: ClusterID(c.Identity), Name: name, Context: c.Context,
		Endpoints: c.Endpoints, Nodes: c.Nodes,
		Source: source, AddedAt: now,
	}, nil
}
