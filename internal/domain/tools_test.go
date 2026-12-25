package domain

import "testing"

func TestFullFilter(t *testing.T) {
	for want, r := range map[string]CaptureRequest{
		"not port 50000":                  {},
		"(tcp or udp) and not port 50000": {Filter: " tcp or udp "},
		"icmp":                            {Filter: "icmp", IncludeAPI: true},
		"":                                {IncludeAPI: true},
	} {
		if got := r.FullFilter(); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestCaptureLink(t *testing.T) {
	links := []Link{
		{Name: "eth0", Physical: true, Up: true, Addresses: []string{"10.0.0.12/24"}},
		{Name: "flannel.1", Addresses: []string{"10.244.0.0/32"}},
		{Name: "cni0", Addresses: []string{"10.244.0.1/24"}},
	}
	for ip, want := range map[string]string{"10.244.0.7": "cni0", "10.0.0.12": "eth0", "10.244.9.9": "eth0", "": "eth0"} {
		if got := CaptureLink(links, ip); got != want {
			t.Errorf("%s: got %s, want %s", ip, got, want)
		}
	}
}

func TestProxyNormalize(t *testing.T) {
	p, err := Proxy{HTTP: " 10.0.0.5:3128 ", HTTPS: "http://u:p@h:1", NoProxy: "a, b\na;.svc"}.Normalize()
	if err != nil || p.HTTP != "http://10.0.0.5:3128" || p.NoProxy != "a,b,.svc" {
		t.Fatal(p, err)
	}
	if p, err := (Proxy{NoProxy: "a"}).Normalize(); err != nil || p != (Proxy{}) {
		t.Fatal("without a proxy there must be no exceptions either", p, err)
	}
	for _, bad := range []string{"ftp://h:1", "http://", "http://[x"} {
		if _, err := (Proxy{HTTP: bad}).Normalize(); CodeOf(err) != CodeInvalid {
			t.Errorf("%s was accepted", bad)
		}
	}
}

func TestAttachPartitions(t *testing.T) {
	got := AttachPartitions([]BlockDevice{{Name: "sda", Path: "/dev/sda"}, {Name: "sdb", Path: "/dev/sdb", System: true}},
		[]Partition{{Label: "B", Disk: "/dev/sdb", Index: 2}, {Label: "A", Disk: "/dev/sdb", Index: 1}})
	if got[0].Name != "sdb" || len(got[0].Partitions) != 2 || got[0].Partitions[0].Label != "A" || got[1].Partitions == nil {
		t.Fatalf("%+v", got)
	}
}
