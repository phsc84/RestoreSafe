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
	cfg := &config.Config{SourceDirectories: []string{`C:\Docs`}}
	if n := ConfigNoticeOf(cfg, `C:\RestoreSafe\config.yaml`); n != nil {
		t.Fatalf("up to date: %+v", n)
	}

	for _, tc := range []struct {
		name    string
		missing []string
		retired []config.Retired
		want    []string
		not     []string
	}{
		{"missing", []string{"reminder_days", "recovery_code", "differential"}, nil,
			[]string{"Missing (defaults apply):\n• reminder_days\n• recovery_code\n• differential\n\nUpdate fixes"},
			[]string{"No longer used"}},
		{"retired", nil, []config.Retired{{Key: "yubikey_spare", Line: 101}},
			[]string{"No longer used (ignored):\n• yubikey_spare (line 101)\n\nUpdate fixes"},
			[]string{"Missing"}},
		{"both", []string{"argon2"}, []config.Retired{{Key: "io_diagnostics", Line: 4}, {Key: "yubikey_spare", Line: 9}},
			[]string{"No longer used (ignored):\n• io_diagnostics (line 4)\n• yubikey_spare (line 9)\n\nMissing (defaults apply):\n• argon2\n\n" +
				"Update fixes the file and keeps a copy of the old one. Not now asks again at the next start."}, nil},
	} {
		cfg.MissingKeys, cfg.RetiredKeys = tc.missing, tc.retired
		n := ConfigNoticeOf(cfg, `C:\RestoreSafe\work.yaml`)
		if n == nil || n.Instruction != "Update work.yaml?" || n.Update != "&Update work.yaml" || n.Later != "&Not now" {
			t.Fatalf("%s: %+v", tc.name, n)
		}
		for _, w := range tc.want {
			if !strings.Contains(n.Content, w) {
				t.Errorf("%s: %q lacks %q", tc.name, n.Content, w)
			}
		}
		for _, w := range tc.not {
			if strings.Contains(n.Content, w) {
				t.Errorf("%s: %q has %q", tc.name, n.Content, w)
			}
		}
		checkWriting(t, n)
	}
}

func TestConfigUpdated(t *testing.T) {
	t.Parallel()
	const saved = "The previous file is saved as work.yaml.2026-10-17_090000.bak. Use it if you go back to an older version of RestoreSafe."
	cfg := &config.Config{Argon2: config.Argon2{MemoryMB: 4096}}
	old := &config.Config{Argon2: config.Argon2{MemoryMB: 512}}
	retired := []config.Retired{{Key: "io_diagnostics", Line: 4}}
	const (
		removed = "Removed, because RestoreSafe no longer uses them:\n• io_diagnostics: Set log_level to \"debug\" if you want the I/O diagnostics."
		added   = "Added with their defaults, which already applied:\n" +
			"• exclude (none): Files and folders to leave out of every backup.\n" +
			"• log_level (info): How much the log says: \"info\" or \"debug\".\n" +
			"• argon2: How much each guess of a password costs an attacker, for new keys only."
		raised = "Recommended value raised:\n• argon2.memory_mb: 4096 is recommended now, your file has 512. " +
			"It makes guessing your password harder. Raise it if every PC that restores your backups has at least 8 GB of memory. It applies when you create new keys."
	)
	missing := []string{"exclude", "log_level", "argon2"}
	for _, tc := range []struct {
		name    string
		done    config.Updated
		cfg     *config.Config
		want    string
		warning bool
	}{
		{"added", config.Updated{Missing: missing}, cfg, added + "\n\n" + saved, false},
		{"removed", config.Updated{Retired: retired}, cfg, removed + "\n\n" + saved, true},
		{"all", config.Updated{Missing: missing, Retired: retired}, old, removed + "\n\n" + added + "\n\n" + raised + "\n\n" + saved, true},
	} {
		tc.done.Copy = `C:\RestoreSafe\work.yaml.2026-10-17_090000.bak`
		m := ConfigUpdated(`C:\RestoreSafe\work.yaml`, tc.done, tc.cfg)
		if m.Instruction != "work.yaml is up to date" || m.Edit != "&Edit work.yaml" || m.OK != "OK" || m.Warning != tc.warning {
			t.Errorf("%s: %+v", tc.name, m)
		}
		if m.Content != tc.want {
			t.Errorf("%s:\n%s\nwant:\n%s", tc.name, m.Content, tc.want)
		}
		checkWriting(t, m)
	}
	failed := ConfigNotUpdated(`C:\RestoreSafe\config.yaml`, errors.New("the file is read-only"))
	if failed.Instruction != "config.yaml wasn't changed" || !strings.Contains(failed.Content, "read-only") || !strings.HasSuffix(failed.Content, "RestoreSafe uses the settings as they are.") {
		t.Fatalf("failed: %+v", failed)
	}
	checkWriting(t, failed)
}

// A setting that is added, retired or gets a higher recommended value needs
// its explanation in the dialog after an update.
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
