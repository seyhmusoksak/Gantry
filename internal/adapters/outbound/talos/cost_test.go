package talos

import (
	"context"
	"os"
	"testing"
	"time"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

// TestCost measures how long a single read takes and what polling costs the node in CPU (read-only).
func TestCost(t *testing.T) {
	path := os.Getenv("TALOS_COST_CONFIG")
	if path == "" {
		t.Skip("TALOS_COST_CONFIG is not set")
	}
	cands, err := ConfigFile{}.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	cl, _ := domain.NewCluster(cands[0], path, time.Now())
	target := ports.Target{Cluster: cl, Credentials: cands[0].Credentials}
	c := New()
	defer c.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 75*time.Second)
	defer cancel()
	members, err := c.Members(ctx, target)
	if err != nil {
		t.Fatal(err)
	}
	node := ""
	for _, m := range members {
		if m.Role == domain.RoleControlPlane {
			node = domain.PickAddress(m.Addresses, cl.Endpoints, "")
		}
		t.Log(m.Hostname, m.Role, m.Addresses)
	}
	timed := func(name string, f func() error) {
		start := time.Now()
		for range 5 {
			if err := f(); err != nil {
				t.Fatal(name, err)
			}
		}
		t.Logf("%-10s %v/call", name, (time.Since(start) / 5).Round(time.Millisecond))
	}
	timed("members", func() error { _, err := c.Members(ctx, target); return err })
	timed("identity", func() error { _, err := c.NodeIdentity(ctx, target, node); return err })
	timed("status", func() error { _, err := c.NodeStatus(ctx, target, node); return err })
	timed("disks", func() error { _, err := c.Disks(ctx, target, node); return err })
	timed("counters", func() error { _, err := c.Counters(ctx, target, node); return err })
	timed("etcd", func() error { _, err := c.Etcd(ctx, target, []string{node}); return err })

	busy := func(poll func()) float64 {
		a, _ := c.Counters(ctx, target, node)
		for end := time.Now().Add(15 * time.Second); time.Now().Before(end); {
			if poll != nil {
				poll()
			}
			time.Sleep(3 * time.Second)
		}
		b, _ := c.Counters(ctx, target, node)
		return (b.CPUBusy - a.CPUBusy) / (b.CPUTotal - a.CPUTotal) * 100
	}
	idle := busy(nil)
	old := busy(func() { // Without the cache: everything on every round.
		_, _ = c.Members(ctx, target)
		_, _ = c.NodeIdentity(ctx, target, node)
		_, _ = c.NodeStatus(ctx, target, node)
		_, _ = c.Etcd(ctx, target, []string{node})
		_, _ = c.Counters(ctx, target, node)
		_, _ = c.Disks(ctx, target, node)
	})
	now := busy(func() { // A regular round with the cache.
		_, _ = c.NodeStatus(ctx, target, node)
		_, _ = c.Counters(ctx, target, node)
	})
	t.Logf("control plane CPU: idle %%%.2f, without cache %%%.2f, with cache %%%.2f", idle, old, now)
}
