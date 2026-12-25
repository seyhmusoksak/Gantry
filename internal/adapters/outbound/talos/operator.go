package talos

import (
	"context"

	"github.com/siderolabs/talos/pkg/machinery/client"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

func (c *Client) Reboot(ctx context.Context, t ports.Target, node string) error {
	conn, err := c.conn(t)
	if err != nil {
		return err
	}
	return translate(conn.Reboot(client.WithNode(ctx, node)))
}

func (c *Client) Shutdown(ctx context.Context, t ports.Target, node string) error {
	conn, err := c.conn(t)
	if err != nil {
		return err
	}
	return translate(conn.Shutdown(client.WithNode(ctx, node)))
}

func (c *Client) Rollback(ctx context.Context, t ports.Target, node string) error {
	conn, err := c.conn(t)
	if err != nil {
		return err
	}
	return translate(conn.Rollback(client.WithNode(ctx, node)))
}

func (c *Client) Service(ctx context.Context, t ports.Target, node, service string, action ports.ServiceAction) error {
	conn, err := c.conn(t)
	if err != nil {
		return err
	}
	ctx = client.WithNode(ctx, node)
	switch action {
	case ports.ServiceStart:
		_, err = conn.ServiceStart(ctx, service)
	case ports.ServiceStop:
		_, err = conn.ServiceStop(ctx, service)
	case ports.ServiceRestart:
		_, err = conn.ServiceRestart(ctx, service)
	default:
		return domain.NewError(domain.CodeInvalid, "Unknown service action", nil)
	}
	return translate(err)
}
