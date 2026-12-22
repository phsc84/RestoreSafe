package setwriter

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/phsc84/restoresafe/internal/format/catalog"
	"github.com/phsc84/restoresafe/internal/format/naming"
	"github.com/phsc84/restoresafe/internal/testutil/filelock"
)

// A virus scanner that holds a finished part for a moment must not cost the
// whole backup.
func TestFinalizePartsWaitsForAHeldFile(t *testing.T) {
	dir := t.TempDir()
	tmp := filepath.Join(dir, "[src]_ABC123_2026-09-26_FULL-001.enc"+naming.TempSuffix)
	if err := os.WriteFile(tmp, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	release := filelock.Hold(t, tmp)
	go func() { time.Sleep(700 * time.Millisecond); release() }()
	if _, err := FinalizeParts([]string{tmp}); err != nil {
		t.Fatalf("FinalizeParts: %v", err)
	}
	if left, _ := catalog.ListTempParts(dir); len(left) != 0 {
		t.Fatalf("not renamed: %v", left)
	}
}
