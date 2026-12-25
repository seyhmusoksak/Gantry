package domain

import (
	"fmt"
	"strings"
)

// RestoreNode is a control plane whose etcd data is replaced during the recovery.
type RestoreNode struct {
	Address   string `json:"address"`
	Hostname  string `json:"hostname"`
	Reachable bool   `json:"reachable"`
	// Waiting means that the disk of the node is already empty and its etcd is waiting to be bootstrapped; it
	// is not wiped again.
	Waiting bool `json:"waiting"`
}

func (n RestoreNode) Name() string {
	if n.Hostname != "" {
		return n.Hostname
	}
	return n.Address
}

// RestorePlan is the plan shown before restoring from a backup and built again when starting.
type RestorePlan struct {
	Backup Backup        `json:"backup"`
	Nodes  []RestoreNode `json:"nodes"`
	Checks []Check       `json:"checks"`
	// Phrase is the text the user has to type to confirm.
	Phrase string `json:"phrase"`
	// SaveFirst reports that the current state can be backed up first because etcd is running.
	SaveFirst bool `json:"saveFirst"`
}

func (p RestorePlan) First(level CheckLevel) (Check, bool) { return first(p.Checks, level) }

// Targets are the nodes that are acted on.
func (p RestorePlan) Targets() []RestoreNode {
	var out []RestoreNode
	for _, n := range p.Nodes {
		if n.Reachable {
			out = append(out, n)
		}
	}
	return out
}

// NewRestorePlan builds the checks from the state of the cluster. damaged is the problem of the backup file.
func NewRestorePlan(cluster string, backup Backup, damaged error, o Overview, waiting map[string]bool) RestorePlan {
	p := RestorePlan{Backup: backup, Phrase: cluster, Nodes: []RestoreNode{}, SaveFirst: o.Etcd.HasQuorum()}
	add := func(level CheckLevel, title, detail string) { p.Checks = append(p.Checks, Check{level, title, detail}) }

	if damaged != nil {
		add(CheckBlocker, "The backup cannot be used", damaged.Error())
	} else {
		add(CheckOK, "Backup integrity verified", "")
	}
	var gone, unknown []string
	wipes := 0
	for _, n := range o.Nodes {
		r := RestoreNode{Address: n.Address, Hostname: n.Hostname, Reachable: n.Reachable, Waiting: waiting[n.Address]}
		switch {
		case n.Role == RoleWorker:
			continue
		case n.Role == RoleUnknown:
			unknown = append(unknown, r.Name())
			continue
		case !n.Reachable:
			gone = append(gone, r.Name())
		case !r.Waiting:
			wipes++
		}
		p.Nodes = append(p.Nodes, r)
	}
	if len(p.Targets()) == 0 {
		add(CheckBlocker, "No control plane node is responding", "At least one control plane node must be online to receive the snapshot")
	}
	if len(unknown) > 0 {
		add(CheckBlocker, "The role of some nodes is unknown", strings.Join(unknown, ", ")+" may be control plane nodes. They must be reachable first, so that no outdated etcd instance keeps running")
	}
	if p.SaveFirst {
		add(CheckWarning, "etcd is currently running", "The current state is backed up first. If that backup fails, no changes are made")
	} else {
		add(CheckConfirm, "The current state cannot be backed up", "etcd is not running. After the restore, this backup will be the only copy of the cluster data")
	}
	add(CheckConfirm, "Changes made after this backup will be lost", "All Kubernetes objects are returned to their state at the time of the backup")
	if wipes > 0 {
		add(CheckConfirm, fmt.Sprintf("Control plane nodes whose /var partition will be wiped: %d", wipes), "Images and logs are recreated. Application data stored under /var by local-path or hostPath volumes on these nodes is permanently lost")
	}
	if len(gone) > 0 {
		add(CheckConfirm, strings.Join(gone, ", ")+" is not responding", "Confirm that it is powered off. It cannot rejoin automatically and must be wiped and rejoined from the etcd page")
	}
	add(CheckConfirm, "The Kubernetes API is unavailable during the restore", "Pods on worker nodes keep running, but kubectl and pod scheduling are unavailable")
	return p
}

// The stages of a recovery. Rebooting and the health check are shared with upgrades.
const (
	StageWipe    = "Wipe existing data"
	StageEmpty   = "Verify empty etcd"
	StageUpload  = "Upload snapshot"
	StageRestore = "Bootstrap etcd"
)
