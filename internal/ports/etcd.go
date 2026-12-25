package ports

import (
	"context"
	"io"
)

// EtcdSnapshotter streams the etcd database. The last 32 bytes are the SHA-256 digest of everything before
// them.
type EtcdSnapshotter interface {
	EtcdSnapshot(ctx context.Context, t Target, node string) (io.ReadCloser, error)
}

// EtcdOperator maintains a running etcd. Every method is called with a control plane address.
type EtcdOperator interface {
	ForfeitLeadership(ctx context.Context, t Target, node string) error
	Defragment(ctx context.Context, t Target, node string) error
	// DisarmAlarms clears the alarms of all members.
	DisarmAlarms(ctx context.Context, t Target, node string) error
	RemoveMember(ctx context.Context, t Target, node, memberID string) error
}

// EtcdRestorer rebuilds the cluster from an etcd backup.
type EtcdRestorer interface {
	BootID(ctx context.Context, t Target, node string) (string, error)
	// WipeState erases the /var partition of the node and reboots it. The machine configuration is kept.
	WipeState(ctx context.Context, t Target, node string) error
	// EtcdWaiting reports that the node has no etcd data and that the service is waiting to be bootstrapped.
	EtcdWaiting(ctx context.Context, t Target, node string) (bool, error)
	UploadSnapshot(ctx context.Context, t Target, node string, snapshot io.Reader) error
	BootstrapFromSnapshot(ctx context.Context, t Target, node string) error
}
