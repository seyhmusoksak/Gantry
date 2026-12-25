// Package store keeps the non-secret application data in a JSON file.
package store

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"gantry/internal/domain"
)

type Clusters struct {
	mu   sync.Mutex
	path string
}

func NewClusters(dir string) *Clusters { return &Clusters{path: filepath.Join(dir, "clusters.json")} }

func (s *Clusters) load() (map[string]domain.Cluster, error) {
	raw, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]domain.Cluster{}, nil
	}
	if err != nil {
		return nil, domain.NewError(domain.CodeInternal, "The cluster list could not be read", err)
	}
	out := map[string]domain.Cluster{}
	if err := json.Unmarshal(raw, &out); err != nil {
		// Overwriting a damaged file would lose the records, so an error is returned instead.
		return nil, domain.NewError(domain.CodeInternal, "The cluster list is corrupt: "+s.path, err)
	}
	return out, nil
}

func (s *Clusters) write(m map[string]domain.Cluster) error {
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	err = errors.Join(os.MkdirAll(filepath.Dir(s.path), 0o700), os.WriteFile(tmp, raw, 0o600))
	if err == nil {
		err = os.Rename(tmp, s.path)
	}
	if err != nil {
		return domain.NewError(domain.CodeInternal, "The cluster list could not be written", err)
	}
	return nil
}

func (s *Clusters) List() ([]domain.Cluster, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, err := s.load()
	if err != nil {
		return nil, err
	}
	out := make([]domain.Cluster, 0, len(m))
	for _, c := range m {
		out = append(out, c)
	}
	slices.SortFunc(out, func(a, b domain.Cluster) int { return strings.Compare(a.Name+a.ID, b.Name+b.ID) })
	return out, nil
}

func (s *Clusters) Get(id string) (domain.Cluster, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, err := s.load()
	if err != nil {
		return domain.Cluster{}, err
	}
	c, ok := m[id]
	if !ok {
		return domain.Cluster{}, domain.NewError(domain.CodeNotFound, "The cluster was not found", nil)
	}
	return c, nil
}

func (s *Clusters) Save(c domain.Cluster) error {
	return s.update(func(m map[string]domain.Cluster) { m[c.ID] = c })
}

func (s *Clusters) Delete(id string) error {
	return s.update(func(m map[string]domain.Cluster) { delete(m, id) })
}

func (s *Clusters) update(change func(map[string]domain.Cluster)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, err := s.load()
	if err != nil {
		return err
	}
	change(m)
	return s.write(m)
}
