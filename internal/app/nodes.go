package app

import (
	"context"
	"sync"
	"time"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

type PowerAction string

const (
	PowerReboot   PowerAction = "reboot"
	PowerShutdown PowerAction = "shutdown"
	PowerRollback PowerAction = "rollback"
)

const disksMaxAge = 30 * time.Second

// Nodes contains the read and management operations on a single node.
type Nodes struct {
	targets   *Targets
	overviews *Overviews
	reader    ports.TalosReader
	operator  ports.TalosOperator
	scheduler ports.NodeScheduler
	jobs      *Jobs

	disks   cache[[]domain.DiskUsage]
	mu      sync.Mutex
	samples map[string]domain.Counters
}

func NewNodes(targets *Targets, overviews *Overviews, reader ports.TalosReader, operator ports.TalosOperator,
	scheduler ports.NodeScheduler, jobs *Jobs) *Nodes {
	return &Nodes{targets: targets, overviews: overviews, reader: reader, operator: operator,
		scheduler: scheduler, jobs: jobs, samples: map[string]domain.Counters{}}
}

func (n *Nodes) Services(ctx context.Context, clusterID, node string) ([]domain.Service, error) {
	target, err := n.targets.Resolve(clusterID)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, n.overviews.timeout)
	defer cancel()
	return n.reader.Services(ctx, target, node)
}

// Metrics computes rates from the difference to the previous call.
func (n *Nodes) Metrics(ctx context.Context, clusterID, node string) (domain.Metrics, error) {
	target, err := n.targets.Resolve(clusterID)
	if err != nil {
		return domain.Metrics{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, n.overviews.timeout)
	defer cancel()
	cur, err := n.reader.Counters(ctx, target, node)
	if err != nil {
		return domain.Metrics{}, err
	}
	key := clusterID + "/" + node
	// Disk usage changes slowly and only enriches the view; failing to read it is not an error.
	cur.Disks, _ = n.disks.get(key, disksMaxAge, func() ([]domain.DiskUsage, error) {
		return n.reader.Disks(ctx, target, node)
	})
	n.mu.Lock()
	defer n.mu.Unlock()
	var prev *domain.Counters
	if p, ok := n.samples[key]; ok {
		prev = &p
	}
	n.samples[key] = cur
	return domain.ComputeMetrics(prev, cur), nil
}

// PowerRisk returns the warning to show the user before the action, or an empty string if there is no risk.
func (n *Nodes) PowerRisk(ctx context.Context, clusterID, node string) (string, error) {
	overview, err := n.overviews.Fresh(ctx, clusterID)
	if err != nil {
		return "", err
	}
	for _, candidate := range overview.Nodes {
		if candidate.Address == node {
			return domain.DisruptionRisk(candidate, overview.Etcd), nil
		}
	}
	return "", domain.NewError(domain.CodeNotFound, "Node not found in this cluster: "+node, nil)
}

// Power checks the risk again itself; it does not trust that the interface has checked it.
func (n *Nodes) Power(ctx context.Context, clusterID, node string, action PowerAction, riskAcknowledged bool) error {
	var run func(context.Context, ports.Target, string) error
	switch action {
	case PowerReboot:
		run = n.operator.Reboot
	case PowerShutdown:
		run = n.operator.Shutdown
	case PowerRollback:
		run = n.operator.Rollback
	default:
		return domain.NewError(domain.CodeInvalid, "Unknown action: "+string(action), nil)
	}
	if err := n.jobs.EnsureIdle(clusterID); err != nil {
		return err
	}
	risk, err := n.PowerRisk(ctx, clusterID, node)
	if err != nil {
		return err
	}
	if risk != "" && !riskAcknowledged {
		return domain.NewError(domain.CodeRiskNotAcked, risk, nil)
	}
	target, err := n.targets.Resolve(clusterID)
	if err != nil {
		return err
	}
	return run(ctx, target, node)
}

func (n *Nodes) ServiceAction(ctx context.Context, clusterID, node, service string, action ports.ServiceAction) error {
	switch action {
	case ports.ServiceStart, ports.ServiceStop, ports.ServiceRestart:
	default:
		return domain.NewError(domain.CodeInvalid, "Unknown service action: "+string(action), nil)
	}
	target, err := n.targets.Resolve(clusterID)
	if err != nil {
		return err
	}
	if err := n.jobs.EnsureIdle(clusterID); err != nil {
		return err
	}
	return n.operator.Service(ctx, target, node, service, action)
}

// SetSchedulable opens the node to new pods or closes it; running pods are not touched.
func (n *Nodes) SetSchedulable(ctx context.Context, clusterID, node string, schedulable bool) error {
	if err := n.jobs.EnsureIdle(clusterID); err != nil {
		return err
	}
	overview, err := n.overviews.Fresh(ctx, clusterID)
	if err != nil {
		return err
	}
	for _, candidate := range overview.Nodes {
		if candidate.Address != node || candidate.KubeName == "" {
			continue
		}
		target, err := n.targets.Resolve(clusterID)
		if err != nil {
			return err
		}
		raw, err := n.targets.Kubeconfig(ctx, target)
		if err != nil {
			return err
		}
		return n.scheduler.SetSchedulable(ctx, clusterID, raw, candidate.KubeName, schedulable)
	}
	return domain.NewError(domain.CodeNotFound, "Node not found in Kubernetes: "+node, nil)
}
