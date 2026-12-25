package app

import (
	"context"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

// Resources browses the resources kept by Talos.
type Resources struct {
	targets *Targets
	reader  ports.ResourceReader
}

func NewResources(targets *Targets, reader ports.ResourceReader) *Resources {
	return &Resources{targets, reader}
}

func (r *Resources) Types(ctx context.Context, clusterID, node string) ([]domain.ResourceType, error) {
	target, err := r.targets.Resolve(clusterID)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, defaultProbeTimeout)
	defer cancel()
	return r.reader.ResourceTypes(ctx, target, node)
}

func (r *Resources) List(ctx context.Context, clusterID, node, kind string) ([]domain.Resource, error) {
	target, err := r.targets.Resolve(clusterID)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, defaultProbeTimeout)
	defer cancel()
	return r.reader.Resources(ctx, target, node, kind)
}

func (r *Resources) Get(ctx context.Context, clusterID, node, kind, namespace, id string, reveal bool) (domain.ResourceDetail, error) {
	target, err := r.targets.Resolve(clusterID)
	if err != nil {
		return domain.ResourceDetail{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, defaultProbeTimeout)
	defer cancel()
	return r.reader.Resource(ctx, target, node, kind, namespace, id, reveal)
}
