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

// TestLiveRuntime only reads, like TestLive; it covers containers, images, processes, network and files.
func TestLiveRuntime(t *testing.T) {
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
	for _, m := range members {
		node := domain.PickAddress(m.Addresses, nil, "")
		pods, err := c.PodContainers(ctx, target, node)
		if err != nil || len(pods) == 0 {
			t.Fatal(len(pods), err)
		}
		system, err := c.SystemContainers(ctx, target, node)
		if err != nil || len(system) == 0 {
			t.Fatal(len(system), err)
		}
		running := 0
		for _, p := range domain.GroupPods(pods) {
			for _, k := range p.Containers {
				if k.Running {
					running++
					if k.Memory == 0 || k.CPUSeconds == 0 {
						t.Errorf("no usage: %+v", k)
					}
					if names, err := c.ContainerFiles(ctx, target, node, k.Runtime, "/"); err != nil || len(names) == 0 {
						t.Errorf("files of %s could not be read: %v", k.Name, err)
					}
				}
			}
		}
		for _, store := range []domain.ImageStore{domain.ImagesKubernetes, domain.ImagesSystem} {
			refs, err := c.Images(ctx, target, node, store)
			if err != nil {
				t.Fatal(err)
			}
			uses, err := c.ImageUses(ctx, target, node, store)
			if err != nil {
				t.Fatal(err)
			}
			images := domain.CollectImages(refs, uses)
			for _, u := range uses {
				found := false
				for _, i := range images {
					for _, by := range i.UsedBy {
						found = found || by == u.By && !i.Removable()
					}
				}
				if !found {
					t.Errorf("%s: %s uses an image that matched nothing: %s", store, u.By, u.Image)
				}
			}
			free := 0
			for _, i := range images {
				if i.Removable() {
					free++
				}
			}
			t.Logf("%s %s: %d names, %d images, %d unused", node, store, len(refs), len(images), free)
		}
		procs, err := c.Processes(ctx, target, node)
		if err != nil || len(procs) == 0 {
			t.Fatal(len(procs), err)
		}
		disks, err := c.BlockDevices(ctx, target, node)
		if err != nil || len(disks) == 0 {
			t.Fatal(disks, err)
		}
		net, err := c.Network(ctx, target, node)
		if err != nil || len(net.Links) == 0 || len(net.Routes) == 0 || len(net.Connections) == 0 {
			t.Fatal(net, err)
		}
		t.Logf("%s: %d running containers, %d processes, %d connections", node, running, len(procs), len(net.Connections))
		for _, l := range net.Links[:min(3, len(net.Links))] {
			t.Logf("%+v", l)
		}
		t.Logf("%+v %+v", net.Routes, net.Connections[:min(3, len(net.Connections))])
		self, entries, err := c.ListFiles(ctx, target, node, "/etc")
		if err != nil || !self.Dir || len(entries) == 0 {
			t.Fatal(self, entries, err)
		}
		raw, err := c.ReadFile(ctx, target, node, "/etc/os-release", 20)
		if err != nil || len(raw) != 20 || !strings.Contains(string(raw), "NAME") {
			t.Fatalf("%q %v", raw, err)
		}
		if _, _, err := c.ListFiles(ctx, target, node, "/missing"); domain.CodeOf(err) != domain.CodeNotFound {
			t.Fatal(err)
		}
	}
}
