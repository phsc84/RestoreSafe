package view

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/phsc84/restoresafe/internal/config"
	"github.com/phsc84/restoresafe/internal/problem"
)

func TestConfigNotice(t *testing.T) {
	t.Parallel()
	retired := HintSection{"No longer used", ToneWarning, GlyphWarning, []Hint{
		{"io_diagnostics (line 4)", "Set log_level to \"debug\" if you want the I/O diagnostics."},
	}}
	missing := HintSection{"Missing, so the default applies", ToneInfo, GlyphInfo, []Hint{
		{"exclude: none", "Files and folders to leave out of every backup."},
		{"log_level: info", "How much the log says: \"info\" or \"debug\"."},
		{"argon2", "How much each guess of a password costs an attacker, for new keys only."},
	}}
	changed := HintSection{"Recommended value changed", ToneWarning, GlyphUp, []Hint{
		{"argon2.memory_mb", "4096 is recommended now, your file has 512. It makes guessing your password harder. " +
			"It counts only for new keys; every PC that restores backups with those needs at least 8 GB of memory."},
	}}
	memory := []config.NewValue{{Key: "argon2.memory_mb", Used: "512", Now: "4096"}}
	keys := []string{"exclude", "log_level", "argon2"}
	old := []config.Retired{{Key: "io_diagnostics", Line: 4}}
	for _, tc := range []struct {
		name    string
		missing []string
		retired []config.Retired
		values  []config.NewValue
		want    []HintSection // nil: no notice
	}{
		{"up to date", nil, nil, nil, nil},
		{"only a new value", nil, nil, memory, []HintSection{changed}},
		{"missing", keys, nil, nil, []HintSection{missing}},
		{"retired", nil, old, nil, []HintSection{retired}},
		{"all", keys, old, memory, []HintSection{retired, missing, changed}},
	} {
		cfg := &config.Config{MissingKeys: tc.missing, RetiredKeys: tc.retired, NewValues: tc.values}
		n := ConfigNoticeOf(cfg, `C:\RestoreSafe\work.yaml`)
		if tc.want == nil {
			if n != nil {
				t.Errorf("%s: %+v", tc.name, n)
			}
			continue
		}
		if n == nil || n.Title != "work.yaml is out of date" || n.Question == "" {
			t.Fatalf("%s: %+v", tc.name, n)
		}
		if !reflect.DeepEqual(n.Hints, tc.want) {
			t.Errorf("%s:\n%+v\nwant:\n%+v", tc.name, n.Hints, tc.want)
		}
		want := []string{"Update", "Edit", "Not now"}
		if tc.values != nil {
			want = []string{"Update", "Keep my values", "Edit", "Not now"}
		}
		var got []string
		for _, c := range n.Choices {
			got = append(got, c.Name)
			if c.Text == "" {
				t.Errorf("%s: %s doesn't say what it does", tc.name, c.Name)
			}
			if c.Kind == ChoiceKeep && strings.Contains(c.Text, "the rest") != (len(n.Hints) > 1) {
				t.Errorf("%s: Keep says %q", tc.name, c.Text)
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: choices %q, want %q", tc.name, got, want)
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

	comments := CommentsUpdated(`C:\RestoreSafe\config.yaml.2027-01-02_090000.bak`)
	if !strings.HasSuffix(comments, "Your settings are unchanged. The previous file is saved as config.yaml.2027-01-02_090000.bak.") {
		t.Errorf("explanations updated: %q", comments)
	}
	if got := CommentsNotUpdated(problem.New("The explanations can't be updated.").WithRemedy("Check the file.")); got != "The explanations can't be updated. Check the file. Your settings aren't affected." {
		t.Errorf("explanations not updated: %q", got)
	}
}

// A setting that is added, retired or gets another recommended value needs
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
	var changed []string
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("source_directories: [\"C:/Docs\"]\nbackup_directory: \"C:/Backup\"\nargon2: {time: 3, memory_mb: 512, threads: 4}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range cfg.NewValues {
		changed = append(changed, n.Key)
	}
	check("changed", changedTexts, changed)
}
