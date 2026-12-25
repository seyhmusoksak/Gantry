package app

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

type fakeRepo struct{ m map[string]domain.Cluster }

func (f *fakeRepo) List() (out []domain.Cluster, _ error) {
	for _, c := range f.m {
		out = append(out, c)
	}
	return out, nil
}
func (f *fakeRepo) Get(id string) (domain.Cluster, error) {
	if c, ok := f.m[id]; ok {
		return c, nil
	}
	return domain.Cluster{}, domain.NewError(domain.CodeNotFound, "missing", nil)
}
func (f *fakeRepo) Save(c domain.Cluster) error { f.m[c.ID] = c; return nil }
func (f *fakeRepo) Delete(id string) error      { delete(f.m, id); return nil }

type fakeSecrets struct{ m map[string]domain.Credentials }

func (f *fakeSecrets) Put(id string, c domain.Credentials) error { f.m[id] = c; return nil }
func (f *fakeSecrets) Get(id string) (domain.Credentials, error) {
	if c, ok := f.m[id]; ok {
		return c, nil
	}
	return domain.Credentials{}, domain.NewError(domain.CodeNotFound, "missing", nil)
}
func (f *fakeSecrets) Delete(id string) error { delete(f.m, id); return nil }

type fakeSource struct {
	path string
	out  []domain.ClusterCandidate
}

func (f *fakeSource) Read(path string) ([]domain.ClusterCandidate, error) {
	f.path = path
	return f.out, nil
}

type fakeKubeconfigs struct{ deleted int }

func (f *fakeKubeconfigs) Write(string, string, []byte) (string, string, error) {
	return "/k", "admin@x", nil
}
func (f *fakeKubeconfigs) Delete(string, string) error { f.deleted++; return nil }

type fakeTalos struct {
	members     []domain.Member
	membersErr  error
	down, hang  string
	etcd        domain.Etcd
	kubeconfigs int
	identities  int
	forgotten   int
	versions    map[string]string
	onReboot    func(node string)
	rebooted    []string
	logLines    []string
	logErr      error
	logHang     bool
	counters    []domain.Counters
	mu          sync.Mutex
}

func (f *fakeTalos) Members(context.Context, ports.Target) ([]domain.Member, error) {
	return f.members, f.membersErr
}
func (f *fakeTalos) NodeStatus(ctx context.Context, _ ports.Target, node string) (ports.NodeStatus, error) {
	if node == f.hang {
		<-ctx.Done()
		return ports.NodeStatus{}, ctx.Err()
	}
	if node == f.down {
		return ports.NodeStatus{}, errors.New("connection refused")
	}
	return ports.NodeStatus{Stage: "running", Ready: true}, nil
}
func (f *fakeTalos) NodeIdentity(_ context.Context, _ ports.Target, node string) (ports.NodeIdentity, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.identities++
	if v := f.versions[node]; v != "" {
		return ports.NodeIdentity{TalosVersion: v}, nil
	}
	return ports.NodeIdentity{TalosVersion: "v1.14.8"}, nil
}
func (f *fakeTalos) Disks(context.Context, ports.Target, string) ([]domain.DiskUsage, error) {
	return nil, nil
}
func (f *fakeTalos) Rollback(context.Context, ports.Target, string) error { return nil }
func (f *fakeTalos) Etcd(context.Context, ports.Target, []string) (domain.Etcd, error) {
	return f.etcd, nil
}
func (f *fakeTalos) Services(context.Context, ports.Target, string) ([]domain.Service, error) {
	return nil, nil
}
func (f *fakeTalos) Counters(context.Context, ports.Target, string) (domain.Counters, error) {
	c := f.counters[0]
	f.counters = f.counters[1:]
	return c, nil
}
func (f *fakeTalos) Kubeconfig(context.Context, ports.Target) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.kubeconfigs++
	return []byte("clusters:\n- cluster:\n    server: https://10.0.0.13:6443\n"), nil
}
func (f *fakeTalos) Logs(ctx context.Context, _ ports.Target, _, _ string, _ int, on func(string)) error {
	for _, l := range f.logLines {
		on(l)
	}
	if f.logHang {
		<-ctx.Done()
		return ctx.Err()
	}
	return f.logErr
}
func (f *fakeTalos) Reboot(_ context.Context, _ ports.Target, n string) error {
	f.rebooted = append(f.rebooted, n)
	if f.onReboot != nil {
		f.onReboot(n)
	}
	return nil
}
func (f *fakeTalos) Shutdown(context.Context, ports.Target, string) error { return nil }
func (f *fakeTalos) Service(context.Context, ports.Target, string, string, ports.ServiceAction) error {
	return nil
}
func (f *fakeTalos) Forget(string) { f.forgotten++ }

type fakeKube struct {
	out domain.Kubernetes
	err error
}

func (f *fakeKube) Summary(context.Context, string, []byte, bool) (domain.Kubernetes, error) {
	return f.out, f.err
}

type world struct {
	repo    *fakeRepo
	secrets *fakeSecrets
	source  *fakeSource
	kc      *fakeKubeconfigs
	talos   *fakeTalos
	kube    *fakeKube
	targets *Targets
	jobs    *Jobs
	sink    *fakeJobSink
}

func candidate(ctx, ca string) domain.ClusterCandidate {
	return domain.ClusterCandidate{Context: ctx, Identity: ca, Endpoints: []string{"10.0.0.12"},
		Credentials: domain.Credentials{Talosconfig: []byte(ca)}}
}

func newWorld() *world {
	w := &world{repo: &fakeRepo{map[string]domain.Cluster{}}, secrets: &fakeSecrets{map[string]domain.Credentials{"c": {}}},
		source: &fakeSource{}, kc: &fakeKubeconfigs{}, kube: &fakeKube{out: domain.Kubernetes{Available: true}},
		talos: &fakeTalos{etcd: domain.Etcd{Available: true, Members: []domain.EtcdMember{{Hostname: "cp", Healthy: true}}},
			members: []domain.Member{
				{Hostname: "cp", Role: domain.RoleControlPlane, Addresses: []string{"10.0.0.12", "10.0.0.13"}},
				{Hostname: "w1", Role: domain.RoleWorker, Addresses: []string{"10.0.0.14"}},
			}}}
	w.sink = &fakeJobSink{done: make(chan domain.Job, 1)}
	w.jobs = NewJobs(w.sink, w.sink)
	w.targets = NewTargets(w.repo, w.secrets, w.source, w.talos)
	w.repo.m["c"] = domain.Cluster{ID: "c", Name: "lab", Endpoints: []string{"10.0.0.12"}}
	return w
}

func (w *world) clusters() *Clusters {
	return NewClusters(w.repo, w.secrets, w.source, w.kc, w.targets, w.jobs, w.talos)
}
func (w *world) overviews() *Overviews {
	o := NewOverviews(w.targets, w.talos, w.kube)
	o.timeout = 50 * time.Millisecond
	return o
}

func TestImport(t *testing.T) {
	w := newWorld()
	w.repo.m = map[string]domain.Cluster{}
	c := w.clusters()

	w.source.out = []domain.ClusterCandidate{candidate("a", "ca-a"), candidate("b", "ca-b")}
	if got, err := c.ImportFile("/cfg"); err != nil || len(got) != 2 || len(w.repo.m) != 2 {
		t.Fatalf("multiple contexts: %v %v", got, err)
	}
	// The same cluster is added again with another context name and from another file.
	w.source.out = []domain.ClusterCandidate{candidate("new-name", "ca-a")}
	if _, err := c.ImportFile("/new/talosconfig"); err != nil || len(w.repo.m) != 2 {
		t.Fatalf("a duplicate was created: %d %v", len(w.repo.m), err)
	}
	if got := w.repo.m[domain.ClusterID("ca-a")]; got.Source != "/new/talosconfig" || got.Name != "new-name" {
		t.Fatalf("not refreshed: %+v", got)
	}
	// If one candidate is invalid, none of them must be added.
	bad := candidate("broken", "ca-d")
	bad.Endpoints = nil
	w.source.out = []domain.ClusterCandidate{candidate("good", "ca-c"), bad}
	if _, err := c.ImportFile("/cfg"); domain.CodeOf(err) != domain.CodeInvalid || len(w.repo.m) != 2 {
		t.Fatalf("partial import: %d %v", len(w.repo.m), err)
	}
}

func TestDisconnect(t *testing.T) {
	w := newWorld()
	finish := make(chan struct{})
	if _, err := w.jobs.start(domain.Job{ClusterID: "c"}, func(context.Context, *jobRun) error { <-finish; return nil }); err != nil {
		t.Fatal(err)
	}
	if err := w.clusters().Disconnect("c"); domain.CodeOf(err) != domain.CodeBusy || w.talos.forgotten != 0 {
		t.Fatalf("the connection of a running job was cut: %v", err)
	}
	close(finish)
	<-w.sink.done
	if err := w.clusters().Disconnect("c"); err != nil || w.talos.forgotten != 1 {
		t.Fatalf("the connection was not closed: %v", err)
	}
	if len(w.repo.m) != 1 || len(w.secrets.m) != 1 {
		t.Fatal("the record was deleted")
	}
}

func TestRemove(t *testing.T) {
	w := newWorld()
	if err := w.clusters().Remove("c", true); err != nil {
		t.Fatal(err)
	}
	if len(w.repo.m) != 0 || len(w.secrets.m) != 0 || w.kc.deleted != 1 {
		t.Fatal("something was left behind")
	}
}

func TestOverviewHealthy(t *testing.T) {
	w := newWorld()
	w.kube.out.Nodes = []domain.KubeNode{{Name: "w1", Ready: true, KubeletVersion: "v1.36.8"}}
	o := w.overviews()
	for range 2 {
		got, err := o.Get(context.Background(), "c")
		if err != nil || got.Health != domain.HealthHealthy {
			t.Fatalf("%+v %v", got, err)
		}
		if got.Nodes[0].Address != "10.0.0.12" || got.Nodes[1].KubeletVersion != "v1.36.8" {
			t.Fatalf("nodes: %+v", got.Nodes)
		}
	}
	if w.talos.identities != 2 {
		t.Fatalf("the version was not cached: %d", w.talos.identities)
	}
	if _, _ = o.Fresh(context.Background(), "c"); w.talos.identities != 4 {
		t.Fatalf("Fresh read from the cache: %d", w.talos.identities)
	}
	if w.talos.kubeconfigs != 1 {
		t.Fatalf("the kubeconfig was generated %d times", w.talos.kubeconfigs)
	}
}

func TestOverviewDegradesInsteadOfFailing(t *testing.T) {
	w := newWorld()
	w.kube.err = errors.New("connection refused")
	w.talos.hang = "10.0.0.14"
	start := time.Now()
	got, err := w.overviews().Get(context.Background(), "c")
	if err != nil || got.Health != domain.HealthWarning {
		t.Fatalf("%+v %v", got, err)
	}
	if time.Since(start) > time.Second {
		t.Fatal("a stuck node held up the view")
	}
	if !got.Nodes[0].Reachable || got.Nodes[1].Reachable || got.Kubernetes.Available {
		t.Fatalf("%+v", got)
	}
}

func TestOverviewFallsBackToConfiguredNodes(t *testing.T) {
	w := newWorld()
	w.talos.membersErr = errors.New("discovery is down")
	got, _ := w.overviews().Get(context.Background(), "c")
	if len(got.Nodes) != 1 || got.Nodes[0].Address != "10.0.0.12" {
		t.Fatalf("%+v", got.Nodes)
	}
}

func TestOverviewRemembersNodesDuringOutage(t *testing.T) {
	w := newWorld()
	o := w.overviews()
	before, _ := o.Fresh(context.Background(), "c")
	w.talos.membersErr = errors.New("control plane is down")
	after, _ := o.Fresh(context.Background(), "c")
	if len(after.Nodes) != len(before.Nodes) || after.Nodes[0].Hostname != before.Nodes[0].Hostname || after.Nodes[0].Role != domain.RoleControlPlane {
		t.Fatalf("%+v", after.Nodes)
	}
}

func TestPowerRequiresAcknowledgement(t *testing.T) {
	w := newWorld()
	n := NewNodes(w.targets, w.overviews(), w.talos, w.talos, nil, w.jobs)
	ctx := context.Background()
	if err := n.Power(ctx, "c", "10.0.0.12", PowerReboot, false); domain.CodeOf(err) != domain.CodeRiskNotAcked {
		t.Fatalf("the risk was not raised: %v", err)
	}
	if len(w.talos.rebooted) != 0 {
		t.Fatal("rebooted without confirmation")
	}
	if err := n.Power(ctx, "c", "10.0.0.12", PowerReboot, true); err != nil {
		t.Fatal(err)
	}
	if err := n.Power(ctx, "c", "10.0.0.14", PowerReboot, false); err != nil {
		t.Fatalf("a worker must not need confirmation: %v", err)
	}
	if err := n.Power(ctx, "c", "10.9.9.9", PowerReboot, true); domain.CodeOf(err) != domain.CodeNotFound {
		t.Fatalf("foreign node: %v", err)
	}
	if err := n.Power(ctx, "c", "10.0.0.14", "format", true); domain.CodeOf(err) != domain.CodeInvalid {
		t.Fatalf("unknown action: %v", err)
	}
	if len(w.talos.rebooted) != 2 {
		t.Fatalf("%v", w.talos.rebooted)
	}
}

func TestMetricsUsesPreviousSample(t *testing.T) {
	w := newWorld()
	boot := time.Unix(1, 0)
	w.talos.counters = []domain.Counters{
		{At: time.Unix(10, 0), BootTime: boot, CPUTotal: 100},
		{At: time.Unix(20, 0), BootTime: boot, CPUTotal: 200, CPUBusy: 50}}
	n := NewNodes(w.targets, w.overviews(), w.talos, w.talos, nil, w.jobs)
	if m, _ := n.Metrics(context.Background(), "c", "x"); m.RatesReady {
		t.Fatal("there must be no rate at the first sample")
	}
	if m, _ := n.Metrics(context.Background(), "c", "x"); m.CPUPercent != 50 {
		t.Fatalf("%+v", m)
	}
}

type fakeSink struct {
	mu    sync.Mutex
	lines []string
	ended chan error
}

func (s *fakeSink) LogLines(_ string, l []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lines = append(s.lines, l...)
}
func (s *fakeSink) LogEnded(_ string, err error) { s.ended <- err }

func TestLogs(t *testing.T) {
	w := newWorld()
	w.talos.logLines, w.talos.logErr = []string{"a", "b"}, errors.New("lost")
	sink := &fakeSink{ended: make(chan error, 1)}
	l := NewLogs(w.targets, w.talos, sink)
	if err := l.Start("s1", "c", "n", "kubelet"); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-sink.ended:
		if err == nil || len(sink.lines) != 2 {
			t.Fatalf("%v %v", err, sink.lines)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the stream did not end")
	}

	w.talos.logHang = true
	if err := l.Start("s2", "c", "n", "kubelet"); err != nil {
		t.Fatal(err)
	}
	l.Stop("s2")
	select {
	case <-sink.ended:
		t.Fatal("a stream closed by the user must not report an error")
	case <-time.After(200 * time.Millisecond):
	}
}
