package app

import (
	"context"
	"errors"
	"io"
	"sync"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

const captureLimit = 200 << 20

var errCaptureFull = domain.NewError(domain.CodeInvalid, "The capture stopped at the 200 MB limit", nil)

// CaptureSink is the inbound adapter that receives the output of a capture.
type CaptureSink interface {
	Packets(captureID string, packets []domain.Packet)
	CaptureEnded(captureID string, err error)
}

// Captures captures packets on nodes; it is the counterpart of tcpdump.
type Captures struct {
	targets  *Targets
	source   ports.PacketSource
	analyzer ports.PacketAnalyzer
	network  ports.NodeInspector
	pods     ports.PodManager
	sink     CaptureSink
	limit    int64

	mu      sync.Mutex
	running map[string]*capture
}

type capture struct {
	cancel context.CancelFunc
	done   chan struct{}
}

func NewCaptures(targets *Targets, source ports.PacketSource, analyzer ports.PacketAnalyzer, network ports.NodeInspector, pods ports.PodManager, sink CaptureSink) *Captures {
	return &Captures{targets: targets, source: source, analyzer: analyzer, network: network, pods: pods, sink: sink,
		limit: captureLimit, running: map[string]*capture{}}
}

// Start checks the filter and starts the capture in the background. The interface generates the ID.
func (c *Captures) Start(ctx context.Context, id, clusterID, node string, req domain.CaptureRequest) error {
	if id == "" || node == "" || req.Interface == "" {
		return domain.NewError(domain.CodeInvalid, "Select a network interface", nil)
	}
	target, err := c.targets.Resolve(clusterID)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, defaultProbeTimeout)
	defer cancel()
	raw, err := c.source.RawLink(ctx, target, node, req.Interface)
	if err != nil {
		return err
	}
	program, err := c.analyzer.Compile(ctx, req.FullFilter(), raw)
	if err != nil {
		return err
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if _, exists := c.running[id]; exists {
		return domain.NewError(domain.CodeInvalid, "This capture is already running", nil)
	}
	packets := make(chan domain.Packet, 1024)
	file, err := c.analyzer.Record(id, func(p domain.Packet) { packets <- p })
	if err != nil {
		return err
	}
	run, stop := context.WithCancel(context.Background())
	session := &capture{cancel: stop, done: make(chan struct{})}
	c.running[id] = session
	go func() {
		defer close(session.done)
		result := make(chan error, 1)
		go func() {
			err := c.source.Capture(run, target, node, ports.CaptureOptions{Interface: req.Interface, Promiscuous: req.Promiscuous, Program: program},
				&limitedWriter{w: file, left: c.limit})
			// Once the file is closed, the decoder has delivered its last packets as well.
			if closeErr := file.Close(); err == nil {
				err = closeErr
			}
			close(packets)
			result <- err
		}()
		inBatches(packets, func(batch []domain.Packet) { c.sink.Packets(id, batch) })
		err := <-result
		if run.Err() != nil && !errors.Is(err, errCaptureFull) {
			err = nil // Stopped by the user.
		}
		stop()
		c.sink.CaptureEnded(id, err)
	}()
	return nil
}

func (c *Captures) find(id string) *capture {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.running[id]
}

// Stop ends the capture; the packets stay available for viewing and saving.
func (c *Captures) Stop(id string) {
	if s := c.find(id); s != nil {
		s.cancel()
	}
}

// Discard stops the capture and deletes its file.
func (c *Captures) Discard(id string) error {
	s := c.find(id)
	if s == nil {
		return nil
	}
	s.cancel()
	<-s.done
	c.mu.Lock()
	delete(c.running, id)
	c.mu.Unlock()
	return c.analyzer.Remove(id)
}

// Shutdown deletes all captures when the application quits.
func (c *Captures) Shutdown() error {
	c.mu.Lock()
	ids := make([]string, 0, len(c.running))
	for id := range c.running {
		ids = append(ids, id)
	}
	c.mu.Unlock()
	var errs []error
	for _, id := range ids {
		errs = append(errs, c.Discard(id))
	}
	return errors.Join(errs...)
}

// Packet returns all layers and the content of a single packet as text.
func (c *Captures) Packet(ctx context.Context, id string, index int) (string, error) {
	return c.analyzer.Describe(ctx, id, index)
}

// Save stores the capture as a pcap file that Wireshark can open too.
func (c *Captures) Save(id, path string) error { return c.analyzer.Save(id, path) }

// PodTarget prepares the interface and the filter that show the traffic of a pod.
func (c *Captures) PodTarget(ctx context.Context, clusterID, node, namespace, pod string) (domain.CaptureRequest, error) {
	target, err := c.targets.Resolve(clusterID)
	if err != nil {
		return domain.CaptureRequest{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, defaultProbeTimeout)
	defer cancel()
	raw, err := c.targets.Kubeconfig(ctx, target)
	if err != nil {
		return domain.CaptureRequest{}, err
	}
	ip, err := c.pods.PodIP(ctx, clusterID, raw, namespace, pod)
	if err != nil {
		return domain.CaptureRequest{}, err
	}
	network, err := c.network.Network(ctx, target, node)
	if err != nil {
		return domain.CaptureRequest{}, err
	}
	return domain.CaptureRequest{Interface: domain.CaptureLink(network.Links, ip), Filter: "host " + ip}, nil
}

type limitedWriter struct {
	w    io.Writer
	left int64
}

func (l *limitedWriter) Write(p []byte) (int, error) {
	if l.left -= int64(len(p)); l.left < 0 {
		return 0, errCaptureFull
	}
	return l.w.Write(p)
}
