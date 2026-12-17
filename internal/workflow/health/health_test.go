package health

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/phsc84/restoresafe/internal/config"
	"github.com/phsc84/restoresafe/internal/format/naming"
	"github.com/phsc84/restoresafe/internal/testutil"
	"github.com/phsc84/restoresafe/internal/workflow/interact"
)

func TestCheckConfigFileHealthOKForExistingFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(configPath, []byte("x"), 0o600); err != nil {
		t.Fatalf("failed to write config file: %v", err)
	}

	items := checkConfigFileHealth(filepath.ToSlash(configPath))
	if len(items) != 1 || items[0].Severity != healthOK {
		t.Fatalf("expected OK health item for existing config, got: %#v", items)
	}
}

func TestCheckConfigFileHealthErrorForMissingFile(t *testing.T) {
	t.Parallel()
	items := checkConfigFileHealth("/nonexistent/config.yaml")
	if len(items) != 1 || items[0].Severity != healthError {
		t.Fatalf("expected ERROR health item for missing config, got: %#v", items)
	}
}

func passwordConfig() *config.Config {
	return &config.Config{AuthenticationMode: config.AuthModePassword}
}

func findItem(items []healthItem, severity healthSeverity, scope, contains string) bool {
	for _, item := range items {
		if item.Severity == severity && item.Scope == scope && strings.Contains(item.Detail, contains) {
			return true
		}
	}
	return false
}

func TestInventoryItemsWarnsWhenNoBackups(t *testing.T) {
	t.Parallel()
	items := checkBackupInventoryHealth(passwordConfig(), t.TempDir())
	if !findItem(items, healthWarn, healthScopeBackupInventory, "No backup sets found") {
		t.Fatalf("expected WARN for empty backup inventory, got: %#v", items)
	}
	if !findItem(items, healthOK, healthScopeKeys, "next backup creates new keys") {
		t.Fatalf("expected key status for empty inventory, got: %#v", items)
	}
}

func TestInventoryItemsReportsCompleteSetAndKeys(t *testing.T) {
	fx := testutil.NewBackupFixture(t, []byte("pw"))
	items := checkBackupInventoryHealth(passwordConfig(), fx.BackupDir)
	if !findItem(items, healthOK, healthScopeBackupInventory, "structurally complete") {
		t.Fatalf("expected complete inventory, got: %#v", items)
	}
	if !findItem(items, healthOK, healthScopeKeys, "Current keys created") {
		t.Fatalf("expected key summary, got: %#v", items)
	}

	yubiCfg := &config.Config{AuthenticationMode: config.AuthModePasswordYubiKey}
	if items := checkBackupInventoryHealth(yubiCfg, fx.BackupDir); !findItem(items, healthWarn, healthScopeKeys, "creates new keys") {
		t.Fatalf("expected warning about new keys after mode change, got: %#v", items)
	}
}

func TestInventoryItemsReportsIncompleteAndOrphanSets(t *testing.T) {
	fx := testutil.NewBackupFixture(t, []byte("pw"))
	// A differential part whose full backup does not exist.
	orphan := naming.BackupEntry{DirectoryName: "Other", ChainID: "ORP001", Date: "2026-03-14", DiffNumber: 1}
	if err := os.WriteFile(naming.PartFileName(fx.BackupDir, orphan, 1), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	items := checkBackupInventoryHealth(passwordConfig(), fx.BackupDir)
	if !findItem(items, healthError, healthScopeBackupSet, orphan.String()) {
		t.Fatalf("expected error for broken set, got: %#v", items)
	}
	if findItem(items, healthOK, healthScopeBackupInventory, "structurally complete") {
		t.Fatalf("did not expect complete inventory message, got: %#v", items)
	}
}

func TestInventoryItemsWarnsAboutLegacyAndTempFiles(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for _, name := range []string{"[Docs]_2026-01-01_OLD001-001.enc", "[Docs]_ABC123_2026-03-14_FULL-001.enc.tmp"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	items := checkBackupInventoryHealth(passwordConfig(), dir)
	if !findItem(items, healthWarn, healthScopeBackupInventory, "RestoreSafe 1.x backups found") {
		t.Fatalf("expected 1.x warning, got: %#v", items)
	}
	if !findItem(items, healthWarn, healthScopeBackupInventory, "interrupted backup") {
		t.Fatalf("expected leftover warning, got: %#v", items)
	}
}

func TestCheckArgon2HealthWarnsOfSettingsForNewKeys(t *testing.T) {
	t.Parallel()

	items := checkArgon2Health(&config.Config{Argon2: config.Argon2{Time: 99, MemoryMB: 512, Threads: 4}})
	if len(items) != 2 || items[0].Code != interact.CodeArgon2OutOfRange || items[1].Code != interact.CodeArgon2NotAdvised {
		t.Fatalf("expected a setting out of range and one not advised, got %#v", items)
	}
	for _, item := range items {
		if item.Severity != healthWarn || item.Scope != healthScopeArgon2 || !strings.Contains(item.Detail, "argon2.") {
			t.Errorf("unexpected item %#v", item)
		}
	}
	// Restores and backups with the current keys go on.
	if r := buildResult(items); r.BlocksBackup() || r.BlocksRestoreOrVerify() {
		t.Error("an argon2 setting must not block anything by itself")
	}
}

func TestCheckArgon2HealthSilentWithTheDefaults(t *testing.T) {
	t.Parallel()

	if items := checkArgon2Health(&config.Config{}); len(items) != 0 {
		t.Fatalf("expected no argon2 health items with the defaults, got: %#v", items)
	}
}

func TestInspectReportsAHealthyConfigWithoutBlocking(t *testing.T) {
	exeDir := t.TempDir()
	source := filepath.Join(exeDir, "Documents")
	backup := filepath.Join(exeDir, "Backups")
	if err := os.MkdirAll(source, 0o750); err != nil {
		t.Fatalf("failed to create source: %v", err)
	}
	if err := os.MkdirAll(backup, 0o750); err != nil {
		t.Fatalf("failed to create backup dir: %v", err)
	}
	configPath := filepath.Join(exeDir, "config.yaml")
	if err := os.WriteFile(configPath, []byte("x"), 0o600); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}

	cfg := &config.Config{
		SourceDirectories: []string{source},
		BackupDirectory:   backup,
		SplitSizeMB:       64,
		LogLevel:          "info",
	}

	result := check(cfg, exeDir, configPath)
	// A healthy config with YubiKey disabled should not block any operation.
	if result.BlocksBackup() {
		t.Fatalf("did not expect a healthy config to block backup, items: %#v", result.items)
	}
	if result.BlocksRestoreOrVerify() {
		t.Fatalf("did not expect a healthy config to block restore/verify, items: %#v", result.items)
	}
}

func TestBuildResultRecordsOnlyErrorScopes(t *testing.T) {
	t.Parallel()

	items := []healthItem{
		{Severity: healthOK, Scope: healthScopeConfig},
		{Severity: healthWarn, Scope: healthScopeSourceDirectory},
		{Severity: healthError, Scope: healthScopeBackupDirectory},
	}

	result := buildResult(items)
	if !result.errorScopes[healthScopeBackupDirectory] {
		t.Fatal("expected backup directory error scope to be recorded")
	}
	if result.errorScopes[healthScopeConfig] {
		t.Fatal("did not expect OK scope to be recorded as error")
	}
	if result.errorScopes[healthScopeSourceDirectory] {
		t.Fatal("did not expect WARN scope to be recorded as error")
	}
}

func TestBlocksBackup(t *testing.T) {
	t.Parallel()

	blockingScopes := []string{
		healthScopeConfig,
		healthScopeSourceDirectory,
		healthScopeBackupDirectory,
		healthScopeYubiKey,
		healthScopeYubiKeys,
	}
	for _, scope := range blockingScopes {
		result := Result{errorScopes: map[string]bool{scope: true}}
		if !result.BlocksBackup() {
			t.Fatalf("expected error in scope %q to block backup", scope)
		}
	}

	if (Result{}).BlocksBackup() {
		t.Fatal("expected no error scopes to allow backup")
	}
	// Backup inventory errors do not block a backup.
	nonBlocking := Result{errorScopes: map[string]bool{healthScopeBackupInventory: true}}
	if nonBlocking.BlocksBackup() {
		t.Fatal("did not expect backup inventory error to block backup")
	}
}

func TestBlocksRestoreOrVerify(t *testing.T) {
	t.Parallel()

	blockingScopes := []string{
		healthScopeConfig,
		healthScopeBackupDirectory,
		healthScopeYubiKey,
	}
	for _, scope := range blockingScopes {
		result := Result{errorScopes: map[string]bool{scope: true}}
		if !result.BlocksRestoreOrVerify() {
			t.Fatalf("expected error in scope %q to block restore/verify", scope)
		}
	}

	if (Result{}).BlocksRestoreOrVerify() {
		t.Fatal("expected no error scopes to allow restore/verify")
	}
	// Source directory errors are irrelevant to restore/verify.
	if (Result{errorScopes: map[string]bool{healthScopeSourceDirectory: true}}).BlocksRestoreOrVerify() {
		t.Fatal("did not expect source directory error to block restore/verify")
	}
}

func TestInspectWarnsOnTrueIdenticalDuplicateSource(t *testing.T) {
	t.Parallel()

	exeDir := t.TempDir()
	shared := filepath.Join(exeDir, "root-a", "Documents")
	target := filepath.Join(exeDir, "target")

	if err := os.MkdirAll(shared, 0o750); err != nil {
		t.Fatalf("failed to create shared source: %v", err)
	}
	if err := os.MkdirAll(target, 0o750); err != nil {
		t.Fatalf("failed to create backup directory: %v", err)
	}

	cfg := &config.Config{
		SourceDirectories: []string{shared, shared},
		BackupDirectory:   target,
		SplitSizeMB:       64,
		LogLevel:          "info",
	}

	items := collectStartupHealthItemsWithConfigPath(cfg, exeDir, filepath.Join(exeDir, "config.yaml"))
	hasDuplicateWarn := false
	for _, item := range items {
		if item.Scope == "Source directory(s)" && item.Severity == healthWarn && strings.Contains(strings.ToLower(item.Detail), "the same folder as") {
			hasDuplicateWarn = true
			break
		}
	}

	if !hasDuplicateWarn {
		t.Fatalf("expected source-directory warning for true identical duplicate, got items: %#v", items)
	}
}

func TestInspectNoAliasCollisionForEncodedSpecialCharacters(t *testing.T) {
	t.Parallel()

	exeDir := t.TempDir()
	first := filepath.Join(exeDir, "Root-A", "Documents")
	second := filepath.Join(exeDir, "Root_A", "Documents")
	third := filepath.Join(exeDir, "Root A", "Documents")
	fourth := filepath.Join(exeDir, "Root.A", "Documents")
	fifth := filepath.Join(exeDir, "Root~A", "Documents")
	target := filepath.Join(exeDir, "target")

	if err := os.MkdirAll(first, 0o750); err != nil {
		t.Fatalf("failed to create first source: %v", err)
	}
	if err := os.MkdirAll(second, 0o750); err != nil {
		t.Fatalf("failed to create second source: %v", err)
	}
	if err := os.MkdirAll(third, 0o750); err != nil {
		t.Fatalf("failed to create third source: %v", err)
	}
	if err := os.MkdirAll(fourth, 0o750); err != nil {
		t.Fatalf("failed to create fourth source: %v", err)
	}
	if err := os.MkdirAll(fifth, 0o750); err != nil {
		t.Fatalf("failed to create fifth source: %v", err)
	}
	if err := os.MkdirAll(target, 0o750); err != nil {
		t.Fatalf("failed to create backup directory: %v", err)
	}

	cfg := &config.Config{
		SourceDirectories: []string{first, second, third, fourth, fifth},
		BackupDirectory:   target,
		SplitSizeMB:       64,
		LogLevel:          "info",
	}

	items := collectStartupHealthItemsWithConfigPath(cfg, exeDir, filepath.Join(exeDir, "config.yaml"))
	hasCollisionError := false
	hasSourceDirectoryError := false
	for _, item := range items {
		if item.Scope == "Source directory" && item.Severity == healthError && strings.Contains(strings.ToLower(item.Detail), "would both be backed up as") {
			hasCollisionError = true
		}
		if item.Scope == "Source directory" && item.Severity == healthError {
			hasSourceDirectoryError = true
		}
	}

	if hasCollisionError {
		t.Fatalf("did not expect alias-collision error, got items: %#v", items)
	}
	if hasSourceDirectoryError {
		t.Fatalf("did not expect source-directory errors for encoded special-character variants, got items: %#v", items)
	}
}

// check is the result of the startup health check, as TakeSnapshot builds
// it; BlocksBackup and
// BlocksRestoreOrVerify decide what its findings block.
func check(cfg *config.Config, exeDir, configPath string) Result {
	return buildResult(inspect(cfg, exeDir, configPath, time.Now()).items)
}

// collectStartupHealthItemsWithConfigPath returns the findings of the startup
// health check.
func collectStartupHealthItemsWithConfigPath(cfg *config.Config, exeDir, configPath string) []healthItem {
	return inspect(cfg, exeDir, configPath, time.Now()).items
}

// checkBackupInventoryHealth returns the findings about the backup directory.
func checkBackupInventoryHealth(cfg *config.Config, backupDir string) []healthItem {
	return inventoryItems(cfg, scanInventory(backupDir), time.Now())
}
