package talos

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"net/netip"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/cosi-project/runtime/pkg/safe"
	machineapi "github.com/siderolabs/talos/pkg/machinery/api/machine"
	"github.com/siderolabs/talos/pkg/machinery/client"
	"github.com/siderolabs/talos/pkg/machinery/nethelpers"
	"github.com/siderolabs/talos/pkg/machinery/resources/network"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

func (c *Client) Processes(ctx context.Context, t ports.Target, node string) ([]domain.Process, error) {
	conn, err := c.conn(t)
	if err != nil {
		return nil, err
	}
	resp, err := conn.Processes(client.WithNode(ctx, node))
	if err != nil {
		return nil, translate(err)
	}
	out := []domain.Process{}
	for _, m := range resp.GetMessages() {
		for _, p := range m.GetProcesses() {
			if p.GetResidentMemory() == 0 { // Kernel threads tell the user nothing.
				continue
			}
			out = append(out, domain.Process{
				PID: p.GetPid(), Command: p.GetCommand(), Args: p.GetArgs(), State: p.GetState(), Threads: p.GetThreads(),
				Memory: p.GetResidentMemory(), CPUSeconds: p.GetCpuTime(),
			})
		}
	}
	return out, nil
}

func (c *Client) Network(ctx context.Context, t ports.Target, node string) (domain.Network, error) {
	conn, err := c.conn(t)
	if err != nil {
		return domain.Network{}, err
	}
	ctx = client.WithNode(ctx, node)
	out := domain.Network{Links: []domain.Link{}, Routes: []domain.Route{}, Connections: []domain.Connection{}}

	addresses, err := safe.StateListAll[*network.AddressStatus](ctx, conn.State())
	if err != nil {
		return out, translate(err)
	}
	byLink := map[string][]string{}
	for a := range addresses.All() {
		byLink[a.TypedSpec().LinkName] = append(byLink[a.TypedSpec().LinkName], a.TypedSpec().Address.String())
	}
	links, err := safe.StateListAll[*network.LinkStatus](ctx, conn.State())
	if err != nil {
		return out, translate(err)
	}
	for l := range links.All() {
		s, name := l.TypedSpec(), l.Metadata().ID()
		out.Links = append(out.Links, domain.Link{
			Name: name, Kind: s.Kind, Physical: s.Physical(), MAC: s.HardwareAddr.String(), MTU: s.MTU,
			// lo and tunnels report their state as "unknown"; they are up if there is a carrier.
			Up:        s.OperationalState == nethelpers.OperStateUp || s.OperationalState == nethelpers.OperStateUnknown && s.LinkState,
			Addresses: append([]string{}, byLink[name]...),
		})
	}
	slices.SortFunc(out.Links, func(a, b domain.Link) int {
		if a.Physical != b.Physical {
			if a.Physical {
				return -1
			}
			return 1
		}
		return strings.Compare(a.Name, b.Name)
	})

	routes, err := safe.StateListAll[*network.RouteStatus](ctx, conn.State())
	if err != nil {
		return out, translate(err)
	}
	for r := range routes.All() {
		s := r.TypedSpec()
		if s.Table != nethelpers.TableMain || s.Type != nethelpers.TypeUnicast || s.Destination.Addr().IsLinkLocalUnicast() {
			continue
		}
		route := domain.Route{Destination: "default", Link: s.OutLinkName, Priority: s.Priority}
		if s.Destination.IsValid() && s.Destination.Bits() > 0 {
			route.Destination = s.Destination.String()
		}
		if s.Gateway.IsValid() {
			route.Gateway = s.Gateway.String()
		}
		out.Routes = append(out.Routes, route)
	}

	resp, err := conn.Netstat(ctx, &machineapi.NetstatRequest{
		Filter:  machineapi.NetstatRequest_ALL,
		Feature: &machineapi.NetstatRequest_Feature{Pid: true},
		L4Proto: &machineapi.NetstatRequest_L4Proto{Tcp: true, Tcp6: true, Udp: true, Udp6: true},
		Netns:   &machineapi.NetstatRequest_NetNS{Hostnetwork: true},
	})
	if err != nil {
		return out, translate(err)
	}
	for _, m := range resp.GetMessages() {
		for _, r := range m.GetConnectrecord() {
			out.Connections = append(out.Connections, connection(r))
		}
	}
	return out, nil
}

func connection(r *machineapi.ConnectRecord) domain.Connection {
	// An unconnected UDP socket also waits for incoming packets; the port counts as open.
	listen := r.GetState() == machineapi.ConnectRecord_LISTEN || strings.HasPrefix(r.GetL4Proto(), "udp") && r.GetRemoteport() == 0
	c := domain.Connection{Protocol: strings.TrimSuffix(r.GetL4Proto(), "6"), State: r.GetState().String(), Listen: listen,
		Local: endpoint(r.GetLocalip(), r.GetLocalport()), Process: r.GetProcess().GetName()}
	if !listen {
		c.Remote = endpoint(r.GetRemoteip(), r.GetRemoteport())
	}
	return c
}

func endpoint(ip string, port uint32) string {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return ip + ":" + strconv.Itoa(int(port))
	}
	return netip.AddrPortFrom(addr.Unmap(), uint16(port)).String()
}

// containerRoot is the directory where containerd mounts running pod containers. Files of a container are
// read from here because Talos does not expose /proc/PID through its API.
const containerRoot = "/run/containerd/io.containerd.runtime.v2.task/k8s.io"

func (c *Client) ContainerFiles(ctx context.Context, t ports.Target, node, runtimeID, dir string) ([]string, error) {
	if runtimeID == "" || strings.ContainsAny(runtimeID, "/.") {
		return nil, domain.NewError(domain.CodeInvalid, "Invalid container ID", nil)
	}
	// If the directory is a link (such as /bin -> usr/bin), not found is returned; this way an absolute link
	// does not show the node's own files.
	_, entries, err := c.ListFiles(ctx, t, node, path.Join(containerRoot, runtimeID, "rootfs", dir))
	if err != nil {
		return nil, err
	}
	names := make([]string, len(entries))
	for i, e := range entries {
		names[i] = e.Name
	}
	return names, nil
}

func (c *Client) ListFiles(ctx context.Context, t ports.Target, node, name string) (domain.File, []domain.File, error) {
	conn, err := c.conn(t)
	if err != nil {
		return domain.File{}, nil, err
	}
	stream, err := conn.LS(client.WithNode(ctx, node), &machineapi.ListRequest{Root: name})
	if err != nil {
		return domain.File{}, nil, translate(err)
	}
	var self *domain.File
	entries := []domain.File{}
	for {
		i, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil && strings.Contains(err.Error(), "no such file or directory") { // Talos does not report this with a separate code.
			return domain.File{}, nil, domain.NewError(domain.CodeNotFound, "No such file or directory: "+name, nil)
		}
		if err != nil {
			return domain.File{}, nil, translate(err)
		}
		if i.GetError() != "" {
			if path.Clean(i.GetName()) == name {
				return domain.File{}, nil, domain.NewError(domain.CodeNotFound, "The path could not be opened", errors.New(i.GetError()))
			}
			continue // A file that disappeared while listing, for example under /proc.
		}
		mode := fs.FileMode(i.GetMode())
		f := domain.File{Name: path.Base(i.GetName()), Dir: i.GetIsDir(), Link: i.GetLink(), Size: i.GetSize(),
			Mode: mode.String(), Modified: time.Unix(i.GetModified(), 0)}
		if path.Clean(i.GetName()) == name {
			self = &f
		} else {
			entries = append(entries, f)
		}
	}
	if self == nil {
		return domain.File{}, nil, domain.NewError(domain.CodeNotFound, "No such file or directory: "+name, nil)
	}
	slices.SortFunc(entries, func(a, b domain.File) int {
		if a.Dir != b.Dir {
			if a.Dir {
				return -1
			}
			return 1
		}
		return strings.Compare(a.Name, b.Name)
	})
	return *self, entries, nil
}

func (c *Client) ReadFile(ctx context.Context, t ports.Target, node, name string, limit int64) ([]byte, error) {
	conn, err := c.conn(t)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(client.WithNode(ctx, node)) // The rest of a large file is not downloaded.
	defer cancel()
	r, err := conn.Read(ctx, name)
	if err != nil {
		return nil, translate(err)
	}
	raw, err := io.ReadAll(io.LimitReader(r, limit))
	if err != nil {
		return nil, translate(err)
	}
	return raw, nil
}
