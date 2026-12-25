package talos

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/cosi-project/runtime/pkg/safe"
	"github.com/cosi-project/runtime/pkg/state"
	"github.com/distribution/reference"
	"github.com/siderolabs/talos/pkg/machinery/api/common"
	machineapi "github.com/siderolabs/talos/pkg/machinery/api/machine"
	"github.com/siderolabs/talos/pkg/machinery/client"
	"github.com/siderolabs/talos/pkg/machinery/constants"
	"github.com/siderolabs/talos/pkg/machinery/resources/etcd"
	"github.com/siderolabs/talos/pkg/machinery/resources/k8s"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

// pinnedLabel marks the images containerd excludes from garbage collection.
const pinnedLabel = "io.cri-containerd.pinned"

func containerd(store domain.ImageStore) *common.ContainerdInstance {
	if store == domain.ImagesSystem {
		return systemContainerd()
	}
	return &common.ContainerdInstance{Driver: common.ContainerDriver_CRI, Namespace: common.ContainerdNamespace_NS_CRI}
}

func (c *Client) PodContainers(ctx context.Context, t ports.Target, node string) ([]domain.Container, error) {
	return c.containers(ctx, t, node, constants.K8sContainerdNamespace, common.ContainerDriver_CRI)
}

func (c *Client) SystemContainers(ctx context.Context, t ports.Target, node string) ([]domain.Container, error) {
	return c.containers(ctx, t, node, constants.SystemContainerdNamespace, common.ContainerDriver_CONTAINERD)
}

func (c *Client) containers(ctx context.Context, t ports.Target, node, namespace string, driver common.ContainerDriver) ([]domain.Container, error) {
	conn, err := c.conn(t)
	if err != nil {
		return nil, err
	}
	ctx = client.WithNode(ctx, node)
	list, err := conn.Containers(ctx, namespace, driver)
	if err != nil {
		return nil, translate(err)
	}
	stats := map[string]*machineapi.Stat{}
	// Usage information enriches the list; failing to read it is not an error.
	if resp, err := conn.Stats(ctx, namespace, driver); err == nil {
		for _, m := range resp.GetMessages() {
			for _, s := range m.GetStats() {
				stats[s.GetId()] = s
			}
		}
	}
	out := []domain.Container{}
	for _, m := range list.GetMessages() {
		for _, i := range m.GetContainers() {
			state := strings.ToLower(strings.TrimPrefix(i.GetStatus(), "CONTAINER_"))
			item := domain.Container{
				ID: i.GetId(), Runtime: i.GetInternalId(), Name: i.GetName(), Image: i.GetImage(), State: state, Running: state == "running", PID: i.GetPid(),
				Memory: stats[i.GetId()].GetMemoryUsage(), CPUSeconds: float64(stats[i.GetId()].GetCpuUsage()) / float64(time.Second),
			}
			if driver == common.ContainerDriver_CRI {
				item.Pod, item.Sandbox = i.GetPodId(), i.GetPodId() == i.GetId()
			}
			out = append(out, item)
		}
	}
	slices.SortFunc(out, func(a, b domain.Container) int { return strings.Compare(a.ID, b.ID) })
	return out, nil
}

func (c *Client) RestartContainer(ctx context.Context, t ports.Target, node, id string) error {
	conn, err := c.conn(t)
	if err != nil {
		return err
	}
	return translate(conn.Restart(client.WithNode(ctx, node), constants.K8sContainerdNamespace, common.ContainerDriver_CRI, id))
}

func (c *Client) Images(ctx context.Context, t ports.Target, node string, store domain.ImageStore) ([]domain.ImageRef, error) {
	conn, err := c.conn(t)
	if err != nil {
		return nil, err
	}
	stream, err := conn.ImageService().List(client.WithNode(ctx, node), &machineapi.ImageServiceListRequest{Containerd: containerd(store)})
	if err != nil {
		return nil, translate(err)
	}
	out := []domain.ImageRef{}
	for {
		i, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, translate(err)
		}
		_, pinned := i.GetLabels()[pinnedLabel]
		out = append(out, domain.ImageRef{Name: i.GetName(), Digest: i.GetDigest(), Size: i.GetSize(), CreatedAt: i.GetCreatedAt().AsTime(), Pinned: pinned})
	}
}

func (c *Client) ImageUses(ctx context.Context, t ports.Target, node string, store domain.ImageStore) ([]domain.ImageUse, error) {
	if store == domain.ImagesSystem {
		return c.systemImageUses(ctx, t, node)
	}
	list, err := c.PodContainers(ctx, t, node)
	if err != nil {
		return nil, err
	}
	out := make([]domain.ImageUse, 0, len(list))
	for _, i := range list {
		if !i.Sandbox {
			out = append(out, domain.ImageUse{Image: i.Image, By: i.Pod})
		}
	}
	return out, nil
}

// systemImageUses reads the images Talos chose for the kubelet and etcd; these services do not appear in the
// container list.
func (c *Client) systemImageUses(ctx context.Context, t ports.Target, node string) ([]domain.ImageUse, error) {
	conn, err := c.conn(t)
	if err != nil {
		return nil, err
	}
	ctx = client.WithNode(ctx, node)
	var out []domain.ImageUse
	kubelet, err := safe.StateGetByID[*k8s.KubeletSpec](ctx, conn.State(), k8s.KubeletID)
	if err == nil {
		out = append(out, domain.ImageUse{Image: kubelet.TypedSpec().Image, By: "kubelet"})
	} else if !state.IsNotFoundError(err) {
		return nil, translate(err)
	}
	db, err := safe.StateGetByID[*etcd.Spec](ctx, conn.State(), etcd.SpecID)
	if err == nil {
		out = append(out, domain.ImageUse{Image: db.TypedSpec().Image, By: "etcd"})
	} else if !state.IsNotFoundError(err) { // Workers have no etcd.
		return nil, translate(err)
	}
	return out, nil
}

func (c *Client) PullStoreImage(ctx context.Context, t ports.Target, node string, store domain.ImageStore, image string) error {
	// containerd wants the full name: "nginx" becomes docker.io/library/nginx:latest.
	named, err := reference.ParseNormalizedNamed(strings.TrimSpace(image))
	if err != nil {
		return domain.NewError(domain.CodeInvalid, "Invalid image reference: "+image, nil)
	}
	_, err = c.pull(ctx, t, node, containerd(store), reference.TagNameOnly(named).String(), func(string) {})
	return err
}

func (c *Client) RemoveImage(ctx context.Context, t ports.Target, node string, store domain.ImageStore, ref string) error {
	conn, err := c.conn(t)
	if err != nil {
		return err
	}
	_, err = conn.ImageService().Remove(client.WithNode(ctx, node), &machineapi.ImageServiceRemoveRequest{Containerd: containerd(store), ImageRef: ref})
	return translate(err)
}
