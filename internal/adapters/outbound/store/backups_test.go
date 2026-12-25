package store

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"

	"gantry/internal/domain"
)

func TestBackups(t *testing.T) {
	b := Backups{Dir: t.TempDir()}
	if list, err := b.List("c"); err != nil || len(list) != 0 {
		t.Fatal(list, err)
	}
	made, err := b.Create("c", domain.BackupEtcd, "../cp_1", strings.NewReader("data"))
	if err != nil {
		t.Fatal(err)
	}
	path, err := b.Path("c", made.ID)
	if err != nil || filepath.Dir(path) != filepath.Join(b.Dir, "c") {
		t.Fatal(path, err)
	}
	if st, _ := os.Stat(path); st.Mode().Perm() != 0o600 {
		t.Fatal(st.Mode())
	}
	if _, err := b.Create("c", domain.BackupEtcd, "cp", iotest.ErrReader(errors.New("lost"))); err == nil {
		t.Fatal("a partial backup was accepted")
	}
	if files, _ := os.ReadDir(filepath.Join(b.Dir, "c")); len(files) != 1 {
		t.Fatal("left behind:", files)
	}
	if list, _ := b.List("c"); len(list) != 1 || list[0].Size != 4 || list[0].Node != "..-cp-1" || list[0].CreatedAt.IsZero() {
		t.Fatalf("%+v", list)
	}
	for _, bad := range []string{"../../x", "clusters.json", ""} {
		if err := b.Delete("c", bad); domain.CodeOf(err) != domain.CodeNotFound {
			t.Fatalf("%q was accepted: %v", bad, err)
		}
	}
	if err := b.Delete("c", made.ID); err != nil {
		t.Fatal(err)
	}
}
