package app

import (
	"context"
	"fmt"
	"slices"
	"time"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

const (
	imagePullLimit   = 15 * time.Minute
	imageRemoveLimit = 5 * time.Minute
	// Talos gives the container 10 seconds to stop and does not answer until it has.
	restartLimit = 30 * time.Second
)

// Runtime manages the containers and images on a node; it is the counterpart of crictl.
type Runtime struct {
	targets *Targets
	runtime ports.ContainerRuntime
	pods    ports.PodManager
	jobs    *Jobs
	timeout time.Duration
	cpu     cpuSampler
}

func NewRuntime(targets *Targets, runtime ports.ContainerRuntime, pods ports.PodManager, jobs *Jobs) *Runtime {
	return &Runtime{targets: targets, runtime: runtime, pods: pods, jobs: jobs, timeout: defaultProbeTimeout}
}

func (r *Runtime) Containers(ctx context.Context, clusterID, node string) (domain.NodeContainers, error) {
	target, err := r.targets.Resolve(clusterID)
	if err != nil {
		return domain.NodeContainers{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	pods, err := r.runtime.PodContainers(ctx, target, node)
	if err != nil {
		return domain.NodeContainers{}, err
	}
	system, err := r.runtime.SystemContainers(ctx, target, node)
	if err != nil {
		return domain.NodeContainers{}, err
	}
	seconds := map[string]float64{}
	for _, list := range [][]domain.Container{pods, system} {
		for _, c := range list {
			seconds[c.ID] = c.CPUSeconds
		}
	}
	percent := r.cpu.percent(clusterID+"/"+node, time.Now(), seconds)
	for _, list := range [][]domain.Container{pods, system} {
		for i := range list {
			list[i].CPU = percent(list[i].ID)
		}
	}
	return domain.NodeContainers{Pods: domain.GroupPods(pods), System: system}, nil
}

// idle returns the connection information of the cluster when no upgrade is running.
func (r *Runtime) idle(clusterID string) (ports.Target, error) {
	if err := r.jobs.EnsureIdle(clusterID); err != nil {
		return ports.Target{}, err
	}
	return r.targets.Resolve(clusterID)
}

// RestartContainer stops the container; the kubelet starts it again according to the policy of the pod.
func (r *Runtime) RestartContainer(ctx context.Context, clusterID, node, id string) error {
	target, err := r.idle(clusterID)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, restartLimit)
	defer cancel()
	return r.runtime.RestartContainer(ctx, target, node, id)
}

// DeletePod deletes the pod through Kubernetes. It asks for confirmation if the pod will not come back.
func (r *Runtime) DeletePod(ctx context.Context, clusterID, namespace, name string, acknowledged bool) error {
	target, err := r.idle(clusterID)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	raw, err := r.targets.Kubeconfig(ctx, target)
	if err != nil {
		return err
	}
	return r.pods.DeletePod(ctx, clusterID, raw, namespace, name, acknowledged)
}

func (r *Runtime) Images(ctx context.Context, clusterID, node string, store domain.ImageStore) ([]domain.NodeImage, error) {
	target, err := r.targets.Resolve(clusterID)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	return r.images(ctx, target, node, store)
}

// images does not return the list if usage information is unavailable; otherwise an image in use would look
// unused.
func (r *Runtime) images(ctx context.Context, target ports.Target, node string, store domain.ImageStore) ([]domain.NodeImage, error) {
	if store != domain.ImagesKubernetes && store != domain.ImagesSystem {
		return nil, domain.NewError(domain.CodeInvalid, "Unknown image store: "+string(store), nil)
	}
	uses, err := r.runtime.ImageUses(ctx, target, node, store)
	if err != nil {
		return nil, err
	}
	refs, err := r.runtime.Images(ctx, target, node, store)
	if err != nil {
		return nil, err
	}
	return domain.CollectImages(refs, uses), nil
}

func (r *Runtime) PullImage(ctx context.Context, clusterID, node string, store domain.ImageStore, image string) error {
	target, err := r.idle(clusterID)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, imagePullLimit)
	defer cancel()
	return r.runtime.PullStoreImage(ctx, target, node, store, image)
}

// RemoveImages removes the given images. An image in use is removed only with acknowledged; usage is checked
// again here, right before removal, because Talos does not check it.
func (r *Runtime) RemoveImages(ctx context.Context, clusterID, node string, store domain.ImageStore, digests []string, acknowledged bool) (domain.ImageCleanup, error) {
	var out domain.ImageCleanup
	target, err := r.idle(clusterID)
	if err != nil {
		return out, err
	}
	ctx, cancel := context.WithTimeout(ctx, imageRemoveLimit)
	defer cancel()
	images, err := r.images(ctx, target, node, store)
	if err != nil {
		return out, err
	}
	var chosen []domain.NodeImage
	for _, img := range images {
		if !slices.Contains(digests, img.Digest) {
			continue
		}
		if !img.Removable() && !acknowledged {
			return out, domain.NewError(domain.CodeRiskNotAcked, "No images were deleted. This image is in use: "+imageName(img), nil)
		}
		chosen = append(chosen, img)
	}
	if len(chosen) == 0 {
		return out, domain.NewError(domain.CodeNotFound, "The image no longer exists on the node", nil)
	}
	for _, img := range chosen {
		for _, ref := range img.Refs {
			if err := r.runtime.RemoveImage(ctx, target, node, store, ref); err != nil && domain.CodeOf(err) != domain.CodeNotFound {
				return out, fmt.Errorf("%s could not be deleted (images deleted: %d): %w", imageName(img), out.Removed, err)
			}
		}
		out.Removed++
		out.Freed += img.Size
	}
	return out, nil
}

func imageName(i domain.NodeImage) string {
	if len(i.Names) > 0 {
		return i.Names[0]
	}
	return i.Digest
}
