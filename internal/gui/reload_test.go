package gui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/phsc84/restoresafe/internal/config"
)

// ST-10: the explanations are updated with each reading, but not while the
// editor is open, which saves only over the text it has opened.
func TestReadConfigUpdatesComments(t *testing.T) {
	t.Parallel()
	const settings = "source_directories: [\"C:/Docs\"]\nbackup_directory: \"C:/Backup\"\n"
	const former = "# Log level: \"info\" (default) or \"debug\" (verbose output)\nlog_level: \"info\"\n"
	for _, tc := range []struct {
		name                   string
		content                string
		update                 updateFunc
		comments               bool
		copied, commentsCopied bool
	}{
		{"read", settings + former, nil, true, false, true},
		{"editor open", settings + former, nil, false, false, false},
		{"up to date", settings, nil, true, false, false},
		{"update", settings + former, config.Update, true, true, true},
		{"keep", settings + "argon2:\n  memory_mb: 512\n", config.UpdateKeeping, true, true, false},
	} {
		path := filepath.Join(t.TempDir(), "config.yaml")
		if err := os.WriteFile(path, []byte(tc.content), 0o600); err != nil {
			t.Fatal(err)
		}
		r := readConfig(path, tc.update, tc.comments)
		if r.err != nil || r.commentsErr != nil || r.cfg == nil || r.comments != tc.comments || r.updating != (tc.update != nil) {
			t.Fatalf("%s: %+v", tc.name, r)
		}
		if (r.copyPath != "") != tc.copied || (r.commentsCopy != "") != tc.commentsCopied {
			t.Errorf("%s: copies %q and %q", tc.name, r.copyPath, r.commentsCopy)
		}
		if *r.stamp != config.StampOf(path) {
			t.Errorf("%s: the stamp is of the file before it was written", tc.name)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if changed := string(data) != tc.content; changed != (tc.copied || tc.commentsCopied) {
			t.Errorf("%s: the file holds %q", tc.name, data)
		}
	}

	r := readConfig(filepath.Join(t.TempDir(), "none.yaml"), config.Update, true)
	if r.err == nil || r.comments || r.stamp != nil {
		t.Errorf("an update that failed: %+v", r)
	}
}

// ST-1: the Settings page names the copy until the next change, and a problem
// until the explanations could be updated.
func TestCommentsUpdated(t *testing.T) {
	t.Parallel()
	a := &app{}
	a.commentsUpdated("", errors.New("no access"))
	if a.configChanged != "" || a.commentsErr == nil {
		t.Errorf("failed: %q, %v", a.configChanged, a.commentsErr)
	}
	a.commentsUpdated(`C:\config.yaml.1.bak`, nil)
	a.commentsUpdated("", nil)
	if !strings.Contains(a.configChanged, "config.yaml.1.bak") || a.commentsErr != nil {
		t.Errorf("updated: %q, %v", a.configChanged, a.commentsErr)
	}
}
