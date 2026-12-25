package talos

import (
	"strings"
	"testing"
)

func TestCompatibility(t *testing.T) {
	for _, tc := range []struct{ talos, kubernetes, want string }{
		{"v1.15.0", "v1.38.0", ""},
		{"v1.15.0", "v1.20.0", "does not support Kubernetes"},
		{"v1.99.0", "v1.38.0", "Update Gantry first"}, // A version the library does not know is not accepted.
	} {
		err := Compatibility{}.Supports(tc.talos, tc.kubernetes)
		if (err == nil) != (tc.want == "") || err != nil && !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s + %s: %v", tc.talos, tc.kubernetes, err)
		}
	}
}
