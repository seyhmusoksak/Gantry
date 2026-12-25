package app

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

type fakePackets struct {
	ports.PacketAnalyzer
	filter  string
	removed int
	on      func(domain.Packet)
	writes  int
}

func (f *fakePackets) Compile(_ context.Context, filter string, _ bool) ([]ports.BPF, error) {
	f.filter = filter
	if filter == "(broken) and not port 50000" {
		return nil, domain.NewError(domain.CodeInvalid, "x", nil)
	}
	return nil, nil
}
func (f *fakePackets) Record(_ string, on func(domain.Packet)) (io.WriteCloser, error) {
	f.on = on
	return f, nil
}
func (f *fakePackets) Write(p []byte) (int, error) {
	f.on(domain.Packet{Index: f.writes})
	f.writes++
	return len(p), nil
}
func (f *fakePackets) Close() error        { return nil }
func (f *fakePackets) Remove(string) error { f.removed++; return nil }

type fakeSourceOfPackets struct{ err error }

func (fakeSourceOfPackets) RawLink(context.Context, ports.Target, string, string) (bool, error) {
	return false, nil
}
func (f fakeSourceOfPackets) Capture(ctx context.Context, _ ports.Target, _ string, _ ports.CaptureOptions, w io.Writer) error {
	for range 3 {
		if _, err := w.Write(make([]byte, 10)); err != nil {
			return err
		}
	}
	if f.err != nil {
		return f.err
	}
	<-ctx.Done()
	return ctx.Err()
}

type captureSink struct {
	packets chan int
	ended   chan error
}

func (s captureSink) Packets(_ string, p []domain.Packet) { s.packets <- len(p) }
func (s captureSink) CaptureEnded(_ string, err error)    { s.ended <- err }

func TestCaptures(t *testing.T) {
	w := newWorld()
	build := func(err error) (*Captures, *fakePackets, captureSink) {
		a, sink := &fakePackets{}, captureSink{make(chan int, 9), make(chan error, 1)}
		return NewCaptures(w.targets, fakeSourceOfPackets{err}, a, nil, nil, sink), a, sink
	}
	req := domain.CaptureRequest{Interface: "eth0", Filter: "icmp"}
	ctx := context.Background()
	wait := func(s captureSink) error {
		select {
		case err := <-s.ended:
			return err
		case <-time.After(3 * time.Second):
			t.Fatal("did not finish")
			return nil
		}
	}

	c, a, sink := build(nil)
	if err := c.Start(ctx, "1", "c", "n", req); err != nil || a.filter != "(icmp) and not port 50000" {
		t.Fatal(err, a.filter)
	}
	if n := <-sink.packets; n != 3 {
		t.Fatal(n)
	}
	if err := c.Start(ctx, "1", "c", "n", req); domain.CodeOf(err) != domain.CodeInvalid {
		t.Fatal("the same ID was opened twice")
	}
	c.Stop("1")
	if err := wait(sink); err != nil {
		t.Fatal("stopping is not an error:", err)
	}
	if a.removed != 0 {
		t.Fatal("stopping must not delete the file")
	}
	if err := c.Shutdown(); err != nil || a.removed != 1 || len(c.running) != 0 {
		t.Fatal(err, a.removed)
	}

	c, _, sink = build(errors.New("lost"))
	_ = c.Start(ctx, "1", "c", "n", req)
	if err := wait(sink); err == nil {
		t.Fatal("the lost connection was not reported")
	}
	c, _, sink = build(nil)
	c.limit = 25
	_ = c.Start(ctx, "1", "c", "n", req)
	if err := wait(sink); !errors.Is(err, errCaptureFull) {
		t.Fatal(err)
	}
	if err := c.Start(ctx, "2", "c", "n", domain.CaptureRequest{Interface: "eth0", Filter: "broken"}); err == nil || c.find("2") != nil {
		t.Fatal("started with a broken filter")
	}
}
