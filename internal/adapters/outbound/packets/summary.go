package packets

import (
	"bytes"
	"fmt"
	"net/netip"
	"strings"
	"unicode/utf8"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"

	"gantry/internal/domain"
)

// summarize describes a packet in one line. For tunnels such as VXLAN it shows the inner packet.
func summarize(p gopacket.Packet) domain.Packet {
	var out domain.Packet
	tunnel := ""
	for _, layer := range p.Layers() {
		switch l := layer.(type) {
		case *layers.Ethernet:
			out.Protocol, out.Source, out.Target = l.EthernetType.String(), l.SrcMAC.String(), l.DstMAC.String()
		case *layers.ARP:
			out.Protocol, out.Source, out.Target = "ARP", ip(l.SourceProtAddress), ip(l.DstProtAddress)
			out.Info = "Who has " + out.Target
			if l.Operation == layers.ARPReply {
				out.Info = fmt.Sprintf("%s is at %x", out.Source, l.SourceHwAddress)
			}
		case *layers.IPv4:
			out.Protocol, out.Source, out.Target = l.Protocol.String(), l.SrcIP.String(), l.DstIP.String()
		case *layers.IPv6:
			out.Protocol, out.Source, out.Target = l.NextHeader.String(), l.SrcIP.String(), l.DstIP.String()
		case *layers.ICMPv4:
			out.Protocol, out.Info = "ICMP", l.TypeCode.String()
		case *layers.ICMPv6:
			out.Protocol, out.Info = "ICMPv6", l.TypeCode.String()
		case *layers.UDP:
			out.Protocol = "UDP"
			out.Source, out.Target = withPort(out.Source, uint16(l.SrcPort)), withPort(out.Target, uint16(l.DstPort))
		case *layers.TCP:
			out.Protocol = "TCP"
			out.Source, out.Target = withPort(out.Source, uint16(l.SrcPort)), withPort(out.Target, uint16(l.DstPort))
			out.Info = tcpInfo(l)
			if name, info := application(l.Payload); name != "" {
				out.Protocol, out.Info = name, info
			}
		case *layers.DNS:
			out.Protocol, out.Info = "DNS", dnsInfo(l)
		case *layers.VXLAN:
			tunnel = fmt.Sprintf("VXLAN %d: ", l.VNI)
			out.Info = ""
		}
	}
	if out.Protocol == "" {
		out.Protocol = "?"
	}
	out.Info = tunnel + out.Info
	return out
}

func ip(raw []byte) string {
	a, _ := netip.AddrFromSlice(raw)
	return a.String()
}

func withPort(address string, port uint16) string {
	a, err := netip.ParseAddr(address)
	if err != nil {
		return address
	}
	return netip.AddrPortFrom(a, port).String()
}

func tcpInfo(t *layers.TCP) string {
	var flags []string
	for _, f := range []struct {
		on   bool
		name string
	}{{t.SYN, "SYN"}, {t.FIN, "FIN"}, {t.RST, "RST"}, {t.PSH, "PSH"}, {t.ACK, "ACK"}} {
		if f.on {
			flags = append(flags, f.name)
		}
	}
	return fmt.Sprintf("[%s] seq %d ack %d win %d len %d", strings.Join(flags, " "), t.Seq, t.Ack, t.Window, len(t.Payload))
}

// application recognizes HTTP and TLS from the start of the payload, regardless of the port.
func application(payload []byte) (name, info string) {
	if len(payload) > 5 && payload[0] == 0x16 && payload[1] == 3 && payload[5] == 1 {
		var tls layers.TLS
		_ = tls.DecodeFromBytes(payload, gopacket.NilDecodeFeedback)
		for _, h := range tls.Handshake {
			if len(h.ClientHello.SNI) > 0 {
				return "TLS", "ClientHello " + string(h.ClientHello.SNI)
			}
		}
		return "TLS", "ClientHello"
	}
	first, _, found := bytes.Cut(payload, []byte("\r\n"))
	if !found || len(first) > 2000 || !utf8.Valid(first) {
		return "", ""
	}
	line := string(first)
	if strings.HasPrefix(line, "HTTP/1.") || strings.HasSuffix(line, " HTTP/1.1") || strings.HasSuffix(line, " HTTP/1.0") {
		return "HTTP", line
	}
	return "", ""
}

func dnsInfo(d *layers.DNS) string {
	var parts []string
	for _, q := range d.Questions {
		parts = append(parts, q.Type.String()+" "+string(q.Name))
	}
	question := strings.Join(parts, ", ")
	if !d.QR {
		return "Query: " + question
	}
	if d.ResponseCode != layers.DNSResponseCodeNoErr {
		return "Response: " + question + ", " + d.ResponseCode.String()
	}
	parts = nil
	for _, a := range d.Answers {
		switch {
		case a.IP != nil:
			parts = append(parts, a.IP.String())
		case len(a.CNAME) > 0:
			parts = append(parts, "CNAME "+string(a.CNAME))
		default:
			parts = append(parts, a.Type.String())
		}
	}
	if len(parts) == 0 {
		return "Response: " + question + ", no records"
	}
	return "Response: " + question + " = " + strings.Join(parts, ", ")
}
