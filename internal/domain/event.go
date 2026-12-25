package domain

import "time"

type EventKind string

const (
	EventMachine EventKind = "machine"
	EventService EventKind = "service"
	EventTask    EventKind = "task"
	EventConfig  EventKind = "config"
	EventNetwork EventKind = "network"
)

type EventLevel string

const (
	EventInfo  EventLevel = "info"
	EventGood  EventLevel = "good"
	EventWarn  EventLevel = "warn"
	EventError EventLevel = "error"
)

// NodeEvent is something that happened on a node (talosctl events).
type NodeEvent struct {
	ID     string     `json:"id"`
	Node   string     `json:"node"`
	At     time.Time  `json:"at"`
	Kind   EventKind  `json:"kind"`
	Level  EventLevel `json:"level"`
	Title  string     `json:"title"`
	Detail string     `json:"detail"`
}
