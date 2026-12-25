package ports

import (
	"context"

	"gantry/internal/domain"
)

// ProxyEditor reads and writes the proxy variables inside a machine configuration.
type ProxyEditor interface {
	ReadProxy(content []byte) (proxy domain.Proxy, clusterNetworks []string, err error)
	WriteProxy(content []byte, proxy domain.Proxy) ([]byte, error)
}

// MachineConfigs reads and changes the machine configuration of a node.
type MachineConfigs interface {
	ReadConfig(ctx context.Context, t Target, node string) ([]byte, error)
	ApplyConfig(ctx context.Context, t Target, node string, content []byte, when ApplyWhen) (domain.ConfigChange, error)
}

type ApplyWhen string

const (
	ApplyDryRun   ApplyWhen = "dry-run"
	ApplyNow      ApplyWhen = "now"
	ApplyNextBoot ApplyWhen = "next-boot"
)
