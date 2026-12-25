package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

const configTimeout = 60 * time.Second

// Configs shows and changes the machine configuration of nodes.
type Configs struct {
	targets *Targets
	machine ports.MachineConfigs
	backups *Backups
	jobs    *Jobs
}

func NewConfigs(targets *Targets, machine ports.MachineConfigs, backups *Backups, jobs *Jobs) *Configs {
	return &Configs{targets, machine, backups, jobs}
}

func (c *Configs) Read(ctx context.Context, clusterID, node string) (domain.MachineConfig, error) {
	target, err := c.targets.Resolve(clusterID)
	if err != nil {
		return domain.MachineConfig{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, configTimeout)
	defer cancel()
	raw, err := c.machine.ReadConfig(ctx, target, node)
	if err != nil {
		return domain.MachineConfig{}, err
	}
	return domain.MachineConfig{Content: string(raw), Revision: revision(raw)}, nil
}

// Preview has Talos validate the change without applying it and returns the difference.
func (c *Configs) Preview(ctx context.Context, clusterID, node, content string) (domain.ConfigChange, error) {
	target, err := c.targets.Resolve(clusterID)
	if err != nil {
		return domain.ConfigChange{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, configTimeout)
	defer cancel()
	return c.machine.ApplyConfig(ctx, target, node, []byte(content), ports.ApplyDryRun)
}

// Apply does nothing if the configuration the edit is based on has changed in the meantime, so nobody's
// change is silently lost. The old configuration is always backed up first.
func (c *Configs) Apply(ctx context.Context, clusterID, node, content, baseRevision string, when ports.ApplyWhen) (domain.ConfigChange, error) {
	if when != ports.ApplyNow && when != ports.ApplyNextBoot {
		return domain.ConfigChange{}, domain.NewError(domain.CodeInvalid, "Unknown apply mode", nil)
	}
	if err := c.jobs.EnsureIdle(clusterID); err != nil {
		return domain.ConfigChange{}, err
	}
	target, err := c.targets.Resolve(clusterID)
	if err != nil {
		return domain.ConfigChange{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, 2*configTimeout)
	defer cancel()
	current, err := c.machine.ReadConfig(ctx, target, node)
	if err != nil {
		return domain.ConfigChange{}, err
	}
	if revision(current) != baseRevision {
		return domain.ConfigChange{}, domain.NewError(domain.CodeConflict, "The configuration changed while it was being edited. Reload it and reapply your changes", nil)
	}
	if _, err := c.machine.ApplyConfig(ctx, target, node, []byte(content), ports.ApplyDryRun); err != nil {
		return domain.ConfigChange{}, err
	}
	if err := c.backups.config(clusterID, node, current); err != nil {
		return domain.ConfigChange{}, err
	}
	return c.machine.ApplyConfig(ctx, target, node, []byte(content), when)
}

func revision(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}
