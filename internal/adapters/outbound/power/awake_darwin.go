// Package power keeps the computer awake during long jobs.
package power

import (
	"os"
	"os/exec"
	"strconv"
)

// Awake uses caffeinate from macOS. If the application crashes, caffeinate exits by itself.
type Awake struct{}

func (Awake) Hold() func() {
	cmd := exec.Command("/usr/bin/caffeinate", "-i", "-s", "-w", strconv.Itoa(os.Getpid()))
	if cmd.Start() != nil {
		return func() {} // The job must continue even if sleep cannot be prevented.
	}
	return func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}
}
