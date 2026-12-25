package kube

import (
	"context"
	"net/http/httptest"
	"os"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"gantry/internal/domain"
)

func TestPodProblem(t *testing.T) {
	waiting := func(r string) corev1.PodStatus {
		return corev1.PodStatus{Phase: corev1.PodPending, ContainerStatuses: []corev1.ContainerStatus{
			{RestartCount: 3, State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: r}}}}}
	}
	for _, tc := range []struct {
		name string
		st   corev1.PodStatus
		want string
	}{
		{"running", corev1.PodStatus{Phase: corev1.PodRunning}, ""},
		{"completed", corev1.PodStatus{Phase: corev1.PodSucceeded}, ""},
		{"failed", corev1.PodStatus{Phase: corev1.PodFailed}, "Failed"},
		{"crashing", waiting("CrashLoopBackOff"), "CrashLoopBackOff"},
		{"creating", waiting("ContainerCreating"), ""},
		{"unschedulable", corev1.PodStatus{Phase: corev1.PodPending, Conditions: []corev1.PodCondition{
			{Type: corev1.PodScheduled, Status: corev1.ConditionFalse, Reason: "Unschedulable"}}}, "Unschedulable"},
	} {
		if got, _ := podProblem(corev1.Pod{Status: tc.st}); got != tc.want {
			t.Errorf("%s: got %q want %q", tc.name, got, tc.want)
		}
	}
}

func TestFiles(t *testing.T) {
	raw := []byte("apiVersion: v1\nkind: Config\ncurrent-context: admin@lab\ncontexts:\n- name: admin@lab\n  context: {cluster: lab, user: a}\n")
	f := Files{Dir: t.TempDir()}
	path, ctx, err := f.Write("0123456789", "../Lab 1", raw)
	if err != nil || ctx != "admin@lab" || path != f.Dir+"/talos----lab-1-012345.yaml" {
		t.Fatal(path, ctx, err)
	}
	if st, _ := os.Stat(path); st.Mode().Perm() != 0o600 {
		t.Fatal(st.Mode())
	}
	if err := f.Delete("0123456789", "../Lab 1"); err != nil {
		t.Fatal(err)
	}
	if left, _ := os.ReadDir(f.Dir); len(left) != 0 {
		t.Fatal(left)
	}
}

func TestDrainAgainstDeadAPI(t *testing.T) {
	srv := httptest.NewServer(nil)
	raw := []byte("apiVersion: v1\nkind: Config\ncurrent-context: a\ncontexts:\n- name: a\n  context: {cluster: a, user: a}\nclusters:\n- name: a\n  cluster: {server: '" + srv.URL + "'}\n")
	srv.Close()
	r := New()
	if err := r.Drain(context.Background(), "c", raw, "n", nil); domain.CodeOf(err) != domain.CodeUnreachable {
		t.Fatalf("was not treated as retryable: %v", err)
	}
}

func TestOrphan(t *testing.T) {
	yes := true
	owned := metav1.ObjectMeta{OwnerReferences: []metav1.OwnerReference{{Controller: &yes}}}
	static := metav1.ObjectMeta{Annotations: map[string]string{corev1.MirrorPodAnnotationKey: "x"}}
	for name, tc := range map[string]struct {
		pod  corev1.Pod
		want bool
	}{
		"orphan":   {corev1.Pod{}, true},
		"owned":    {corev1.Pod{ObjectMeta: owned}, false},
		"static":   {corev1.Pod{ObjectMeta: static}, false},
		"finished": {corev1.Pod{Status: corev1.PodStatus{Phase: corev1.PodSucceeded}}, false},
	} {
		if orphan(tc.pod) != tc.want {
			t.Errorf("%s: want %v", name, tc.want)
		}
	}
}
