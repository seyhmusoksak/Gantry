package wailsapi

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

	"gantry/internal/app"
	"gantry/internal/domain"
)

// ClusterService exposes the cluster records to the interface.
type ClusterService struct{ clusters *app.Clusters }

func NewClusterService(c *app.Clusters) *ClusterService { return &ClusterService{c} }

func (s *ClusterService) List() ([]domain.Cluster, error) { return s.clusters.List() }

// PickTalosconfig lets the user select a file. It returns an empty list if the user cancels.
func (s *ClusterService) PickTalosconfig() ([]domain.Cluster, error) {
	path, err := application.Get().Dialog.OpenFile().
		SetTitle("Select a talosconfig file").SetButtonText("Add").
		CanChooseFiles(true).CanChooseDirectories(false).ShowHiddenFiles(true).
		PromptForSingleSelection()
	if err != nil || path == "" {
		return []domain.Cluster{}, err
	}
	return s.clusters.ImportFile(path)
}

// ImportPath adds the typed path; for a directory, the talosconfig inside it is read.
func (s *ClusterService) ImportPath(path string) ([]domain.Cluster, error) {
	path = strings.TrimSpace(path)
	if rest, ok := strings.CutPrefix(path, "~/"); ok {
		if home, err := os.UserHomeDir(); err == nil {
			path = filepath.Join(home, rest)
		}
	}
	if !filepath.IsAbs(path) {
		return nil, domain.NewError(domain.CodeInvalid, "Enter an absolute path", nil)
	}
	if st, err := os.Stat(path); err == nil && st.IsDir() {
		path = filepath.Join(path, "talosconfig")
	}
	return s.clusters.ImportFile(path)
}

func (s *ClusterService) Remove(id string, deleteKubeconfig bool) error {
	return s.clusters.Remove(id, deleteKubeconfig)
}

func (s *ClusterService) Disconnect(id string) error { return s.clusters.Disconnect(id) }
