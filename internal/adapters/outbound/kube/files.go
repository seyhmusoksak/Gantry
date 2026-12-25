package kube

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"k8s.io/client-go/tools/clientcmd"

	"gantry/internal/domain"
)

// Files keeps a separate kubeconfig file per cluster for external tools. It never touches the user's own
// ~/.kube/config.
type Files struct{ Dir string }

func (f Files) path(id, name string) string {
	slug := strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-':
			return r
		case r >= 'A' && r <= 'Z':
			return r + ('a' - 'A')
		}
		return '-'
	}, name)
	return filepath.Join(f.Dir, "talos-"+slug+"-"+id[:min(6, len(id))]+".yaml")
}

func (f Files) Write(id, name string, raw []byte) (string, string, error) {
	cfg, err := clientcmd.Load(raw)
	if err != nil || cfg.CurrentContext == "" {
		return "", "", domain.NewError(domain.CodeInvalid, "The kubeconfig returned by Talos could not be read", err)
	}
	path := f.path(id, name)
	if current, err := os.ReadFile(path); err == nil && bytes.Equal(current, raw) {
		return path, cfg.CurrentContext, nil
	}
	if err := os.MkdirAll(f.Dir, 0o700); err != nil {
		return "", "", domain.NewError(domain.CodeInternal, "The directory could not be created", err)
	}
	tmp, err := os.CreateTemp(f.Dir, ".talos-*.tmp") // created with mode 0600
	if err != nil {
		return "", "", domain.NewError(domain.CodeInternal, "The kubeconfig could not be written", err)
	}
	defer os.Remove(tmp.Name()) //nolint:errcheck
	_, werr := tmp.Write(raw)
	if err := errors.Join(werr, tmp.Close(), os.Rename(tmp.Name(), path)); err != nil {
		return "", "", domain.NewError(domain.CodeInternal, "The kubeconfig could not be written", err)
	}
	return path, cfg.CurrentContext, nil
}

func (f Files) Delete(id, name string) error {
	if err := os.Remove(f.path(id, name)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return domain.NewError(domain.CodeInternal, "The kubeconfig could not be deleted", err)
	}
	return nil
}
