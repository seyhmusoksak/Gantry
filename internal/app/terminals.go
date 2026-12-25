package app

import (
	"context"
	"io"
	"sync"
	"time"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

// terminalFlush is short enough not to be felt while typing and long enough not to flood the interface during
// heavy output.
const terminalFlush = 12 * time.Millisecond

// TerminalSink is the inbound adapter that receives the output of shells.
type TerminalSink interface {
	TerminalData(id string, data []byte)
	TerminalEnded(id string, err error)
}

type terminal struct {
	cancel context.CancelFunc
	input  *io.PipeWriter
	keys   chan []byte
	resize chan domain.TerminalSize
}

// Terminals manages the lifetime of the shells open in the application.
type Terminals struct {
	targets *Targets
	nodes   ports.NodeShells
	pods    ports.PodShells
	boards  ports.Dashboards
	sink    TerminalSink

	mu   sync.Mutex
	open map[string]*terminal
}

func NewTerminals(targets *Targets, nodes ports.NodeShells, pods ports.PodShells, boards ports.Dashboards, sink TerminalSink) *Terminals {
	return &Terminals{targets: targets, nodes: nodes, pods: pods, boards: boards, sink: sink, open: map[string]*terminal{}}
}

// Open opens the shell in the background. The interface generates the ID, so the first output is not lost.
func (t *Terminals) Open(id string, request domain.TerminalRequest, size domain.TerminalSize) error {
	if err := request.Validate(); err != nil {
		return err
	}
	target, err := t.targets.Resolve(request.ClusterID)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	input, writer := io.Pipe()
	term := &terminal{cancel: cancel, input: writer, keys: make(chan []byte, 256), resize: make(chan domain.TerminalSize, 1)}
	t.mu.Lock()
	if _, exists := t.open[id]; exists || id == "" {
		t.mu.Unlock()
		cancel()
		return domain.NewError(domain.CodeInvalid, "This terminal is already open", nil)
	}
	t.open[id] = term
	t.mu.Unlock()
	term.setSize(size)
	go term.forwardKeys(ctx)
	go t.run(ctx, id, target, request, input, term)
	return nil
}

func (t *Terminals) run(ctx context.Context, id string, target ports.Target, request domain.TerminalRequest, input *io.PipeReader, term *terminal) {
	out := newTerminalOutput(func(data []byte) { t.sink.TerminalData(id, data) })
	tty := ports.TerminalIO{Input: input, Output: out, Resize: term.resize}
	err := func() error {
		if len(request.Dashboard) > 0 {
			return t.boards.Dashboard(ctx, target, request.Dashboard, tty)
		}
		if request.Pod == nil {
			return t.nodes.NodeShell(ctx, target, request.Node, request.NodeImage, tty)
		}
		kubeconfig, err := t.targets.Kubeconfig(ctx, target)
		if err != nil {
			return err
		}
		return t.pods.PodShell(ctx, request.ClusterID, kubeconfig, *request.Pod, tty)
	}()
	_ = input.Close()
	out.Close()
	stopped := ctx.Err() != nil
	t.Close(id)
	if stopped {
		return // Closed by the user; there is nothing to report.
	}
	t.sink.TerminalEnded(id, err)
}

// Write sends keys to the shell in order.
func (t *Terminals) Write(id string, data []byte) error {
	term := t.get(id)
	if term == nil {
		return domain.NewError(domain.CodeNotFound, "The terminal is closed", nil)
	}
	select {
	case term.keys <- data:
		return nil
	case <-time.After(5 * time.Second):
		return domain.NewError(domain.CodeUnreachable, "The shell is not responding", nil)
	}
}

func (t *Terminals) Resize(id string, size domain.TerminalSize) {
	if term := t.get(id); term != nil {
		term.setSize(size)
	}
}

func (t *Terminals) Close(id string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if term, ok := t.open[id]; ok {
		term.cancel()
		_ = term.input.Close()
		delete(t.open, id)
	}
}

func (t *Terminals) CloseAll() {
	t.mu.Lock()
	ids := make([]string, 0, len(t.open))
	for id := range t.open {
		ids = append(ids, id)
	}
	t.mu.Unlock()
	for _, id := range ids {
		t.Close(id)
	}
}

func (t *Terminals) get(id string) *terminal {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.open[id]
}

func (t *terminal) forwardKeys(ctx context.Context) {
	for {
		select {
		case data := <-t.keys:
			if _, err := t.input.Write(data); err != nil {
				return
			}
		case <-ctx.Done():
			return
		}
	}
}

// setSize replaces an old size that has not been read yet; only the last size matters.
func (t *terminal) setSize(size domain.TerminalSize) {
	if size.Cols == 0 || size.Rows == 0 {
		return
	}
	for {
		select {
		case t.resize <- size:
			return
		default:
		}
		select {
		case <-t.resize:
		default:
		}
	}
}

// terminalOutput joins small consecutive pieces before delivering them.
type terminalOutput struct {
	emit func([]byte)

	mu     sync.Mutex
	buffer []byte
	timer  *time.Timer
}

func newTerminalOutput(emit func([]byte)) *terminalOutput { return &terminalOutput{emit: emit} }

func (o *terminalOutput) Write(p []byte) (int, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.buffer = append(o.buffer, p...)
	if len(o.buffer) > 64<<10 {
		o.flushLocked()
	} else if o.timer == nil {
		o.timer = time.AfterFunc(terminalFlush, func() {
			o.mu.Lock()
			defer o.mu.Unlock()
			o.flushLocked()
		})
	}
	return len(p), nil
}

func (o *terminalOutput) Close() {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.flushLocked()
}

// flushLocked delivers while holding the lock, so the pieces stay in order.
func (o *terminalOutput) flushLocked() {
	if o.timer != nil {
		o.timer.Stop()
		o.timer = nil
	}
	if len(o.buffer) > 0 {
		o.emit(o.buffer)
		o.buffer = nil
	}
}
