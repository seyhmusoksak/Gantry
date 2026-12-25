package app

import (
	"context"
	"sync"
	"time"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

const eventRetry = 5 * time.Second

// EventSink is the inbound adapter that receives the event stream.
type EventSink interface {
	NodeEvents(streamID string, events []domain.NodeEvent)
	// NodeEventState reports the error when the connection is lost and nil when it is back.
	NodeEventState(streamID, node string, err error)
}

// Events merges the events of several nodes into one stream. It renews lost connections itself.
type Events struct {
	targets *Targets
	source  ports.EventSource
	sink    EventSink
	retry   time.Duration

	mu      sync.Mutex
	streams map[string]context.CancelFunc
}

func NewEvents(targets *Targets, source ports.EventSource, sink EventSink) *Events {
	return &Events{targets: targets, source: source, sink: sink, retry: eventRetry, streams: map[string]context.CancelFunc{}}
}

func (e *Events) Start(id, clusterID string, nodes []string) error {
	target, err := e.targets.Resolve(clusterID)
	if err != nil {
		return err
	}
	if id == "" || len(nodes) == 0 {
		return domain.NewError(domain.CodeInvalid, "Select a node", nil)
	}
	ctx, cancel := context.WithCancel(context.Background())
	e.mu.Lock()
	if _, exists := e.streams[id]; exists {
		e.mu.Unlock()
		cancel()
		return domain.NewError(domain.CodeInvalid, "This stream is already open", nil)
	}
	e.streams[id] = cancel
	e.mu.Unlock()

	events := make(chan domain.NodeEvent, 1024)
	var readers sync.WaitGroup
	for _, node := range nodes {
		readers.Go(func() { e.follow(ctx, id, target, node, events) })
	}
	go func() { readers.Wait(); close(events) }()
	go inBatches(events, func(batch []domain.NodeEvent) {
		if ctx.Err() == nil {
			e.sink.NodeEvents(id, batch)
		}
	})
	return nil
}

// follow keeps watching even if the node reboots. Old events that arrive after reconnecting are filtered out
// by their time.
func (e *Events) follow(ctx context.Context, id string, target ports.Target, node string, out chan<- domain.NodeEvent) {
	var last string
	down := false
	for {
		err := e.source.NodeEvents(ctx, target, node, func(event domain.NodeEvent) {
			if down {
				down = false
				e.sink.NodeEventState(id, node, nil)
			}
			if event.ID <= last { // IDs are in increasing order over time.
				return
			}
			last = event.ID
			select {
			case out <- event:
			case <-ctx.Done():
			}
		})
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			down = true
			e.sink.NodeEventState(id, node, err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(e.retry):
		}
	}
}

func (e *Events) Stop(id string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if cancel, ok := e.streams[id]; ok {
		cancel()
		delete(e.streams, id)
	}
}

func (e *Events) StopAll() {
	e.mu.Lock()
	defer e.mu.Unlock()
	for id, cancel := range e.streams {
		cancel()
		delete(e.streams, id)
	}
}
