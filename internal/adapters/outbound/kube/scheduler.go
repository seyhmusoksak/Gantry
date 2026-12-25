package kube

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"sync/atomic"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/kubectl/pkg/drain"

	"gantry/internal/domain"
)

const podTimeout = 5 * time.Minute

func (r *Reader) SetSchedulable(ctx context.Context, clusterID string, kubeconfig []byte, node string, schedulable bool) error {
	c, err := r.client(clusterID, kubeconfig)
	if err != nil {
		return err
	}
	n, err := c.CoreV1().Nodes().Get(ctx, node, metav1.GetOptions{})
	if err == nil {
		err = drain.RunCordonOrUncordon(helper(ctx, c, nil), n, !schedulable)
	}
	if err != nil {
		return classify("The node's scheduling state could not be changed", err)
	}
	return nil
}

func (r *Reader) DrainBlockers(ctx context.Context, clusterID string, kubeconfig []byte, node string) ([]string, error) {
	c, err := r.client(clusterID, kubeconfig)
	if err != nil {
		return nil, err
	}
	pods, err := c.CoreV1().Pods("").List(ctx, metav1.ListOptions{FieldSelector: "spec.nodeName=" + node})
	if err != nil {
		return nil, unreachable(ctx, err)
	}
	var out []string
	for _, p := range pods.Items {
		if orphan(p) {
			out = append(out, p.Namespace+"/"+p.Name)
		}
	}
	return out, nil
}

// DeletePod does the same as kubectl delete pod without waiting for it to finish.
func (r *Reader) DeletePod(ctx context.Context, clusterID string, kubeconfig []byte, namespace, name string, acknowledged bool) error {
	c, err := r.client(clusterID, kubeconfig)
	if err != nil {
		return err
	}
	p, err := c.CoreV1().Pods(namespace).Get(ctx, name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		return domain.NewError(domain.CodeNotFound, "The pod no longer exists", nil)
	}
	if err != nil {
		return classify("The pod could not be read", err)
	}
	if _, static := p.Annotations[corev1.MirrorPodAnnotationKey]; static {
		return domain.NewError(domain.CodeInvalid, "This is a static pod managed by Talos and cannot be deleted. Restart its container instead", nil)
	}
	if orphan(*p) && !acknowledged {
		return domain.NewError(domain.CodeRiskNotAcked, "This pod has no controller and will not be recreated after deletion", nil)
	}
	// The UID condition prevents deleting another pod created with the same name in the meantime.
	if err := c.CoreV1().Pods(namespace).Delete(ctx, name, metav1.DeleteOptions{Preconditions: &metav1.Preconditions{UID: &p.UID}}); err != nil {
		return classify("The pod could not be deleted", err)
	}
	return nil
}

func (r *Reader) PodIP(ctx context.Context, clusterID string, kubeconfig []byte, namespace, name string) (string, error) {
	c, err := r.client(clusterID, kubeconfig)
	if err != nil {
		return "", err
	}
	p, err := c.CoreV1().Pods(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return "", classify("The pod could not be read", err)
	}
	if p.Status.PodIP == "" {
		return "", domain.NewError(domain.CodeNotFound, "The pod has not been assigned an address", nil)
	}
	return p.Status.PodIP, nil
}

// orphan recognizes a pod without a controller that would recreate it.
func orphan(p corev1.Pod) bool {
	_, static := p.Annotations[corev1.MirrorPodAnnotationKey]
	finished := p.Status.Phase == corev1.PodSucceeded || p.Status.Phase == corev1.PodFailed
	return !static && !finished && metav1.GetControllerOf(&p) == nil
}

func (r *Reader) Drain(ctx context.Context, clusterID string, kubeconfig []byte, node string, onLine func(string)) error {
	cfg, err := clientcmd.RESTConfigFromKubeConfig(kubeconfig)
	if err != nil {
		return domain.NewError(domain.CodeInvalid, "The kubeconfig could not be read", err)
	}
	// Tracked separately here because kubectl's drain code turns connection errors into plain text.
	var disconnected atomic.Bool
	cfg.Wrap(func(next http.RoundTripper) http.RoundTripper {
		return roundTripper(func(req *http.Request) (*http.Response, error) {
			resp, err := next.RoundTrip(req)
			if err != nil {
				disconnected.Store(true)
			}
			return resp, err
		})
	})
	c, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return domain.NewError(domain.CodeInvalid, "The Kubernetes client could not be initialized", err)
	}
	if err := drain.RunNodeDrain(helper(ctx, c, onLine), node); err != nil {
		if disconnected.Load() {
			return domain.NewError(domain.CodeUnreachable, "The connection to the Kubernetes API was lost while draining the node", err)
		}
		return classify("The node could not be drained", err)
	}
	return nil
}

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// classify separates errors that occur because the API is unreachable and may pass from the others.
func classify(message string, err error) error {
	var transport *url.Error
	if errors.As(err, &transport) || apierrors.IsServiceUnavailable(err) || apierrors.IsServerTimeout(err) || apierrors.IsTimeout(err) {
		return domain.NewError(domain.CodeUnreachable, message+": the Kubernetes API is not responding", err)
	}
	return domain.NewError(domain.CodeInternal, message, err)
}

func helper(ctx context.Context, c kubernetes.Interface, onLine func(string)) *drain.Helper {
	out := lines(onLine)
	return &drain.Helper{
		Ctx: ctx, Client: c, Out: out, ErrOut: out,
		GracePeriodSeconds: -1, IgnoreAllDaemonSets: true, DeleteEmptyDirData: true, Timeout: podTimeout,
	}
}

type lines func(string)

func (l lines) Write(p []byte) (int, error) {
	if l != nil {
		l(string(p))
	}
	return len(p), nil
}
