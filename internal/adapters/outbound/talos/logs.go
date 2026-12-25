package talos

import (
	"bufio"
	"context"
	"errors"
	"io"
	"strings"

	"github.com/siderolabs/talos/pkg/machinery/api/common"
	"github.com/siderolabs/talos/pkg/machinery/client"
	"github.com/siderolabs/talos/pkg/machinery/constants"

	"gantry/internal/ports"
)

func (c *Client) Logs(ctx context.Context, t ports.Target, node, service string, tail int, onLine func(string)) error {
	conn, err := c.conn(t)
	if err != nil {
		return err
	}
	if id, ok := strings.CutPrefix(service, ContainerLog); ok {
		return c.containerLogs(ctx, t, node, containerLog{id: id, tail: tail, follow: true}, onLine)
	}
	if pod, ok := strings.CutPrefix(service, PodLog); ok {
		return c.podLogs(ctx, t, node, pod, tail, onLine)
	}
	ctx = client.WithNode(ctx, node)
	var stream client.MachineStream
	if service == KernelLog {
		stream, err = conn.Dmesg(ctx, true, false)
	} else {
		stream, err = conn.Logs(ctx, constants.SystemContainerdNamespace, common.ContainerDriver_CONTAINERD, service, true, int32(tail))
	}
	if err != nil {
		return translate(err)
	}
	return readLines(ctx, stream, onLine)
}

// readLines passes lines on until the stream ends.
func readLines(ctx context.Context, stream client.MachineStream, onLine func(string)) error {
	r, err := client.ReadStream(stream)
	if err != nil {
		return translate(err)
	}
	defer r.Close() //nolint:errcheck
	buf := bufio.NewReader(r)
	for {
		line, err := buf.ReadString('\n')
		if line = strings.TrimRight(line, "\r\n"); line != "" {
			onLine(line)
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return translate(err)
		}
	}
}
