package app

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

type fakeRuntime struct {
	ports.ContainerRuntime
	refs    []domain.ImageRef
	uses    []domain.ImageUse
	usesErr error
	removed []string
	failOn  string
}

func (f *fakeRuntime) Images(context.Context, ports.Target, string, domain.ImageStore) ([]domain.ImageRef, error) {
	return f.refs, nil
}
func (f *fakeRuntime) ImageUses(context.Context, ports.Target, string, domain.ImageStore) ([]domain.ImageUse, error) {
	return f.uses, f.usesErr
}
func (f *fakeRuntime) RemoveImage(_ context.Context, _ ports.Target, _ string, _ domain.ImageStore, ref string) error {
	if ref == f.failOn {
		return errors.New("broken")
	}
	f.removed = append(f.removed, ref)
	return nil
}

func (f *fakeRuntime) RestartContainer(ctx context.Context, _ ports.Target, _, _ string) error {
	if d, ok := ctx.Deadline(); !ok || time.Until(d) < 15*time.Second {
		return errors.New("the shutdown period was not waited for")
	}
	return nil
}

func TestRestartWaitsForGracePeriod(t *testing.T) {
	w := newWorld()
	if err := NewRuntime(w.targets, &fakeRuntime{}, nil, w.jobs).RestartContainer(context.Background(), "c", "n", "id"); err != nil {
		t.Fatal(err)
	}
}

func TestRemoveImages(t *testing.T) {
	refs := []domain.ImageRef{{Name: "a:1", Digest: "A", Size: 5}, {Name: "sha256:a", Digest: "A", Size: 5}, {Name: "b:1", Digest: "B", Size: 7}, {Name: "c:1", Digest: "C", Pinned: true}}
	remove := func(f *fakeRuntime, digests ...string) (domain.ImageCleanup, error) {
		w := newWorld()
		return NewRuntime(w.targets, f, nil, w.jobs).RemoveImages(context.Background(), "c", "n", domain.ImagesKubernetes, digests, false)
	}

	f := &fakeRuntime{refs: refs}
	got, err := remove(f, "A", "B")
	if err != nil || got.Removed != 2 || got.Freed != 12 || !slices.Equal(f.removed, []string{"a:1", "sha256:a", "b:1"}) {
		t.Fatalf("all names must be removed: %+v %v %v", got, f.removed, err)
	}
	// An image that came into use after it was listed is kept, together with the ones next to it.
	f = &fakeRuntime{refs: refs, uses: []domain.ImageUse{{Image: "b:1", By: "ns/p"}}}
	if _, err := remove(f, "A", "B"); domain.CodeOf(err) != domain.CodeRiskNotAcked || f.removed != nil {
		t.Fatalf("%v %v", err, f.removed)
	}
	w := newWorld()
	if got, err := NewRuntime(w.targets, f, nil, w.jobs).RemoveImages(context.Background(), "c", "n", domain.ImagesKubernetes, []string{"B"}, true); err != nil || got.Removed != 1 {
		t.Fatalf("a confirmed image in use must be removed: %v %v", got, err)
	}
	if _, err := remove(&fakeRuntime{refs: refs}, "C"); domain.CodeOf(err) != domain.CodeRiskNotAcked {
		t.Fatal(err)
	}
	if _, err := remove(&fakeRuntime{refs: refs}, "missing"); domain.CodeOf(err) != domain.CodeNotFound {
		t.Fatal(err)
	}
	// If usage cannot be read, nothing is removed.
	f = &fakeRuntime{refs: refs, usesErr: errors.New("x")}
	if _, err := remove(f, "A"); err == nil || f.removed != nil {
		t.Fatal(err, f.removed)
	}
	// If interrupted, what was removed up to that point is reported.
	if got, err := remove(&fakeRuntime{refs: refs, failOn: "b:1"}, "A", "B"); err == nil || got.Removed != 1 {
		t.Fatal(got, err)
	}
}

func TestCPUSampler(t *testing.T) {
	var s cpuSampler
	now := time.Now()
	if s.percent("k", now, map[string]float64{"a": 1})("a") != nil {
		t.Fatal("there must be no percentage at the first sample")
	}
	p := s.percent("k", now.Add(2*time.Second), map[string]float64{"a": 2, "new": 9})
	if v := p("a"); v == nil || *v != 50 || p("new") != nil {
		t.Fatal(v)
	}
	// The counter of a restarted container drops back.
	if s.percent("k", now.Add(3*time.Second), map[string]float64{"a": 0.1})("a") != nil {
		t.Fatal("negative percentage")
	}
}

type fakeInspector struct {
	ports.NodeInspector
	files map[string]domain.File
	body  []byte
}

func (f fakeInspector) ListFiles(_ context.Context, _ ports.Target, _, p string) (domain.File, []domain.File, error) {
	return f.files[p], nil, nil
}
func (f fakeInspector) ReadFile(_ context.Context, _ ports.Target, _, _ string, limit int64) ([]byte, error) {
	return f.body[:min(int64(len(f.body)), limit)], nil
}

func TestBrowse(t *testing.T) {
	w := newWorld()
	f := fakeInspector{files: map[string]domain.File{
		"/etc": {Dir: true}, "/a/rel": {Link: "../b"}, "/b": {Link: "/c/abs"}, "/c/abs": {}, "/loop": {Link: "loop"},
	}, body: []byte("welcome")}
	browse := func(p string) (domain.FileView, error) {
		return NewInspector(w.targets, f).Browse(context.Background(), "c", "n", p)
	}
	if v, err := browse("etc/../etc/"); err != nil || !v.Dir || v.Path != "/etc" {
		t.Fatal(v, err)
	}
	if v, err := browse("/a/rel"); err != nil || v.Path != "/c/abs" || v.Content != "welcome" {
		t.Fatal(v, err)
	}
	if _, err := browse("/loop"); domain.CodeOf(err) != domain.CodeInvalid {
		t.Fatal(err)
	}
	f.body = []byte{'E', 0, 'L'}
	if v, _ := browse("/c/abs"); !v.Binary || v.Content != "" {
		t.Fatal(v)
	}
	f.body = make([]byte, fileViewLimit+5)
	for i := range f.body {
		f.body[i] = 'x'
	}
	if v, _ := browse("/c/abs"); !v.Truncated || len(v.Content) != fileViewLimit {
		t.Fatal(len(v.Content))
	}
}

func (f fakeShells) ContainerFiles(_ context.Context, _ ports.Target, _, _, dir string) ([]string, error) {
	if dir == f.broken {
		return nil, domain.NewError(domain.CodeUnreachable, "lost", nil)
	}
	names, ok := f.dirs[dir]
	if !ok {
		return nil, domain.NewError(domain.CodeNotFound, "missing", nil)
	}
	return names, nil
}

type fakeShells struct {
	ports.NodeInspector
	dirs   map[string][]string
	broken string
}

func TestShells(t *testing.T) {
	w := newWorld()
	shells := func(f fakeShells) ([]string, error) {
		return NewInspector(w.targets, f).Shells(context.Background(), "c", "n", "id")
	}
	got, err := shells(fakeShells{dirs: map[string][]string{"/": nil, "/bin": {"sh", "ls"}, "/usr/bin": {"sh", "bash"}}})
	if err != nil || !slices.Equal(got, []string{"/usr/bin/bash", "/bin/sh"}) {
		t.Fatal(got, err)
	}
	if got, err := shells(fakeShells{dirs: map[string][]string{"/": {"coredns"}}}); err != nil || got == nil || len(got) != 0 {
		t.Fatal(got, err)
	}
	if _, err := shells(fakeShells{}); domain.CodeOf(err) != domain.CodeNotFound {
		t.Fatal(err)
	}
	if _, err := shells(fakeShells{dirs: map[string][]string{"/": nil}, broken: "/bin"}); domain.CodeOf(err) != domain.CodeUnreachable {
		t.Fatal(err)
	}
}
