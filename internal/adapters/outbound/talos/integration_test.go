package talos

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

func TestParseSplitsContexts(t *testing.T) {
	raw := []byte("context: a\ncontexts:\n  a: {endpoints: [1.1.1.1], ca: Q0E=, crt: Yw==, key: aw==}\n  b: {endpoints: [2.2.2.2], ca: Q0Ey, crt: Yw==, key: aw==}\n")
	got, err := Parse(raw)
	if err != nil || len(got) != 2 || got[0].Context != "a" || got[0].Identity == got[1].Identity {
		t.Fatalf("%+v %v", got, err)
	}
	if s := string(got[0].Credentials.Talosconfig); strings.Contains(s, "2.2.2.2") {
		t.Fatal("data of the other cluster leaked")
	}
	if _, err := Parse([]byte("a: [")); domain.CodeOf(err) != domain.CodeInvalid {
		t.Fatal(err)
	}
}

// TestLive only reads from the real cluster given by TALOS_TEST_CONFIG.
func TestLive(t *testing.T) {
	path := os.Getenv("TALOS_TEST_CONFIG")
	if path == "" {
		t.Skip("TALOS_TEST_CONFIG is not set")
	}
	cands, err := ConfigFile{}.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	cl, _ := domain.NewCluster(cands[0], path, time.Now())
	target := ports.Target{Cluster: cl, Credentials: cands[0].Credentials}
	c := New()
	defer c.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	members, err := c.Members(ctx, target)
	if err != nil || len(members) == 0 {
		t.Fatal(members, err)
	}
	var cps []string
	for _, m := range members {
		addr := domain.PickAddress(m.Addresses, nil, "")
		if m.Role == domain.RoleControlPlane {
			cps = append(cps, addr)
		}
		info, err := c.NodeIdentity(ctx, target, addr)
		if err != nil || info.TalosVersion == "" {
			t.Fatal(info, err)
		}
		cnt, err := c.Counters(ctx, target, addr)
		if err != nil || cnt.MemTotal == 0 || cnt.CPUTotal == 0 || cnt.Cores == 0 {
			t.Fatal(cnt, err)
		}
		if st, err := c.NodeStatus(ctx, target, addr); err != nil || st.Stage == "" {
			t.Fatal(st, err)
		}
		disks, err := c.Disks(ctx, target, addr)
		if err != nil {
			t.Fatal(err)
		}
		svcs, err := c.Services(ctx, target, addr)
		if err != nil || len(svcs) == 0 {
			t.Fatal(svcs, err)
		}
		t.Logf("%s %v role=%s info=%+v rx=%d disks=%v services=%d", m.Hostname, m.Addresses, m.Role, info, cnt.RxBytes, disks, len(svcs))
	}
	etcd, err := c.Etcd(ctx, target, cps)
	if err != nil || len(etcd.Members) == 0 || !etcd.Members[0].Healthy {
		t.Fatal(etcd, err)
	}
	t.Logf("etcd=%+v", etcd)
	if kc, err := c.Kubeconfig(ctx, target); err != nil || !strings.Contains(string(kc), "server:") {
		t.Fatal(err)
	}
	for _, svc := range []string{"kubelet", KernelLog} {
		lctx, stop := context.WithTimeout(ctx, 3*time.Second)
		n := 0
		_ = c.Logs(lctx, target, cps[0], svc, 20, func(string) { n++ })
		stop()
		t.Logf("%s: %d lines", svc, n)
		if n == 0 && svc != KernelLog {
			t.Fatal("no log arrived")
		}
	}
}
