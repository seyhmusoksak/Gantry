package talos

import (
	"context"
	"os"
	"testing"
	"time"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

// TestLiveResources reads every type the node knows; the content of sensitive types must not arrive unless
// requested.
func TestLiveResources(t *testing.T) {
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
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Second)
	defer cancel()
	members, err := c.Members(ctx, target)
	if err != nil {
		t.Fatal(err)
	}
	node := domain.PickAddress(members[0].Addresses, nil, "")
	types, err := c.ResourceTypes(ctx, target, node)
	if err != nil || len(types) < 100 {
		t.Fatal(len(types), err)
	}
	items, hidden := 0, 0
	for _, k := range types {
		list, err := c.Resources(ctx, target, node, k.Type)
		if err != nil {
			t.Errorf("%s: %v", k.Type, err)
			continue
		}
		items += len(list)
		for _, r := range list {
			if len(r.Cells) != len(k.Columns) {
				t.Errorf("%s: %d cells, %d columns", k.Type, len(r.Cells), len(k.Columns))
			}
		}
		if len(list) == 0 {
			continue
		}
		d, err := c.Resource(ctx, target, node, k.Type, list[0].Namespace, list[0].ID, false)
		if err != nil {
			t.Errorf("%s/%s: %v", k.Type, list[0].ID, err)
			continue
		}
		if d.Hidden != k.Sensitive || k.Sensitive && d.YAML != "" {
			t.Errorf("%s: sensitive %v, want %v", k.Type, d.Hidden, k.Sensitive)
		}
		if d.Hidden {
			hidden++
		}
	}
	t.Logf("%d types, %d records, %d sensitive types", len(types), items, hidden)
}
