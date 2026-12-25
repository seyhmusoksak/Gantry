package talos

import (
	"testing"

	"github.com/rs/xid"
	machineapi "github.com/siderolabs/talos/pkg/machinery/api/machine"
	"github.com/siderolabs/talos/pkg/machinery/client"

	"gantry/internal/domain"
)

func TestDescribeEvent(t *testing.T) {
	id := xid.New()
	service := func(a machineapi.ServiceStateEvent_Action, h *machineapi.ServiceHealth) *machineapi.ServiceStateEvent {
		return &machineapi.ServiceStateEvent{Service: "etcd", Action: a, Health: h}
	}
	for _, c := range []struct {
		event client.Event
		title string
		level domain.EventLevel
	}{
		{client.Event{Payload: service(machineapi.ServiceStateEvent_RUNNING, &machineapi.ServiceHealth{Healthy: true})}, "etcd is healthy", domain.EventGood},
		{client.Event{Payload: service(machineapi.ServiceStateEvent_RUNNING, &machineapi.ServiceHealth{Unknown: true})}, "etcd is running", domain.EventInfo},
		{client.Event{Payload: service(machineapi.ServiceStateEvent_RUNNING, &machineapi.ServiceHealth{})}, "etcd is unhealthy", domain.EventWarn},
		{client.Event{Payload: service(machineapi.ServiceStateEvent_FAILED, nil)}, "etcd failed", domain.EventError},
		{client.Event{Payload: &machineapi.SequenceEvent{Sequence: "boot", Action: machineapi.SequenceEvent_STOP}}, "Boot completed", domain.EventInfo},
		{client.Event{Payload: &machineapi.PhaseEvent{Phase: "etcd", Action: machineapi.PhaseEvent_START}}, "Phase etcd started", domain.EventInfo},
		{client.Event{Payload: &machineapi.MachineStatusEvent{Stage: machineapi.MachineStatusEvent_RUNNING, Status: &machineapi.MachineStatusEvent_MachineStatus{Ready: true}}}, "Node is ready", domain.EventGood},
		{client.Event{Payload: &machineapi.MachineStatusEvent{Stage: machineapi.MachineStatusEvent_REBOOTING}}, "Node is rebooting", domain.EventWarn},
	} {
		c.event.ID = id.String()
		got, ok := describeEvent(&c.event)
		if !ok || got.Title != c.title || got.Level != c.level || !got.At.Equal(id.Time()) {
			t.Errorf("%+v, want %q %s", got, c.title, c.level)
		}
	}
	if _, ok := describeEvent(&client.Event{}); ok {
		t.Error("an unknown event was passed on")
	}
}
