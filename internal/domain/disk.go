package domain

import (
	"cmp"
	"slices"
)

// BlockDevice is a disk on the node and the partitions on it.
type BlockDevice struct {
	Name       string      `json:"name"`
	Path       string      `json:"path"`
	Size       uint64      `json:"size"`
	Model      string      `json:"model"`
	Serial     string      `json:"serial"`
	Transport  string      `json:"transport"`
	Rotational bool        `json:"rotational"`
	ReadOnly   bool        `json:"readOnly"`
	System     bool        `json:"system"` // the disk Talos is installed on
	Filesystem string      `json:"filesystem"`
	Mounts     []string    `json:"mounts"`
	Partitions []Partition `json:"partitions"`
}

type Partition struct {
	Path       string   `json:"path"`
	Label      string   `json:"label"`
	Filesystem string   `json:"filesystem"`
	Size       uint64   `json:"size"`
	Mounts     []string `json:"mounts"`
	Index      uint     `json:"-"`
	Disk       string   `json:"-"` // path of the disk it belongs to
}

// AttachPartitions places the partitions on their disks. The system disk comes first.
func AttachPartitions(disks []BlockDevice, partitions []Partition) []BlockDevice {
	for i := range disks {
		disks[i].Partitions = []Partition{}
		for _, p := range partitions {
			if p.Disk == disks[i].Path {
				disks[i].Partitions = append(disks[i].Partitions, p)
			}
		}
		slices.SortFunc(disks[i].Partitions, func(a, b Partition) int { return cmp.Compare(a.Index, b.Index) })
	}
	slices.SortFunc(disks, func(a, b BlockDevice) int {
		if a.System != b.System {
			if a.System {
				return -1
			}
			return 1
		}
		return cmp.Compare(a.Name, b.Name)
	})
	return disks
}
