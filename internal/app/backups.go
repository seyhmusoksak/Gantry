package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"hash"
	"io"
	"time"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

const snapshotTimeout = 10 * time.Minute

// Backups manages etcd backups and the machine configurations saved before they were changed.
type Backups struct {
	targets   *Targets
	overviews *Overviews
	etcd      ports.EtcdSnapshotter
	store     ports.BackupStore
	revealer  ports.FileRevealer
}

func NewBackups(targets *Targets, overviews *Overviews, etcd ports.EtcdSnapshotter, store ports.BackupStore, revealer ports.FileRevealer) *Backups {
	return &Backups{targets, overviews, etcd, store, revealer}
}

func (b *Backups) List(clusterID string) ([]domain.Backup, error) { return b.store.List(clusterID) }

func (b *Backups) Delete(clusterID, id string) error { return b.store.Delete(clusterID, id) }

func (b *Backups) Reveal(clusterID, id string) error {
	path, err := b.store.Path(clusterID, id)
	if err != nil {
		return err
	}
	return b.revealer.Reveal(path)
}

// Etcd takes a backup from a healthy control plane. A damaged or partial backup is not kept.
func (b *Backups) Etcd(ctx context.Context, clusterID string) (domain.Backup, error) {
	overview, err := b.overviews.Fresh(ctx, clusterID)
	if err != nil {
		return domain.Backup{}, err
	}
	target, err := b.targets.Resolve(clusterID)
	if err != nil {
		return domain.Backup{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, snapshotTimeout)
	defer cancel()
	last := error(domain.NewError(domain.CodeUnreachable, "No control plane node is responding", nil))
	for _, n := range overview.Nodes {
		if n.Role != domain.RoleControlPlane || !n.Reachable {
			continue
		}
		var backup domain.Backup
		if backup, last = b.snapshot(ctx, target, n); last == nil {
			return backup, nil
		}
	}
	return domain.Backup{}, last
}

func (b *Backups) snapshot(ctx context.Context, target ports.Target, n domain.Node) (domain.Backup, error) {
	stream, err := b.etcd.EtcdSnapshot(ctx, target, n.Address)
	if err != nil {
		return domain.Backup{}, err
	}
	defer stream.Close() //nolint:errcheck
	return b.store.Create(target.Cluster.ID, domain.BackupEtcd, n.Hostname, &snapshotVerifier{src: stream, sum: sha256.New()})
}

func (b *Backups) config(clusterID, node string, content []byte) error {
	_, err := b.store.Create(clusterID, domain.BackupConfig, node, bytes.NewReader(content))
	return err
}

// snapshotVerifier checks the digest at the end of the backup being read and ends the read with an error if
// it does not match.
type snapshotVerifier struct {
	src  io.Reader
	sum  hash.Hash
	tail []byte // last bytes not yet added to sum because they may be the digest
	size int64
}

func (v *snapshotVerifier) Read(p []byte) (int, error) {
	n, err := v.src.Read(p)
	v.size += int64(n)
	v.tail = append(v.tail, p[:n]...)
	if extra := len(v.tail) - sha256.Size; extra > 0 {
		v.sum.Write(v.tail[:extra])
		v.tail = append(v.tail[:0], v.tail[extra:]...)
	}
	if errors.Is(err, io.EOF) && (v.size <= sha256.Size || !bytes.Equal(v.sum.Sum(nil), v.tail)) {
		return n, domain.NewError(domain.CodeInternal, "The etcd snapshot is incomplete or corrupt", nil)
	}
	return n, err
}

// asStage takes a backup as the first step of a job. Without a backup, the job ends before it starts.
func (b *Backups) asStage(ctx context.Context, clusterID string, run *jobRun) error {
	run.begin(0, domain.StageBackup)
	run.log("Copying the etcd database")
	backup, err := b.Etcd(ctx, clusterID)
	if err != nil {
		return fmt.Errorf("backup failed, no changes were made: %w", err)
	}
	run.log("Saved and verified: " + backup.ID)
	run.done(0)
	return nil
}
