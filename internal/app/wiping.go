package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

// wiper erases the old data of control planes and waits for them to boot again.
type wiper struct {
	watcher
	restorer ports.EtcdRestorer
}

// wipe does not touch nodes whose disk is already empty.
func (w wiper) wipe(ctx context.Context, target ports.Target, nodes []domain.RestoreNode, run *jobRun, step int) error {
	run.begin(step, domain.StageWipe)
	boots := map[string]string{}
	for _, n := range nodes {
		if n.Waiting {
			run.log(n.Name() + " is already empty and was skipped")
			continue
		}
		boot, err := w.boot(ctx, target, n.Address)
		if err != nil {
			return fmt.Errorf("%s: %w", n.Name(), err)
		}
		boots[n.Address] = boot
	}
	errs := make([]error, len(nodes))
	var wg sync.WaitGroup
	for i, n := range nodes {
		if n.Waiting {
			continue
		}
		wg.Go(func() {
			run.log("Wiping " + n.Name())
			if err := w.restorer.WipeState(ctx, target, n.Address); err != nil {
				errs[i] = fmt.Errorf("%s: %w", n.Name(), err)
			}
		})
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return err
	}

	run.begin(step, domain.StageReboot)
	note := run.changes()
	for {
		var pending []string
		for _, n := range nodes {
			if n.Waiting {
				continue
			}
			if boot, err := w.boot(ctx, target, n.Address); err != nil || boot == boots[n.Address] {
				pending = append(pending, n.Name())
			}
		}
		if len(pending) == 0 {
			return nil
		}
		note("Waiting for " + strings.Join(pending, ", "))
		if !w.pause(ctx) {
			return domain.NewError(domain.CodeUnreachable, "The wiped node did not come back online: "+strings.Join(pending, ", "), nil)
		}
	}
}

func (w wiper) boot(ctx context.Context, target ports.Target, node string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, w.overviews.timeout)
	defer cancel()
	return w.restorer.BootID(ctx, target, node)
}
