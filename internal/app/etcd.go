package app

import (
	"context"
	"fmt"
	"slices"
	"time"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

const (
	defragLimit   = 5 * time.Minute
	etcdCallLimit = 30 * time.Second
	stageDefrag   = "Defragment database"
	stageDisarm   = "Clear alarm"
)

// Etcd maintains a running etcd. Every operation decides based on the current state.
type Etcd struct {
	wiper
	targets  *Targets
	operator ports.EtcdOperator
	jobs     *Jobs
}

func NewEtcd(targets *Targets, overviews *Overviews, operator ports.EtcdOperator, restorer ports.EtcdRestorer, jobs *Jobs) *Etcd {
	return &Etcd{wiper{watcher{overviews, returnPollPeriod}, restorer}, targets, operator, jobs}
}

func (e *Etcd) current(ctx context.Context, clusterID string) (ports.Target, domain.Overview, error) {
	target, err := e.targets.Resolve(clusterID)
	if err != nil {
		return ports.Target{}, domain.Overview{}, err
	}
	if err := e.jobs.EnsureIdle(clusterID); err != nil {
		return ports.Target{}, domain.Overview{}, err
	}
	overview, err := e.overviews.Fresh(ctx, clusterID)
	return target, overview, err
}

// MoveLeader makes the member hand over leadership. etcd chooses the new leader.
func (e *Etcd) MoveLeader(ctx context.Context, clusterID, memberID string) error {
	target, overview, err := e.current(ctx, clusterID)
	if err != nil {
		return err
	}
	m, err := overview.Etcd.CheckTransfer(memberID)
	if err != nil {
		return err
	}
	defer e.overviews.etcdCache.forget(clusterID)
	ctx, cancel := context.WithTimeout(ctx, etcdCallLimit)
	defer cancel()
	return e.operator.ForfeitLeadership(ctx, target, m.Node)
}

// RemoveMember removes a member that is permanently lost. confirm must equal the name of the member.
func (e *Etcd) RemoveMember(ctx context.Context, clusterID, memberID, confirm string) error {
	target, overview, err := e.current(ctx, clusterID)
	if err != nil {
		return err
	}
	m, err := overview.Etcd.CheckRemoval(memberID)
	if err != nil {
		return err
	}
	if confirm != m.Hostname {
		return domain.NewError(domain.CodeRiskNotAcked, "Type "+m.Hostname+" to confirm", nil)
	}
	healthy := slices.IndexFunc(overview.Etcd.Members, func(m domain.EtcdMember) bool { return m.Healthy && !m.Learner && m.Node != "" })
	if healthy < 0 {
		return domain.NewError(domain.CodeUnreachable, "No etcd member is responding", nil)
	}
	defer e.overviews.etcdCache.forget(clusterID)
	ctx, cancel := context.WithTimeout(ctx, etcdCallLimit)
	defer cancel()
	return e.operator.RemoveMember(ctx, target, overview.Etcd.Members[healthy].Node, m.ID)
}

// Defragment shrinks the database file of the selected members one by one. A member does not answer during
// this time, so the next one does not start until it has recovered. If there is a space quota alarm, it is
// cleared at the end.
func (e *Etcd) Defragment(ctx context.Context, clusterID string, memberIDs []string) (domain.Job, error) {
	target, overview, err := e.current(ctx, clusterID)
	if err != nil {
		return domain.Job{}, err
	}
	members, err := overview.Etcd.MaintenanceOrder(memberIDs)
	if err != nil {
		return domain.Job{}, err
	}
	full := slices.ContainsFunc(overview.Etcd.Alarms, func(a domain.EtcdAlarm) bool { return a.Kind == domain.AlarmNoSpace })
	// A data corruption alarm must be examined by hand; clearing it would hide the problem.
	disarm := full && !slices.ContainsFunc(overview.Etcd.Alarms, func(a domain.EtcdAlarm) bool { return a.Kind != domain.AlarmNoSpace })

	job := domain.Job{ClusterID: clusterID, Area: domain.AreaEtcd, Title: "etcd defragmentation", Stoppable: len(members) > 1}
	for _, m := range members {
		job.Steps = append(job.Steps, domain.NewJobStep(m.Hostname, stageDefrag, domain.StageHealth))
	}
	if disarm {
		job.Steps = append(job.Steps, domain.NewJobStep("Space quota alarm", stageDisarm))
	}
	return e.jobs.start(job, func(ctx context.Context, run *jobRun) error {
		defer e.overviews.etcdCache.forget(clusterID)
		for i, m := range members {
			if run.stopRequested() {
				return errStopped
			}
			if err := e.defragment(ctx, target, m, run, i); err != nil {
				return fmt.Errorf("%s: %w", m.Hostname, err)
			}
		}
		if disarm {
			run.begin(len(members), stageDisarm)
			ctx, cancel := context.WithTimeout(ctx, etcdCallLimit)
			defer cancel()
			if err := e.operator.DisarmAlarms(ctx, target, members[0].Node); err != nil {
				return err
			}
			run.log("The cluster is accepting writes again")
			run.done(len(members))
		}
		return nil
	})
}

func (e *Etcd) defragment(ctx context.Context, target ports.Target, m domain.EtcdMember, run *jobRun, step int) error {
	ctx, cancel := context.WithTimeout(ctx, defragLimit)
	defer cancel()
	run.begin(step, stageDefrag)
	run.log("Database size " + mb(m.DBSize) + ", in use " + mb(m.DBUsed))
	if err := e.operator.Defragment(ctx, target, m.Node); err != nil {
		return err
	}
	run.begin(step, domain.StageHealth)
	size := int64(0)
	if err := e.waitUntil(ctx, target.Cluster.ID, func(o domain.Overview) (bool, error) {
		for _, cur := range o.Etcd.Members {
			if cur.ID == m.ID && cur.Healthy {
				size = cur.DBSize
			}
		}
		total, healthy := o.Etcd.Voters()
		return o.Etcd.Available && size > 0 && healthy == total, nil
	}); err != nil {
		return err
	}
	run.log("New database size " + mb(size))
	run.done(step)
	return nil
}

// Rejoin erases the old data of a control plane that is not an etcd member and waits for it to join etcd
// again. confirm must be the name of the node.
func (e *Etcd) Rejoin(ctx context.Context, clusterID, address, confirm string) (domain.Job, error) {
	target, overview, err := e.current(ctx, clusterID)
	if err != nil {
		return domain.Job{}, err
	}
	node, err := overview.CheckRejoin(address)
	if err != nil {
		return domain.Job{}, err
	}
	if confirm != node.Hostname {
		return domain.Job{}, domain.NewError(domain.CodeRiskNotAcked, "Type "+node.Hostname+" to confirm", nil)
	}
	job := domain.Job{ClusterID: clusterID, Area: domain.AreaEtcd, Title: "Rejoin " + node.Hostname,
		Steps: []domain.JobStep{domain.NewJobStep(node.Hostname, domain.StageWipe, domain.StageReboot, domain.StageHealth)}}
	return e.jobs.start(job, func(ctx context.Context, run *jobRun) error {
		defer e.overviews.etcdCache.forget(clusterID)
		ctx, cancel := context.WithTimeout(ctx, wipeTimeout)
		defer cancel()
		if err := e.wipe(ctx, target, []domain.RestoreNode{{Address: node.Address, Hostname: node.Hostname}}, run, 0); err != nil {
			return err
		}
		run.begin(0, domain.StageHealth)
		note := run.changes()
		if err := e.waitUntil(ctx, clusterID, func(o domain.Overview) (bool, error) {
			for _, m := range o.Etcd.Members {
				if m.Hostname == node.Hostname && m.Healthy && !m.Learner {
					return true, nil
				}
			}
			note("Waiting for the node to join etcd")
			return false, nil
		}); err != nil {
			return err
		}
		run.log("The node joined etcd")
		run.done(0)
		return nil
	})
}

func mb(n int64) string { return fmt.Sprintf("%.1f MB", float64(n)/(1<<20)) }
