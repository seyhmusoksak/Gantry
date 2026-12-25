package ports

import (
	"io"

	"gantry/internal/domain"
)

// BackupStore keeps backups in files that only the user can read.
type BackupStore interface {
	// Create leaves no file behind if reading fails.
	Create(clusterID string, kind domain.BackupKind, node string, content io.Reader) (domain.Backup, error)
	List(clusterID string) ([]domain.Backup, error)
	Path(clusterID, id string) (string, error)
	Open(clusterID, id string) (io.ReadCloser, error)
	Delete(clusterID, id string) error
}

// FileRevealer shows a file in the file manager.
type FileRevealer interface {
	Reveal(path string) error
}

// Awake keeps the computer awake during a long job.
type Awake interface {
	Hold() (release func())
}

type Tool string

const (
	ToolFreelens Tool = "freelens"
	ToolK9s      Tool = "k9s"
	ToolShell    Tool = "shell"
)

// ToolLauncher opens installed tools connected to the cluster.
type ToolLauncher interface {
	Available() []Tool
	Launch(tool Tool, kubeconfigPath, contextName string) error
}

// KubeconfigStore writes a separate kubeconfig file per cluster for external tools.
type KubeconfigStore interface {
	Write(clusterID, clusterName string, kubeconfig []byte) (path, contextName string, err error)
	Delete(clusterID, clusterName string) error
}
