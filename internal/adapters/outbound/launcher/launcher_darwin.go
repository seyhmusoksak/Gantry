package launcher

import (
	"os"

	"gantry/internal/domain"
)

const (
	utf8Locale  = "en_US.UTF-8"
	freelensApp = "/Applications/Freelens.app"
	opener      = "/usr/bin/open"
)

var searchDirs = []string{"/opt/homebrew/bin", "/usr/local/bin", "/usr/bin"}

func freelensInstalled() bool {
	_, err := os.Stat(freelensApp)
	return err == nil
}

func startFreelens() error { return run(opener, "-a", freelensApp) }

func openURL(url string) error { return run(opener, url) }

func hasTerminal() bool { return true }

// openTerminal runs the .command file in the user's terminal application.
func openTerminal(script string) error { return run(opener, script) }

// Reveal shows the file selected in Finder.
func (l Launcher) Reveal(path string) error {
	if err := run(opener, "-R", path); err != nil {
		return domain.NewError(domain.CodeInternal, "The file manager could not be opened", err)
	}
	return nil
}
