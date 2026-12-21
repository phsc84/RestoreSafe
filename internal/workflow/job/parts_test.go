package job

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/phsc84/restoresafe/internal/testutil/filelock"
)

func TestDeletePartsSkipsGoneFilesAndStopsAtALockedOne(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	paths := []string{filepath.Join(dir, "a.enc"), filepath.Join(dir, "gone.enc"), filepath.Join(dir, "b.enc")}
	for _, p := range []string{paths[0], paths[2]} {
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	release := filelock.Hold(t, paths[2])
	removed, err := DeleteParts(paths)
	if err == nil || len(removed) != 1 || removed[0] != "a.enc" {
		t.Fatalf("a locked part: removed %v, err %v", removed, err)
	}
	release()
	if removed, err := DeleteParts(paths); err != nil || len(removed) != 1 || removed[0] != "b.enc" {
		t.Fatalf("after the lock: removed %v, err %v", removed, err)
	}
}
