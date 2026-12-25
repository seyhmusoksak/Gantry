package talos

import (
	"slices"
	"testing"

	"gantry/internal/domain"
)

// The lines are in the form written by the Talos v1.15.0 library.
func TestStageOf(t *testing.T) {
	var got []string
	for _, line := range []string{
		`discovered controlplane nodes ["10.0.0.12"]`,
		` > "10.0.0.12": pre-pulling registry.k8s.io/kube-apiserver:v1.37.4`,
		`updating "kube-apiserver" to version "1.37.4"`,
		` > "10.0.0.12": starting update`,
		`updating "kube-controller-manager" to version "1.37.4"`,
		`updating "kube-scheduler" to version "1.37.4"`,
		`updating kube-proxy to version "1.37.4"`,
		`updating kubelet to version "1.37.4"`,
		`updating manifests`,
	} {
		if s := stageOf(line); s != "" {
			got = append(got, s)
		}
	}
	if all := domain.KubernetesStages(); !slices.Equal(got, all[1:len(all)-1]) {
		t.Fatal(got)
	}
}
