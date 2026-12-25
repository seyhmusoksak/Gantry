package store

import (
	"os"
	"testing"

	"gantry/internal/domain"
)

func TestRoundTrip(t *testing.T) {
	s := NewClusters(t.TempDir())
	if l, err := s.List(); err != nil || len(l) != 0 {
		t.Fatal(l, err)
	}
	for _, id := range []string{"b", "a"} {
		if err := s.Save(domain.Cluster{ID: id, Name: id}); err != nil {
			t.Fatal(err)
		}
	}
	if l, _ := s.List(); len(l) != 2 || l[0].ID != "a" {
		t.Fatal(l)
	}
	if st, _ := os.Stat(s.path); st.Mode().Perm() != 0o600 {
		t.Fatal(st.Mode())
	}
	if err := s.Delete("a"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get("a"); domain.CodeOf(err) != domain.CodeNotFound {
		t.Fatal(err)
	}
}

func TestCorruptFileIsNotOverwritten(t *testing.T) {
	s := NewClusters(t.TempDir())
	if err := os.WriteFile(s.path, []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := s.Save(domain.Cluster{ID: "a"}); err == nil {
		t.Fatal("expected an error")
	}
	if raw, _ := os.ReadFile(s.path); string(raw) != "{broken" {
		t.Fatal("the file was overwritten")
	}
}
