package launcher

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

type screen struct {
	mu sync.Mutex
	bytes.Buffer
}

func (s *screen) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.Buffer.Write(p)
}

// TestMain redirects a test process reopened for the dashboard to the given script instead of the real
// dashboard.
func TestMain(m *testing.M) {
	if script := os.Getenv("DASHBOARD_SCRIPT"); script != "" && len(os.Args) > 1 && os.Args[1] == dashboardArg {
		cmd := exec.Command("/bin/sh", append([]string{"-c", script, "sh"}, os.Args[1:]...)...)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
		cmd.ExtraFiles = []*os.File{os.NewFile(3, "talosconfig")}
		if cmd.Run() != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// TestDashboardIsBuiltIn verifies that the command and the flags we use exist inside the application.
func TestDashboardIsBuiltIn(t *testing.T) {
	old := os.Args
	defer func() { os.Args = old }()
	os.Args = []string{"Gantry"}
	if ran, _ := RunDashboard(); ran {
		t.Fatal("a normal launch was taken for the dashboard")
	}
	config := filepath.Join(t.TempDir(), "talosconfig")
	if err := os.WriteFile(config, []byte("context: missing\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	os.Args = []string{"Gantry", dashboardArg, "--talosconfig", config, "--nodes", "10.0.0.1"}
	if ran, err := RunDashboard(); !ran || err == nil || !strings.Contains(err.Error(), "endpoints") {
		t.Fatal(ran, err)
	}
}

func runDashboard(t *testing.T, ctx context.Context, script string) (string, error) {
	t.Helper()
	t.Setenv("DASHBOARD_SCRIPT", script)
	sizes := make(chan domain.TerminalSize, 1)
	sizes <- domain.TerminalSize{Cols: 91, Rows: 33}
	out := &screen{}
	target := ports.Target{Credentials: domain.Credentials{Talosconfig: []byte("context: lab\n")}}
	err := Launcher{}.Dashboard(ctx, target, []string{"10.0.0.1", "10.0.0.2"}, ports.TerminalIO{Input: strings.NewReader("q\n"), Output: out, Resize: sizes})
	return out.String(), err
}

func TestDashboardRunsInTerminal(t *testing.T) {
	out, err := runDashboard(t, t.Context(), `echo "$@"; cat "$3"; stty size; read key; echo "key=$key"`)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{dashboardArg + " --talosconfig /dev/fd/3 --nodes 10.0.0.1,10.0.0.2", "context: lab", "33 91", "key=q"} {
		if !strings.Contains(out, want) {
			t.Errorf("%q is missing:\n%s", want, out)
		}
	}
}

func TestDashboardStops(t *testing.T) {
	if _, err := runDashboard(t, t.Context(), "exit 3"); err == nil {
		t.Fatal("the failed exit was not reported")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, _ = runDashboard(t, ctx, "exec sleep 20")
	if time.Since(start) > 5*time.Second {
		t.Fatal("the closed dashboard kept running")
	}
}
