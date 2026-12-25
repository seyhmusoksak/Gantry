package kube

import (
	"context"
	"os"
	"testing"
	"time"
)

// TestLive only reads from the real cluster given by KUBE_TEST_CONFIG.
func TestLive(t *testing.T) {
	path := os.Getenv("KUBE_TEST_CONFIG")
	if path == "" {
		t.Skip("KUBE_TEST_CONFIG is not set")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	r := New()
	defer r.Forget("live")
	for _, fresh := range []bool{true, false, false} {
		start := time.Now()
		got, err := r.Summary(ctx, "live", raw, fresh)
		if err != nil || !got.Available || got.Version == "" || len(got.Nodes) == 0 {
			t.Fatalf("%+v %v", got, err)
		}
		t.Logf("fresh=%v %v nodes=%d pods=%d failing=%d", fresh, time.Since(start), len(got.Nodes), got.PodCount, len(got.ProblemPods))
	}
}
