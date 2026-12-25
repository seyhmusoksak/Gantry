package kube

import (
	"context"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

func TestWatcherFollowsChangesAndStopsWhenIdle(t *testing.T) {
	pod := func(name string) *corev1.Pod {
		return &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "d", Annotations: map[string]string{"large": "data"}}}
	}
	c := fake.NewClientset(pod("a"))
	idle := make(chan struct{})
	w := newWatcher(c, 300*time.Millisecond, func(w *watcher) { w.close(); close(idle) })
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, pods, err := w.list(ctx); err != nil || len(pods) != 1 || pods[0].Annotations != nil {
		t.Fatal(pods, err)
	}
	time.Sleep(50 * time.Millisecond) // the fake client starts the watch after the list
	if _, err := c.CoreV1().Pods("d").Create(ctx, pod("b"), metav1.CreateOptions{}); err != nil {
		t.Fatal(err)
	}
	for {
		if _, pods, _ := w.list(ctx); len(pods) == 2 {
			break
		}
		if ctx.Err() != nil {
			t.Fatal("the new pod did not appear")
		}
		time.Sleep(10 * time.Millisecond)
	}
	select {
	case <-idle:
	case <-ctx.Done():
		t.Fatal("the unused watcher did not close")
	}
}
