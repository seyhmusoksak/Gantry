package domain

import "time"

// Counters are the raw, growing counters read from a node.
type Counters struct {
	At                time.Time
	CPUBusy, CPUTotal float64
	Cores             int
	BootTime          time.Time
	MemTotal, MemUsed uint64
	Load1             float64
	RxBytes, TxBytes  uint64
	Disks             []DiskUsage
}

type DiskUsage struct {
	Mount string `json:"mount"`
	Total uint64 `json:"total"`
	Used  uint64 `json:"used"`
}

// Metrics are the computed values shown in the interface.
type Metrics struct {
	At time.Time `json:"at"`
	// RatesReady indicates that the rates could be computed; it is false at the first sample.
	RatesReady    bool        `json:"ratesReady"`
	CPUPercent    float64     `json:"cpuPercent"`
	RxPerSec      float64     `json:"rxPerSec"`
	TxPerSec      float64     `json:"txPerSec"`
	Cores         int         `json:"cores"`
	Load1         float64     `json:"load1"`
	MemTotal      uint64      `json:"memTotal"`
	MemUsed       uint64      `json:"memUsed"`
	UptimeSeconds int64       `json:"uptimeSeconds"`
	Disks         []DiskUsage `json:"disks"`
}

// ComputeMetrics computes rates from the difference between two samples.
func ComputeMetrics(prev *Counters, cur Counters) Metrics {
	m := Metrics{
		At: cur.At, Cores: cur.Cores, Load1: cur.Load1,
		MemTotal: cur.MemTotal, MemUsed: cur.MemUsed, Disks: cur.Disks,
	}
	if m.Disks == nil {
		m.Disks = []DiskUsage{}
	}
	if !cur.BootTime.IsZero() {
		m.UptimeSeconds = int64(cur.At.Sub(cur.BootTime).Seconds())
	}
	if prev == nil || !prev.BootTime.Equal(cur.BootTime) {
		return m // First sample, or the node rebooted: the counters cannot be compared.
	}
	secs := cur.At.Sub(prev.At).Seconds()
	total := cur.CPUTotal - prev.CPUTotal
	if secs <= 0 || total <= 0 {
		return m
	}
	m.RatesReady = true
	m.CPUPercent = min(100, max(0, (cur.CPUBusy-prev.CPUBusy)/total*100))
	m.RxPerSec = rate(prev.RxBytes, cur.RxBytes, secs)
	m.TxPerSec = rate(prev.TxBytes, cur.TxBytes, secs)
	return m
}

func rate(prev, cur uint64, secs float64) float64 {
	if cur < prev {
		return 0 // The interface was removed or its counter was reset.
	}
	return float64(cur-prev) / secs
}
