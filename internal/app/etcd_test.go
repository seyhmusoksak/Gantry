package app

import (
	"context"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

type fakeEtcd struct {
	*fakeOps
	waiting map[string]bool
	got     string
}

func (f *fakeEtcd) ForfeitLeadership(_ context.Context, _ ports.Target, n string) error {
	return f.call("forfeit " + n)
}
func (f *fakeEtcd) Defragment(_ context.Context, _ ports.Target, n string) error {
	return f.call("defrag " + n)
}
func (f *fakeEtcd) DisarmAlarms(_ context.Context, _ ports.Target, n string) error {
	return f.call("disarm " + n)
}
func (f *fakeEtcd) RemoveMember(_ context.Context, _ ports.Target, n, id string) error {
	return f.call("remove " + id + " via " + n)
}
func (f *fakeEtcd) WipeState(_ context.Context, _ ports.Target, n string) error {
	if err := f.call("wipe " + n); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.boots[n], f.waiting[n] = "new", true
	return nil
}
func (f *fakeEtcd) EtcdWaiting(_ context.Context, _ ports.Target, n string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.waiting[n], nil
}
func (f *fakeEtcd) UploadSnapshot(_ context.Context, _ ports.Target, n string, r io.Reader) error {
	raw, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	f.got = string(raw)
	return f.call("upload " + n)
}
func (f *fakeEtcd) BootstrapFromSnapshot(_ context.Context, _ ports.Target, n string) error {
	return f.call("bootstrap " + n)
}

func newEtcdWorld() (*world, *fakeEtcd, *Etcd, *Restores) {
	w, ops, _ := newUpgradeWorld()
	f := &fakeEtcd{fakeOps: ops, waiting: map[string]bool{}}
	ops.boots["10.0.0.12"] = "old"
	w.talos.etcd.Members = []domain.EtcdMember{
		{ID: "1", Hostname: "cp", Healthy: true, Leader: true, Node: "10.0.0.12", DBSize: 10},
		{ID: "2", Hostname: "cp2", Healthy: true, Node: "10.0.0.22", DBSize: 10},
		{ID: "3", Hostname: "cp3", Healthy: true, Node: "10.0.0.32", DBSize: 10},
	}
	o := w.overviews()
	e := NewEtcd(w.targets, o, f, f, w.jobs)
	r := NewRestores(w.targets, o, NewBackups(w.targets, o, f, f, f), f, w.jobs)
	e.poll, r.poll = time.Millisecond, time.Millisecond
	return w, f, e, r
}

func TestEtcdMaintenance(t *testing.T) {
	w, f, e, _ := newEtcdWorld()
	ctx := context.Background()
	w.talos.etcd.Alarms = []domain.EtcdAlarm{{Member: "cp", Kind: domain.AlarmNoSpace}}
	if _, err := e.Defragment(ctx, "c", []string{"1", "2", "3"}); err != nil {
		t.Fatal(err)
	}
	if j := w.wait(t); j.State != domain.JobSucceeded || j.Area != domain.AreaEtcd {
		t.Fatalf("%+v", j)
	}
	if want := []string{"defrag 10.0.0.22", "defrag 10.0.0.32", "defrag 10.0.0.12", "disarm 10.0.0.22"}; !slices.Equal(f.calls, want) {
		t.Fatal(f.calls)
	}

	// A data corruption alarm is never cleared; after a member fails, the next one is not started.
	w.talos.etcd.Alarms = append(w.talos.etcd.Alarms, domain.EtcdAlarm{Member: "cp", Kind: "CORRUPT"})
	f.calls, f.fail = nil, "defrag 10.0.0.32"
	if _, err := e.Defragment(ctx, "c", []string{"1", "2", "3"}); err != nil {
		t.Fatal(err)
	}
	if j := w.wait(t); j.State != domain.JobFailed || len(f.calls) != 2 {
		t.Fatal(j.State, f.calls)
	}
}

func TestEtcdMembership(t *testing.T) {
	w, f, e, _ := newEtcdWorld()
	ctx := context.Background()
	if err := e.MoveLeader(ctx, "c", "1"); err != nil {
		t.Fatal(err)
	}
	w.talos.etcd.Members[0].Healthy, w.talos.etcd.Members[0].Node = false, ""
	if err := e.RemoveMember(ctx, "c", "1", "wrong"); domain.CodeOf(err) != domain.CodeRiskNotAcked {
		t.Fatal(err)
	}
	if err := e.RemoveMember(ctx, "c", "1", "cp"); err != nil {
		t.Fatal(err)
	}
	if want := []string{"forfeit 10.0.0.12", "remove 1 via 10.0.0.22"}; !slices.Equal(f.calls, want) {
		t.Fatal(f.calls)
	}
}

func TestRestore(t *testing.T) {
	w, f, _, r := newEtcdWorld()
	ctx := context.Background()
	w.talos.etcd.Members = w.talos.etcd.Members[:1]
	if _, err := r.Start(ctx, "c", "config-backup", "lab"); domain.CodeOf(err) != domain.CodeNotFound {
		t.Fatal("a configuration backup was restored", err)
	}
	if _, err := r.Start(ctx, "c", "old", ""); domain.CodeOf(err) != domain.CodeRiskNotAcked || len(f.calls) != 0 {
		t.Fatal("started without confirmation", err, f.calls)
	}

	// If the current state cannot be backed up, nothing is erased.
	f.fail = "snapshot"
	if _, err := r.Start(ctx, "c", "old", "lab"); err != nil {
		t.Fatal(err)
	}
	if j := w.wait(t); j.State != domain.JobFailed || !slices.Equal(f.calls, []string{"snapshot"}) {
		t.Fatal(j.Error, f.calls)
	}

	f.calls, f.fail = nil, "bootstrap 10.0.0.12"
	if _, err := r.Start(ctx, "c", "old", "lab"); err != nil {
		t.Fatal(err)
	}
	if j := w.wait(t); j.State != domain.JobFailed || !strings.Contains(j.Error, "with the same backup") {
		t.Fatal(j.Error)
	}
	if f.got != string(f.snapshot) || !slices.Equal(f.calls, []string{"snapshot", "wipe 10.0.0.12", "upload 10.0.0.12", "bootstrap 10.0.0.12"}) {
		t.Fatal(f.got, f.calls)
	}

	// An interrupted recovery continues without wiping a node whose disk is already empty.
	f.calls, f.fail = nil, ""
	if _, err := r.Start(ctx, "c", "old", "lab"); err != nil {
		t.Fatal(err)
	}
	if j := w.wait(t); j.State != domain.JobSucceeded || slices.Contains(f.calls, "wipe 10.0.0.12") {
		t.Fatal(j.Error, f.calls)
	}

	f.snapshot[0]++
	if _, err := r.Start(ctx, "c", "old", "lab"); domain.CodeOf(err) != domain.CodeInvalid {
		t.Fatal("a damaged backup was restored", err)
	}
}
