package app

import (
	"context"
	"fmt"
	"time"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

const (
	releasesMaxAge  = time.Hour
	pullTimeout     = 20 * time.Minute
	drainTimeout    = 6 * time.Minute
	settleTimeout   = 5 * time.Minute
	reopenTimeout   = 3 * time.Minute
	installTimeout  = 15 * time.Minute
	returnTimeout   = 15 * time.Minute
	kubernetesLimit = time.Hour
)

// UpgradeDeps are the external capabilities an upgrade uses.
type UpgradeDeps struct {
	Talos         ports.TalosUpgrader
	Kubernetes    ports.KubernetesUpgrader
	Scheduler     ports.NodeScheduler
	Releases      ports.Releases
	Compatibility ports.Compatibility
}

// Upgrades plans and runs Talos and Kubernetes upgrades.
type Upgrades struct {
	watcher
	targets *Targets
	backups *Backups
	jobs    *Jobs
	UpgradeDeps

	releases cache[[]string]
}

func NewUpgrades(targets *Targets, overviews *Overviews, backups *Backups, jobs *Jobs, deps UpgradeDeps) *Upgrades {
	return &Upgrades{watcher: watcher{overviews, returnPollPeriod}, targets: targets, backups: backups, jobs: jobs, UpgradeDeps: deps}
}

// Paths returns the current versions of the cluster and the ones it can move to.
type Paths struct {
	Talos      domain.UpgradePath `json:"talos"`
	Kubernetes domain.UpgradePath `json:"kubernetes"`
}

// Start builds the plan again; it does not trust that the plan on screen is still valid.
func (u *Upgrades) Start(ctx context.Context, clusterID string, kind domain.UpgradeKind, version string, acknowledged bool) (domain.Job, error) {
	if err := u.jobs.EnsureIdle(clusterID); err != nil {
		return domain.Job{}, err
	}
	plan, err := u.Plan(ctx, clusterID, kind)
	if err != nil {
		return domain.Job{}, err
	}
	if plan.Target != version {
		return domain.Job{}, domain.NewError(domain.CodeConflict, "The upgrade plan is out of date. The next version is now "+plan.Target+". Review the plan again", nil)
	}
	if c, blocked := plan.First(domain.CheckBlocker); blocked {
		return domain.Job{}, domain.NewError(domain.CodeInvalid, c.Title+": "+c.Detail, nil)
	}
	if c, needed := plan.First(domain.CheckConfirm); needed && !acknowledged {
		return domain.Job{}, domain.NewError(domain.CodeRiskNotAcked, c.Title+": "+c.Detail, nil)
	}
	target, err := u.targets.Resolve(clusterID)
	if err != nil {
		return domain.Job{}, err
	}

	job := domain.Job{ClusterID: clusterID, Area: domain.AreaUpgrades, Steps: []domain.JobStep{domain.NewJobStep("etcd backup", domain.StageBackup)}}
	if kind == domain.UpgradeKubernetes {
		job.Title = "Kubernetes upgrade to " + plan.Target
		job.Steps = append(job.Steps, domain.NewJobStep("Kubernetes "+plan.Target, domain.KubernetesStages()...))
		return u.jobs.start(job, func(ctx context.Context, run *jobRun) error {
			if err := u.backups.asStage(ctx, clusterID, run); err != nil {
				return err
			}
			return u.runKubernetes(ctx, target, plan, run)
		})
	}
	job.Title, job.Stoppable = "Talos upgrade to "+plan.Target, true
	for _, n := range plan.Nodes {
		job.Steps = append(job.Steps, domain.NewJobStep(n.Hostname, domain.TalosStages()...))
	}
	return u.jobs.start(job, func(ctx context.Context, run *jobRun) error {
		if err := u.backups.asStage(ctx, clusterID, run); err != nil {
			return err
		}
		for i, n := range plan.Nodes {
			if run.stopRequested() {
				return errStopped
			}
			if err := u.upgradeNode(ctx, target, n, plan.Target, run, i+1); err != nil {
				return fmt.Errorf("%s: %w", n.Hostname, err)
			}
		}
		return nil
	})
}

func (u *Upgrades) runKubernetes(ctx context.Context, target ports.Target, plan domain.UpgradePlan, run *jobRun) error {
	ctx, cancel := context.WithTimeout(ctx, kubernetesLimit)
	defer cancel()
	run.begin(1, domain.StagePrepare)
	settle, stop := context.WithTimeout(ctx, settleTimeout)
	defer stop()
	if err := u.settled(settle, target.Cluster.ID, run); err != nil {
		return fmt.Errorf("Kubernetes was not changed: %w", err)
	}
	raw, err := u.targets.Kubeconfig(ctx, target)
	if err != nil {
		return err
	}
	if err := u.Kubernetes.UpgradeKubernetes(ctx, target, serverAddress(raw), plan.From, plan.Target, func(stage string) { run.begin(1, stage) }, run.log); err != nil {
		return err
	}
	run.begin(1, domain.StageHealth)
	note := run.changes()
	err = u.waitUntil(ctx, target.Cluster.ID, func(o domain.Overview) (bool, error) {
		_, installed := installedVersions(o)
		note(waitingFor(o))
		return installed == plan.Target && ready(o), nil
	})
	if err != nil {
		return err
	}
	run.log("Kubernetes " + plan.Target + " is running")
	run.done(1)
	return nil
}
