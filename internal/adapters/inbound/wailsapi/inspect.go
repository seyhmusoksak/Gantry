package wailsapi

import (
	"context"

	"gantry/internal/app"
	"gantry/internal/domain"
)

// InspectService exposes the inside of a node to the interface, read-only.
type InspectService struct{ inspector *app.Inspector }

func NewInspectService(i *app.Inspector) *InspectService { return &InspectService{i} }

func (s *InspectService) Processes(ctx context.Context, clusterID, node string) ([]domain.Process, error) {
	return s.inspector.Processes(ctx, clusterID, node)
}

func (s *InspectService) Network(ctx context.Context, clusterID, node string) (domain.Network, error) {
	return s.inspector.Network(ctx, clusterID, node)
}

func (s *InspectService) Browse(ctx context.Context, clusterID, node, path string) (domain.FileView, error) {
	return s.inspector.Browse(ctx, clusterID, node, path)
}

func (s *InspectService) BlockDevices(ctx context.Context, clusterID, node string) ([]domain.BlockDevice, error) {
	return s.inspector.BlockDevices(ctx, clusterID, node)
}

func (s *InspectService) Shells(ctx context.Context, clusterID, node, runtimeID string) ([]string, error) {
	return s.inspector.Shells(ctx, clusterID, node, runtimeID)
}
