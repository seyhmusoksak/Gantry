package wailsapi

import (
	"context"

	"github.com/wailsapp/wails/v3/pkg/application"

	"gantry/internal/app"
	"gantry/internal/domain"
)

const (
	eventNodeEvents     = "node:events"
	eventNodeEventState = "node:event-state"
)

type NodeEvents struct {
	StreamID string             `json:"streamId"`
	Events   []domain.NodeEvent `json:"events"`
}

type NodeEventState struct {
	StreamID string `json:"streamId"`
	Node     string `json:"node"`
	Error    string `json:"error"`
}

func init() {
	application.RegisterEvent[NodeEvents](eventNodeEvents)
	application.RegisterEvent[NodeEventState](eventNodeEventState)
}

func (EventSink) NodeEvents(id string, events []domain.NodeEvent) {
	application.Get().Event.Emit(eventNodeEvents, NodeEvents{id, events})
}

func (EventSink) NodeEventState(id, node string, err error) {
	state := NodeEventState{StreamID: id, Node: node}
	if err != nil {
		state.Error = err.Error()
	}
	application.Get().Event.Emit(eventNodeEventState, state)
}

// ResourceService exposes Talos resources and the event stream to the interface.
type ResourceService struct {
	resources *app.Resources
	events    *app.Events
}

func NewResourceService(r *app.Resources, e *app.Events) *ResourceService {
	return &ResourceService{r, e}
}

func (s *ResourceService) Types(ctx context.Context, clusterID, node string) ([]domain.ResourceType, error) {
	return s.resources.Types(ctx, clusterID, node)
}

func (s *ResourceService) List(ctx context.Context, clusterID, node, kind string) ([]domain.Resource, error) {
	return s.resources.List(ctx, clusterID, node, kind)
}

func (s *ResourceService) Get(ctx context.Context, clusterID, node, kind, namespace, id string, reveal bool) (domain.ResourceDetail, error) {
	return s.resources.Get(ctx, clusterID, node, kind, namespace, id, reveal)
}

func (s *ResourceService) WatchEvents(streamID, clusterID string, nodes []string) error {
	return s.events.Start(streamID, clusterID, nodes)
}

func (s *ResourceService) StopEvents(streamID string) { s.events.Stop(streamID) }

func (s *ResourceService) ServiceShutdown() error {
	s.events.StopAll()
	return nil
}
