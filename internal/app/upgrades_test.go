package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

type fakeJobSink struct {
	done     chan domain.Job
	mu       sync.Mutex
	held     int
	released int
}

func (s *fakeJobSink) JobChanged(j domain.Job) {
	if j.State != domain.JobRunning {
		s.done <- j
	}
}
func (s *fakeJobSink) Hold() func() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.held++
	return func() { s.mu.Lock(); s.released++; s.mu.Unlock() }
}

// fakeOps records every external call of the upgrade in order.
type fakeOps struct {
	w        *world
	mu       sync.Mutex
	calls    []string
	fail     string // this call fails
	flaky    string // this call fails the first time because the API is lost
	boots    map[string]string
	snapshot []byte
	backups  map[string][]byte
	config   []byte
	stuck    []string
	block    chan struct{}
}

func (f *fakeOps) call(name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, name)
	if name == f.flaky {
		f.flaky = ""
		return domain.NewError(domain.CodeUnreachable, "EOF", nil)
	}
	if name == f.fail {
		return errors.New("failed")
	}
	return nil
}
func (f *fakeOps) InstallerImage(_ context.Context, _ ports.Target, node, v string) (string, error) {
	return "img/" + node + ":" + v, nil
}
func (f *fakeOps) PullImage(_ context.Context, _ ports.Target, node, image string, _ func(string)) (string, error) {
	return image + "@pulled", f.call("pull " + node)
}
func (f *fakeOps) Install(_ context.Context, _ ports.Target, node, image string, _ func(string)) error {
	if f.block != nil {
		f.block <- struct{}{} // the installation started
		<-f.block
	}
	if !strings.HasSuffix(image, "@pulled") {
		return errors.New("the downloaded name was not used")
	}
	return f.call("install " + node)
}
func (f *fakeOps) PowerCycle(ctx context.Context, t ports.Target, node string) error {
	return f.w.talos.Reboot(ctx, t, node)
}
func (f *fakeOps) BootID(_ context.Context, _ ports.Target, node string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.boots[node], nil
}
func (f *fakeOps) SetSchedulable(_ context.Context, _ string, _ []byte, node string, ok bool) error {
	if ok {
		return f.call("uncordon " + node)
	}
	return f.call("cordon " + node)
}
func (f *fakeOps) DrainBlockers(context.Context, string, []byte, string) ([]string, error) {
	return f.stuck, nil
}
func (f *fakeOps) Drain(_ context.Context, _ string, _ []byte, node string, _ func(string)) error {
	return f.call("drain " + node)
}
func (f *fakeOps) UpgradeKubernetes(_ context.Context, _ ports.Target, endpoint, from, to string, onStage, _ func(string)) error {
	for _, s := range domain.KubernetesStages()[1:8] {
		onStage(s)
	}
	for i := range f.w.kube.out.Nodes {
		f.w.kube.out.Nodes[i].KubeletVersion = to
	}
	f.w.kube.out.Version = to
	return f.call("k8s " + endpoint + " " + from + " " + to)
}
func (f *fakeOps) Talos(context.Context) ([]string, error) {
	return []string{"v1.14.9", "v1.15.0", "v1.16.0-alpha.0"}, nil
}
func (f *fakeOps) Kubernetes(context.Context, domain.Version) ([]string, error) {
	return []string{"v1.36.8", "v1.37.4"}, nil
}
func (f *fakeOps) Supports(string, string) error { return nil }
func (f *fakeOps) EtcdSnapshot(context.Context, ports.Target, string) (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader(f.snapshot)), f.call("snapshot")
}
func (f *fakeOps) Create(_ string, kind domain.BackupKind, node string, r io.Reader) (domain.Backup, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return domain.Backup{}, err
	}
	f.backups[string(kind)] = raw
	return domain.Backup{ID: "b1", Kind: kind, Node: node}, nil
}
func (f *fakeOps) List(string) ([]domain.Backup, error) {
	return []domain.Backup{{ID: "old", Kind: domain.BackupEtcd}, {ID: "config-backup", Kind: domain.BackupConfig}}, nil
}
func (f *fakeOps) Open(string, string) (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader(f.snapshot)), nil
}
func (f *fakeOps) Path(string, string) (string, error) { return "", nil }
func (f *fakeOps) Delete(string, string) error         { return nil }
func (f *fakeOps) Reveal(string) error                 { return nil }
func (f *fakeOps) ReadConfig(context.Context, ports.Target, string) ([]byte, error) {
	return f.config, nil
}
func (f *fakeOps) ApplyConfig(_ context.Context, _ ports.Target, _ string, c []byte, when ports.ApplyWhen) (domain.ConfigChange, error) {
	if err := f.call("apply " + string(when)); err != nil {
		return domain.ConfigChange{}, err
	}
	if when != ports.ApplyDryRun {
		f.config = c
	}
	return domain.ConfigChange{}, nil
}

func snapshotOf(data string) []byte {
	sum := sha256.Sum256([]byte(data))
	return append([]byte(data), sum[:]...)
}

func newUpgradeWorld() (*world, *fakeOps, *Upgrades) {
	w := newWorld()
	w.talos.versions = map[string]string{}
	w.kube.out = domain.Kubernetes{Available: true, Version: "v1.36.8", Nodes: []domain.KubeNode{
		{Name: "cp", Ready: true, KubeletVersion: "v1.36.8"}, {Name: "w1", Ready: true, KubeletVersion: "v1.36.8"}}}
	f := &fakeOps{w: w, boots: map[string]string{}, snapshot: snapshotOf("database"), backups: map[string][]byte{}}
	w.talos.onReboot = func(node string) { // Normally the node boots the new version.
		_ = f.call("reboot " + node)
		w.talos.mu.Lock()
		w.talos.versions[node] = "v1.14.9"
		w.talos.mu.Unlock()
		f.mu.Lock()
		f.boots[node] = "new"
		f.mu.Unlock()
	}
	o := w.overviews()
	backups := NewBackups(w.targets, o, f, f, f)
	u := NewUpgrades(w.targets, o, backups, w.jobs, UpgradeDeps{
		Talos: f, Kubernetes: f, Scheduler: f, Releases: f, Compatibility: f})
	u.poll = time.Millisecond
	return w, f, u
}

func (w *world) wait(t *testing.T) domain.Job {
	t.Helper()
	select {
	case j := <-w.sink.done:
		return j
	case <-time.After(5 * time.Second):
		t.Fatal("the job did not finish")
		return domain.Job{}
	}
}

// assertStages verifies that the first n stages ran, that the last of them ended with state and that the rest
// are pending.
func assertStages(t *testing.T, step domain.JobStep, state domain.JobState, n int) {
	t.Helper()
	if step.State != state {
		t.Fatalf("%s: %s", step.Title, step.State)
	}
	for i, s := range step.Stages {
		want := domain.JobSucceeded
		if i == n-1 {
			want = state
		} else if i >= n {
			want = domain.JobPending
		}
		if ran := i < n; s.State != want || (s.StartedAt != nil) != ran || (s.FinishedAt != nil) != ran {
			t.Fatalf("%s / %s: %+v, want %s", step.Title, s.Title, s, want)
		}
	}
}

func TestTalosUpgradeOrder(t *testing.T) {
	w, f, u := newUpgradeWorld()
	ctx := context.Background()
	if _, err := u.Start(ctx, "c", domain.UpgradeTalos, "v1.14.9", false); domain.CodeOf(err) != domain.CodeRiskNotAcked {
		t.Fatal("confirmation was not requested for a single control plane:", err)
	}
	if _, err := u.Start(ctx, "c", domain.UpgradeTalos, "v1.15.0", true); domain.CodeOf(err) != domain.CodeConflict {
		t.Fatal("a patch could be skipped:", err)
	}
	if len(f.calls) != 0 {
		t.Fatal("acted without confirmation:", f.calls)
	}
	if _, err := u.Start(ctx, "c", domain.UpgradeTalos, "v1.14.9", true); err != nil {
		t.Fatal(err)
	}
	job := w.wait(t)
	if job.State != domain.JobSucceeded {
		t.Fatalf("%+v", job)
	}
	for _, s := range job.Steps {
		assertStages(t, s, domain.JobSucceeded, len(s.Stages))
	}
	want := []string{"snapshot",
		"pull 10.0.0.14", "cordon w1", "drain w1", "install 10.0.0.14", "reboot 10.0.0.14", "uncordon w1",
		"pull 10.0.0.12", "cordon cp", "drain cp", "install 10.0.0.12", "reboot 10.0.0.12", "uncordon cp"}
	if !slices.Equal(f.calls, want) {
		t.Fatalf("order:\n%v\nwant:\n%v", f.calls, want)
	}
	if string(f.backups["etcd"]) != string(f.snapshot) || w.sink.held != 1 || w.sink.released != 1 {
		t.Fatal("the backup or the sleep inhibitor is wrong")
	}
}

func TestTalosUpgradeStopsAtFirstProblem(t *testing.T) {
	for _, tc := range []struct {
		name, fail string
		setup      func(*world, *fakeOps)
		last       string // last call made
		message    string
		stage      string // stage in which the error must appear
	}{
		{name: "damaged backup", setup: func(_ *world, f *fakeOps) { f.snapshot = []byte(strings.Repeat("x", 100)) },
			last: "snapshot", message: "no changes were made"},
		{name: "drain failed", stage: domain.StageDrain, fail: "drain w1", last: "uncordon w1", message: "Talos was not changed"},
		{name: "installation error", stage: domain.StageInstall, fail: "install 10.0.0.14", last: "install 10.0.0.14", message: "remains cordoned"},
		{name: "fallback to the old version", stage: domain.StageReboot, last: "reboot 10.0.0.14", message: "rolled back", setup: func(w *world, f *fakeOps) {
			w.talos.onReboot = func(n string) {
				_ = f.call("reboot " + n)
				f.mu.Lock()
				f.boots[n] = "new"
				f.mu.Unlock()
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, f, u := newUpgradeWorld()
			f.fail = tc.fail
			if tc.setup != nil {
				tc.setup(w, f)
			}
			if _, err := u.Start(context.Background(), "c", domain.UpgradeTalos, "v1.14.9", true); err != nil {
				t.Fatal(err)
			}
			job := w.wait(t)
			if job.State != domain.JobFailed || !strings.Contains(job.Error, tc.message) {
				t.Fatalf("%s: %s", job.State, job.Error)
			}
			if tc.stage != "" {
				i := slices.Index(domain.TalosStages(), tc.stage)
				assertStages(t, job.Steps[1], domain.JobFailed, i+1)
				if log := job.Steps[1].Stages[i].Log; len(log) == 0 || !strings.Contains(log[len(log)-1], tc.message) {
					t.Fatalf("the error is not in the log of the stage: %v", log)
				}
			}
			if f.calls[len(f.calls)-1] != tc.last || slices.Contains(f.calls, "pull 10.0.0.12") {
				t.Fatalf("%v", f.calls)
			}
		})
	}
}

func TestUpgradeSurvivesAPIBlip(t *testing.T) {
	w, f, u := newUpgradeWorld()
	f.flaky = "drain w1"
	if _, err := u.Start(context.Background(), "c", domain.UpgradeTalos, "v1.14.9", true); err != nil {
		t.Fatal(err)
	}
	if job := w.wait(t); job.State != domain.JobSucceeded {
		t.Fatalf("%+v", job)
	}
}

func TestUpgradeBlockers(t *testing.T) {
	for name, setup := range map[string]func(*world, *fakeOps){
		"node is down":       func(w *world, _ *fakeOps) { w.talos.down = "10.0.0.14" },
		"etcd incomplete":    func(w *world, _ *fakeOps) { w.talos.etcd.Members[0].Healthy = false },
		"kubernetes is down": func(w *world, _ *fakeOps) { w.kube.err = errors.New("down") },
		"node NotReady":      func(w *world, _ *fakeOps) { w.kube.out.Nodes[1].Ready = false },
		"orphan pod":         func(_ *world, f *fakeOps) { f.stuck = []string{"default/single"} },
		"old Talos version":  func(w *world, _ *fakeOps) { w.talos.versions["10.0.0.14"] = "v1.14.0-beta.1" },
	} {
		w, f, u := newUpgradeWorld()
		setup(w, f)
		if _, err := u.Start(context.Background(), "c", domain.UpgradeTalos, "v1.14.9", true); domain.CodeOf(err) != domain.CodeInvalid {
			t.Errorf("%s: %v", name, err)
		}
		if len(f.calls) != 0 {
			t.Errorf("%s: acted anyway %v", name, f.calls)
		}
	}
}

// An interrupted upgrade leaves the node unschedulable; this must be visible when resuming, and losing pods
// must be confirmed.
func TestUpgradeReportsCordonedNode(t *testing.T) {
	w, f, u := newUpgradeWorld()
	w.kube.out.Nodes[1].Unschedulable = true
	plan, err := u.Plan(context.Background(), "c", domain.UpgradeTalos)
	if err != nil {
		t.Fatal(err)
	}
	if c, ok := plan.First(domain.CheckWarning); !ok || !strings.Contains(c.Title, "w1") {
		t.Fatalf("%+v", plan.Checks)
	}
	if _, err := u.Start(context.Background(), "c", domain.UpgradeTalos, "v1.14.9", true); err != nil {
		t.Fatal(err)
	}
	job := w.wait(t)
	health := job.Steps[1].Stages[len(job.Steps[1].Stages)-1].Log
	if job.State != domain.JobSucceeded || slices.Contains(f.calls, "uncordon w1") || !strings.Contains(health[len(health)-1], "remains cordoned") {
		t.Fatalf("%v %v", f.calls, health)
	}
}

func TestStopFinishesCurrentNode(t *testing.T) {
	w, f, u := newUpgradeWorld()
	f.block = make(chan struct{})
	ctx := context.Background()
	job, err := u.Start(ctx, "c", domain.UpgradeTalos, "v1.14.9", true)
	if err != nil {
		t.Fatal(err)
	}
	<-f.block
	if !w.jobs.Running() {
		t.Fatal("the job is not visible; the application could have quit")
	}
	n := NewNodes(w.targets, w.overviews(), w.talos, w.talos, f, w.jobs)
	for name, err := range map[string]error{
		"second upgrade":        func() error { _, err := u.Start(ctx, "c", domain.UpgradeTalos, "v1.14.9", true); return err }(),
		"reboot":                n.Power(ctx, "c", "10.0.0.14", PowerReboot, true),
		"removal from the list": w.clusters().Remove("c", false),
	} {
		if domain.CodeOf(err) != domain.CodeBusy {
			t.Errorf("%s was not blocked while a job was running: %v", name, err)
		}
	}
	if err := w.jobs.Stop(job.ID); err != nil {
		t.Fatal(err)
	}
	close(f.block)
	if got := w.wait(t); got.State != domain.JobStopped {
		t.Fatalf("%+v", got)
	}
	if f.calls[len(f.calls)-1] != "uncordon w1" {
		t.Fatalf("the node was left half done: %v", f.calls)
	}
}

func TestKubernetesUpgrade(t *testing.T) {
	w, f, u := newUpgradeWorld()
	if _, err := u.Start(context.Background(), "c", domain.UpgradeKubernetes, "v1.37.4", true); err != nil {
		t.Fatal(err)
	}
	if job := w.wait(t); job.State != domain.JobSucceeded {
		t.Fatalf("%+v", job)
	} else {
		assertStages(t, job.Steps[1], domain.JobSucceeded, len(domain.KubernetesStages()))
	}
	if want := []string{"snapshot", "k8s https://10.0.0.13:6443 v1.36.8 v1.37.4"}; !slices.Equal(f.calls, want) {
		t.Fatalf("%v", f.calls)
	}
}

func TestConfigApply(t *testing.T) {
	w, f, u := newUpgradeWorld()
	f.config = []byte("a: 1")
	c := NewConfigs(w.targets, f, u.backups, w.jobs)
	ctx := context.Background()
	got, err := c.Read(ctx, "c", "10.0.0.14")
	if err != nil || got.Content != "a: 1" {
		t.Fatal(got, err)
	}
	f.config = []byte("a: 2") // Someone else changed it in the meantime.
	if _, err := c.Apply(ctx, "c", "10.0.0.14", "a: 3", got.Revision, ports.ApplyNow); domain.CodeOf(err) != domain.CodeConflict {
		t.Fatal("someone else's change was overwritten:", err)
	}
	got, _ = c.Read(ctx, "c", "10.0.0.14")
	f.fail = "apply dry-run"
	if _, err := c.Apply(ctx, "c", "10.0.0.14", "a: 3", got.Revision, ports.ApplyNow); err == nil || string(f.config) != "a: 2" {
		t.Fatal("a configuration that failed the dry run was applied")
	}
	f.fail = ""
	if _, err := c.Apply(ctx, "c", "10.0.0.14", "a: 3", got.Revision, ports.ApplyNow); err != nil {
		t.Fatal(err)
	}
	if string(f.backups["config"]) != "a: 2" || string(f.config) != "a: 3" {
		t.Fatalf("backup=%s config=%s", f.backups["config"], f.config)
	}
}
