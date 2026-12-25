package app

import (
	"context"
	"errors"
	"sync"
	"time"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

const (
	logFlushInterval = 120 * time.Millisecond
	logTailLines     = 500
)

// LogSink is the inbound adapter that receives the output of a stream.
type LogSink interface {
	LogLines(streamID string, lines []string)
	LogEnded(streamID string, err error)
}

// Logs manages the lifetime of live log streams.
type Logs struct {
	targets *Targets
	reader  ports.TalosReader
	sink    LogSink

	mu      sync.Mutex
	streams map[string]context.CancelFunc
}

func NewLogs(targets *Targets, reader ports.TalosReader, sink LogSink) *Logs {
	return &Logs{targets: targets, reader: reader, sink: sink, streams: map[string]context.CancelFunc{}}
}

// Start starts the stream in the background. The interface generates the ID, so the first lines are not lost
// by arriving before the interface knows it.
func (l *Logs) Start(id, clusterID, node, service string) error {
	target, err := l.targets.Resolve(clusterID)
	if err != nil {
		return err
	}
	if id == "" || node == "" || service == "" {
		return domain.NewError(domain.CodeInvalid, "Select a node and a service", nil)
	}
	ctx, cancel := context.WithCancel(context.Background())
	l.mu.Lock()
	if _, exists := l.streams[id]; exists {
		l.mu.Unlock()
		cancel()
		return domain.NewError(domain.CodeInvalid, "This log stream is already open", nil)
	}
	l.streams[id] = cancel
	l.mu.Unlock()
	go l.run(ctx, id, target, node, service)
	return nil
}

func (l *Logs) run(ctx context.Context, id string, target ports.Target, node, service string) {
	lines := make(chan string, 1024)
	done := make(chan error, 1)
	go func() {
		err := l.reader.Logs(ctx, target, node, service, logTailLines, func(s string) {
			select {
			case lines <- s:
			case <-ctx.Done():
			}
		})
		close(lines)
		done <- err
	}()

	inBatches(lines, func(batch []string) {
		if ctx.Err() == nil {
			l.sink.LogLines(id, batch)
		}
	})
	err := <-done
	stopped := ctx.Err() != nil
	l.Stop(id)
	if stopped || errors.Is(err, context.Canceled) {
		return // Closed by the user; there is nothing to report.
	}
	l.sink.LogEnded(id, err)
}

func (l *Logs) Stop(id string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if cancel, ok := l.streams[id]; ok {
		cancel()
		delete(l.streams, id)
	}
}

func (l *Logs) StopAll() {
	l.mu.Lock()
	defer l.mu.Unlock()
	for id, cancel := range l.streams {
		cancel()
		delete(l.streams, id)
	}
}
