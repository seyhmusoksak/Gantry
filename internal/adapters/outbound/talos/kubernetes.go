package talos

import (
	"bytes"
	"context"
	"strings"
	"sync"
	"time"

	"github.com/siderolabs/go-kubernetes/kubernetes/ssa"
	"github.com/siderolabs/go-kubernetes/kubernetes/upgrade"
	"github.com/siderolabs/talos/pkg/cluster"
	k8s "github.com/siderolabs/talos/pkg/cluster/kubernetes"
	"github.com/siderolabs/talos/pkg/machinery/config/encoder"
	"github.com/siderolabs/talos/pkg/machinery/constants"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

const manifestTimeout = 5 * time.Minute

// UpgradeKubernetes uses the same code and defaults as talosctl upgrade-k8s.
func (c *Client) UpgradeKubernetes(ctx context.Context, t ports.Target, endpoint, from, to string, onStage, onLine func(string)) error {
	conn, err := c.conn(t)
	if err != nil {
		return err
	}
	path, err := upgrade.NewPath(strings.TrimPrefix(from, "v"), strings.TrimPrefix(to, "v"))
	if err != nil {
		return domain.NewError(domain.CodeInvalid, "The Kubernetes version could not be parsed", err)
	}
	// The provider is not closed because the connection belongs to the application.
	clients := &cluster.ConfigClientProvider{DefaultClient: conn}
	provider := struct {
		cluster.ClientProvider
		cluster.K8sProvider
	}{clients, &cluster.KubernetesClient{ClientProvider: clients, ForceEndpoint: endpoint}}

	out := &lineWriter{emit: func(line string) {
		if stage := stageOf(line); stage != "" {
			onStage(stage)
		}
		onLine(line)
	}}
	defer out.flush()
	err = k8s.Upgrade(ctx, &provider, k8s.UpgradeOptions{
		Path: path, LogOutput: out, PrePullImages: true, UpgradeKubelet: true,
		EncoderOpt:             encoder.WithComments(encoder.CommentsDisabled),
		KubeletImage:           constants.KubeletImage,
		APIServerImage:         constants.KubernetesAPIServerImage,
		ControllerManagerImage: constants.KubernetesControllerManagerImage,
		SchedulerImage:         constants.KubernetesSchedulerImage,
		ProxyImage:             constants.KubeProxyImage,
		ReconcileTimeout:       manifestTimeout,
		InventoryPolicy:        ssa.InventoryPolicyAdoptIfNoInventory,
	})
	if err != nil {
		return domain.NewError(domain.CodeInternal, "The Kubernetes upgrade was interrupted. Start it again to resume", err)
	}
	return nil
}

// stageOf returns the name of the stage if the line written by the library starts a new one.
func stageOf(line string) string {
	for _, s := range []struct{ mark, stage string }{
		{": pre-pulling ", domain.StageKubeImages},
		{`updating "kube-apiserver" to version`, domain.StageKubeAPIServer},
		{`updating "kube-controller-manager" to version`, domain.StageKubeController},
		{`updating "kube-scheduler" to version`, domain.StageKubeScheduler},
		{"updating kube-proxy to version", domain.StageKubeProxy},
		{"updating kubelet to version", domain.StageKubelet},
		{"updating manifests", domain.StageKubeManifests},
	} {
		if strings.Contains(line, s.mark) {
			return s.stage
		}
	}
	return ""
}

// lineWriter passes on what is written line by line. The library can write a message without a newline, so
// each write without one also counts as a separate line.
type lineWriter struct {
	mu   sync.Mutex
	buf  bytes.Buffer
	emit func(string)
}

func (w *lineWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.buf.Write(p)
	w.drain()
	return len(p), nil
}

func (w *lineWriter) flush() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.drain()
}

func (w *lineWriter) drain() {
	for line := range strings.Lines(w.buf.String()) {
		if line = strings.TrimSpace(line); line != "" {
			w.emit(line)
		}
	}
	w.buf.Reset()
}
