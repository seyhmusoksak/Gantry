package talos

import (
	"bytes"
	"context"
	"slices"
	"strings"

	"github.com/cosi-project/runtime/pkg/resource"
	"github.com/cosi-project/runtime/pkg/resource/meta"
	"github.com/cosi-project/runtime/pkg/safe"
	"github.com/cosi-project/runtime/pkg/state"
	"github.com/siderolabs/talos/pkg/machinery/client"
	"go.yaml.in/yaml/v3"
	"k8s.io/client-go/util/jsonpath"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

// ResourceTypes lists the resource types known to the node; they depend on the Talos version.
func (c *Client) ResourceTypes(ctx context.Context, t ports.Target, node string) ([]domain.ResourceType, error) {
	conn, err := c.conn(t)
	if err != nil {
		return nil, err
	}
	list, err := safe.StateListAll[*meta.ResourceDefinition](client.WithNode(ctx, node), conn.State())
	if err != nil {
		return nil, translate(err)
	}
	out := []domain.ResourceType{}
	for d := range list.All() {
		out = append(out, resourceType(d))
	}
	slices.SortFunc(out, func(a, b domain.ResourceType) int {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return out, nil
}

func resourceType(d *meta.ResourceDefinition) domain.ResourceType {
	s := d.TypedSpec()
	_, group, _ := strings.Cut(s.Type, ".")
	columns := make([]string, len(s.PrintColumns))
	for i, p := range s.PrintColumns {
		columns[i] = p.Name
	}
	return domain.ResourceType{
		Type: s.Type, Name: s.DisplayType, Group: group, Namespace: s.DefaultNamespace,
		Aliases: append([]string{}, s.Aliases...), Columns: columns, Sensitive: s.Sensitivity == meta.Sensitive,
	}
}

func (c *Client) Resources(ctx context.Context, t ports.Target, node, kind string) ([]domain.Resource, error) {
	conn, definition, err := c.definition(ctx, t, node, kind)
	if err != nil {
		return nil, err
	}
	s := definition.TypedSpec()
	list, err := conn.State().List(client.WithNode(ctx, node), resource.NewMetadata(s.DefaultNamespace, s.Type, "", resource.VersionUndefined))
	if err != nil {
		return nil, translate(err)
	}
	columns := make([]*jsonpath.JSONPath, len(s.PrintColumns))
	for i, p := range s.PrintColumns {
		columns[i] = jsonpath.New(p.Name).AllowMissingKeys(true)
		if err := columns[i].Parse(p.JSONPath); err != nil {
			columns[i] = nil // A column this version does not understand stays empty; the list is still shown.
		}
	}
	out := make([]domain.Resource, 0, len(list.Items))
	for _, r := range list.Items {
		item := summary(r)
		var spec any
		if len(columns) > 0 {
			if raw, err := yaml.Marshal(r.Spec()); err == nil {
				_ = yaml.Unmarshal(raw, &spec)
			}
		}
		for _, column := range columns {
			var cell bytes.Buffer
			if column != nil && spec != nil && column.Execute(&cell, spec) != nil {
				cell.Reset()
			}
			item.Cells = append(item.Cells, cell.String())
		}
		out = append(out, item)
	}
	return out, nil
}

func (c *Client) Resource(ctx context.Context, t ports.Target, node, kind, namespace, id string, reveal bool) (domain.ResourceDetail, error) {
	conn, definition, err := c.definition(ctx, t, node, kind)
	if err != nil {
		return domain.ResourceDetail{}, err
	}
	s := definition.TypedSpec()
	r, err := conn.State().Get(client.WithNode(ctx, node), resource.NewMetadata(namespace, s.Type, id, resource.VersionUndefined))
	if state.IsNotFoundError(err) {
		return domain.ResourceDetail{}, domain.NewError(domain.CodeNotFound, "This resource no longer exists", nil)
	}
	if err != nil {
		return domain.ResourceDetail{}, translate(err)
	}
	m := r.Metadata()
	detail := domain.ResourceDetail{Resource: summary(r), Owner: m.Owner(), Created: m.Created(), Labels: []string{}}
	for _, key := range m.Labels().Keys() {
		value, _ := m.Labels().Get(key)
		detail.Labels = append(detail.Labels, key+"="+value)
	}
	if s.Sensitivity == meta.Sensitive && !reveal {
		detail.Hidden = true
		return detail, nil
	}
	raw, err := yaml.Marshal(r.Spec())
	if err != nil {
		return domain.ResourceDetail{}, domain.NewError(domain.CodeInternal, "The resource could not be decoded", err)
	}
	detail.YAML = string(raw)
	return detail, nil
}

func (c *Client) definition(ctx context.Context, t ports.Target, node, kind string) (*client.Client, *meta.ResourceDefinition, error) {
	conn, err := c.conn(t)
	if err != nil {
		return nil, nil, err
	}
	d, err := safe.StateGetByID[*meta.ResourceDefinition](client.WithNode(ctx, node), conn.State(), strings.ToLower(kind))
	if state.IsNotFoundError(err) {
		return nil, nil, domain.NewError(domain.CodeNotFound, "Resource type "+kind+" is not registered on this node", nil)
	}
	if err != nil {
		return nil, nil, translate(err)
	}
	return conn, d, nil
}

func summary(r resource.Resource) domain.Resource {
	m := r.Metadata()
	return domain.Resource{Namespace: m.Namespace(), ID: m.ID(), Version: m.Version().String(), Phase: m.Phase().String(), Updated: m.Updated(), Cells: []string{}}
}
