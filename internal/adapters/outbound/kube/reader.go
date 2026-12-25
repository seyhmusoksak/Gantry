// Package kube is the adapter that reads only summary information from Kubernetes.
package kube

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"net"
	"slices"
	"strings"
	"sync"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/connrotation"

	"gantry/internal/domain"
)

// idleAfter is how long the watch stays open while nobody is looking.
const idleAfter = time.Minute

const dialTimeout = 30 * time.Second

type entry struct {
	hash    [32]byte
	client  kubernetes.Interface
	conns   *connrotation.Dialer
	watcher *watcher
}

// close only stops the watch; the requests of a running job are not affected.
func (e *entry) close() {
	if e.watcher != nil {
		e.watcher.close()
		e.watcher = nil
	}
}

type Reader struct {
	mu       sync.Mutex
	clusters map[string]*entry
}

func New() *Reader { return &Reader{clusters: map[string]*entry{}} }

func (r *Reader) client(id string, kubeconfig []byte) (kubernetes.Interface, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	e, err := r.entry(id, kubeconfig)
	if err != nil {
		return nil, err
	}
	return e.client, nil
}

// entry is called with r.mu held.
func (r *Reader) entry(id string, kubeconfig []byte) (*entry, error) {
	hash := sha256.Sum256(kubeconfig)
	if e, ok := r.clusters[id]; ok {
		if e.hash == hash {
			return e, nil
		}
		e.close()
	}
	cfg, err := clientcmd.RESTConfigFromKubeConfig(kubeconfig)
	if err != nil {
		return nil, domain.NewError(domain.CodeInvalid, "The kubeconfig could not be read", err)
	}
	conns := connrotation.NewDialer((&net.Dialer{Timeout: dialTimeout, KeepAlive: dialTimeout}).DialContext)
	cfg.Dial = conns.DialContext
	created, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return nil, domain.NewError(domain.CodeInvalid, "The Kubernetes client could not be initialized", err)
	}
	e := &entry{hash: hash, client: created, conns: conns}
	r.clusters[id] = e
	return e, nil
}

func (r *Reader) watch(id string, kubeconfig []byte) (*watcher, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	e, err := r.entry(id, kubeconfig)
	if err != nil {
		return nil, err
	}
	if e.watcher == nil {
		e.watcher = newWatcher(e.client, idleAfter, func(idle *watcher) {
			r.mu.Lock()
			defer r.mu.Unlock()
			if e.watcher == idle {
				e.close()
			}
		})
	}
	e.watcher.idle.Reset(idleAfter)
	return e.watcher, nil
}

// Forget releases the client and the watch of a cluster.
func (r *Reader) Forget(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if e, ok := r.clusters[id]; ok {
		e.close()
		e.conns.CloseAll() // The HTTP client does not close idle connections by itself.
		delete(r.clusters, id)
	}
}

func (r *Reader) Summary(ctx context.Context, clusterID string, kubeconfig []byte, fresh bool) (domain.Kubernetes, error) {
	c, err := r.client(clusterID, kubeconfig)
	if err != nil {
		return domain.Kubernetes{}, err
	}
	// This small request also proves that the API is up; the cached list cannot show that.
	version, err := serverVersion(ctx, c)
	if err != nil {
		return domain.Kubernetes{}, unreachable(ctx, err)
	}
	nodes, pods, err := r.objects(ctx, c, clusterID, kubeconfig, fresh)
	if err != nil {
		return domain.Kubernetes{}, unreachable(ctx, err)
	}
	out := domain.Kubernetes{Available: true, Version: version, PodCount: len(pods), ProblemPods: []domain.ProblemPod{}}
	for _, n := range nodes {
		out.Nodes = append(out.Nodes, kubeNode(*n))
	}
	for _, p := range pods {
		if reason, restarts := podProblem(*p); reason != "" {
			out.ProblemPods = append(out.ProblemPods, domain.ProblemPod{
				Namespace: p.Namespace, Name: p.Name, Node: p.Spec.NodeName, Reason: reason, Restarts: restarts})
		}
	}
	slices.SortFunc(out.ProblemPods, func(a, b domain.ProblemPod) int {
		return strings.Compare(a.Namespace+"/"+a.Name, b.Namespace+"/"+b.Name)
	})
	return out, nil
}

func (r *Reader) objects(ctx context.Context, c kubernetes.Interface, id string, kubeconfig []byte, fresh bool) ([]*corev1.Node, []*corev1.Pod, error) {
	if !fresh {
		w, err := r.watch(id, kubeconfig)
		if err != nil {
			return nil, nil, err
		}
		return w.list(ctx)
	}
	nodes, err := c.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, nil, err
	}
	pods, err := c.CoreV1().Pods("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, nil, err
	}
	return pointers(nodes.Items), pointers(pods.Items), nil
}

func pointers[T any](items []T) []*T {
	out := make([]*T, len(items))
	for i := range items {
		out[i] = &items[i]
	}
	return out
}

func serverVersion(ctx context.Context, c kubernetes.Interface) (string, error) {
	raw, err := c.Discovery().RESTClient().Get().AbsPath("/version").Do(ctx).Raw()
	if err != nil {
		return "", err
	}
	var info struct{ GitVersion string }
	if err := json.Unmarshal(raw, &info); err != nil {
		return "", err
	}
	return info.GitVersion, nil
}

func unreachable(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return domain.NewError(domain.CodeUnreachable, "Request timed out: the Kubernetes API did not respond", nil)
	}
	return domain.NewError(domain.CodeUnreachable, "Kubernetes API error", err)
}

func kubeNode(n corev1.Node) domain.KubeNode {
	out := domain.KubeNode{Name: n.Name, KubeletVersion: n.Status.NodeInfo.KubeletVersion, Unschedulable: n.Spec.Unschedulable}
	for _, a := range n.Status.Addresses {
		if a.Type == corev1.NodeInternalIP {
			out.Addresses = append(out.Addresses, a.Address)
		}
	}
	for _, c := range n.Status.Conditions {
		if c.Type == corev1.NodeReady {
			out.Ready = c.Status == corev1.ConditionTrue
		}
	}
	return out
}

// podProblem returns why the pod is failing, or an empty string if it is not.
func podProblem(p corev1.Pod) (reason string, restarts int32) {
	statuses := slices.Concat(p.Status.InitContainerStatuses, p.Status.ContainerStatuses)
	for _, s := range statuses {
		restarts += s.RestartCount
	}
	if p.Status.Phase == corev1.PodSucceeded {
		return "", restarts
	}
	if p.Status.Phase == corev1.PodFailed {
		if p.Status.Reason != "" {
			return p.Status.Reason, restarts
		}
		return "Failed", restarts
	}
	for _, s := range statuses {
		if w := s.State.Waiting; w != nil && w.Reason != "" && w.Reason != "ContainerCreating" && w.Reason != "PodInitializing" {
			return w.Reason, restarts
		}
	}
	for _, c := range p.Status.Conditions {
		if c.Type == corev1.PodScheduled && c.Status == corev1.ConditionFalse {
			return c.Reason, restarts
		}
	}
	return "", restarts
}
