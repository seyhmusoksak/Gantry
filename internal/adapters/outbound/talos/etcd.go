package talos

import (
	"context"
	"io"
	"strconv"
	"strings"

	machineapi "github.com/siderolabs/talos/pkg/machinery/api/machine"
	"github.com/siderolabs/talos/pkg/machinery/client"
	"github.com/siderolabs/talos/pkg/machinery/constants"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

func (c *Client) ForfeitLeadership(ctx context.Context, t ports.Target, node string) error {
	conn, err := c.conn(t)
	if err != nil {
		return err
	}
	_, err = conn.EtcdForfeitLeadership(client.WithNode(ctx, node), &machineapi.EtcdForfeitLeadershipRequest{})
	return translate(err)
}

func (c *Client) Defragment(ctx context.Context, t ports.Target, node string) error {
	conn, err := c.conn(t)
	if err != nil {
		return err
	}
	_, err = conn.EtcdDefragment(client.WithNode(ctx, node))
	return translate(err)
}

func (c *Client) DisarmAlarms(ctx context.Context, t ports.Target, node string) error {
	conn, err := c.conn(t)
	if err != nil {
		return err
	}
	_, err = conn.EtcdAlarmDisarm(client.WithNode(ctx, node))
	return translate(err)
}

func (c *Client) RemoveMember(ctx context.Context, t ports.Target, node, memberID string) error {
	id, err := strconv.ParseUint(memberID, 16, 64)
	if err != nil {
		return domain.NewError(domain.CodeInvalid, "Invalid etcd member ID", nil)
	}
	conn, err := c.conn(t)
	if err != nil {
		return err
	}
	return translate(conn.EtcdRemoveMemberByID(client.WithNode(ctx, node), &machineapi.EtcdRemoveMemberByIDRequest{MemberId: id}))
}

// WipeState does not touch the STATE partition, which holds the machine configuration.
func (c *Client) WipeState(ctx context.Context, t ports.Target, node string) error {
	conn, err := c.conn(t)
	if err != nil {
		return err
	}
	return translate(conn.ResetGeneric(client.WithNode(ctx, node), &machineapi.ResetRequest{
		Graceful: false, Reboot: true,
		SystemPartitionsToWipe: []*machineapi.ResetPartitionSpec{{Label: constants.EphemeralPartitionLabel, Wipe: true}},
	}))
}

func (c *Client) EtcdWaiting(ctx context.Context, t ports.Target, node string) (bool, error) {
	conn, err := c.conn(t)
	if err != nil {
		return false, err
	}
	services, err := conn.ServiceInfo(client.WithNode(ctx, node), "etcd")
	if err != nil {
		return false, translate(err)
	}
	if len(services) == 0 || services[0].Service.GetState() != "Preparing" {
		return false, nil
	}
	// A working etcd is also in this state for a moment while starting; the difference is the data on its
	// disk.
	_, _, err = c.ListFiles(ctx, t, node, constants.EtcdDataPath+"/member")
	if domain.CodeOf(err) == domain.CodeNotFound {
		return true, nil
	}
	return false, err
}

func (c *Client) UploadSnapshot(ctx context.Context, t ports.Target, node string, snapshot io.Reader) error {
	conn, err := c.conn(t)
	if err != nil {
		return err
	}
	_, err = conn.EtcdRecover(client.WithNode(ctx, node), snapshot)
	return translate(err)
}

func (c *Client) BootstrapFromSnapshot(ctx context.Context, t ports.Target, node string) error {
	conn, err := c.conn(t)
	if err != nil {
		return err
	}
	err = conn.Bootstrap(client.WithNode(ctx, node), &machineapi.BootstrapRequest{RecoverEtcd: true})
	if err != nil && strings.Contains(err.Error(), "etcd data directory is not empty") {
		return domain.NewError(domain.CodeConflict, "The node already contains etcd data", nil)
	}
	return translate(err)
}
