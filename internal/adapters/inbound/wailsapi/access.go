package wailsapi

import (
	"context"

	"gantry/internal/app"
	"gantry/internal/ports"
)

// AccessService exposes the "Open with" feature to the interface.
type AccessService struct{ access *app.Access }

func NewAccessService(a *app.Access) *AccessService { return &AccessService{a} }

func (s *AccessService) Tools() []string {
	out := []string{}
	for _, t := range s.access.Tools() {
		out = append(out, string(t))
	}
	return out
}

func (s *AccessService) Open(ctx context.Context, clusterID, tool string) error {
	return s.access.Open(ctx, clusterID, ports.Tool(tool))
}

// ExportKubeconfig returns the path of the written file.
func (s *AccessService) ExportKubeconfig(ctx context.Context, clusterID string) (string, error) {
	path, _, err := s.access.ExportKubeconfig(ctx, clusterID)
	return path, err
}
