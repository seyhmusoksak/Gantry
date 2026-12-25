package launcher

import (
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	"gantry/internal/domain"
)

const (
	utf8Locale      = "C.UTF-8"
	freelensFlatpak = "app.freelens.Freelens"
)

var searchDirs = []string{"/usr/local/bin", "/usr/bin", "/snap/bin", "/home/linuxbrew/.linuxbrew/bin"}

// terminals lists the flag each terminal expects for running a script; the first one found is used.
var terminals = []struct{ name, flag string }{
	{"xdg-terminal-exec", ""},
	{"x-terminal-emulator", "-e"},
	{"gnome-terminal", "--"},
	{"kgx", "--"},
	{"ptyxis", "--"},
	{"konsole", "-e"},
	{"xfce4-terminal", "-x"},
	{"kitty", ""},
	{"alacritty", "-e"},
	{"foot", ""},
	{"xterm", "-e"},
}

// freelens is the command that starts Freelens, installed from a package or from Flatpak.
func freelens() []string {
	if bin := find("freelens"); bin != "" {
		return []string{bin}
	}
	home, _ := os.UserHomeDir()
	for _, dir := range []string{"/var/lib/flatpak", filepath.Join(home, ".local/share/flatpak")} {
		if _, err := os.Stat(filepath.Join(dir, "app", freelensFlatpak)); err == nil {
			return []string{"flatpak", "run", freelensFlatpak}
		}
	}
	return nil
}

func freelensInstalled() bool { return freelens() != nil }

func startFreelens() error { return start(freelens()) }

func openURL(url string) error { return run("xdg-open", url) }

func terminalCommand() []string {
	if name := os.Getenv("TERMINAL"); name != "" {
		if bin := find(name); bin != "" {
			return []string{bin, "-e"}
		}
	}
	for _, t := range terminals {
		if bin := find(t.name); bin != "" {
			if t.flag == "" {
				return []string{bin}
			}
			return []string{bin, t.flag}
		}
	}
	return nil
}

func hasTerminal() bool { return terminalCommand() != nil }

func openTerminal(script string) error {
	command := terminalCommand()
	if command == nil {
		return domain.NewError(domain.CodeToolMissing, "No terminal application was found", nil)
	}
	return start(append(command, script))
}

// start opens the program without waiting for it. It runs in its own session, so it stays open when Gantry
// quits.
func start(command []string) error {
	cmd := exec.Command(command[0], command[1:]...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return domain.NewError(domain.CodeInternal, "The application could not be opened", err)
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

// Reveal shows the file selected; if the file manager does not support that, it opens the directory.
func (l Launcher) Reveal(path string) error {
	file := url.URL{Scheme: "file", Path: path}
	err := run("dbus-send", "--session", "--print-reply", "--dest=org.freedesktop.FileManager1", "/org/freedesktop/FileManager1",
		"org.freedesktop.FileManager1.ShowItems", "array:string:"+file.String(), "string:")
	if err != nil {
		err = run("xdg-open", filepath.Dir(path))
	}
	if err != nil {
		return domain.NewError(domain.CodeInternal, "The file manager could not be opened", err)
	}
	return nil
}
