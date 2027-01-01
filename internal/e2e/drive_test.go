package e2e

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/phsc84/restoresafe/internal/format/catalog"
	"github.com/phsc84/restoresafe/internal/testutil"
	"github.com/phsc84/restoresafe/internal/testutil/drive"
	"github.com/phsc84/restoresafe/internal/workflow/backup"
	"github.com/phsc84/restoresafe/internal/workflow/interact"
	"github.com/phsc84/restoresafe/internal/workflow/restore"
)

// TestDriveGoneDuringBackup: the drive with the source folder or the one with
// the backup directory is pulled out while a folder is backed up. The run
// fails, and the older backup is still there and complete, though retention
// keeps only one (SF-35).
func TestDriveGoneDuringBackup(t *testing.T) {
	t.Parallel()
	for _, gone := range []string{"source", "backup directory"} {
		t.Run(gone, func(t *testing.T) {
			t.Parallel()
			sources, backups := t.TempDir(), t.TempDir()
			for _, name := range []string{"a.txt", "b.txt", "sub/c.txt"} {
				writeFile(t, filepath.Join(sources, "Docs", name), strings.Repeat(name, 200_000))
			}
			srcRoot, unplugSource := drive.Map(t, sources)
			dstRoot, unplugBackups := drive.Map(t, backups)
			cfg := progressConfig([]string{filepath.Join(srcRoot, "Docs")}, dstRoot)
			cfg.RetentionKeep = 1
			s := useScript(t, yes, password, password)
			if err := backup.Run(context.Background(), s.ui, cfg, ""); err != nil {
				t.Fatal(err)
			}

			unplug := unplugSource
			if gone == "backup directory" {
				unplug = unplugBackups
			}
			s = useScript(t, yes, password)
			o, hit := cancelAt(s, interact.PhaseBackingUp, unplug)
			err := backup.Run(context.Background(), o, cfg, "")
			if !*hit || err == nil || len(s.ui.Results) != 0 {
				t.Errorf("the backup must fail: pulled out %v, error %v, results %+v", *hit, err, s.ui.Results)
			}
			infos, err := catalog.Inventory(backups)
			if err != nil || len(infos) != 1 || !infos[0].Complete() {
				t.Errorf("expected the first backup alone, got %+v, %v", infos, err)
			}
		})
	}
}

// TestDriveGoneDuringRestore: the drive with the backups or the one that is
// restored to is pulled out while files are written. The restore fails, and
// what it wrote never gets the folder's real name.
func TestDriveGoneDuringRestore(t *testing.T) {
	t.Parallel()
	for _, gone := range []string{"backup directory", "destination"} {
		t.Run(gone, func(t *testing.T) {
			t.Parallel()
			root, backups, restored := t.TempDir(), t.TempDir(), t.TempDir()
			docs := filepath.Join(root, "Docs")
			// More than a part: the parts after the first are opened later.
			writeFile(t, filepath.Join(docs, "a.bin"), testutil.RandomText(3<<20))
			writeFile(t, filepath.Join(docs, "b.txt"), "b")
			backupRoot, unplugBackups := drive.Map(t, backups)
			destRoot, unplugDest := drive.Map(t, restored)
			cfg := progressConfig([]string{docs}, backupRoot)
			s := useScript(t, yes, password, password)
			if err := backup.Run(context.Background(), s.ui, cfg, ""); err != nil {
				t.Fatal(err)
			}

			unplug := unplugDest
			if gone == "backup directory" {
				unplug = unplugBackups
			}
			sets := newestRun(t, cfg)
			s = useScript(t, yes, password)
			o, hit := cancelAt(s, interact.PhaseRestoring, unplug)
			err := restore.Run(context.Background(), o, cfg, "", restore.Request{Sets: sets, Destination: filepath.Join(destRoot, "Restore")})
			if !*hit || err == nil || len(s.ui.Results) != 0 {
				t.Errorf("the restore must fail: pulled out %v, error %v, results %+v", *hit, err, s.ui.Results)
			}
			if _, err := os.Stat(filepath.Join(restored, "Restore", "Docs")); !os.IsNotExist(err) {
				t.Errorf("a folder under its real name passes for complete: %v", err)
			}
		})
	}
}
