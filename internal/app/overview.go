package app

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

const defaultProbeTimeout = 6 * time.Second

// This information rarely changes, so it is not requested again on every refresh.
const (
	membersMaxAge  = 15 * time.Second
	etcdMaxAge     = 15 * time.Second
	identityMaxAge = time.Minute
)

// Overviews collects the current state of a cluster.
type Overviews struct {
	targets *Targets
	talos   ports.TalosReader
	kube    ports.KubernetesReader
	timeout time.Duration
	now     func() time.Time

	membersCache  cache[[]domain.Member]
	etcdCache     cache[domain.Etcd]
	identityCache cache[ports.NodeIdentity]

	seenMu sync.Mutex
	seen   map[string][]memberNode
}

func NewOverviews(targets *Targets, talos ports.TalosReader, kube ports.KubernetesReader) *Overviews {
	return &Overviews{targets: targets, talos: talos, kube: kube, timeout: defaultProbeTimeout, now: time.Now, seen: map[string][]memberNode{}}
}

// Get returns parts that do not answer as part of the state instead of as an error. A single node or
// Kubernetes being down does not keep the view from opening.
func (o *Overviews) Get(ctx context.Context, clusterID string) (domain.Overview, error) {
	return o.collect(ctx, clusterID, false)
}

// Fresh does not use the cache. Every operation that changes the cluster decides based on it.
func (o *Overviews) Fresh(ctx context.Context, clusterID string) (domain.Overview, error) {
	return o.collect(ctx, clusterID, true)
}

func (o *Overviews) collect(ctx context.Context, clusterID string, fresh bool) (domain.Overview, error) {
	target, err := o.targets.Resolve(clusterID)
	if err != nil {
		return domain.Overview{}, err
	}
	members := o.members(ctx, target, fresh)

	var (
		wg    sync.WaitGroup
		nodes = make([]domain.Node, len(members))
		etcd  domain.Etcd
		kube  domain.Kubernetes
	)
	for i, m := range members {
		wg.Go(func() { nodes[i] = o.node(ctx, target, m, fresh) })
	}
	wg.Go(func() { etcd = o.etcd(ctx, target, members, fresh) })
	wg.Go(func() { kube = o.kubernetes(ctx, target, fresh) })
	wg.Wait()

	for _, n := range nodes {
		if !n.Reachable { // If a node is gone, the etcd and member information is outdated as well.
			o.membersCache.forget(clusterID)
			o.etcdCache.forget(clusterID)
			break
		}
	}
	mergeKubeNodes(nodes, kube.Nodes)
	slices.SortFunc(nodes, func(a, b domain.Node) int {
		if a.Role != b.Role {
			return strings.Compare(string(a.Role), string(b.Role)) // controlplane comes first
		}
		return strings.Compare(a.Hostname+a.Address, b.Hostname+b.Address)
	})
	health, problems := domain.Evaluate(nodes, etcd, kube)
	return domain.Overview{
		ClusterID: clusterID, Health: health, Problems: problems,
		Nodes: nodes, Etcd: etcd, Kubernetes: kube, CheckedAt: o.now(),
	}, nil
}

type memberNode struct {
	address, hostname string
	role              domain.Role
}

// members returns the last known list if the member list cannot be read; otherwise the names and roles of
// nodes that are down would disappear from the screen. If it was never read, it falls back to the addresses
// in the talosconfig.
func (o *Overviews) members(ctx context.Context, target ports.Target, fresh bool) []memberNode {
	ctx, cancel := context.WithTimeout(ctx, o.timeout)
	defer cancel()

	known := slices.Concat(target.Cluster.Nodes, target.Cluster.Endpoints)
	list, err := o.membersCache.get(target.Cluster.ID, age(membersMaxAge, fresh), func() ([]domain.Member, error) {
		return o.talos.Members(ctx, target)
	})
	var out []memberNode
	if err == nil {
		apiHost := o.apiHost(ctx, target)
		for _, m := range list {
			if addr := domain.PickAddress(m.Addresses, known, apiHost); addr != "" {
				out = append(out, memberNode{addr, m.Hostname, m.Role})
			}
		}
	}
	// If the addresses have changed, the old list no longer describes this cluster.
	key := target.Cluster.ID + "/" + strings.Join(known, ",")
	o.seenMu.Lock()
	defer o.seenMu.Unlock()
	if len(out) > 0 {
		o.seen[key] = out
		return out
	}
	if last := o.seen[key]; len(last) > 0 {
		return last
	}
	fallback := target.Cluster.Nodes
	if len(fallback) == 0 {
		fallback = target.Cluster.Endpoints
	}
	for _, addr := range fallback {
		out = append(out, memberNode{addr, "", domain.RoleUnknown})
	}
	return out
}

func (o *Overviews) apiHost(ctx context.Context, target ports.Target) string {
	raw, err := o.targets.Kubeconfig(ctx, target)
	if err != nil {
		return ""
	}
	return serverHost(raw)
}

func (o *Overviews) node(ctx context.Context, target ports.Target, m memberNode, fresh bool) domain.Node {
	ctx, cancel := context.WithTimeout(ctx, o.timeout)
	defer cancel()
	n := domain.Node{Address: m.address, Hostname: m.hostname, Role: m.role, Unmet: []string{}}
	key := target.Cluster.ID + "/" + m.address
	status, err := o.talos.NodeStatus(ctx, target, m.address)
	if err != nil {
		o.identityCache.forget(key)
		n.Error = err.Error()
		return n
	}
	// If it is not running, the node may be booting a new version; the stored version cannot be trusted.
	id, err := o.identityCache.get(key, age(identityMaxAge, fresh || status.Stage != "running"), func() (ports.NodeIdentity, error) {
		return o.talos.NodeIdentity(ctx, target, m.address)
	})
	if err != nil {
		n.Error = err.Error()
		return n
	}
	n.Reachable = true
	if id.Hostname != "" {
		n.Hostname = id.Hostname
	}
	if id.Role != "" { // When the member list is unavailable, the role is known only from here.
		n.Role = id.Role
	}
	n.TalosVersion, n.Arch, n.Stage, n.Ready = id.TalosVersion, id.Arch, status.Stage, status.Ready
	if status.Unmet != nil {
		n.Unmet = status.Unmet
	}
	return n
}

func (o *Overviews) etcd(ctx context.Context, target ports.Target, members []memberNode, fresh bool) domain.Etcd {
	ctx, cancel := context.WithTimeout(ctx, o.timeout)
	defer cancel()
	var cps []string
	for _, m := range members {
		if m.role == domain.RoleControlPlane {
			cps = append(cps, m.address)
		}
	}
	if len(cps) == 0 {
		cps = target.Cluster.Endpoints
	}
	etcd, err := o.etcdCache.get(target.Cluster.ID, age(etcdMaxAge, fresh), func() (domain.Etcd, error) {
		return o.talos.Etcd(ctx, target, cps)
	})
	if err != nil {
		return domain.Etcd{Error: err.Error(), Members: []domain.EtcdMember{}, Alarms: []domain.EtcdAlarm{}}
	}
	return etcd
}

func (o *Overviews) kubernetes(ctx context.Context, target ports.Target, fresh bool) domain.Kubernetes {
	// This is supporting information, so an API that is down must not hold up the whole view.
	ctx, cancel := context.WithTimeout(ctx, o.timeout/2)
	defer cancel()
	raw, err := o.targets.Kubeconfig(ctx, target)
	if err == nil {
		var k domain.Kubernetes
		if k, err = o.kube.Summary(ctx, target.Cluster.ID, raw, fresh); err == nil {
			return k
		}
	}
	return domain.Kubernetes{Error: err.Error(), ProblemPods: []domain.ProblemPod{}}
}

func mergeKubeNodes(nodes []domain.Node, kube []domain.KubeNode) {
	for i := range nodes {
		for _, k := range kube {
			if k.Name != nodes[i].Hostname && !slices.Contains(k.Addresses, nodes[i].Address) {
				continue
			}
			ready := k.Ready
			nodes[i].KubeName = k.Name
			nodes[i].KubeReady, nodes[i].KubeletVersion, nodes[i].Unschedulable = &ready, k.KubeletVersion, k.Unschedulable
			break
		}
	}
}

func age(normal time.Duration, fresh bool) time.Duration {
	if fresh {
		return 0
	}
	return normal
}
