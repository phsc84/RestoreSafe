package deletion

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/phsc84/restoresafe/internal/format/catalog"
	"github.com/phsc84/restoresafe/internal/format/naming"
	"github.com/phsc84/restoresafe/internal/testutil"
	"github.com/phsc84/restoresafe/internal/testutil/drive"
	"github.com/phsc84/restoresafe/internal/workflow/interact/interacttest"
	"github.com/phsc84/restoresafe/internal/workflow/job"
)

// TestRunFailsWhenTheDriveIsGone: sets on a drive that was pulled out
// aren't deleted, and nobody may be told they were (SF-36).
func TestRunFailsWhenTheDriveIsGone(t *testing.T) {
	c := newChainFixture(t)
	before := left(t, c.BackupDir)
	root, unplug := drive.Map(t, c.BackupDir)
	cfg := c.Config()
	cfg.BackupDirectory = root
	testHookBeforeSet = func(n int) {
		if n == 1 {
			unplug()
		}
	}
	t.Cleanup(func() { testHookBeforeSet = nil })

	u := &interacttest.Script{}
	err := Run(context.Background(), u, cfg, "", confirmed(t, root, c.Entry))
	if err == nil || len(u.Results) != 0 {
		t.Errorf("the deletion must fail, got %v and the results %+v", err, u.Results)
	}
	want := slices.DeleteFunc(before, func(name string) bool { return name == c.diffs[1].String() })
	if got := left(t, c.BackupDir); !slices.Equal(got, want) {
		t.Errorf("left %v, want %v", got, want)
	}
}

// TestDeletionGoesOnAfterACrash: RestoreSafe ended while it deleted a full
// backup, whose first part is still there. What is left is shown as an incomplete set, never
// as a backup, and can be deleted.
func TestDeletionGoesOnAfterACrash(t *testing.T) {
	c := newChainFixture(t)
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "big.bin"), []byte(testutil.RandomText(3<<20)), 0o600); err != nil {
		t.Fatal(err)
	}
	big := naming.BackupEntry{DirectoryName: "Big", ChainID: "BIG001", Date: "2026-03-14"}
	testutil.WriteFullSet(t, src, c.BackupDir, big, c.KeySet, c.Master)
	before := confirmed(t, c.BackupDir, big)
	if parts := before.Confirmed[0].Parts; len(parts) < 2 {
		t.Fatalf("the backup must have several parts, got %v", parts)
	} else if _, err := job.DeleteParts(parts[len(parts)-1:]); err != nil {
		t.Fatal(err)
	}

	again := confirmed(t, c.BackupDir, big)
	if s := again.Confirmed[0]; s.Complete() || !catalog.IsIncomplete(s.Err) {
		t.Fatalf("what is left must be incomplete, got %v", s.Err)
	}
	if err := Run(context.Background(), &interacttest.Script{}, c.Config(), "", again); err != nil {
		t.Fatal(err)
	}
	if got := left(t, c.BackupDir); slices.Contains(got, big.String()) || len(got) != 4 {
		t.Fatalf("left %v", got)
	}
}
