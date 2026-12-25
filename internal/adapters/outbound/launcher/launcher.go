// Package launcher opens installed Kubernetes tools connected to the cluster.
package launcher

import (
	"crypto/md5" //nolint:gosec // The format of Freelens cluster IDs; not used for security.
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

type Launcher struct {
	// ScriptDir is where the short-lived files run by the terminal are written.
	ScriptDir string
}

func (l Launcher) Available() []ports.Tool {
	out := []ports.Tool{}
	if freelensInstalled() {
		out = append(out, ports.ToolFreelens)
	}
	if !hasTerminal() {
		return out
	}
	if find("k9s") != "" {
		out = append(out, ports.ToolK9s)
	}
	if find("kubectl") != "" {
		out = append(out, ports.ToolShell)
	}
	return out
}

func (l Launcher) Launch(tool ports.Tool, kubeconfig, contextName string) error {
	switch tool {
	case ports.ToolFreelens:
		return openFreelens(kubeconfig, contextName)
	case ports.ToolK9s:
		bin := find("k9s")
		if bin == "" {
			return domain.NewError(domain.CodeToolMissing, "k9s is not installed", nil)
		}
		return l.terminal("k9s", k9sScript(bin, kubeconfig, contextName))
	case ports.ToolShell:
		return l.terminal("kubectl", shellScript(kubeconfig, contextName))
	}
	return domain.NewError(domain.CodeInvalid, "Unknown tool: "+string(tool), nil)
}

// FreelensURL is a link that leads directly to the cluster Freelens found under ~/.kube. Freelens computes
// its ID as md5("file path:context").
func FreelensURL(kubeconfig, contextName string) string {
	sum := md5.Sum([]byte(kubeconfig + ":" + contextName)) //nolint:gosec
	return "freelens://app/cluster/" + hex.EncodeToString(sum[:])
}

func openFreelens(kubeconfig, contextName string) error {
	if !freelensInstalled() {
		return domain.NewError(domain.CodeToolMissing, "Freelens is not installed", nil)
	}
	// If the link is opened before Freelens notices the file, the cluster is not found.
	if exec.Command("pgrep", "-ix", "freelens").Run() != nil {
		if err := startFreelens(); err != nil {
			return err
		}
		time.Sleep(6 * time.Second)
	} else if st, err := os.Stat(kubeconfig); err == nil && time.Since(st.ModTime()) < 5*time.Second {
		time.Sleep(2 * time.Second)
	}
	return openURL(FreelensURL(kubeconfig, contextName))
}

func (l Launcher) terminal(name, script string) error {
	if err := os.MkdirAll(l.ScriptDir, 0o700); err != nil {
		return domain.NewError(domain.CodeInternal, "The terminal script could not be written", err)
	}
	path := filepath.Join(l.ScriptDir, name+".command")
	if err := os.WriteFile(path, []byte(script), 0o700); err != nil { //nolint:gosec // must be executable
		return domain.NewError(domain.CodeInternal, "The terminal script could not be written", err)
	}
	return openTerminal(path)
}

func k9sScript(bin, kubeconfig, contextName string) string {
	return "#!/bin/sh\nexec " + quote(bin) + " --kubeconfig " + quote(kubeconfig) + " --context " + quote(contextName) + "\n"
}

func shellScript(kubeconfig, contextName string) string {
	return "#!/bin/sh\nexport KUBECONFIG=" + quote(kubeconfig) + "\nclear\nprintf '%s\\n' " +
		quote("Connected cluster: "+contextName) + "\nexec \"${SHELL:-/bin/sh}\" -i\n"
}

// quote makes a value safe for the shell; the context name comes from outside.
func quote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// find also looks in searchDirs besides PATH; applications started from the desktop can have an incomplete
// PATH.
func find(name string) string {
	if p, err := exec.LookPath(name); err == nil {
		return p
	}
	for _, dir := range searchDirs {
		p := filepath.Join(dir, name)
		if st, err := os.Stat(p); err == nil && !st.IsDir() && st.Mode()&0o111 != 0 {
			return p
		}
	}
	return ""
}

func run(name string, args ...string) error {
	if out, err := exec.Command(name, args...).CombinedOutput(); err != nil {
		return domain.NewError(domain.CodeInternal, "The application could not be opened: "+strings.TrimSpace(string(out)), err)
	}
	return nil
}
