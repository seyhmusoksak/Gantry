package talos

import (
	"context"
	"slices"
	"strings"
	"time"

	machineapi "github.com/siderolabs/talos/pkg/machinery/api/machine"
	"github.com/siderolabs/talos/pkg/machinery/client"
	"google.golang.org/protobuf/types/known/emptypb"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

func (c *Client) Counters(ctx context.Context, t ports.Target, node string) (domain.Counters, error) {
	conn, err := c.conn(t)
	if err != nil {
		return domain.Counters{}, err
	}
	ctx = client.WithNode(ctx, node)
	out := domain.Counters{At: time.Now()}

	stat, err := conn.MachineService().SystemStat(ctx, &emptypb.Empty{})
	if err != nil {
		return domain.Counters{}, translate(err)
	}
	for _, m := range stat.GetMessages() {
		cpu := m.GetCpuTotal()
		idle := cpu.GetIdle() + cpu.GetIowait()
		out.CPUBusy = cpu.GetUser() + cpu.GetNice() + cpu.GetSystem() + cpu.GetIrq() + cpu.GetSoftIrq() + cpu.GetSteal()
		out.CPUTotal = out.CPUBusy + idle
		out.Cores = len(m.GetCpu())
		out.BootTime = time.Unix(int64(m.GetBootTime()), 0)
	}
	mem, err := conn.Memory(ctx)
	if err != nil {
		return domain.Counters{}, translate(err)
	}
	for _, m := range mem.GetMessages() {
		info := m.GetMeminfo() // values are in KiB
		out.MemTotal = info.GetMemtotal() * 1024
		if info.GetMemavailable() <= info.GetMemtotal() {
			out.MemUsed = (info.GetMemtotal() - info.GetMemavailable()) * 1024
		}
	}
	// The following only enriches the view; failing to read it is not an error.
	if load, err := conn.MachineService().LoadAvg(ctx, &emptypb.Empty{}); err == nil {
		for _, m := range load.GetMessages() {
			out.Load1 = m.GetLoad1()
		}
	}
	if devs, err := conn.MachineService().NetworkDeviceStats(ctx, &emptypb.Empty{}); err == nil {
		for _, m := range devs.GetMessages() {
			for _, d := range m.GetDevices() {
				if physical(d.GetName()) {
					out.RxBytes += d.GetRxBytes()
					out.TxBytes += d.GetTxBytes()
				}
			}
		}
	}
	return out, nil
}

func (c *Client) Disks(ctx context.Context, t ports.Target, node string) ([]domain.DiskUsage, error) {
	conn, err := c.conn(t)
	if err != nil {
		return nil, err
	}
	mounts, err := conn.Mounts(client.WithNode(ctx, node))
	if err != nil {
		return nil, translate(err)
	}
	var out []domain.DiskUsage
	for _, m := range mounts.GetMessages() {
		out = append(out, disks(m.GetStats())...)
	}
	return out, nil
}

// physical filters out pod and tunnel interfaces so that the same traffic is not counted twice.
func physical(name string) bool {
	for _, prefix := range []string{"eth", "en", "wl", "ib"} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

// disks returns each block device once, with its shortest mount point.
func disks(stats []*machineapi.MountStat) []domain.DiskUsage {
	byDevice := map[string]domain.DiskUsage{}
	for _, s := range stats {
		dev := s.GetFilesystem()
		if !strings.HasPrefix(dev, "/dev/") || strings.HasPrefix(dev, "/dev/loop") || s.GetSize() == 0 {
			continue
		}
		if prev, ok := byDevice[dev]; ok && len(prev.Mount) <= len(s.GetMountedOn()) {
			continue
		}
		byDevice[dev] = domain.DiskUsage{Mount: s.GetMountedOn(), Total: s.GetSize(), Used: s.GetSize() - min(s.GetSize(), s.GetAvailable())}
	}
	out := make([]domain.DiskUsage, 0, len(byDevice))
	for _, d := range byDevice {
		out = append(out, d)
	}
	slices.SortFunc(out, func(a, b domain.DiskUsage) int { return strings.Compare(a.Mount, b.Mount) })
	return out
}
