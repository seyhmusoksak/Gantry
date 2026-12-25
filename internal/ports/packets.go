package ports

import (
	"context"
	"io"

	"gantry/internal/domain"
)

// BPF is one instruction of a compiled packet filter.
type BPF struct{ Op, Jt, Jf, K uint32 }

type CaptureOptions struct {
	Interface   string
	Promiscuous bool
	Program     []BPF
}

// PacketSource reads packets from the network of a node.
type PacketSource interface {
	// RawLink reports that the interface carries no Ethernet header; the filter is compiled accordingly.
	RawLink(ctx context.Context, t Target, node, name string) (bool, error)
	// Capture writes packets in pcap format until ctx is cancelled.
	Capture(ctx context.Context, t Target, node string, o CaptureOptions, w io.Writer) error
}

// PacketAnalyzer stores and decodes captured packets.
type PacketAnalyzer interface {
	Compile(ctx context.Context, filter string, raw bool) ([]BPF, error)
	// Record stores the pcap stream written to it; Close returns once every packet has been reported.
	Record(id string, onPacket func(domain.Packet)) (io.WriteCloser, error)
	Describe(ctx context.Context, id string, index int) (string, error)
	Save(id, path string) error
	Remove(id string) error
}
