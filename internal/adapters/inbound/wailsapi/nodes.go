package wailsapi

import (
	"context"

	"gantry/internal/app"
	"gantry/internal/domain"
	"gantry/internal/ports"
)

// NodeService exposes the cluster state and node operations to the interface.
type NodeService struct {
	overviews *app.Overviews
	nodes     *app.Nodes
}

func NewNodeService(o *app.Overviews, n *app.Nodes) *NodeService { return &NodeService{o, n} }

func (s *NodeService) Overview(ctx context.Context, clusterID string) (domain.Overview, error) {
	return s.overviews.Get(ctx, clusterID)
}

func (s *NodeService) Services(ctx context.Context, clusterID, node string) ([]domain.Service, error) {
	return s.nodes.Services(ctx, clusterID, node)
}

func (s *NodeService) Metrics(ctx context.Context, clusterID, node string) (domain.Metrics, error) {
	return s.nodes.Metrics(ctx, clusterID, node)
}

func (s *NodeService) PowerRisk(ctx context.Context, clusterID, node string) (string, error) {
	return s.nodes.PowerRisk(ctx, clusterID, node)
}

func (s *NodeService) Power(ctx context.Context, clusterID, node, action string, riskAcknowledged bool) error {
	return s.nodes.Power(ctx, clusterID, node, app.PowerAction(action), riskAcknowledged)
}

func (s *NodeService) ServiceAction(ctx context.Context, clusterID, node, service, action string) error {
	return s.nodes.ServiceAction(ctx, clusterID, node, service, ports.ServiceAction(action))
}

func (s *NodeService) SetSchedulable(ctx context.Context, clusterID, node string, schedulable bool) error {
	return s.nodes.SetSchedulable(ctx, clusterID, node, schedulable)
}
