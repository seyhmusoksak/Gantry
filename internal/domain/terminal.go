package domain

import "strings"

// TerminalRequest describes the terminal to open in the application. If Dashboard is set, the Talos dashboard
// for these nodes opens; if Pod is set, a container shell. If both are empty, the shell runs on the node
// itself, in a privileged container started from NodeImage.
type TerminalRequest struct {
	ClusterID string        `json:"clusterId"`
	Node      string        `json:"node"`
	NodeImage string        `json:"nodeImage"`
	Pod       *ShellRequest `json:"pod"`
	Dashboard []string      `json:"dashboard"`
}

func (r TerminalRequest) Validate() error {
	if len(r.Dashboard) > 0 {
		for _, node := range r.Dashboard {
			if node == "" || strings.HasPrefix(node, "-") || strings.ContainsAny(node, ", \t\n") {
				return NewError(CodeInvalid, "Invalid node address: "+node, nil)
			}
		}
		return nil
	}
	if r.Pod != nil {
		return r.Pod.Validate()
	}
	if r.Node == "" {
		return NewError(CodeInvalid, "No node selected", nil)
	}
	if image := strings.TrimSpace(r.NodeImage); image == "" || strings.ContainsAny(image, " \t\n") {
		return NewError(CodeInvalid, "Invalid image reference: "+r.NodeImage, nil)
	}
	return nil
}

type TerminalSize struct {
	Cols uint16
	Rows uint16
}
