package talos

import (
	"context"
	"slices"
	"strings"

	"github.com/cosi-project/runtime/pkg/safe"
	"github.com/siderolabs/talos/pkg/machinery/client"
	"github.com/siderolabs/talos/pkg/machinery/config/machine"
	"github.com/siderolabs/talos/pkg/machinery/resources/cluster"
	"github.com/siderolabs/talos/pkg/machinery/resources/config"
	"github.com/siderolabs/talos/pkg/machinery/resources/network"
	"github.com/siderolabs/talos/pkg/machinery/resources/runtime"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

// KernelLog is the special name that selects the kernel log (dmesg) instead of a service log.
const KernelLog = "kernel"

// PodLog is the prefix that selects all containers of a pod; "namespace/name" follows it.
const PodLog = "pod/"

// ContainerLog is the prefix that selects a pod container instead of a service name; the container ID follows
// it.
const ContainerLog = "cri/"

func (c *Client) Members(ctx context.Context, t ports.Target) ([]domain.Member, error) {
	conn, err := c.conn(t)
	if err != nil {
		return nil, err
	}
	list, err := safe.StateListAll[*cluster.Member](ctx, conn.State())
	if err != nil {
		return nil, translate(err)
	}
	var out []domain.Member
	for m := range list.All() {
		spec := m.TypedSpec()
		member := domain.Member{Hostname: spec.Hostname, Role: domain.RoleUnknown}
		if role := roleOf(spec.MachineType); role != "" {
			member.Role = role
		}
		for _, a := range spec.Addresses {
			member.Addresses = append(member.Addresses, a.String())
		}
		out = append(out, member)
	}
	return out, nil
}

func roleOf(t machine.Type) domain.Role {
	switch t {
	case machine.TypeControlPlane, machine.TypeInit:
		return domain.RoleControlPlane
	case machine.TypeWorker:
		return domain.RoleWorker
	}
	return ""
}

func (c *Client) NodeIdentity(ctx context.Context, t ports.Target, node string) (ports.NodeIdentity, error) {
	conn, err := c.conn(t)
	if err != nil {
		return ports.NodeIdentity{}, err
	}
	ctx = client.WithNode(ctx, node)
	version, err := conn.Version(ctx)
	if err != nil {
		return ports.NodeIdentity{}, translate(err)
	}
	var id ports.NodeIdentity
	for _, m := range version.GetMessages() {
		id.TalosVersion, id.Arch = m.GetVersion().GetTag(), m.GetVersion().GetArch()
	}
	if host, err := safe.StateGetByID[*network.HostnameStatus](ctx, conn.State(), network.HostnameID); err == nil {
		id.Hostname = host.TypedSpec().Hostname
	}
	if t, err := safe.StateGetByID[*config.MachineType](ctx, conn.State(), config.MachineTypeID); err == nil {
		id.Role = roleOf(t.MachineType())
	}
	return id, nil
}

func (c *Client) NodeStatus(ctx context.Context, t ports.Target, node string) (ports.NodeStatus, error) {
	conn, err := c.conn(t)
	if err != nil {
		return ports.NodeStatus{}, err
	}
	st, err := safe.StateGetByID[*runtime.MachineStatus](client.WithNode(ctx, node), conn.State(), runtime.MachineStatusID)
	if err != nil {
		return ports.NodeStatus{}, translate(err)
	}
	out := ports.NodeStatus{Stage: st.TypedSpec().Stage.String(), Ready: st.TypedSpec().Status.Ready}
	for _, u := range st.TypedSpec().Status.UnmetConditions {
		out.Unmet = append(out.Unmet, u.Name+": "+u.Reason)
	}
	return out, nil
}

func (c *Client) Services(ctx context.Context, t ports.Target, node string) ([]domain.Service, error) {
	conn, err := c.conn(t)
	if err != nil {
		return nil, err
	}
	resp, err := conn.ServiceList(client.WithNode(ctx, node))
	if err != nil {
		return nil, translate(err)
	}
	out := []domain.Service{}
	for _, m := range resp.GetMessages() {
		for _, s := range m.GetServices() {
			svc := domain.Service{ID: s.GetId(), State: s.GetState()}
			if h := s.GetHealth(); h != nil && !h.GetUnknown() {
				healthy := h.GetHealthy()
				svc.Healthy, svc.Message = &healthy, h.GetLastMessage()
			}
			if ev := s.GetEvents().GetEvents(); svc.Message == "" && len(ev) > 0 {
				svc.Message = ev[len(ev)-1].GetMsg()
			}
			out = append(out, svc)
		}
	}
	slices.SortFunc(out, func(a, b domain.Service) int { return strings.Compare(a.ID, b.ID) })
	return out, nil
}

func (c *Client) Kubeconfig(ctx context.Context, t ports.Target) ([]byte, error) {
	conn, err := c.conn(t)
	if err != nil {
		return nil, err
	}
	raw, err := conn.Kubeconfig(ctx)
	return raw, translate(err)
}
