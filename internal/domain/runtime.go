package domain

import (
	"slices"
	"strings"
	"time"
)

// ImageStore is one of the two separate image stores on a node.
type ImageStore string

const (
	ImagesKubernetes ImageStore = "kubernetes" // pod images
	ImagesSystem     ImageStore = "system"     // kubelet, etcd and installer images
)

// Container is a running or finished container on the node.
type Container struct {
	ID      string `json:"id"`
	Runtime string `json:"runtimeId"` // containerd ID
	Name    string `json:"name"`
	Image   string `json:"image"`
	State   string `json:"state"`
	Running bool   `json:"running"`
	PID     uint32 `json:"pid"`
	Memory  uint64 `json:"memory"`
	// CPU is the percentage of a single core; it is empty until the second sample.
	CPU        *float64 `json:"cpu"`
	CPUSeconds float64  `json:"-"`
	Pod        string   `json:"-"` // namespace/name; empty if it does not belong to a pod
	Sandbox    bool     `json:"-"`
}

// Pod groups the containers on the node by Kubernetes pod.
type Pod struct {
	Namespace  string      `json:"namespace"`
	Name       string      `json:"name"`
	Containers []Container `json:"containers"`
}

// NodeContainers are all containers on the node.
type NodeContainers struct {
	Pods   []Pod       `json:"pods"`
	System []Container `json:"system"` // Talos's own containers
}

// GroupPods groups containers into pods; the sandbox that holds the network of the pod is not shown.
func GroupPods(containers []Container) []Pod {
	byPod := map[string]*Pod{}
	for _, c := range containers {
		p := byPod[c.Pod]
		if p == nil {
			namespace, name, _ := strings.Cut(c.Pod, "/")
			p = &Pod{Namespace: namespace, Name: name, Containers: []Container{}}
			byPod[c.Pod] = p
		}
		if !c.Sandbox {
			p.Containers = append(p.Containers, c)
		}
	}
	out := make([]Pod, 0, len(byPod))
	for _, p := range byPod {
		// Running ones first; finished init containers come last.
		slices.SortFunc(p.Containers, func(a, b Container) int {
			if a.Running != b.Running {
				if a.Running {
					return -1
				}
				return 1
			}
			return strings.Compare(a.Name+a.ID, b.Name+b.ID)
		})
		out = append(out, *p)
	}
	slices.SortFunc(out, func(a, b Pod) int {
		return strings.Compare(a.Namespace+"/"+a.Name, b.Namespace+"/"+b.Name)
	})
	return out
}

// ImageRef is a single name in the store; one image can have several names.
type ImageRef struct {
	Name      string
	Digest    string
	Size      int64
	CreatedAt time.Time
	Pinned    bool
}

// NodeImage groups all names that point to the same content.
type NodeImage struct {
	Digest    string    `json:"digest"`
	Names     []string  `json:"names"` // names that mean something to the user
	Size      int64     `json:"size"`
	CreatedAt time.Time `json:"createdAt"`
	UsedBy    []string  `json:"usedBy"`
	// Pinned is an image the runtime reserves for itself (pause).
	Pinned bool     `json:"pinned"`
	Refs   []string `json:"-"` // all names in the store; removal deletes all of them
}

// Removable reports that removing it affects nothing that is running.
func (i NodeImage) Removable() bool { return len(i.UsedBy) == 0 && !i.Pinned }

// ImageUse describes who uses an image.
type ImageUse struct{ Image, By string }

// CollectImages groups names by content and marks who uses them.
func CollectImages(refs []ImageRef, uses []ImageUse) []NodeImage {
	byDigest := map[string]*NodeImage{}
	for _, r := range refs {
		img := byDigest[r.Digest]
		if img == nil {
			img = &NodeImage{Digest: r.Digest, Names: []string{}, UsedBy: []string{}, CreatedAt: r.CreatedAt}
			byDigest[r.Digest] = img
		}
		img.Refs = append(img.Refs, r.Name)
		img.Size, img.Pinned = max(img.Size, r.Size), img.Pinned || r.Pinned
	}
	out := make([]NodeImage, 0, len(byDigest))
	for _, img := range byDigest {
		for _, u := range uses {
			if (u.Image == img.Digest || slices.Contains(img.Refs, u.Image)) && !slices.Contains(img.UsedBy, u.By) {
				img.UsedBy = append(img.UsedBy, u.By)
			}
		}
		img.Names = displayNames(img.Refs)
		slices.Sort(img.Refs)
		slices.Sort(img.UsedBy)
		out = append(out, *img)
	}
	slices.SortFunc(out, func(a, b NodeImage) int {
		return strings.Compare(strings.Join(append(slices.Clone(a.Names), a.Digest), " "), strings.Join(append(slices.Clone(b.Names), b.Digest), " "))
	})
	return out
}

// displayNames selects the tagged names; if no tag is left, it returns the repository name without the
// digest.
func displayNames(refs []string) []string {
	tagged, untagged := []string{}, []string{}
	for _, r := range refs {
		if strings.HasPrefix(r, "sha256:") {
			continue
		}
		if repo, _, digested := strings.Cut(r, "@"); digested {
			untagged = append(untagged, repo)
		} else {
			tagged = append(tagged, r)
		}
	}
	if len(tagged) == 0 {
		tagged = untagged
	}
	slices.Sort(tagged)
	return slices.Compact(tagged)
}

// ImageCleanup is the result of a removal.
type ImageCleanup struct {
	Removed int   `json:"removed"`
	Freed   int64 `json:"freed"`
}
