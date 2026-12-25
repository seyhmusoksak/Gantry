// Package talos is the adapter that connects to the Talos gRPC API.
package talos

import (
	"os"
	"slices"
	"strings"

	clientconfig "github.com/siderolabs/talos/pkg/machinery/client/config"

	"gantry/internal/domain"
)

// ConfigFile reads talosconfig files.
type ConfigFile struct{}

func (ConfigFile) Read(path string) ([]domain.ClusterCandidate, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, domain.NewError(domain.CodeNotFound, "The talosconfig could not be read", err)
	}
	return Parse(raw)
}

// Parse splits each context into a separate talosconfig that can be used on its own.
func Parse(raw []byte) ([]domain.ClusterCandidate, error) {
	cfg, err := clientconfig.FromBytes(raw)
	if err != nil {
		return nil, domain.NewError(domain.CodeInvalid, "The file is not a valid talosconfig", err)
	}
	var out []domain.ClusterCandidate
	for name, c := range cfg.Contexts {
		if c == nil {
			continue
		}
		single := &clientconfig.Config{Context: name, Contexts: map[string]*clientconfig.Context{name: c}}
		creds, err := single.Bytes()
		if err != nil {
			return nil, domain.NewError(domain.CodeInvalid, "The talosconfig could not be processed", err)
		}
		identity := c.CA + "|" + c.Cluster
		if c.CA == "" { // Configurations without a CA, such as Omni
			identity = name + "|" + strings.Join(c.Endpoints, ",") + "|" + c.Cluster
		}
		out = append(out, domain.ClusterCandidate{
			Context: name, ClusterName: c.Cluster, Endpoints: c.Endpoints, Nodes: c.Nodes,
			Identity: identity, Credentials: domain.Credentials{Talosconfig: creds},
		})
	}
	slices.SortFunc(out, func(a, b domain.ClusterCandidate) int { return strings.Compare(a.Context, b.Context) })
	return out, nil
}
