package app

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"time"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

const (
	wipeTimeout    = 15 * time.Minute
	recoverTimeout = 15 * time.Minute
	stepBackup     = 0
	stepEmpty      = 1
	stepRestore    = 2
)

// Restores returns the cluster to an etcd backup: the etcd data of every control plane is erased, the backup
// is uploaded to one of them and the others join it.
type Restores struct {
	wiper
	targets *Targets
	backups *Backups
	jobs    *Jobs
}

func NewRestores(targets *Targets, overviews *Overviews, backups *Backups, restorer ports.EtcdRestorer, jobs *Jobs) *Restores {
	return &Restores{wiper{watcher{overviews, returnPollPeriod}, restorer}, targets, backups, jobs}
}

func (r *Restores) Plan(ctx context.Context, clusterID, backupID string) (domain.RestorePlan, error) {
	target, err := r.targets.Resolve(clusterID)
	if err != nil {
		return domain.RestorePlan{}, err
	}
	list, err := r.backups.List(clusterID)
	if err != nil {
		return domain.RestorePlan{}, err
	}
	i := slices.IndexFunc(list, func(b domain.Backup) bool { return b.ID == backupID && b.Kind == domain.BackupEtcd })
	if i < 0 {
		return domain.RestorePlan{}, domain.NewError(domain.CodeNotFound, "The etcd backup was not found", nil)
	}
	damaged := r.verify(clusterID, backupID)
	overview, err := r.overviews.Fresh(ctx, clusterID)
	if err != nil {
		return domain.RestorePlan{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, r.overviews.timeout)
	defer cancel()
	return domain.NewRestorePlan(target.Cluster.Name, list[i], damaged, overview, r.waiting(ctx, target, overview)), nil
}

// waiting finds the control planes that have no data and are waiting to be bootstrapped. This is how an
// interrupted recovery continues.
func (r *Restores) waiting(ctx context.Context, target ports.Target, o domain.Overview) map[string]bool {
	var (
		wg  sync.WaitGroup
		mu  sync.Mutex
		out = map[string]bool{}
	)
	for _, n := range o.Nodes {
		if n.Role != domain.RoleControlPlane || !n.Reachable {
			continue
		}
		wg.Go(func() {
			ok, err := r.restorer.EtcdWaiting(ctx, target, n.Address)
			mu.Lock()
			defer mu.Unlock()
			out[n.Address] = ok && err == nil
		})
	}
	wg.Wait()
	return out
}

func (r *Restores) verify(clusterID, backupID string) error {
	file, err := r.backups.store.Open(clusterID, backupID)
	if err != nil {
		return err
	}
	defer file.Close() //nolint:errcheck
	_, err = io.Copy(io.Discard, &snapshotVerifier{src: file, sum: sha256.New()})
	return err
}

// Start builds the plan again. confirm must be the text requested by the plan.
func (r *Restores) Start(ctx context.Context, clusterID, backupID, confirm string) (domain.Job, error) {
	if err := r.jobs.EnsureIdle(clusterID); err != nil {
		return domain.Job{}, err
	}
	plan, err := r.Plan(ctx, clusterID, backupID)
	if err != nil {
		return domain.Job{}, err
	}
	if c, blocked := plan.First(domain.CheckBlocker); blocked {
		return domain.Job{}, domain.NewError(domain.CodeInvalid, c.Title+": "+c.Detail, nil)
	}
	if confirm != plan.Phrase {
		return domain.Job{}, domain.NewError(domain.CodeRiskNotAcked, "Type "+plan.Phrase+" to confirm", nil)
	}
	target, err := r.targets.Resolve(clusterID)
	if err != nil {
		return domain.Job{}, err
	}
	first := plan.Targets()[0]
	job := domain.Job{ClusterID: clusterID, Area: domain.AreaBackups, Title: "Cluster restore", Steps: []domain.JobStep{
		domain.NewJobStep("Current state", domain.StageBackup),
		domain.NewJobStep("Control plane", domain.StageWipe, domain.StageReboot, domain.StageEmpty),
		domain.NewJobStep("Restore", domain.StageUpload, domain.StageRestore, domain.StageHealth),
	}}
	return r.jobs.start(job, func(ctx context.Context, run *jobRun) error {
		if plan.SaveFirst {
			if err := r.backups.asStage(ctx, clusterID, run); err != nil {
				return err
			}
		} else {
			run.begin(stepBackup, domain.StageBackup)
			run.log("etcd is not running, so a new backup cannot be created")
			run.done(stepBackup)
		}
		if err := r.empty(ctx, target, plan.Targets(), run); err != nil {
			return fmt.Errorf("%w. The cluster may currently be without etcd. Start the restore again with the same backup to resume", err)
		}
		if err := r.restore(ctx, target, first, backupID, run); err != nil {
			return fmt.Errorf("%w. Start the restore again with the same backup", err)
		}
		return r.settle(ctx, target, plan, run)
	})
}

// empty wipes all control planes at the same time. If they were wiped in turn, the first node would rejoin
// the old etcd that is still running.
func (r *Restores) empty(ctx context.Context, target ports.Target, nodes []domain.RestoreNode, run *jobRun) error {
	ctx, cancel := context.WithTimeout(ctx, wipeTimeout)
	defer cancel()
	if err := r.wipe(ctx, target, nodes, run, stepEmpty); err != nil {
		return err
	}
	note := run.changes()
	run.begin(stepEmpty, domain.StageEmpty)
	// A booting node can look empty for a moment and still join an old etcd; the same answer is required
	// several times in a row.
	for round := 0; round < stableRounds; {
		var pending []string
		for _, n := range nodes {
			probe, cancel := context.WithTimeout(ctx, r.overviews.timeout)
			ok, err := r.restorer.EtcdWaiting(probe, target, n.Address)
			cancel()
			if err != nil || !ok {
				pending = append(pending, n.Name())
			}
		}
		if round++; len(pending) > 0 {
			round = 0
			note("Waiting for etcd to start empty: " + strings.Join(pending, ", "))
		}
		if round < stableRounds && !r.pause(ctx) {
			return domain.NewError(domain.CodeUnreachable, "etcd did not start empty: "+strings.Join(pending, ", "), nil)
		}
	}
	run.log("All control plane nodes are ready for the snapshot")
	run.done(stepEmpty)
	return nil
}

func (r *Restores) restore(ctx context.Context, target ports.Target, node domain.RestoreNode, backupID string, run *jobRun) error {
	ctx, cancel := context.WithTimeout(ctx, snapshotTimeout)
	defer cancel()
	run.begin(stepRestore, domain.StageUpload)
	run.log(backupID + " → " + node.Name())
	file, err := r.backups.store.Open(target.Cluster.ID, backupID)
	if err != nil {
		return err
	}
	defer file.Close() //nolint:errcheck
	if err := r.restorer.UploadSnapshot(ctx, target, node.Address, &snapshotVerifier{src: file, sum: sha256.New()}); err != nil {
		return err
	}
	run.begin(stepRestore, domain.StageRestore)
	return r.restorer.BootstrapFromSnapshot(ctx, target, node.Address)
}

// settle waits until every node that answered at the start is ready and every control plane has joined etcd.
func (r *Restores) settle(ctx context.Context, target ports.Target, plan domain.RestorePlan, run *jobRun) error {
	ctx, cancel := context.WithTimeout(ctx, recoverTimeout)
	defer cancel()
	note := run.changes()
	var untouched []string
	for _, n := range plan.Nodes {
		if !n.Reachable {
			untouched = append(untouched, n.Name())
		}
	}
	members := len(plan.Targets())
	if err := r.waitUntil(ctx, target.Cluster.ID, func(o domain.Overview) (bool, error) {
		total, healthy := o.Etcd.Voters()
		if o.Etcd.Available && healthy > 0 {
			run.begin(stepRestore, domain.StageHealth)
		}
		if healthy != members || total != members {
			note(fmt.Sprintf("etcd: %d of %d members healthy", healthy, members))
			return false, nil
		}
		if !o.Kubernetes.Available {
			note("etcd is ready. Waiting for the Kubernetes API")
			return false, nil
		}
		for _, n := range o.Nodes {
			if !n.Reachable || slices.Contains(untouched, n.Hostname) || n.Ready && n.KubeReady != nil && *n.KubeReady {
				continue
			}
			reason := "not ready in Kubernetes"
			if len(n.Unmet) > 0 {
				reason = n.Unmet[0]
			}
			note("Waiting for " + n.Hostname + ": " + reason)
			return false, nil
		}
		note("Nodes, etcd and Kubernetes are ready")
		return true, nil
	}); err != nil {
		return err
	}
	for _, name := range untouched {
		run.log(name + " was not included. Once it is online, use \"Wipe and rejoin\" on the etcd page to add it back")
	}
	run.log("The cluster is running from the restored snapshot")
	run.done(stepRestore)
	return nil
}
