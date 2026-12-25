package app

import (
	"net/url"
	"strings"
)

// serverAddress returns the first "server:" address in a kubeconfig. It is read as text to avoid depending on
// a YAML library for a single line.
func serverAddress(kubeconfig []byte) string {
	for line := range strings.Lines(string(kubeconfig)) {
		if value, ok := strings.CutPrefix(strings.TrimSpace(line), "server:"); ok {
			return strings.Trim(strings.TrimSpace(value), `"'`)
		}
	}
	return ""
}

// serverHost is the host part of that address.
func serverHost(kubeconfig []byte) string {
	u, err := url.Parse(serverAddress(kubeconfig))
	if err != nil {
		return ""
	}
	return u.Hostname()
}
