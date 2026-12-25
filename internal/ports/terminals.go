package ports

import (
	"context"
	"io"

	"gantry/internal/domain"
)

// TerminalIO is the input and output of a remote shell. Closing Input closes the shell as well.
type TerminalIO struct {
	Input  io.Reader
	Output io.Writer
	Resize <-chan domain.TerminalSize
}

// NodeShells opens a shell on the node itself and returns when the shell exits.
type NodeShells interface {
	NodeShell(ctx context.Context, t Target, node, image string, tty TerminalIO) error
}

// PodShells opens a shell in a container of the pod or in a debug container added next to it.
type PodShells interface {
	PodShell(ctx context.Context, clusterID string, kubeconfig []byte, shell domain.ShellRequest, tty TerminalIO) error
}

// Dashboards shows the given nodes in Talos's own terminal dashboard.
type Dashboards interface {
	Dashboard(ctx context.Context, t Target, nodes []string, tty TerminalIO) error
}
