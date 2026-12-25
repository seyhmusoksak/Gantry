package app

import (
	"context"
	"time"

	"gantry/internal/domain"
)

const (
	returnPollPeriod = 4 * time.Second
	// stableRounds is the number of consecutive healthy checks required so that a node that looks ready for a
	// moment and drops again is not trusted.
	stableRounds = 3
)

// watcher is what long jobs use to wait for the cluster to recover.
type watcher struct {
	overviews *Overviews
	poll      time.Duration
}

// waitingFor describes, as a log line, what is still missing for the cluster to count as ready.
func waitingFor(o domain.Overview) string {
	for _, c := range domain.ReadinessChecks(o) {
		if c.Level == domain.CheckBlocker {
			return "Waiting: " + c.Title
		}
	}
	return "Nodes, etcd and Kubernetes are ready"
}

// ready is the state required before moving on to the next node.
func ready(o domain.Overview) bool {
	for _, c := range domain.ReadinessChecks(o) {
		if c.Level == domain.CheckBlocker {
			return false
		}
	}
	return true
}

// waitUntil polls the cluster until the condition holds several times in a row.
func (w watcher) waitUntil(ctx context.Context, clusterID string, done func(domain.Overview) (bool, error)) error {
	last := "cluster status not yet available"
	for round := 0; ; {
		if o, err := w.overviews.Fresh(ctx, clusterID); err == nil {
			ok, err := done(o)
			if err != nil {
				return err
			}
			if round++; !ok {
				round = 0
				if len(o.Problems) > 0 {
					last = o.Problems[0].Title
				}
			}
			if round >= stableRounds {
				return nil
			}
		}
		if !w.pause(ctx) {
			return domain.NewError(domain.CodeUnreachable, "The cluster did not recover within the expected time ("+last+")", nil)
		}
	}
}

// settled waits for anything that broke after the plan was made to recover.
func (w watcher) settled(ctx context.Context, clusterID string, run *jobRun) error {
	note := run.changes()
	return w.waitUntil(ctx, clusterID, func(o domain.Overview) (bool, error) {
		note(waitingFor(o))
		return ready(o), nil
	})
}

func always(error) bool          { return true }
func unreachable(err error) bool { return domain.CodeOf(err) == domain.CodeUnreachable }

// retry tries again until the time runs out, only for errors that again considers temporary.
func (w watcher) retry(ctx context.Context, limit time.Duration, again func(error) bool, f func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	for {
		err := f(ctx)
		if err == nil || !again(err) || !w.pause(ctx) {
			return err
		}
	}
}

// pause waits between two polls; it returns false if the time has run out.
func (w watcher) pause(ctx context.Context) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(w.poll):
		return true
	}
}
