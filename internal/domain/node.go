package domain

import (
	"net/netip"
	"slices"
)

type Role string

const (
	RoleControlPlane Role = "controlplane"
	RoleWorker       Role = "worker"
	RoleUnknown      Role = "unknown"
)

// Member is a member reported by the cluster itself.
type Member struct {
	Hostname  string
	Addresses []string
	Role      Role
}

// Node is the current state of a machine.
type Node struct {
	Address      string   `json:"address"`
	Hostname     string   `json:"hostname"`
	Role         Role     `json:"role"`
	Reachable    bool     `json:"reachable"`
	Error        string   `json:"error,omitempty"`
	TalosVersion string   `json:"talosVersion"`
	Arch         string   `json:"arch"`
	Stage        string   `json:"stage"`
	Ready        bool     `json:"ready"`
	Unmet        []string `json:"unmet"`
	// The Kubernetes fields stay empty if the Kubernetes API cannot be reached.
	KubeName       string `json:"-"`
	KubeletVersion string `json:"kubeletVersion"`
	KubeReady      *bool  `json:"kubeReady"`
	Unschedulable  bool   `json:"unschedulable"`
}

// Service is a Talos service on the node.
type Service struct {
	ID      string `json:"id"`
	State   string `json:"state"`
	Healthy *bool  `json:"healthy"`
	Message string `json:"message"`
}

// PickAddress selects the address that belongs to the node among the addresses of a member.
//
// Control plane nodes can also report the shared virtual IP (VIP) as their own address. The VIP can move to
// another node, so it is never used as a node address; the only exception is when there is no other address.
func PickAddress(addresses, known []string, apiHost string) string {
	var candidates []string
	for _, a := range addresses {
		if a != apiHost {
			candidates = append(candidates, a)
		}
	}
	if len(candidates) == 0 {
		candidates = addresses
	}
	for _, a := range candidates {
		if slices.Contains(known, a) {
			return a
		}
	}
	for _, a := range candidates {
		if ip, err := netip.ParseAddr(a); err == nil && ip.Is4() {
			return a
		}
	}
	if len(candidates) > 0 {
		return candidates[0]
	}
	return ""
}
