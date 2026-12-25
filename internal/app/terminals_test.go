package app

import (
	"context"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

type termSink struct {
	mu    sync.Mutex
	out   strings.Builder
	ended chan error
}

func (s *termSink) TerminalData(_ string, data []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.out.Write(data)
}
func (s *termSink) TerminalEnded(_ string, err error) { s.ended <- err }
func (s *termSink) text() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.out.String()
}

// echoShell writes back what is typed until "exit" arrives.
type echoShell struct{ sizes chan domain.TerminalSize }

func (e echoShell) NodeShell(ctx context.Context, _ ports.Target, _, image string, tty ports.TerminalIO) error {
	e.sizes <- <-tty.Resize
	buffer := make([]byte, 64)
	for {
		n, err := tty.Input.Read(buffer)
		if err != nil {
			return err
		}
		if string(buffer[:n]) == "exit" {
			_, _ = io.WriteString(tty.Output, "[bye "+image+"]")
			return errors.New("lost")
		}
		_, _ = tty.Output.Write(buffer[:n])
	}
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for range 200 {
		if ok() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal(what)
}

func TestTerminal(t *testing.T) {
	w := newWorld()
	sink := &termSink{ended: make(chan error, 1)}
	shell := echoShell{sizes: make(chan domain.TerminalSize, 1)}
	terms := NewTerminals(w.targets, shell, nil, nil, sink)
	request := domain.TerminalRequest{ClusterID: "c", Node: "n", NodeImage: "alpine"}

	if err := terms.Open("1", domain.TerminalRequest{ClusterID: "c", Node: "n"}, domain.TerminalSize{}); domain.CodeOf(err) != domain.CodeInvalid {
		t.Fatal(err)
	}
	if err := terms.Open("1", request, domain.TerminalSize{Cols: 80, Rows: 24}); err != nil {
		t.Fatal(err)
	}
	if err := terms.Open("1", request, domain.TerminalSize{}); domain.CodeOf(err) != domain.CodeInvalid {
		t.Fatal("the same ID was opened twice", err)
	}
	if s := <-shell.sizes; s.Cols != 80 {
		t.Fatal(s)
	}
	var want strings.Builder
	for i := range 200 { // The order must be kept.
		key := string(rune('a' + i%26))
		want.WriteString(key)
		if err := terms.Write("1", []byte(key)); err != nil {
			t.Fatal(err)
		}
	}
	eventually(t, "output is missing", func() bool { return sink.text() == want.String() })
	_ = terms.Write("1", []byte("exit"))
	if err := <-sink.ended; err == nil || err.Error() != "lost" || !strings.HasSuffix(sink.text(), "[bye alpine]") {
		t.Fatal(err, sink.text())
	}
	if err := terms.Write("1", nil); domain.CodeOf(err) != domain.CodeNotFound {
		t.Fatal(err)
	}

	// No error is reported when the user closes it.
	if err := terms.Open("2", request, domain.TerminalSize{Cols: 1, Rows: 1}); err != nil {
		t.Fatal(err)
	}
	<-shell.sizes
	terms.CloseAll()
	select {
	case err := <-sink.ended:
		t.Fatal("the closed terminal reported an error", err)
	case <-time.After(50 * time.Millisecond):
	}
}

type eventSink struct {
	mu     sync.Mutex
	ids    []string
	states []string
}

func (s *eventSink) NodeEvents(_ string, events []domain.NodeEvent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, e := range events {
		s.ids = append(s.ids, e.ID)
	}
}
func (s *eventSink) NodeEventState(_, node string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil {
		s.states = append(s.states, "lost "+node)
	} else {
		s.states = append(s.states, "back "+node)
	}
}

type flakyEvents struct{ calls chan int }

func (f flakyEvents) NodeEvents(ctx context.Context, _ ports.Target, _ string, on func(domain.NodeEvent)) error {
	n := <-f.calls
	on(domain.NodeEvent{ID: "a"})
	on(domain.NodeEvent{ID: "b"})
	if n == 1 {
		return errors.New("connection lost")
	}
	on(domain.NodeEvent{ID: "c"})
	<-ctx.Done()
	return ctx.Err()
}

func TestEventsReconnectWithoutDuplicates(t *testing.T) {
	w := newWorld()
	sink := &eventSink{}
	source := flakyEvents{calls: make(chan int, 2)}
	source.calls <- 1
	source.calls <- 2
	events := NewEvents(w.targets, source, sink)
	events.retry = time.Millisecond
	if err := events.Start("s", "c", []string{"n"}); err != nil {
		t.Fatal(err)
	}
	eventually(t, "events are missing", func() bool {
		sink.mu.Lock()
		defer sink.mu.Unlock()
		return strings.Join(sink.ids, "") == "abc" && strings.Join(sink.states, ",") == "lost n,back n"
	})
	events.StopAll()
}
