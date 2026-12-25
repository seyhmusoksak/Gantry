// Package power keeps the computer awake during long jobs.
package power

import (
	"os"
	"os/exec"
	"strconv"
	"syscall"
)

// Awake uses systemd-inhibit. If the application crashes, tail exits and the inhibitor is released by itself.
type Awake struct{}

func (Awake) Hold() func() {
	cmd := exec.Command("systemd-inhibit", "--what=sleep:idle", "--who=Gantry", "--why=A cluster operation is in progress", "--mode=block",
		"tail", "-f", "/dev/null", "--pid="+strconv.Itoa(os.Getpid()))
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} // Allows tail to be stopped together with it.
	if cmd.Start() != nil {
		return func() {} // The job must continue even if sleep cannot be prevented.
	}
	return func() {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
		_ = cmd.Wait()
	}
}
