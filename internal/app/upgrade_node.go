package app

import (
	"context"
	"fmt"
	"slices"
	"time"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

// upgradeNode upgrades a single node and does not finish until the node is back and healthy.
func (u *Upgrades) upgradeNode(ctx context.Context, target ports.Target, n domain.UpgradeNode, version string, run *jobRun, step int) (err error) {
	id := target.Cluster.ID
	raw, err := u.targets.Kubeconfig(ctx, target)
	if err != nil {
		return err
	}
	phase := func(stage string) { run.begin(step, stage) }
	limited := func(limit time.Duration, f func(context.Context) error) error {
		ctx, cancel := context.WithTimeout(ctx, limit)
		defer cancel()
		return f(ctx)
	}

	phase(domain.StagePrepare)
	if err := limited(settleTimeout, func(ctx context.Context) error { return u.settled(ctx, id, run) }); err != nil {
		return fmt.Errorf("Talos was not changed: %w", err)
	}
	phase(domain.StagePull)
	run.log(n.Image)
	image := n.Image
	if err := limited(pullTimeout, func(ctx context.Context) (err error) {
		image, err = u.Talos.PullImage(ctx, target, n.Address, n.Image, run.log)
		return err
	}); err != nil {
		return err
	}

	// If an error occurs before the installation starts, the node is unchanged and is made schedulable again.
	reopen := func() error {
		if n.Cordoned {
			return nil
		}
		return u.retry(ctx, reopenTimeout, always, func(ctx context.Context) error {
			return u.Scheduler.SetSchedulable(ctx, id, raw, n.KubeName, true)
		})
	}
	installed := false
	defer func() {
		if err != nil && !installed {
			if reopenErr := reopen(); reopenErr != nil {
				err = fmt.Errorf("%w; the node could not be uncordoned: %w", err, reopenErr)
			}
		}
	}()

	phase(domain.StageDrain)
	run.log("Cordoning the node")
	// A short loss of the API is normal; real drain errors are reported immediately.
	if err := u.retry(ctx, drainTimeout, unreachable, func(ctx context.Context) error {
		if err := u.Scheduler.SetSchedulable(ctx, id, raw, n.KubeName, false); err != nil {
			return err
		}
		return u.Scheduler.Drain(ctx, id, raw, n.KubeName, run.log)
	}); err != nil {
		return fmt.Errorf("the node could not be drained, Talos was not changed: %w", err)
	}

	boot, err := u.Talos.BootID(ctx, target, n.Address)
	if err != nil {
		return err
	}
	phase(domain.StageInstall)
	installed = true
	if err := limited(installTimeout, func(ctx context.Context) error {
		return u.Talos.Install(ctx, target, n.Address, image, run.log)
	}); err != nil {
		return fmt.Errorf("the installation did not complete, the node remains cordoned: %w", err)
	}
	phase(domain.StageReboot)
	run.log("Requesting a reboot")
	if err := limited(time.Minute, func(ctx context.Context) error { return u.Talos.PowerCycle(ctx, target, n.Address) }); err != nil {
		return fmt.Errorf("installed, but the reboot failed; the node remains cordoned: %w", err)
	}
	note := run.changes()
	waitErr := limited(returnTimeout, func(ctx context.Context) error {
		return u.waitUntil(ctx, id, func(o domain.Overview) (bool, error) {
			if isBack(o, n.Address, version) {
				phase(domain.StageHealth)
				note(waitingFor(o))
			} else {
				note(rebootNote(o, n.Address))
			}
			return u.returned(ctx, target, n, version, boot, o)
		})
	})
	if waitErr != nil {
		return fmt.Errorf("%w; the node remains cordoned", waitErr)
	}
	if err := reopen(); err != nil {
		return fmt.Errorf("upgraded, but the node could not be uncordoned: %w", err)
	}
	if n.Cordoned {
		run.log("The node is running Talos " + version + ". It was cordoned before the upgrade and remains cordoned")
	} else {
		run.log("The node is uncordoned and running Talos " + version)
	}
	run.done(step)
	return nil
}

// returned reports that the node has booted the target version and the whole cluster has recovered. Talos
// falls back to the old version if the new one does not boot; that counts as an error without waiting.
func (u *Upgrades) returned(ctx context.Context, target ports.Target, n domain.UpgradeNode, version, oldBoot string, o domain.Overview) (bool, error) {
	for _, cur := range o.Nodes {
		if cur.Address != n.Address || !cur.Reachable {
			continue
		}
		if cur.TalosVersion == version {
			return ready(o), nil
		}
		if cur.Ready {
			if boot, err := u.Talos.BootID(ctx, target, n.Address); err == nil && boot != oldBoot {
				return false, domain.NewError(domain.CodeInternal, "The new version failed to boot. The node rolled back to "+cur.TalosVersion, nil)
			}
		}
	}
	return false, nil
}

// isBack reports whether the node answers with the target version.
func isBack(o domain.Overview, address, version string) bool {
	return slices.ContainsFunc(o.Nodes, func(n domain.Node) bool {
		return n.Address == address && n.Reachable && n.TalosVersion == version
	})
}

func rebootNote(o domain.Overview, address string) string {
	for _, n := range o.Nodes {
		if n.Address == address && n.Reachable {
			return "The node is responding with " + n.TalosVersion + ". Waiting for the new version"
		}
	}
	return "The node is down. Waiting for it to boot"
}
