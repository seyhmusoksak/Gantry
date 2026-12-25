package packets

import (
	"bytes"
	"context"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
	"github.com/gopacket/gopacket/pcapgo"

	"gantry/internal/domain"
)

func frame(t *testing.T, transport gopacket.SerializableLayer, payload string) []byte {
	t.Helper()
	eth := &layers.Ethernet{SrcMAC: net.HardwareAddr{2, 0, 0, 0, 0, 1}, DstMAC: net.HardwareAddr{2, 0, 0, 0, 0, 2}, EthernetType: layers.EthernetTypeIPv4}
	ip := &layers.IPv4{Version: 4, TTL: 64, SrcIP: net.IP{10, 0, 0, 1}, DstIP: net.IP{10, 0, 0, 2}, Protocol: layers.IPProtocolTCP}
	if u, ok := transport.(*layers.UDP); ok {
		ip.Protocol = layers.IPProtocolUDP
		_ = u.SetNetworkLayerForChecksum(ip)
	} else {
		_ = transport.(*layers.TCP).SetNetworkLayerForChecksum(ip)
	}
	buf := gopacket.NewSerializeBuffer()
	if err := gopacket.SerializeLayers(buf, gopacket.SerializeOptions{FixLengths: true, ComputeChecksums: true}, eth, ip, transport, gopacket.Payload(payload)); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestRecordDescribeSave(t *testing.T) {
	dns := gopacket.NewSerializeBuffer()
	_ = (&layers.DNS{ID: 1, QDCount: 1, Questions: []layers.DNSQuestion{{Name: []byte("web.default"), Type: layers.DNSTypeA, Class: layers.DNSClassIN}}}).SerializeTo(dns, gopacket.SerializeOptions{FixLengths: true})
	frames := [][]byte{
		frame(t, &layers.TCP{SrcPort: 1234, DstPort: 80, SYN: true, Seq: 7}, ""),
		frame(t, &layers.TCP{SrcPort: 1234, DstPort: 8080, PSH: true, ACK: true}, "GET /welcome HTTP/1.1\r\nHost: x\r\n\r\n"),
		frame(t, &layers.UDP{SrcPort: 999, DstPort: 53}, string(dns.Bytes())),
	}
	var a Analyzer
	var got []domain.Packet
	rec, err := a.Record("x", func(p domain.Packet) { got = append(got, p) })
	if err != nil {
		t.Fatal(err)
	}
	var pcap bytes.Buffer
	w := pcapgo.NewWriter(&pcap)
	_ = w.WriteFileHeader(4096, layers.LinkTypeEthernet)
	for _, f := range frames {
		_ = w.WritePacket(gopacket.CaptureInfo{Timestamp: time.Unix(1700000000, 0), CaptureLength: len(f), Length: len(f)}, f)
	}
	for b := range bytes.Lines(pcap.Bytes()) { // The chunks do not line up with packet boundaries.
		if _, err := rec.Write(b); err != nil {
			t.Fatal(err)
		}
	}
	if err := rec.Close(); err != nil {
		t.Fatal(err)
	}
	want := []domain.Packet{
		{Protocol: "TCP", Info: "[SYN] seq 7", Target: "10.0.0.2:80"},
		{Protocol: "HTTP", Info: "GET /welcome HTTP/1.1", Target: "10.0.0.2:8080"},
		{Protocol: "DNS", Info: "Query: A web.default", Target: "10.0.0.2:53"},
	}
	if len(got) != len(want) {
		t.Fatalf("%+v", got)
	}
	for i, p := range got {
		if p.Index != i || p.Protocol != want[i].Protocol || p.Target != want[i].Target || !strings.HasPrefix(p.Info, want[i].Info) || p.Length != len(frames[i]) {
			t.Errorf("%d: %+v", i, p)
		}
	}
	text, err := a.Describe(context.Background(), "x", 1)
	if err != nil || !strings.Contains(text, "10.0.0.1.1234 > 10.0.0.2.8080") || !strings.Contains(text, "GET /welcome") {
		t.Fatal(text, err)
	}
	if _, err := a.Describe(context.Background(), "x", 3); domain.CodeOf(err) != domain.CodeNotFound {
		t.Fatal(err)
	}
	saved := filepath.Join(t.TempDir(), "s.pcap")
	if err := a.Save("x", saved); err != nil {
		t.Fatal(err)
	}
	if raw, _ := os.ReadFile(saved); !bytes.Equal(raw, pcap.Bytes()) {
		t.Fatal("the file differs from what was captured")
	}
	dir := a.dir
	if err := a.Remove("x"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("the temporary directory was left behind")
	}
	if _, err := a.Record("../x", nil); err == nil {
		t.Fatal("writing outside the directory was possible")
	}
}

func TestCompile(t *testing.T) {
	var a Analyzer
	ctx := context.Background()
	eth, err := a.Compile(ctx, "(tcp port 80) and not port 50000", false)
	if err != nil || len(eth) < 5 {
		t.Fatal(eth, err)
	}
	raw, err := a.Compile(ctx, "(tcp port 80) and not port 50000", true)
	if err != nil || eth[0] == raw[0] {
		t.Fatal("the link type was ignored", err)
	}
	for _, bad := range []string{"broken filter", "-z /bin/sh", "tcp port"} {
		if _, err := a.Compile(ctx, bad, false); domain.CodeOf(err) != domain.CodeInvalid {
			t.Errorf("%q: %v", bad, err)
		}
	}
}
