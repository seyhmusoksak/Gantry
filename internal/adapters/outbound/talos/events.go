package talos

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/rs/xid"
	machineapi "github.com/siderolabs/talos/pkg/machinery/api/machine"
	"github.com/siderolabs/talos/pkg/machinery/client"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

const eventHistory = 300

// NodeEvents passes on the recent events of a node and then the new ones.
func (c *Client) NodeEvents(ctx context.Context, t ports.Target, node string, onEvent func(domain.NodeEvent)) error {
	conn, err := c.conn(t)
	if err != nil {
		return err
	}
	ctx, cancel := watch(ctx, conn, node)
	defer cancel()
	stream, err := conn.Events(ctx, client.WithTailEvents(eventHistory))
	if err != nil {
		return translate(err)
	}
	var addresses string
	for {
		raw, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return streamError(ctx, err)
		}
		event, err := client.UnmarshalEvent(raw)
		if err != nil {
			continue // An event type this version does not know.
		}
		if e, ok := describeEvent(event); ok {
			if e.Kind == domain.EventNetwork {
				// Talos repeats the addresses every ten minutes even if they have not changed.
				if e.Detail == addresses {
					continue
				}
				addresses = e.Detail
			}
			e.Node = node
			onEvent(e)
		}
	}
}

func describeEvent(event *client.Event) (domain.NodeEvent, bool) {
	e := domain.NodeEvent{ID: event.ID, Level: domain.EventInfo, At: time.Time{}}
	if id, err := xid.FromString(event.ID); err == nil {
		e.At = id.Time() // The time of the event is inside its ID.
	}
	switch m := event.Payload.(type) {
	case *machineapi.SequenceEvent:
		e.Kind, e.Title = domain.EventMachine, sequence(m.GetSequence())+" "+action(m.GetAction().String())
		if m.GetError() != nil && m.GetError().GetMessage() != "" {
			e.Level, e.Title, e.Detail = domain.EventError, sequence(m.GetSequence())+" failed", m.GetError().GetMessage()
		}
	case *machineapi.PhaseEvent:
		e.Kind, e.Title = domain.EventTask, "Phase "+m.GetPhase()+" "+action(m.GetAction().String())
	case *machineapi.TaskEvent:
		e.Kind, e.Title = domain.EventTask, "Task "+m.GetTask()+" "+action(m.GetAction().String())
	case *machineapi.ServiceStateEvent:
		e.Kind, e.Detail = domain.EventService, m.GetMessage()
		e.Title, e.Level = serviceEvent(m)
	case *machineapi.RestartEvent:
		e.Kind, e.Level, e.Title = domain.EventMachine, domain.EventWarn, "Reboot requested"
	case *machineapi.ConfigLoadErrorEvent:
		e.Kind, e.Level, e.Title, e.Detail = domain.EventConfig, domain.EventError, "Machine configuration could not be loaded", m.GetError()
	case *machineapi.ConfigValidationErrorEvent:
		e.Kind, e.Level, e.Title, e.Detail = domain.EventConfig, domain.EventError, "Machine configuration is invalid", m.GetError()
	case *machineapi.AddressEvent:
		e.Kind, e.Title, e.Detail = domain.EventNetwork, "Node addresses", strings.Join(slices.Sorted(slices.Values(m.GetAddresses())), ", ")
	case *machineapi.MachineStatusEvent:
		e.Kind = domain.EventMachine
		e.Title, e.Detail, e.Level = machineEvent(m)
	default:
		return e, false
	}
	return e, true
}

func serviceEvent(m *machineapi.ServiceStateEvent) (string, domain.EventLevel) {
	name := m.GetService()
	switch m.GetAction() {
	case machineapi.ServiceStateEvent_RUNNING:
		if h := m.GetHealth(); h != nil && !h.GetUnknown() && !h.GetHealthy() {
			return name + " is unhealthy", domain.EventWarn
		} else if h != nil && h.GetHealthy() {
			return name + " is healthy", domain.EventGood
		}
		return name + " is running", domain.EventInfo
	case machineapi.ServiceStateEvent_FAILED:
		return name + " failed", domain.EventError
	case machineapi.ServiceStateEvent_FINISHED:
		return name + " finished", domain.EventInfo
	case machineapi.ServiceStateEvent_WAITING:
		return name + " is waiting", domain.EventInfo
	case machineapi.ServiceStateEvent_STOPPING:
		return name + " is stopping", domain.EventWarn
	case machineapi.ServiceStateEvent_SKIPPED:
		return name + " was skipped", domain.EventInfo
	case machineapi.ServiceStateEvent_STARTING:
		return name + " is starting", domain.EventInfo
	}
	return name + " is preparing", domain.EventInfo
}

func machineEvent(m *machineapi.MachineStatusEvent) (title, detail string, level domain.EventLevel) {
	stages := map[machineapi.MachineStatusEvent_MachineStage]string{
		machineapi.MachineStatusEvent_BOOTING: "Node is booting", machineapi.MachineStatusEvent_INSTALLING: "Talos is being installed",
		machineapi.MachineStatusEvent_MAINTENANCE: "Node is in maintenance mode", machineapi.MachineStatusEvent_REBOOTING: "Node is rebooting",
		machineapi.MachineStatusEvent_SHUTTING_DOWN: "Node is shutting down", machineapi.MachineStatusEvent_RESETTING: "Node is being reset",
		machineapi.MachineStatusEvent_UPGRADING: "Talos is being upgraded",
	}
	var unmet []string
	for _, u := range m.GetStatus().GetUnmetConditions() {
		unmet = append(unmet, u.GetName()+": "+u.GetReason())
	}
	detail = strings.Join(unmet, "\n")
	if m.GetStage() != machineapi.MachineStatusEvent_RUNNING {
		title = stages[m.GetStage()]
		if title == "" {
			title = "Node state: " + strings.ToLower(m.GetStage().String())
		}
		return title, detail, domain.EventWarn
	}
	if m.GetStatus().GetReady() {
		return "Node is ready", detail, domain.EventGood
	}
	return "Node is not ready", detail, domain.EventWarn
}

func sequence(name string) string {
	names := map[string]string{"boot": "Boot", "initialize": "Initialization", "install": "Installation", "reboot": "Reboot",
		"shutdown": "Shutdown", "upgrade": "Upgrade", "reset": "Reset", "stageUpgrade": "Upgrade staging", "maintenanceUpgrade": "Maintenance upgrade"}
	if n, ok := names[name]; ok {
		return n
	}
	return name
}

func action(name string) string {
	switch name {
	case "START":
		return "started"
	case "STOP":
		return "completed"
	}
	return "skipped"
}
