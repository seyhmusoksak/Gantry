package launcher

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestOpenTerminalUsesPreferredTerminal(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "log")
	fake := "#!/bin/sh\necho \"$@\" > " + log + ".tmp && mv " + log + ".tmp " + log + "\n"
	if err := os.WriteFile(filepath.Join(dir, "myterm"), []byte(fake), 0o700); err != nil { //nolint:gosec // will be executed
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	t.Setenv("TERMINAL", "myterm")
	if err := (Launcher{ScriptDir: dir}).terminal("k9s", "#!/bin/sh\n"); err != nil {
		t.Fatal(err)
	}
	want := "-e " + filepath.Join(dir, "k9s.command") + "\n"
	for deadline := time.Now().Add(3 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if got, err := os.ReadFile(log); err == nil {
			if string(got) != want {
				t.Fatalf("got %q want %q", got, want)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("terminal did not open")
		}
	}
}
