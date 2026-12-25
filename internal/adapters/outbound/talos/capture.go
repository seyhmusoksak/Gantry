package talos

import (
	"context"
	"io"

	"github.com/cosi-project/runtime/pkg/safe"
	machineapi "github.com/siderolabs/talos/pkg/machinery/api/machine"
	"github.com/siderolabs/talos/pkg/machinery/client"
	"github.com/siderolabs/talos/pkg/machinery/nethelpers"
	"github.com/siderolabs/talos/pkg/machinery/resources/network"

	"gantry/internal/ports"
)

// RawLink reports that the interface carries no Ethernet header (such as WireGuard).
func (c *Client) RawLink(ctx context.Context, t ports.Target, node, name string) (bool, error) {
	conn, err := c.conn(t)
	if err != nil {
		return false, err
	}
	link, err := safe.StateGetByID[*network.LinkStatus](client.WithNode(ctx, node), conn.State(), name)
	if err != nil {
		return false, translate(err)
	}
	return link.TypedSpec().Type == nethelpers.LinkNone, nil
}

// Capture writes packets to w in pcap format until ctx is cancelled.
func (c *Client) Capture(ctx context.Context, t ports.Target, node string, o ports.CaptureOptions, w io.Writer) error {
	conn, err := c.conn(t)
	if err != nil {
		return err
	}
	ctx, cancel := watch(ctx, conn, node)
	defer cancel()
	req := &machineapi.PacketCaptureRequest{Interface: o.Interface, Promiscuous: o.Promiscuous}
	for _, i := range o.Program {
		req.BpfFilter = append(req.BpfFilter, &machineapi.BPFInstruction{Op: i.Op, Jt: i.Jt, Jf: i.Jf, K: i.K})
	}
	stream, err := conn.MachineService().PacketCapture(ctx, req)
	if err != nil {
		return translate(err)
	}
	for {
		data, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return streamError(ctx, err)
		}
		if _, err := w.Write(data.GetBytes()); err != nil {
			return err // The writer's own message is kept.
		}
	}
}
