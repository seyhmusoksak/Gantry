package app

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

// Proxies manages the proxy settings of nodes through the machine configuration. Applying and backing up go
// through Configs, which also validates and protects against conflicts.
type Proxies struct {
	configs *Configs
	targets *Targets
	talos   ports.TalosReader
	editor  ports.ProxyEditor
}

func NewProxies(configs *Configs, targets *Targets, talos ports.TalosReader, editor ports.ProxyEditor) *Proxies {
	return &Proxies{configs, targets, talos, editor}
}

func (p *Proxies) Get(ctx context.Context, clusterID, node string) (domain.NodeProxy, error) {
	config, err := p.configs.Read(ctx, clusterID, node)
	if err != nil {
		return domain.NodeProxy{}, err
	}
	proxy, networks, err := p.editor.ReadProxy([]byte(config.Content))
	if err != nil {
		return domain.NodeProxy{}, err
	}
	target, err := p.targets.Resolve(clusterID)
	if err != nil {
		return domain.NodeProxy{}, err
	}
	// If traffic inside the cluster goes to the proxy, the nodes cannot find each other.
	hosts := append([]string{"localhost", "127.0.0.1"}, networks...)
	hosts = append(hosts, target.Cluster.Endpoints...)
	members, err := p.talos.Members(ctx, target)
	if err != nil {
		return domain.NodeProxy{}, err
	}
	for _, m := range members {
		for _, a := range m.Addresses {
			if !strings.Contains(a, ":") {
				hosts = append(hosts, a)
			}
		}
	}
	suggested, err := domain.Proxy{HTTP: "http://x", NoProxy: strings.Join(hosts, ",")}.Normalize()
	return domain.NodeProxy{Proxy: proxy, Suggested: suggested.NoProxy}, err
}

// Set applies the settings to the nodes in order and stops at the first error.
func (p *Proxies) Set(ctx context.Context, clusterID string, nodes []string, proxy domain.Proxy) error {
	proxy, err := proxy.Normalize()
	if err != nil {
		return err
	}
	if len(nodes) == 0 {
		return domain.NewError(domain.CodeInvalid, "No node selected", nil)
	}
	for i, node := range slices.Compact(nodes) {
		if err := p.set(ctx, clusterID, node, proxy); err != nil {
			if i > 0 {
				return fmt.Errorf("could not be applied to %s; nodes already updated: %d: %w", node, i, err)
			}
			return err
		}
	}
	return nil
}

func (p *Proxies) set(ctx context.Context, clusterID, node string, proxy domain.Proxy) error {
	config, err := p.configs.Read(ctx, clusterID, node)
	if err != nil {
		return err
	}
	content, err := p.editor.WriteProxy([]byte(config.Content), proxy)
	if err != nil {
		return err
	}
	if string(content) == config.Content {
		return nil
	}
	_, err = p.configs.Apply(ctx, clusterID, node, string(content), config.Revision, ports.ApplyNow)
	return err
}
