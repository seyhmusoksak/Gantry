package kube

import (
	"context"
	"sync"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/client-go/informers"
	"k8s.io/client-go/kubernetes"
	listers "k8s.io/client-go/listers/core/v1"
	"k8s.io/client-go/tools/cache"
)

// watcher fetches the node and pod lists once and then only listens for changes.
type watcher struct {
	nodes  listers.NodeLister
	pods   listers.PodLister
	synced []cache.InformerSynced
	stop   func()
	idle   *time.Timer
}

// newWatcher calls onIdle if it is not used for the idle duration.
func newWatcher(c kubernetes.Interface, idle time.Duration, onIdle func(*watcher)) *watcher {
	factory := informers.NewSharedInformerFactoryWithOptions(c, 0, informers.WithTransform(trim))
	nodes, pods := factory.Core().V1().Nodes(), factory.Core().V1().Pods()
	w := &watcher{
		nodes: nodes.Lister(), pods: pods.Lister(),
		synced: []cache.InformerSynced{nodes.Informer().HasSynced, pods.Informer().HasSynced},
	}
	done := make(chan struct{})
	w.stop = sync.OnceFunc(func() { close(done) })
	w.idle = time.AfterFunc(idle, func() { onIdle(w) })
	factory.Start(done)
	return w
}

func (w *watcher) close() {
	w.idle.Stop()
	w.stop()
}

func (w *watcher) list(ctx context.Context) ([]*corev1.Node, []*corev1.Pod, error) {
	if !cache.WaitForCacheSync(ctx.Done(), w.synced...) {
		return nil, nil, context.DeadlineExceeded
	}
	nodes, err := w.nodes.List(labels.Everything())
	if err != nil {
		return nil, nil, err
	}
	pods, err := w.pods.List(labels.Everything())
	return nodes, pods, err
}

// trim keeps only the fields shown on screen in memory.
func trim(obj any) (any, error) {
	switch o := obj.(type) {
	case *corev1.Pod:
		return &corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{Name: o.Name, Namespace: o.Namespace, UID: o.UID, ResourceVersion: o.ResourceVersion},
			Spec:       corev1.PodSpec{NodeName: o.Spec.NodeName},
			Status: corev1.PodStatus{Phase: o.Status.Phase, Reason: o.Status.Reason, Conditions: o.Status.Conditions,
				InitContainerStatuses: trimContainers(o.Status.InitContainerStatuses), ContainerStatuses: trimContainers(o.Status.ContainerStatuses)},
		}, nil
	case *corev1.Node:
		return &corev1.Node{
			ObjectMeta: metav1.ObjectMeta{Name: o.Name, UID: o.UID, ResourceVersion: o.ResourceVersion},
			Spec:       corev1.NodeSpec{Unschedulable: o.Spec.Unschedulable},
			Status:     corev1.NodeStatus{Addresses: o.Status.Addresses, Conditions: o.Status.Conditions, NodeInfo: o.Status.NodeInfo},
		}, nil
	}
	return obj, nil
}

func trimContainers(in []corev1.ContainerStatus) []corev1.ContainerStatus {
	out := make([]corev1.ContainerStatus, len(in))
	for i, s := range in {
		out[i] = corev1.ContainerStatus{RestartCount: s.RestartCount, State: corev1.ContainerState{Waiting: s.State.Waiting}}
	}
	return out
}
