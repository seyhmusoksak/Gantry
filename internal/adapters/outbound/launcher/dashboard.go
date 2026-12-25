package launcher

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/creack/pty"
	talosctl "github.com/siderolabs/talos/cmd/talosctl/cmd/talos"
	"github.com/spf13/cobra"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

// An application started with dashboardArg runs the Talos dashboard instead of a window.
const dashboardArg = "talos-dashboard"

// RunDashboard runs the dashboard and returns true if the process was started for it. The talosctl command is
// compiled into the application and does not have to be installed.
func RunDashboard() (bool, error) {
	if len(os.Args) < 2 || os.Args[1] != dashboardArg {
		return false, nil
	}
	i := slices.IndexFunc(talosctl.Commands, func(c *cobra.Command) bool { return c.Name() == "dashboard" })
	if i < 0 {
		return true, errors.New("dashboard command not found")
	}
	cmd := talosctl.Commands[i]
	cmd.SilenceUsage, cmd.SilenceErrors = true, true
	cmd.SetArgs(os.Args[2:])
	return true, cmd.ExecuteContext(context.Background())
}

// Dashboard opens Talos's own terminal dashboard. Because it controls the whole terminal, the application
// starts itself as a separate process.
func (l Launcher) Dashboard(ctx context.Context, t ports.Target, nodes []string, tty ports.TerminalIO) error {
	self, err := os.Executable()
	if err != nil {
		return domain.NewError(domain.CodeInternal, "The Talos dashboard could not be started", err)
	}
	// The talosconfig is read from a pipe so that keys are not written to disk; 3 is the first entry of
	// ExtraFiles.
	config, writer, err := os.Pipe()
	if err != nil {
		return domain.NewError(domain.CodeInternal, "The Talos dashboard could not be started", err)
	}
	go func() {
		_, _ = writer.Write(t.Credentials.Talosconfig)
		_ = writer.Close()
	}()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	cmd := exec.CommandContext(ctx, self, dashboardArg, "--talosconfig", "/dev/fd/3", "--nodes", strings.Join(nodes, ","))
	cmd.ExtraFiles = []*os.File{config}
	cmd.Env = append(os.Environ(), "TERM=xterm-256color", "COLORTERM=truecolor", "LC_ALL="+utf8Locale)
	size := <-tty.Resize
	screen, err := pty.StartWithSize(cmd, &pty.Winsize{Cols: size.Cols, Rows: size.Rows})
	_ = config.Close()
	if err != nil {
		return domain.NewError(domain.CodeInternal, "The Talos dashboard could not be started", err)
	}
	defer screen.Close() //nolint:errcheck
	go func() {
		for {
			select {
			case s := <-tty.Resize:
				_ = pty.Setsize(screen, &pty.Winsize{Cols: s.Cols, Rows: s.Rows})
			case <-ctx.Done():
				return
			}
		}
	}()
	go func() { _, _ = io.Copy(screen, tty.Input) }()
	_, _ = io.Copy(tty.Output, screen) // When the process exits, reading the PTY ends with an error; Wait reports the result.
	var exit *exec.ExitError
	if err := cmd.Wait(); errors.As(err, &exit) {
		return domain.NewError(domain.CodeInternal, "The Talos dashboard ended unexpectedly", nil)
	}
	return nil
}
