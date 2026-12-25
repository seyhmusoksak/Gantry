package app

import (
	"context"
	"strings"
	"sync"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

func (u *Upgrades) Paths(ctx context.Context, clusterID string) (Paths, error) {
	overview, err := u.overviews.Get(ctx, clusterID)
	if err != nil {
		return Paths{}, err
	}
	return u.paths(ctx, overview), nil
}

func (u *Upgrades) paths(ctx context.Context, o domain.Overview) Paths {
	talos, kubernetes := installedVersions(o)
	var (
		out Paths
		wg  sync.WaitGroup
	)
	wg.Go(func() { out.Talos = u.path(ctx, talos, "talos", u.Releases.Talos) })
	wg.Go(func() {
		out.Kubernetes = u.path(ctx, kubernetes, "kubernetes/"+kubernetes, func(ctx context.Context) ([]string, error) {
			current, _ := domain.ParseVersion(kubernetes)
			return u.Releases.Kubernetes(ctx, current)
		})
	})
	wg.Wait()
	return out
}

func (u *Upgrades) path(ctx context.Context, current, key string, load func(context.Context) ([]string, error)) domain.UpgradePath {
	if current == "" {
		return domain.UpgradePath{Error: "The installed version could not be read"}
	}
	available, err := u.releases.get(key, releasesMaxAge, func() ([]string, error) { return load(ctx) })
	if err != nil {
		return domain.UpgradePath{Current: current, Error: err.Error()}
	}
	return domain.NewUpgradePath(current, available)
}

// installedVersions returns the oldest version when nodes differ; this is how an interrupted upgrade is
// resumed.
func installedVersions(o domain.Overview) (talos, kubernetes string) {
	var t, k []string
	for _, n := range o.Nodes {
		t, k = append(t, n.TalosVersion), append(k, n.KubeletVersion)
	}
	return domain.LowestVersion(t), domain.LowestVersion(append(k, o.Kubernetes.Version))
}

// Plan runs every check without starting the upgrade.
func (u *Upgrades) Plan(ctx context.Context, clusterID string, kind domain.UpgradeKind) (domain.UpgradePlan, error) {
	overview, err := u.overviews.Fresh(ctx, clusterID)
	if err != nil {
		return domain.UpgradePlan{}, err
	}
	target, err := u.targets.Resolve(clusterID)
	if err != nil {
		return domain.UpgradePlan{}, err
	}
	paths := u.paths(ctx, overview)
	path := paths.Talos
	if kind == domain.UpgradeKubernetes {
		path = paths.Kubernetes
	} else if kind != domain.UpgradeTalos {
		return domain.UpgradePlan{}, domain.NewError(domain.CodeInvalid, "Unknown upgrade type", nil)
	}
	if path.Error != "" {
		return domain.UpgradePlan{}, domain.NewError(domain.CodeInternal, path.Error, nil)
	}
	if path.Next == "" {
		return domain.UpgradePlan{}, domain.NewError(domain.CodeInvalid, "No newer version is available", nil)
	}
	plan := domain.UpgradePlan{Kind: kind, From: path.Current, Target: path.Next, Nodes: []domain.UpgradeNode{}, Checks: domain.ReadinessChecks(overview)}
	if kind == domain.UpgradeTalos {
		u.planTalos(ctx, target, overview, &plan)
	} else {
		u.planKubernetes(overview, &plan)
	}
	return plan, nil
}

func (u *Upgrades) planTalos(ctx context.Context, target ports.Target, o domain.Overview, plan *domain.UpgradePlan) {
	add := func(level domain.CheckLevel, title, detail string) {
		plan.Checks = append(plan.Checks, domain.Check{Level: level, Title: title, Detail: detail})
	}
	_, kubernetes := installedVersions(o)
	if err := u.Compatibility.Supports(plan.Target, kubernetes); err != nil {
		add(domain.CheckBlocker, "Incompatible Kubernetes version", err.Error())
	}
	plan.Nodes = domain.NodesToUpgrade(o.Nodes, plan.Target)

	raw, kubeErr := u.targets.Kubeconfig(ctx, target)
	var (
		wg sync.WaitGroup
		mu sync.Mutex
	)
	for i := range plan.Nodes {
		n := &plan.Nodes[i]
		if !domain.AtLeast(n.From, domain.MinUpgradableTalos) {
			add(domain.CheckBlocker, n.Hostname+" runs an unsupported Talos version", "Upgrades require Talos "+domain.MinUpgradableTalos+" or later")
			continue
		}
		wg.Go(func() {
			ctx, cancel := context.WithTimeout(ctx, 3*u.overviews.timeout)
			defer cancel()
			image, err := u.Talos.InstallerImage(ctx, target, n.Address, plan.Target)
			var stuck []string
			if n.KubeName != "" && kubeErr == nil {
				var drainErr error
				if stuck, drainErr = u.Scheduler.DrainBlockers(ctx, target.Cluster.ID, raw, n.KubeName); drainErr != nil && err == nil {
					err = drainErr
				}
			}
			mu.Lock()
			defer mu.Unlock()
			n.Image = image
			if err != nil {
				add(domain.CheckBlocker, n.Hostname+" cannot be upgraded", err.Error())
			}
			if len(stuck) > 0 {
				add(domain.CheckBlocker, n.Hostname+" cannot be drained", "These pods have no controller and would not be recreated: "+strings.Join(stuck, ", "))
			}
		})
	}
	wg.Wait()
	plan.Checks = append(plan.Checks, domain.DisruptionChecks(o, plan.Nodes)...)
}

func (u *Upgrades) planKubernetes(o domain.Overview, plan *domain.UpgradePlan) {
	talos, _ := installedVersions(o)
	if err := u.Compatibility.Supports(talos, plan.Target); err != nil {
		plan.Checks = append(plan.Checks, domain.Check{Level: domain.CheckBlocker, Title: "Talos must be upgraded first", Detail: err.Error()})
	}
	for _, n := range o.Nodes {
		plan.Nodes = append(plan.Nodes, domain.UpgradeNode{Address: n.Address, Hostname: n.Hostname, Role: n.Role, From: n.KubeletVersion})
	}
	if total, _ := o.Etcd.Voters(); total == 1 {
		plan.Checks = append(plan.Checks, domain.Check{Level: domain.CheckConfirm, Title: "The Kubernetes API will be briefly unavailable",
			Detail: "The cluster has a single control plane node. kubectl may disconnect several times while the API server restarts"})
	}
}
