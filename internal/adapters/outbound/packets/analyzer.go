// Package packets keeps captured packets in a file and decodes them. It uses the tcpdump on this computer to
// compile filters and to show a single packet in detail; neither needs elevated privileges.
package packets

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/pcapgo"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

const (
	linkEthernet = 1
	linkRaw      = 101
	headerSize   = 24
	maxSnapLen   = 262144
)

type Analyzer struct {
	mu  sync.Mutex
	dir string // temporary directory created on the first capture
}

func (a *Analyzer) path(id string) (string, error) {
	if id == "" || filepath.Base(id) != id || strings.HasPrefix(id, ".") {
		return "", domain.NewError(domain.CodeInvalid, "Invalid capture ID", nil)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.dir == "" {
		dir, err := os.MkdirTemp("", "gantry-")
		if err != nil {
			return "", domain.NewError(domain.CodeInternal, "The temporary directory could not be created", err)
		}
		a.dir = dir
	}
	return filepath.Join(a.dir, id+".pcap"), nil
}

// Compile translates a tcpdump filter into a BPF program the kernel understands.
func (a *Analyzer) Compile(ctx context.Context, filter string, raw bool) ([]ports.BPF, error) {
	if filter == "" {
		return nil, nil
	}
	link := uint32(linkEthernet)
	if raw {
		link = linkRaw
	}
	// If tcpdump learns the link type from a file, it opens no network device and needs no privileges.
	out, err := runTcpdump(ctx, fileHeader(link), "-dd", "--", filter)
	if domain.CodeOf(err) == domain.CodeToolMissing {
		return nil, err
	}
	if err != nil {
		return nil, domain.NewError(domain.CodeInvalid, "The capture filter is invalid", err)
	}
	var program []ports.BPF
	for line := range strings.Lines(out) {
		var i ports.BPF
		if _, err := fmt.Sscanf(strings.TrimSpace(line), "{ 0x%x, %d, %d, 0x%x },", &i.Op, &i.Jt, &i.Jf, &i.K); err != nil {
			return nil, domain.NewError(domain.CodeInternal, "The capture filter could not be compiled", err)
		}
		program = append(program, i)
	}
	return program, nil
}

func fileHeader(link uint32) []byte {
	h := binary.LittleEndian.AppendUint32(nil, 0xa1b2c3d4)
	h = binary.LittleEndian.AppendUint16(h, 2)
	h = binary.LittleEndian.AppendUint16(h, 4)
	h = append(h, make([]byte, 8)...)
	h = binary.LittleEndian.AppendUint32(h, maxSnapLen)
	return binary.LittleEndian.AppendUint32(h, link)
}

// findTcpdump also looks in sbin, which may be missing from the PATH of regular users.
func findTcpdump() (string, error) {
	for _, name := range []string{"tcpdump", "/usr/sbin/tcpdump", "/sbin/tcpdump"} {
		if path, err := exec.LookPath(name); err == nil {
			return path, nil
		}
	}
	return "", domain.NewError(domain.CodeToolMissing, "tcpdump is not installed on this device", nil)
}

// runTcpdump passes the content through a temporary file; the tcpdump on macOS cannot read from a pipe.
func runTcpdump(ctx context.Context, pcap []byte, args ...string) (string, error) {
	tcpdump, err := findTcpdump()
	if err != nil {
		return "", err
	}
	f, err := os.CreateTemp("", "gantry-*.pcap")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name()) //nolint:errcheck
	_, err = f.Write(pcap)
	if err = errors.Join(err, f.Close()); err != nil {
		return "", err
	}
	cmd := exec.CommandContext(ctx, tcpdump, append([]string{"-r", f.Name()}, args...)...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		message := ""
		for line := range strings.Lines(stderr.String()) {
			if !strings.HasPrefix(line, "reading from file") {
				message = strings.TrimSpace(strings.TrimPrefix(line, "tcpdump: "))
			}
		}
		if message == "" {
			return "", err
		}
		return "", errors.New(message)
	}
	return string(out), nil
}

// recording writes the incoming pcap stream both to the file and to the decoder.
type recording struct {
	file *os.File
	pipe *io.PipeWriter
	done chan struct{}
}

func (r *recording) Write(p []byte) (int, error) {
	if n, err := r.file.Write(p); err != nil {
		return n, domain.NewError(domain.CodeInternal, "Packets could not be written to disk", err)
	}
	return r.pipe.Write(p)
}

func (r *recording) Close() error {
	r.pipe.Close() //nolint:errcheck
	<-r.done
	return r.file.Close()
}

// Record reports each packet through onPacket. Close returns once every packet has been reported.
func (a *Analyzer) Record(id string, onPacket func(domain.Packet)) (io.WriteCloser, error) {
	path, err := a.path(id)
	if err != nil {
		return nil, err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return nil, domain.NewError(domain.CodeInternal, "The capture file could not be opened", err)
	}
	pr, pw := io.Pipe()
	rec := &recording{file: file, pipe: pw, done: make(chan struct{})}
	go func() {
		defer close(rec.done)
		// Writing to the file continues even if decoding breaks.
		defer io.Copy(io.Discard, pr) //nolint:errcheck
		reader, err := pcapgo.NewReader(pr)
		if err != nil {
			return
		}
		reader.SetSnaplen(maxSnapLen)
		for index := 0; ; index++ {
			data, info, err := reader.ReadPacketData()
			if err != nil {
				return
			}
			p := summarize(gopacket.NewPacket(data, reader.LinkType(), gopacket.DecodeOptions{Lazy: true, NoCopy: true}))
			p.Index, p.At, p.Length = index, info.Timestamp, info.Length
			onPacket(p)
		}
	}()
	return rec, nil
}

// Describe explains a single packet with the output of tcpdump -vvv -X.
func (a *Analyzer) Describe(ctx context.Context, id string, index int) (string, error) {
	path, err := a.path(id)
	if err != nil {
		return "", err
	}
	one, err := extract(path, index)
	if err != nil {
		return "", domain.NewError(domain.CodeNotFound, "The packet was not found", err)
	}
	out, err := runTcpdump(ctx, one, "-nn", "-e", "-tttt", "-vvv", "-X")
	if domain.CodeOf(err) == domain.CodeToolMissing {
		return "", err
	}
	if err != nil {
		return "", domain.NewError(domain.CodeInternal, "The packet could not be decoded", err)
	}
	return out, nil
}

// extract produces a pcap that contains only the requested packet.
func extract(path string, index int) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close() //nolint:errcheck
	header := make([]byte, headerSize)
	if _, err := io.ReadFull(f, header); err != nil {
		return nil, err
	}
	// Talos writes little-endian; the other order is valid pcap too.
	var order binary.ByteOrder = binary.LittleEndian
	if header[0] == 0xa1 {
		order = binary.BigEndian
	}
	record := make([]byte, 16)
	for i := 0; ; i++ {
		if _, err := io.ReadFull(f, record); err != nil {
			return nil, err
		}
		size := order.Uint32(record[8:])
		if size > maxSnapLen {
			return nil, errors.New("corrupt record")
		}
		if i < index {
			if _, err := f.Seek(int64(size), io.SeekCurrent); err != nil {
				return nil, err
			}
			continue
		}
		data := make([]byte, size)
		if _, err := io.ReadFull(f, data); err != nil {
			return nil, err
		}
		return bytes.Join([][]byte{header, record, data}, nil), nil
	}
}

func (a *Analyzer) Save(id, target string) error {
	path, err := a.path(id)
	if err != nil {
		return err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return domain.NewError(domain.CodeNotFound, "The capture file does not exist", err)
	}
	if err := os.WriteFile(target, raw, 0o600); err != nil {
		return domain.NewError(domain.CodeInternal, "The file could not be saved", err)
	}
	return nil
}

// Remove deletes the file and, once empty, the temporary directory.
func (a *Analyzer) Remove(id string) error {
	path, err := a.path(id)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return domain.NewError(domain.CodeInternal, "The capture file could not be deleted", err)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if os.Remove(a.dir) == nil {
		a.dir = ""
	}
	return nil
}
