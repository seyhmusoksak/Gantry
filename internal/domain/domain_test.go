package domain

import (
	"strings"
	"testing"
	"time"
)

func ptr[T any](v T) *T { return &v }

func cp(host string) Node {
	return Node{Address: host, Hostname: host, Role: RoleControlPlane, Reachable: true, Ready: true}
}

func etcdOf(healthy ...bool) Etcd {
	e := Etcd{Available: true}
	for i, h := range healthy {
		e.Members = append(e.Members, EtcdMember{Hostname: string(rune('a' + i)), Healthy: h})
	}
	return e
}

func TestEvaluate(t *testing.T) {
	kubeOK := Kubernetes{Available: true}
	down := Node{Address: "w", Hostname: "w", Role: RoleWorker}
	cpDown := Node{Address: "b", Hostname: "b", Role: RoleControlPlane}
	notReady := cp("a")
	notReady.Ready = false
	kubeletDown := cp("a")
	kubeletDown.KubeReady = ptr(false)

	for _, tc := range []struct {
		name  string
		nodes []Node
		etcd  Etcd
		kube  Kubernetes
		want  Health
	}{
		{"healthy", []Node{cp("a")}, etcdOf(true), kubeOK, HealthHealthy},
		{"no nodes", nil, Etcd{}, Kubernetes{}, HealthUnreachable},
		{"all down", []Node{down}, Etcd{}, Kubernetes{}, HealthUnreachable},
		{"worker down", []Node{cp("a"), down}, etcdOf(true), kubeOK, HealthWarning},
		{"control plane is down", []Node{cp("a"), cpDown}, etcdOf(true, true, true), kubeOK, HealthCritical},
		{"not ready", []Node{notReady}, etcdOf(true), kubeOK, HealthWarning},
		{"kubelet not ready", []Node{kubeletDown}, etcdOf(true), kubeOK, HealthWarning},
		{"kubernetes is down", []Node{cp("a")}, etcdOf(true), Kubernetes{Error: "x"}, HealthWarning},
		{"etcd member missing", []Node{cp("a")}, etcdOf(true, true, false), kubeOK, HealthWarning},
		{"etcd quorum lost", []Node{cp("a")}, etcdOf(true, false, false), kubeOK, HealthCritical},
		{"etcd unknown", []Node{cp("a")}, Etcd{}, kubeOK, HealthCritical},
		{"failing pod", []Node{cp("a")}, etcdOf(true), Kubernetes{Available: true, ProblemPods: []ProblemPod{{}}}, HealthWarning},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, problems := Evaluate(tc.nodes, tc.etcd, tc.kube)
			if got != tc.want {
				t.Fatalf("got %s, want %s (%+v)", got, tc.want, problems)
			}
			if (got == HealthHealthy) != (len(problems) == 0) {
				t.Fatalf("the problem list does not match the health: %+v", problems)
			}
		})
	}
}

func TestDisruptionRisk(t *testing.T) {
	for _, tc := range []struct {
		name string
		node Node
		etcd Etcd
		risk bool
	}{
		{"worker", Node{Role: RoleWorker}, Etcd{}, false},
		{"single control plane", cp("a"), etcdOf(true), true},
		{"three healthy", cp("a"), etcdOf(true, true, true), false},
		{"one of three already down", cp("a"), etcdOf(true, true, false), true},
		{"stopping the one that is down", cp("c"), etcdOf(true, true, false), false},
		{"two members", cp("a"), etcdOf(true, true), true},
		{"etcd unknown", cp("a"), Etcd{}, true},
		{"unknown role", Node{Role: RoleUnknown}, Etcd{}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := DisruptionRisk(tc.node, tc.etcd); (got != "") != tc.risk {
				t.Fatalf("risk=%q, want %v", got, tc.risk)
			}
		})
	}
}

func TestPickAddress(t *testing.T) {
	for _, tc := range []struct {
		name         string
		addrs, known []string
		api, want    string
	}{
		{"the VIP is skipped", []string{"10.0.0.13", "10.0.0.16"}, nil, "10.0.0.13", "10.0.0.16"},
		{"the VIP is skipped even if it is an endpoint", []string{"10.0.0.13", "10.0.0.16"}, []string{"10.0.0.13"}, "10.0.0.13", "10.0.0.16"},
		{"single node without a VIP", []string{"10.0.0.12"}, nil, "10.0.0.12", "10.0.0.12"},
		{"a known address comes first", []string{"10.0.0.1", "10.0.0.2"}, []string{"10.0.0.2"}, "", "10.0.0.2"},
		{"IPv4 comes first", []string{"fd00::1", "10.0.0.2"}, nil, "", "10.0.0.2"},
		{"empty", nil, nil, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := PickAddress(tc.addrs, tc.known, tc.api); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestComputeMetrics(t *testing.T) {
	boot := time.Unix(1000, 0)
	a := Counters{At: time.Unix(2000, 0), BootTime: boot, CPUBusy: 10, CPUTotal: 100, RxBytes: 1000, TxBytes: 500}
	b := Counters{At: time.Unix(2010, 0), BootTime: boot, CPUBusy: 35, CPUTotal: 200, RxBytes: 6000, TxBytes: 400}

	if m := ComputeMetrics(nil, a); m.RatesReady || m.UptimeSeconds != 1000 {
		t.Fatalf("the first sample is wrong: %+v", m)
	}
	m := ComputeMetrics(&a, b)
	if !m.RatesReady || m.CPUPercent != 25 || m.RxPerSec != 500 || m.TxPerSec != 0 {
		t.Fatalf("the rate is wrong: %+v", m)
	}
	rebooted := b
	rebooted.BootTime = time.Unix(1990, 0)
	if m := ComputeMetrics(&a, rebooted); m.RatesReady {
		t.Fatal("no rate must be computed after a reboot")
	}
}

func TestCordonedNodeIsReported(t *testing.T) {
	yes := true
	n := Node{Address: "a", Role: RoleWorker, Reachable: true, Ready: true, KubeReady: &yes, Unschedulable: true}
	etcd := Etcd{Available: true, Members: []EtcdMember{{Healthy: true}}}
	if h, p := Evaluate([]Node{n}, etcd, Kubernetes{Available: true}); h != HealthWarning || len(p) != 1 || p[0].Node != "a" {
		t.Fatal(h, p)
	}
}

func TestDisruptionChecks(t *testing.T) {
	node := func(name string, role Role, cordoned bool) Node {
		return Node{Hostname: name, Role: role, Unschedulable: cordoned}
	}
	workers := []Node{node("w1", RoleWorker, false), node("w2", RoleWorker, false)}
	cp := []UpgradeNode{{Role: RoleControlPlane}}
	for name, tc := range map[string]struct {
		voters  int
		nodes   []Node
		upgrade []UpgradeNode
		confirm string
		warn    bool
	}{
		"three members without interruption":   {3, workers, cp, "", false},
		"two members lose quorum":              {2, workers, cp, "control plane nodes reboot", false},
		"single member":                        {1, workers, cp, "several minutes", false},
		"the control plane is not reached":     {1, workers, []UpgradeNode{{Role: RoleWorker}}, "", false},
		"a worker that is down does not count": {3, []Node{workers[0], node("w2", RoleWorker, true)}, cp, "Workloads", true},
	} {
		o := Overview{Nodes: tc.nodes, Etcd: Etcd{Available: true}}
		for range tc.voters {
			o.Etcd.Members = append(o.Etcd.Members, EtcdMember{Healthy: true})
		}
		checks := DisruptionChecks(o, tc.upgrade)
		c, confirm := first(checks, CheckConfirm)
		_, warn := first(checks, CheckWarning)
		if confirm != (tc.confirm != "") || !strings.Contains(c.Title, tc.confirm) || warn != tc.warn {
			t.Errorf("%s: %+v", name, checks)
		}
	}
}
