package talos

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/siderolabs/talos/pkg/machinery/api/common"
	"github.com/siderolabs/talos/pkg/machinery/client"
	"github.com/siderolabs/talos/pkg/machinery/constants"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

const containerLogPoll = 2 * time.Second

// containerLog is a container to follow. If label is set, it is written at the start of every line.
type containerLog struct {
	id, label string
	tail      int
	follow    bool
}

// podLogs follows all containers of a pod together. It moves on to the new copy of a restarted container by
// itself and ends when the pod leaves the node.
func (c *Client) podLogs(ctx context.Context, t ports.Target, node, pod string, tail int, onLine func(string)) error {
	ctx, cancel := context.WithCancel(ctx)
	var wg sync.WaitGroup
	defer wg.Wait()
	defer cancel()
	seen := map[string]bool{}
	for first := true; ; first = false {
		list, err := c.PodContainers(ctx, t, node)
		if err != nil && first {
			return err
		}
		present := err != nil // If the state could not be read, keep following.
		names := map[string]bool{}
		var started []domain.Container
		for _, i := range list {
			if i.Pod != pod {
				continue
			}
			present = true
			if i.Sandbox {
				continue
			}
			names[i.Name] = true
			if !seen[i.ID] {
				seen[i.ID] = true
				started = append(started, i)
			}
		}
		if !present {
			return ctx.Err()
		}
		// Finished containers are read first and in order, so they do not mix with the lines of running ones.
		slices.SortStableFunc(started, func(a, b domain.Container) int {
			switch {
			case a.Running == b.Running:
				return 0
			case b.Running:
				return -1
			}
			return 1
		})
		for _, i := range started {
			log := containerLog{id: i.ID, tail: tail, follow: i.Running}
			if len(names) > 1 {
				log.label = i.Name
			}
			if !i.Running {
				_ = c.containerLogs(ctx, t, node, log, onLine) // An old copy whose log was deleted does not block the others.
				continue
			}
			wg.Go(func() { _ = c.containerLogs(ctx, t, node, log, onLine) })
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(containerLogPoll):
		}
	}
}

// containerLogs follows the log of a pod container until the container ends. Newer Talos versions end a
// "follow" request for pod logs after the existing lines; the stream is therefore requested again each time
// it ends, and lines already passed on are filtered out by their timestamp.
func (c *Client) containerLogs(ctx context.Context, t ports.Target, node string, log containerLog, onLine func(string)) error {
	conn, err := c.conn(t)
	if err != nil {
		return err
	}
	var last time.Time
	for {
		fresh := false
		stream, err := conn.Logs(client.WithNode(ctx, node), constants.K8sContainerdNamespace, common.ContainerDriver_CRI, log.id, log.follow, int32(log.tail))
		if err != nil {
			return translate(err)
		}
		err = readLines(ctx, stream, func(line string) {
			at, text := criLine(line, log.label)
			if !at.IsZero() {
				if !at.After(last) {
					return
				}
				last = at
			}
			fresh = true
			onLine(text)
		})
		if err != nil {
			return err
		}
		if !log.follow || !fresh && !c.containerRunning(ctx, t, node, log.id) {
			return ctx.Err()
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(containerLogPoll):
		}
	}
}

func (c *Client) containerRunning(ctx context.Context, t ports.Target, node, id string) bool {
	list, err := c.PodContainers(ctx, t, node)
	for _, i := range list {
		if i.ID == id {
			return i.Running
		}
	}
	return err != nil // If the state could not be read, keep following.
}

// criLine turns a line in the form "time stdout F message" into one with a shortened time. A line in another
// form is returned as is, without a time.
func criLine(line, label string) (time.Time, string) {
	parts := strings.SplitN(line, " ", 4)
	if len(parts) < 4 || (parts[1] != "stdout" && parts[1] != "stderr") {
		return time.Time{}, line
	}
	at, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		return time.Time{}, line
	}
	if label != "" {
		label = "[" + label + "]  "
	}
	return at, at.Local().Format(time.DateTime) + "  " + label + parts[3]
}
