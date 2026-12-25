package talos

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"

	"github.com/distribution/reference"
	"github.com/siderolabs/talos/pkg/machinery/api/common"
	machineapi "github.com/siderolabs/talos/pkg/machinery/api/machine"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

// NodeShell opens a shell in a privileged container that sees the network and processes of the node, and its
// disk under /host (talosctl debug). The image is stored in memory; no trace is left after a reboot, and the
// container is deleted when the shell exits.
func (c *Client) NodeShell(ctx context.Context, t ports.Target, node, image string, tty ports.TerminalIO) error {
	conn, err := c.conn(t)
	if err != nil {
		return err
	}
	named, err := reference.ParseNormalizedNamed(strings.TrimSpace(image))
	if err != nil {
		return domain.NewError(domain.CodeInvalid, "Invalid image reference: "+image, nil)
	}
	store := &common.ContainerdInstance{Driver: common.ContainerDriver_CONTAINERD, Namespace: common.ContainerdNamespace_NS_SYSTEM}
	fmt.Fprintf(tty.Output, "\x1b[2mPreparing %s…\x1b[0m\r\n", reference.FamiliarString(named))
	pulled, err := c.pull(ctx, t, node, store, reference.TagNameOnly(named).String(), func(string) {})
	if err != nil {
		return err
	}

	ctx, cancel := watch(ctx, conn, node)
	defer cancel()
	stream, err := conn.DebugService().ContainerRun(ctx)
	if err != nil {
		return translate(err)
	}
	var sending sync.Mutex // A gRPC stream cannot be written to from two places at once.
	send := func(r *machineapi.DebugContainerRunRequest) error {
		sending.Lock()
		defer sending.Unlock()
		return stream.Send(r)
	}
	if err := send(&machineapi.DebugContainerRunRequest{Request: &machineapi.DebugContainerRunRequest_Spec{Spec: &machineapi.DebugContainerRunRequestSpec{
		Containerd: store, ImageName: pulled, Tty: true, Profile: machineapi.DebugContainerRunRequestSpec_PROFILE_PRIVILEGED,
		Args: []string{"sh", "-c", "cd /host; command -v bash >/dev/null && exec bash || exec sh"},
		Env:  map[string]string{"TERM": "xterm-256color"},
	}}}); err != nil {
		return translate(err)
	}
	go func() {
		for {
			select {
			case size := <-tty.Resize:
				_ = send(&machineapi.DebugContainerRunRequest{Request: &machineapi.DebugContainerRunRequest_TermResize{
					TermResize: &machineapi.DebugContainerTerminalResize{Width: int32(size.Cols), Height: int32(size.Rows)}}})
			case <-ctx.Done():
				return
			}
		}
	}()
	go func() {
		buffer := make([]byte, 32<<10)
		for {
			n, err := tty.Input.Read(buffer)
			if n > 0 {
				data := append([]byte(nil), buffer[:n]...)
				if send(&machineapi.DebugContainerRunRequest{Request: &machineapi.DebugContainerRunRequest_StdinData{StdinData: data}}) != nil {
					return
				}
			}
			if err != nil {
				return
			}
		}
	}()
	for {
		msg, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return streamError(ctx, err)
		}
		if _, done := msg.GetResp().(*machineapi.DebugContainerRunResponse_ExitCode); done {
			return nil // The exit code of the last command does not mean that the shell could not be opened.
		}
		if _, err := tty.Output.Write(msg.GetStdoutData()); err != nil {
			return err
		}
	}
}
