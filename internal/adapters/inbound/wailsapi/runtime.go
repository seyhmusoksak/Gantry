package wailsapi

import (
	"context"

	"gantry/internal/app"
	"gantry/internal/domain"
)

// RuntimeService exposes the containers and images on a node to the interface.
type RuntimeService struct{ runtime *app.Runtime }

func NewRuntimeService(r *app.Runtime) *RuntimeService { return &RuntimeService{r} }

func (s *RuntimeService) Containers(ctx context.Context, clusterID, node string) (domain.NodeContainers, error) {
	return s.runtime.Containers(ctx, clusterID, node)
}

func (s *RuntimeService) RestartContainer(ctx context.Context, clusterID, node, id string) error {
	return s.runtime.RestartContainer(ctx, clusterID, node, id)
}

func (s *RuntimeService) DeletePod(ctx context.Context, clusterID, namespace, name string, acknowledged bool) error {
	return s.runtime.DeletePod(ctx, clusterID, namespace, name, acknowledged)
}

func (s *RuntimeService) Images(ctx context.Context, clusterID, node, store string) ([]domain.NodeImage, error) {
	return s.runtime.Images(ctx, clusterID, node, domain.ImageStore(store))
}

func (s *RuntimeService) PullImage(ctx context.Context, clusterID, node, store, image string) error {
	return s.runtime.PullImage(ctx, clusterID, node, domain.ImageStore(store), image)
}

func (s *RuntimeService) RemoveImages(ctx context.Context, clusterID, node, store string, digests []string, acknowledged bool) (domain.ImageCleanup, error) {
	return s.runtime.RemoveImages(ctx, clusterID, node, domain.ImageStore(store), digests, acknowledged)
}
