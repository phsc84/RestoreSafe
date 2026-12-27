package view

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/phsc84/restoresafe/internal/config"
)

func TestConfigNotice(t *testing.T) {
	t.Parallel()
	const (
		retired = "No longer used (ignored):\n• io_diagnostics (line 4): Set log_level to \"debug\" if you want the I/O diagnostics."
		missing = "Missing (defaults apply):\n" +
			"• exclude (none): Files and folders to leave out of every backup.\n" +
			"• log_level (info): How much the log says: \"info\" or \"debug\".\n" +
			"• argon2: How much each guess of a password costs an attacker, for new keys only."
		raised = "Recommended value raised:\n• argon2.memory_mb: 4096 is recommended now, your file has 512. " +
			"It makes guessing your password harder. Raise it if every PC that restores your backups has at least 8 GB of memory. It applies when you create new keys."
		does = "Update removes the settings no longer used, adds the missing ones with their defaults, and keeps a copy of the old file. " +
			"Edit opens the file with this explanation beside it. Not now asks again at the next start."
	)
	keys := []string{"exclude", "log_level", "argon2"}
	old := []config.Retired{{Key: "io_diagnostics", Line: 4}}
	for _, tc := range []struct {
		name    string
		missing []string
		retired []config.Retired
		memory  int
		want    []string // nil: no notice
	}{
		{"up to date", nil, nil, 4096, nil},
		{"only raised", nil, nil, 512, nil}, // the health check names it
		{"missing", keys, nil, 4096, []string{missing, does}},
		{"retired", nil, old, 4096, []string{retired, does}},
		{"all", keys, old, 512, []string{retired, missing, raised, does}},
	} {
		cfg := &config.Config{MissingKeys: tc.missing, RetiredKeys: tc.retired, Argon2: config.Argon2{MemoryMB: tc.memory}}
		n := ConfigNoticeOf(cfg, `C:\RestoreSafe\work.yaml`)
		if tc.want == nil {
			if n != nil {
				t.Errorf("%s: %+v", tc.name, n)
			}
			continue
		}
		if n == nil || n.Instruction != "Update work.yaml?" || n.Update != "&Update" || n.Edit != "&Edit" || n.Later != "&Not now" || n.Warning != (tc.retired != nil) {
			t.Fatalf("%s: %+v", tc.name, n)
		}
		if want := strings.Join(tc.want, "\n\n"); n.Content != want {
			t.Errorf("%s:\n%s\nwant:\n%s", tc.name, n.Content, want)
		}
		if len(n.Hints) != len(tc.want)-1 {
			t.Errorf("%s: %d sections beside the editor, want %d", tc.name, len(n.Hints), len(tc.want)-1)
		}
		checkWriting(t, n)
	}
}

func TestConfigUpdated(t *testing.T) {
	t.Parallel()
	done := ConfigUpdated(`C:\RestoreSafe\config.yaml.2026-10-17_090000.bak`)
	if done != "Updated. The previous file is saved as config.yaml.2026-10-17_090000.bak. Use it if you go back to an older version of RestoreSafe." {
		t.Errorf("updated: %q", done)
	}
	failed := ConfigNotUpdated(`C:\RestoreSafe\config.yaml`, errors.New("the file is read-only"))
	if failed.Instruction != "config.yaml wasn't changed" || !strings.Contains(failed.Content, "read-only") || !strings.HasSuffix(failed.Content, "RestoreSafe uses the settings as they are.") {
		t.Errorf("failed: %+v", failed)
	}
	checkWriting(t, failed)
}

// A setting that is added, retired or gets a higher recommended value needs
// its explanation in the notice.
func TestEverySettingIsExplained(t *testing.T) {
	t.Parallel()
	check := func(kind string, texts map[string]string, keys []string) {
		for _, key := range keys {
			if texts[key] == "" {
				t.Errorf("%s %s has no explanation", kind, key)
			}
			checkWriting(t, texts[key])
		}
		if len(texts) != len(keys) {
			t.Errorf("%d explanations for %d %s settings", len(texts), len(keys), kind)
		}
	}
	// A file without any block lacks each by its name, one with a key of each
	// block lacks the others by their paths.
	known := map[string]bool{"differential.enabled": true, "argon2.time": true}
	for _, blocks := range []string{"", "differential:\n  enabled: true\nargon2:\n  time: 2\n"} {
		path := filepath.Join(t.TempDir(), "config.yaml")
		if err := os.WriteFile(path, []byte("source_directories: [\"C:/Docs\"]\nbackup_directory: \"C:/Backup\"\n"+blocks), 0o600); err != nil {
			t.Fatal(err)
		}
		cfg, err := config.Load(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, key := range cfg.MissingKeys {
			known[key] = true
		}
	}
	check("known", settingTexts, slices.Collect(maps.Keys(known)))
	check("retired", retiredTexts, config.RetiredKeys)
	var raised []string
	for _, r := range (&config.Config{Argon2: config.Argon2{MemoryMB: 512}}).RaisedDefaults() {
		raised = append(raised, r.Key)
	}
	check("raised", raisedTexts, raised)
}
