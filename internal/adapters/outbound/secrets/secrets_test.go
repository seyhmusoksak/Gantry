package secrets

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

func roundTrip(t *testing.T, s ports.SecretStore) {
	t.Helper()
	const id = "roundtrip"
	t.Cleanup(func() { _ = s.Delete(id) })
	for _, size := range []int{10, 8000} { // The second one tests both an update and large data.
		want := bytes.Repeat([]byte("x"), size)
		if err := s.Put(id, domain.Credentials{Talosconfig: want}); err != nil {
			t.Fatal(err)
		}
		got, err := s.Get(id)
		if err != nil || !bytes.Equal(got.Talosconfig, want) {
			t.Fatalf("%d bytes: %v", size, err)
		}
	}
	if err := s.Delete(id); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(id); domain.CodeOf(err) != domain.CodeNotFound {
		t.Fatalf("a deleted record was read: %v", err)
	}
	if err := s.Delete(id); err != nil {
		t.Fatalf("a second delete must not fail: %v", err)
	}
}

func TestFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "secrets")
	roundTrip(t, File{Dir: dir})

	if err := (File{Dir: dir}).Put("mode", domain.Credentials{Talosconfig: []byte("x")}); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]os.FileMode{dir: 0o700, filepath.Join(dir, "mode.talosconfig"): 0o600} {
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != want {
			t.Errorf("%s is accessible to others: %v %v", path, info, err)
		}
	}
}
