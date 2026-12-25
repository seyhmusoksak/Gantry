package domain

import (
	"slices"
	"testing"
)

func TestCollectImages(t *testing.T) {
	refs := []ImageRef{
		{Name: "docker.io/library/nginx:1.29", Digest: "sha256:n", Size: 10},
		{Name: "docker.io/library/nginx@sha256:n", Digest: "sha256:n", Size: 10},
		{Name: "sha256:cfg-n", Digest: "sha256:n", Size: 10},
		{Name: "docker.io/library/old@sha256:o", Digest: "sha256:o"},
		{Name: "sha256:cfg-o", Digest: "sha256:o"},
		{Name: "registry.k8s.io/pause:3.10.2", Digest: "sha256:p", Pinned: true},
	}
	// A container refers to an image that lost its tag only by its ID; it must still count as in use.
	got := CollectImages(refs, []ImageUse{{"sha256:cfg-o", "ns/a"}, {"sha256:cfg-o", "ns/a"}, {"other:1", "ns/b"}})
	if len(got) != 3 {
		t.Fatalf("%+v", got)
	}
	nginx, old, pause := got[0], got[1], got[2]
	if !slices.Equal(nginx.Names, []string{"docker.io/library/nginx:1.29"}) || len(nginx.Refs) != 3 || nginx.Size != 10 || !nginx.Removable() {
		t.Fatalf("%+v", nginx)
	}
	if !slices.Equal(old.Names, []string{"docker.io/library/old"}) || !slices.Equal(old.UsedBy, []string{"ns/a"}) || old.Removable() {
		t.Fatalf("%+v", old)
	}
	if pause.Removable() {
		t.Fatal("a reserved image looked removable")
	}
}

func TestGroupPods(t *testing.T) {
	got := GroupPods([]Container{
		{ID: "b/p", Pod: "b/p", Sandbox: true},
		{ID: "a/p", Pod: "a/p", Sandbox: true},
		{ID: "a/p:init:1", Name: "init", Pod: "a/p"},
		{ID: "a/p:web:2", Name: "web", Pod: "a/p", Running: true},
	})
	if len(got) != 2 || got[0].Namespace != "a" || got[0].Name != "p" || len(got[0].Containers) != 2 || got[0].Containers[0].Name != "web" {
		t.Fatalf("%+v", got)
	}
	if got[1].Containers == nil || len(got[1].Containers) != 0 {
		t.Fatal("a pod without containers must appear with an empty list")
	}
}
