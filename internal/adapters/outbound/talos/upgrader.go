package talos

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"github.com/cosi-project/runtime/pkg/safe"
	"github.com/cosi-project/runtime/pkg/state"
	"github.com/siderolabs/talos/pkg/images"
	"github.com/siderolabs/talos/pkg/machinery/api/common"
	machineapi "github.com/siderolabs/talos/pkg/machinery/api/machine"
	"github.com/siderolabs/talos/pkg/machinery/client"
	"github.com/siderolabs/talos/pkg/machinery/compatibility"
	"github.com/siderolabs/talos/pkg/machinery/resources/runtime"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

const pullProgressPeriod = 2 * time.Second

// containerPlatform is the platform name of Talos running in Docker, which cannot be upgraded.
const containerPlatform = "container"

func systemContainerd() *common.ContainerdInstance {
	return &common.ContainerdInstance{Driver: common.ContainerDriver_CRI, Namespace: common.ContainerdNamespace_NS_SYSTEM}
}

// InstallerImage selects the image of the new version while keeping the schematic, platform and Secure Boot
// information of the node.
func (c *Client) InstallerImage(ctx context.Context, t ports.Target, node, version string) (string, error) {
	conn, err := c.conn(t)
	if err != nil {
		return "", err
	}
	ctx = client.WithNode(ctx, node)
	platform, err := safe.StateGetByID[*runtime.PlatformMetadata](ctx, conn.State(), runtime.PlatformMetadataID)
	if err != nil {
		return "", translate(err)
	}
	name := strings.ToLower(platform.TypedSpec().Platform)
	if name == containerPlatform {
		return "", domain.NewError(domain.CodeInvalid, "Talos running in Docker cannot be upgraded", nil)
	}
	schematic, err := safe.StateGetByID[*runtime.ImageFactorySchematic](ctx, conn.State(), runtime.ImageFactorySchematicID)
	if state.IsNotFoundError(err) {
		return "", domain.NewError(domain.CodeInvalid, "The node was not installed from Image Factory, so the correct installer image cannot be determined", nil)
	}
	if err != nil {
		return "", translate(err)
	}
	host := ""
	if raw := schematic.TypedSpec().APIURL; raw != "" {
		u, err := url.Parse(raw)
		if err != nil || u.Host == "" {
			return "", domain.NewError(domain.CodeInvalid, "The node's Image Factory reference could not be read", err)
		}
		host = u.Host
	}
	security, err := safe.StateGetByID[*runtime.SecurityState](ctx, conn.State(), runtime.SecurityStateID)
	if err != nil {
		return "", translate(err)
	}
	return images.NewInstallerImage(host, name, schematic.TypedSpec().SchematicID, version,
		images.SecureBoot(security.TypedSpec().SecureBoot)), nil
}

func (c *Client) PullImage(ctx context.Context, t ports.Target, node, image string, onLine func(string)) (string, error) {
	return c.pull(ctx, t, node, systemContainerd(), image, onLine)
}

func (c *Client) pull(ctx context.Context, t ports.Target, node string, in *common.ContainerdInstance, image string, onLine func(string)) (string, error) {
	conn, err := c.conn(t)
	if err != nil {
		return "", err
	}
	stream, err := conn.ImageService().Pull(client.WithNode(ctx, node), &machineapi.ImageServicePullRequest{Containerd: in, ImageRef: image})
	if err != nil {
		return "", translate(err)
	}
	name, progress := "", newPullProgress(onLine)
	for {
		resp, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", translate(err)
		}
		if n := resp.GetName(); n != "" {
			name = n
		}
		progress.update(resp.GetPullProgress())
	}
	if name == "" {
		return "", domain.NewError(domain.CodeInternal, "The image was pulled, but the node did not report its name", nil)
	}
	return name, nil
}

// pullProgress turns the layer-by-layer progress into occasional lines with the total size.
type pullProgress struct {
	emit   func(string)
	layers map[string]*machineapi.ImageServicePullLayerProgress
	last   time.Time
}

func newPullProgress(emit func(string)) *pullProgress {
	return &pullProgress{emit: emit, layers: map[string]*machineapi.ImageServicePullLayerProgress{}, last: time.Now()}
}

func (p *pullProgress) update(u *machineapi.ImageServicePullProgress) {
	if u.GetProgress().GetTotal() <= 0 {
		return
	}
	p.layers[u.GetLayerId()] = u.GetProgress()
	if time.Since(p.last) < pullProgressPeriod {
		return
	}
	p.last = time.Now()
	var got, total int64
	for _, l := range p.layers {
		total += l.GetTotal()
		if l.GetStatus() == machineapi.ImageServicePullLayerProgress_DOWNLOADING {
			got += l.GetOffset()
		} else {
			got += l.GetTotal()
		}
	}
	p.emit(fmt.Sprintf("Downloaded %d of %d MB", got>>20, total>>20))
}

func (c *Client) Install(ctx context.Context, t ports.Target, node, image string, onLine func(string)) error {
	conn, err := c.conn(t)
	if err != nil {
		return err
	}
	stream, err := conn.LifecycleService().Upgrade(client.WithNode(ctx, node), &machineapi.LifecycleServiceUpgradeRequest{
		Containerd: systemContainerd(), Source: &machineapi.InstallArtifactsSource{ImageName: image},
	})
	if err != nil {
		return translate(err)
	}
	finished := false
	for {
		resp, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return translate(err)
		}
		switch r := resp.GetProgress().GetResponse().(type) {
		case *machineapi.LifecycleServiceInstallProgress_Message:
			onLine(r.Message)
		case *machineapi.LifecycleServiceInstallProgress_ExitCode:
			if r.ExitCode != 0 {
				return domain.NewError(domain.CodeInternal, fmt.Sprintf("The Talos installer failed with exit code %d", r.ExitCode), nil)
			}
			finished = true
		}
	}
	if !finished { // A stream that closes without an exit code does not count as success.
		return domain.NewError(domain.CodeInternal, "Completion of the installation could not be verified", nil)
	}
	return nil
}

func (c *Client) PowerCycle(ctx context.Context, t ports.Target, node string) error {
	conn, err := c.conn(t)
	if err != nil {
		return err
	}
	return translate(conn.Reboot(client.WithNode(ctx, node), client.WithPowerCycle))
}

func (c *Client) BootID(ctx context.Context, t ports.Target, node string) (string, error) {
	conn, err := c.conn(t)
	if err != nil {
		return "", err
	}
	r, err := conn.Read(client.WithNode(ctx, node), "/proc/sys/kernel/random/boot_id")
	if err != nil {
		return "", translate(err)
	}
	defer r.Close() //nolint:errcheck
	raw, err := io.ReadAll(r)
	if err != nil {
		return "", translate(err)
	}
	return strings.TrimSpace(string(raw)), nil
}

func (c *Client) EtcdSnapshot(ctx context.Context, t ports.Target, node string) (io.ReadCloser, error) {
	conn, err := c.conn(t)
	if err != nil {
		return nil, err
	}
	r, err := conn.EtcdSnapshot(client.WithNode(ctx, node), &machineapi.EtcdSnapshotRequest{})
	return r, translate(err)
}

// Compatibility uses Talos's own compatibility table.
type Compatibility struct{}

func (Compatibility) Supports(talosVersion, kubernetesVersion string) error {
	target, err := compatibility.ParseTalosVersion(&machineapi.VersionInfo{Tag: talosVersion})
	if err != nil {
		return domain.NewError(domain.CodeInvalid, "The Talos version could not be parsed", err)
	}
	k, err := compatibility.ParseKubernetesVersion(strings.TrimPrefix(kubernetesVersion, "v"))
	if err != nil {
		return domain.NewError(domain.CodeInvalid, "The Kubernetes version could not be parsed", err)
	}
	if err := k.SupportedWith(target); err != nil {
		if strings.HasPrefix(err.Error(), "compatibility with version") { // The table does not know this Talos version yet.
			return domain.NewError(domain.CodeInvalid, "This version of Gantry does not support Talos "+talosVersion+" yet. Update Gantry first", nil)
		}
		return domain.NewError(domain.CodeInvalid, "Talos "+talosVersion+" does not support Kubernetes "+kubernetesVersion, nil)
	}
	return nil
}
