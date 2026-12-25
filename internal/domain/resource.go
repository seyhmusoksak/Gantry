package domain

import "time"

// ResourceType is a type of resource kept by Talos (talosctl get rd).
type ResourceType struct {
	Type      string   `json:"type"` // e.g. LinkStatuses.net.talos.dev
	Name      string   `json:"name"` // e.g. LinkStatus
	Group     string   `json:"group"`
	Namespace string   `json:"namespace"`
	Aliases   []string `json:"aliases"`
	Columns   []string `json:"columns"`
	// Sensitive types can contain private keys; their content is returned only on explicit request.
	Sensitive bool `json:"sensitive"`
}

// Resource is the summary of a resource shown in the list. Cells are in the same order as the Columns field
// of the type.
type Resource struct {
	Namespace string    `json:"namespace"`
	ID        string    `json:"id"`
	Version   string    `json:"version"`
	Phase     string    `json:"phase"`
	Updated   time.Time `json:"updated"`
	Cells     []string  `json:"cells"`
}

// ResourceDetail is a resource as YAML. If Hidden is set, the content was left empty because it is sensitive.
type ResourceDetail struct {
	Resource
	Owner   string    `json:"owner"`
	Created time.Time `json:"created"`
	Labels  []string  `json:"labels"`
	YAML    string    `json:"yaml"`
	Hidden  bool      `json:"hidden"`
}
