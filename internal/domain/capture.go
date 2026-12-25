package domain

import (
	"net/netip"
	"strings"
	"time"
)

// Packet is a one-line summary of a captured packet.
type Packet struct {
	Index    int       `json:"index"`
	At       time.Time `json:"at"`
	Protocol string    `json:"protocol"`
	Source   string    `json:"source"`
	Target   string    `json:"target"`
	Length   int       `json:"length"`
	Info     string    `json:"info"`
}

// CaptureRequest is a capture request, the counterpart of a tcpdump call. Filter uses tcpdump syntax.
type CaptureRequest struct {
	Interface   string `json:"interface"`
	Filter      string `json:"filter"`
	Promiscuous bool   `json:"promiscuous"`
	// IncludeAPI also captures the application's own Talos traffic.
	IncludeAPI bool `json:"includeApi"`
}

// FullFilter leaves out the Talos API traffic. Every captured packet arrives from the node over that same
// connection, so including it would make the capture feed itself.
func (r CaptureRequest) FullFilter() string {
	filter := strings.TrimSpace(r.Filter)
	switch {
	case r.IncludeAPI:
		return filter
	case filter == "":
		return "not port 50000"
	}
	return "(" + filter + ") and not port 50000"
}

// CaptureLink selects the interface that carries traffic to the address: the one whose network contains the
// address, otherwise the first physical interface.
func CaptureLink(links []Link, address string) string {
	addr, err := netip.ParseAddr(address)
	fallback := ""
	for _, l := range links {
		if fallback == "" && l.Physical && l.Up {
			fallback = l.Name
		}
		for _, a := range l.Addresses {
			if p, perr := netip.ParsePrefix(a); err == nil && perr == nil && !p.IsSingleIP() && p.Contains(addr) {
				return l.Name
			}
		}
	}
	return fallback
}
