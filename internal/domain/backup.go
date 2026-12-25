package domain

import "time"

type BackupKind string

const (
	BackupEtcd   BackupKind = "etcd"
	BackupConfig BackupKind = "config"
)

// Backup is an etcd backup or an old machine configuration saved on this computer. Both contain secrets.
type Backup struct {
	ID        string     `json:"id"`
	Kind      BackupKind `json:"kind"`
	Node      string     `json:"node"`
	Size      int64      `json:"size"`
	CreatedAt time.Time  `json:"createdAt"`
}

// MachineConfig is the persistent configuration of a node and the digest that identifies it.
type MachineConfig struct {
	Content  string `json:"content"`
	Revision string `json:"revision"`
}

// ConfigChange is the answer of Talos to a configuration change.
type ConfigChange struct {
	Details  string   `json:"details"`
	Warnings []string `json:"warnings"`
}
