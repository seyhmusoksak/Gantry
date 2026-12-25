package launcher

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestFreelensURL(t *testing.T) {
	// md5("/home/x/.kube/a.yaml:admin@lab")
	want := "freelens://app/cluster/3be9ea82dfd0226fa67835f6fd26e99d"
	if got := FreelensURL("/home/x/.kube/a.yaml", "admin@lab"); got != want {
		t.Fatalf("got %s want %s", got, want)
	}
}

func TestScriptQuotesHostileContext(t *testing.T) {
	evil := `x'; touch /tmp/pwned; echo '$(id)`
	out, err := exec.Command("/bin/sh", "-c", "printf %s "+quote(evil)).Output()
	if err != nil || strings.TrimSpace(string(out)) != evil {
		t.Fatalf("%q %v", out, err)
	}
	if s := k9sScript("/bin/k9s", "/a b/c", evil); !strings.Contains(s, quote(evil)) || !strings.Contains(s, "'/a b/c'") {
		t.Fatal(s)
	}
}

// TestShellScriptRuns verifies that the script passes KUBECONFIG on to the user's own shell.
func TestShellScriptRuns(t *testing.T) {
	dir := t.TempDir()
	shell, script := filepath.Join(dir, "shell"), filepath.Join(dir, "run")
	for path, content := range map[string]string{shell: "#!/bin/sh\necho \"$1 $KUBECONFIG\"\n", script: shellScript("/a b/c", "admin@lab")} {
		if err := os.WriteFile(path, []byte(content), 0o700); err != nil { //nolint:gosec // will be executed
			t.Fatal(err)
		}
	}
	cmd := exec.Command(script)
	cmd.Env = []string{"SHELL=" + shell, "TERM=xterm", "PATH=" + os.Getenv("PATH")}
	out, err := cmd.Output()
	if err != nil || !strings.Contains(string(out), "Connected cluster: admin@lab\n-i /a b/c\n") {
		t.Fatalf("%q %v", out, err)
	}
}
