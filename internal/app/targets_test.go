package app

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

// freshCerts returns a different kubeconfig on every call, like the real Talos.
type freshCerts struct {
	ports.TalosReader
	arrived sync.WaitGroup
	mu      sync.Mutex
	calls   int
}

func (f *freshCerts) Kubeconfig(context.Context, ports.Target) ([]byte, error) {
	f.arrived.Done()
	f.arrived.Wait() // Both requests must overlap during generation.
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	return fmt.Appendf(nil, "certificate-%d", f.calls), nil
}

func TestConcurrentCallersShareOneKubeconfig(t *testing.T) {
	talos := &freshCerts{}
	talos.arrived.Add(2)
	targets := NewTargets(nil, nil, nil, talos)
	var (
		wg  sync.WaitGroup
		got [2]string
	)
	for i := range got {
		wg.Go(func() {
			raw, err := targets.Kubeconfig(context.Background(), ports.Target{Cluster: domain.Cluster{ID: "a"}})
			if err != nil {
				t.Error(err)
			}
			got[i] = string(raw)
		})
	}
	wg.Wait()
	if got[0] != got[1] {
		t.Fatalf("the requests received different kubeconfigs: %v", got)
	}
}

func TestMissingCredentialsAreReadFromSource(t *testing.T) {
	w := newWorld()
	id := domain.ClusterID("ca-a")
	w.repo.m[id] = domain.Cluster{ID: id, Name: "lab", Source: "/lab/talosconfig"}

	w.source.out = []domain.ClusterCandidate{candidate("b", "ca-b")}
	if _, err := w.targets.Resolve(id); domain.CodeOf(err) != domain.CodeNotFound || len(w.secrets.m) != 1 {
		t.Fatalf("credentials of another cluster were used: %v", err)
	}
	w.source.out = append(w.source.out, candidate("a", "ca-a"))
	got, err := w.targets.Resolve(id)
	if err != nil || string(got.Credentials.Talosconfig) != "ca-a" || w.source.path != "/lab/talosconfig" {
		t.Fatalf("not read from the source: %+v %v", got, err)
	}
	if string(w.secrets.m[id].Talosconfig) != "ca-a" {
		t.Fatal("the credentials that were read were not stored")
	}
}
