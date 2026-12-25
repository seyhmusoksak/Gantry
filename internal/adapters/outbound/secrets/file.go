// Package secrets stores cluster credentials.
package secrets

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"gantry/internal/domain"
)

// File keeps credentials in files that only the user can read, as talosctl does.
type File struct{ Dir string }

func (f File) path(id string) string { return filepath.Join(f.Dir, filepath.Base(id)+".talosconfig") }

func (f File) Put(id string, c domain.Credentials) error {
	if err := os.MkdirAll(f.Dir, 0o700); err != nil {
		return err
	}
	// Written next to the target first, so an interrupted write does not damage the existing data.
	tmp := f.path(id) + ".tmp"
	if err := os.WriteFile(tmp, c.Talosconfig, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, f.path(id))
}

func (f File) Get(id string) (domain.Credentials, error) {
	raw, err := os.ReadFile(f.path(id))
	if errors.Is(err, fs.ErrNotExist) {
		return domain.Credentials{}, domain.NewError(domain.CodeNotFound, "No credentials are stored for this cluster", err)
	}
	if err != nil {
		return domain.Credentials{}, domain.NewError(domain.CodeDenied, "The credentials of this cluster could not be read", err)
	}
	return domain.Credentials{Talosconfig: raw}, nil
}

func (f File) Delete(id string) error {
	if err := os.Remove(f.path(id)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
