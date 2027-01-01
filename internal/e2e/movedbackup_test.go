package e2e

import (
	"context"
	"crypto/rand"
	"os"
	"path/filepath"
	"testing"

	"github.com/phsc84/restoresafe/internal/config"
	"github.com/phsc84/restoresafe/internal/format/catalog"
	"github.com/phsc84/restoresafe/internal/testutil"
	"github.com/phsc84/restoresafe/internal/workflow/interact"
	"github.com/phsc84/restoresafe/internal/workflow/restore"
)

// Core spec 9 (SF-98): the user moves an older backup back into the backup
// directory, and a backup runs when only some of its files are there. They are
// the only copy, so the cleanup leaves them, and the backup can be restored
// once the rest has followed.
func TestBackupKeepsABackupThatIsBeingMovedBack(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	docs := filepath.Join(root, "Documents")
	big := make([]byte, 2_500_000) // three parts of 1 MB
	rand.Read(big)                 //nolint:errcheck
	writeFile(t, filepath.Join(docs, "big.bin"), string(big))
	cfg := &config.Config{
		SourceDirectories: []string{docs}, BackupDirectory: filepath.Join(root, "Backups"),
		SplitSizeMB: 1, RetentionKeep: 3, LogLevel: "info",
		AuthenticationMode: config.AuthModePassword, Argon2: testutil.FastArgon2Config, Differential: fullBackupsOnly,
	}
	runBackup(t, cfg, yes, password, password)
	infos, err := catalog.Inventory(cfg.BackupDirectory)
	if err != nil || len(infos) != 1 || len(infos[0].Parts) != 3 {
		t.Fatalf("expected one backup of three parts: %v, %v", infos, err)
	}
	old := infos[0]
	runBackup(t, cfg, yes, password)

	last, elsewhere := old.Parts[2], filepath.Join(root, "last part")
	if err := os.Rename(last, elsewhere); err != nil {
		t.Fatal(err)
	}
	runBackup(t, cfg, []interact.BackupStart{interact.BackupAsPlanned}, password)
	if err := os.Rename(elsewhere, last); err != nil {
		t.Fatal(err)
	}

	dest := filepath.Join(root, "Restore")
	s := useScript(t, yes, password)
	if err := restore.Run(context.Background(), s.ui, cfg, "", restore.Request{Sets: runSets(t, cfg, string(old.Entry.ChainID)), Destination: dest}); err != nil {
		t.Fatalf("restore: %v", err)
	}
	assertTreesEqual(t, docs, filepath.Join(dest, "Documents"))
}
