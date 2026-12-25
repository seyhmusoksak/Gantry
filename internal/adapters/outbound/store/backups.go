package store

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"gantry/internal/domain"
)

const backupTime = "20060102T150405.000Z"

var backupExt = map[domain.BackupKind]string{domain.BackupEtcd: ".db", domain.BackupConfig: ".yaml"}

// Backups keeps backups in one directory per cluster. The file name carries all the information:
// "<time>_<kind>_<node>.<extension>".
type Backups struct{ Dir string }

func (b Backups) Create(clusterID string, kind domain.BackupKind, node string, content io.Reader) (domain.Backup, error) {
	fail := func(err error) (domain.Backup, error) {
		var known *domain.Error
		if errors.As(err, &known) {
			return domain.Backup{}, err
		}
		return domain.Backup{}, domain.NewError(domain.CodeInternal, "The backup could not be saved", err)
	}
	dir := filepath.Join(b.Dir, clusterID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fail(err)
	}
	tmp, err := os.CreateTemp(dir, ".yedek-*.tmp") // created with mode 0600
	if err != nil {
		return fail(err)
	}
	defer os.Remove(tmp.Name()) //nolint:errcheck
	size, err := io.Copy(tmp, content)
	if err = errors.Join(err, tmp.Sync(), tmp.Close()); err != nil {
		return fail(err)
	}
	now := time.Now().UTC()
	id := now.Format(backupTime) + "_" + string(kind) + "_" + safeName(node) + backupExt[kind]
	if err := os.Rename(tmp.Name(), filepath.Join(dir, id)); err != nil {
		return fail(err)
	}
	return domain.Backup{ID: id, Kind: kind, Node: safeName(node), Size: size, CreatedAt: now}, nil
}

func (b Backups) List(clusterID string) ([]domain.Backup, error) {
	entries, err := os.ReadDir(filepath.Join(b.Dir, clusterID))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, domain.NewError(domain.CodeInternal, "Backups could not be read", err)
	}
	out := []domain.Backup{}
	for _, e := range entries {
		backup, ok := parseBackup(e.Name())
		info, err := e.Info()
		if !ok || err != nil {
			continue
		}
		backup.Size = info.Size()
		out = append(out, backup)
	}
	slices.SortFunc(out, func(a, b domain.Backup) int { return b.CreatedAt.Compare(a.CreatedAt) })
	return out, nil
}

func parseBackup(name string) (domain.Backup, bool) {
	parts := strings.SplitN(name, "_", 3)
	if len(parts) != 3 {
		return domain.Backup{}, false
	}
	at, err := time.Parse(backupTime, parts[0])
	kind := domain.BackupKind(parts[1])
	node, matches := strings.CutSuffix(parts[2], backupExt[kind])
	if err != nil || backupExt[kind] == "" || !matches {
		return domain.Backup{}, false
	}
	return domain.Backup{ID: name, Kind: kind, Node: node, CreatedAt: at}, true
}

// Path accepts only names written by this store; it cannot lead outside the directory.
func (b Backups) Path(clusterID, id string) (string, error) {
	_, ok := parseBackup(id)
	path := filepath.Join(b.Dir, clusterID, id)
	if _, err := os.Stat(path); !ok || filepath.Base(id) != id || filepath.Base(clusterID) != clusterID || err != nil {
		return "", domain.NewError(domain.CodeNotFound, "The backup was not found", nil)
	}
	return path, nil
}

func (b Backups) Open(clusterID, id string) (io.ReadCloser, error) {
	path, err := b.Path(clusterID, id)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, domain.NewError(domain.CodeInternal, "The backup could not be read", err)
	}
	return f, nil
}

func (b Backups) Delete(clusterID, id string) error {
	path, err := b.Path(clusterID, id)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil {
		return domain.NewError(domain.CodeInternal, "The backup could not be deleted", err)
	}
	return nil
}

func safeName(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '.' {
			return r
		}
		return '-'
	}, s)
}
