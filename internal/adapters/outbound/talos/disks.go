package talos

import (
	"context"
	"path"
	"slices"

	"github.com/cosi-project/runtime/pkg/safe"
	"github.com/cosi-project/runtime/pkg/state"
	"github.com/siderolabs/talos/pkg/machinery/client"
	"github.com/siderolabs/talos/pkg/machinery/resources/block"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

// BlockDevices reads the disks together with their partitions and mount points.
func (c *Client) BlockDevices(ctx context.Context, t ports.Target, node string) ([]domain.BlockDevice, error) {
	conn, err := c.conn(t)
	if err != nil {
		return nil, err
	}
	ctx = client.WithNode(ctx, node)
	disks, err := safe.StateListAll[*block.Disk](ctx, conn.State())
	if err != nil {
		return nil, translate(err)
	}
	volumes, err := safe.StateListAll[*block.DiscoveredVolume](ctx, conn.State())
	if err != nil {
		return nil, translate(err)
	}
	mounted, err := safe.StateListAll[*block.MountStatus](ctx, conn.State())
	if err != nil {
		return nil, translate(err)
	}
	system := ""
	if s, err := safe.StateGetByID[*block.SystemDisk](ctx, conn.State(), block.SystemDiskID); err == nil {
		system = s.TypedSpec().DevPath
	} else if !state.IsNotFoundError(err) {
		return nil, translate(err)
	}

	mounts := map[string][]string{}
	for m := range mounted.All() {
		s := m.TypedSpec()
		if !slices.Contains(mounts[s.Source], s.Target) {
			mounts[s.Source] = append(mounts[s.Source], s.Target)
		}
	}
	at := func(dev string) []string { return append([]string{}, mounts[dev]...) }

	var partitions []domain.Partition
	whole := map[string]string{} // file system of a disk without partitions
	for v := range volumes.All() {
		s := v.TypedSpec()
		if s.Type != "partition" {
			whole[s.DevPath] = s.Name
			continue
		}
		label := s.PartitionLabel
		if label == "" {
			label = s.Label
		}
		partitions = append(partitions, domain.Partition{Path: s.DevPath, Label: label, Filesystem: s.Name, Size: s.Size,
			Mounts: at(s.DevPath), Index: s.PartitionIndex, Disk: s.ParentDevPath})
	}
	out := []domain.BlockDevice{}
	for d := range disks.All() {
		s := d.TypedSpec()
		if s.Readonly && s.Transport == "" && s.Model == "" { // Talos's own read-only image (loop).
			continue
		}
		out = append(out, domain.BlockDevice{Name: path.Base(s.DevPath), Path: s.DevPath, Size: s.Size, Model: s.Model, Serial: s.Serial,
			Transport: s.Transport, Rotational: s.Rotational, ReadOnly: s.Readonly, System: s.DevPath == system,
			Filesystem: whole[s.DevPath], Mounts: at(s.DevPath)})
	}
	return domain.AttachPartitions(out, partitions), nil
}
