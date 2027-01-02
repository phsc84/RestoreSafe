package config

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

var commentsTime = time.Date(2027, 1, 2, 9, 0, 0, 0, time.UTC)

const (
	formerLog  = "# Log level: \"info\" (default) or \"debug\" (verbose output)\n" // 1.0.0
	formerDays = "# Remind on the Overview when the newest backup is older than this many\n# days. RestoreSafe checks it only while it is open; it never runs in the\n# background.\n# 0 = no reminder\n# Default: 7  |  Minimum: 0  |  Maximum: 365\n"
)

// present returns the present explanation of key, as lines with indent.
func present(t testing.TB, key, indent string) string {
	t.Helper()
	lines := currentSample.comments[key]
	if len(lines) == 0 {
		t.Fatalf("no explanation of %s", key)
	}
	var out strings.Builder
	for _, l := range lines {
		out.WriteString(indent + strings.TrimSpace(l) + "\n")
	}
	return out.String()
}

// hasText checks the file at path, which can have a copy beside it.
func hasText(t *testing.T, path, text string) {
	t.Helper()
	if data, err := os.ReadFile(path); err != nil || string(data) != text {
		t.Errorf("%s holds %q (%v), want %q", filepath.Base(path), data, err, text)
	}
}

// copies returns the copies of the configuration file at path.
func copies(t testing.TB, path string) []string {
	t.Helper()
	found, err := filepath.Glob(path + ".*")
	if err != nil {
		t.Fatal(err)
	}
	return found
}

// Every released sample gets the explanations of the present one, and keeps
// its values, the user's comments and its line endings.
func TestUpdateCommentsOfReleasedSamples(t *testing.T) {
	t.Parallel()
	files, err := releasedFiles.ReadDir("samples")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		for _, eol := range []string{"\n", "\r\n"} {
			data, err := releasedFiles.ReadFile("samples/" + f.Name())
			if err != nil {
				t.Fatal(err)
			}
			text := strings.ReplaceAll(string(data), "\r\n", "\n")
			own := []string{"# mine: three are enough", "#retention_keep: 9", "log_level: \"debug\" # for a while", "#  - \"D:/Old\""}
			text = strings.Replace(text, "retention_keep: 3\n", own[0]+"\n"+own[1]+"\nretention_keep: 5\n", 1)
			text = strings.Replace(text, "log_level: \"info\"\n", own[2]+"\n", 1)
			text = strings.Replace(text, "  - \"C:/Users/Username/Pictures\"\n", "  - \"E:/Ünï\"\n"+own[3]+"\n", 1)
			text = strings.ReplaceAll(text, "\n", eol)
			path := textFile(t, text)
			before, err := Load(path)
			if err != nil {
				t.Fatal(err)
			}

			backup, err := UpdateComments(path, commentsTime)
			if err != nil || backup != path+".2027-01-02_090000.bak" {
				t.Fatalf("%s: %q, %v", f.Name(), backup, err)
			}
			hasText(t, backup, text)
			after, err := Load(path)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(effective(before), effective(after)) || after.RetentionKeep != 5 || !slices.Equal(before.MissingKeys, after.MissingKeys) || len(before.RetiredKeys) != len(after.RetiredKeys) {
				t.Errorf("%s: before %+v, after %+v", f.Name(), before, after)
			}
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			lines := strings.Split(string(got), eol)
			for _, line := range own {
				if !slices.Contains(lines, line) {
					t.Errorf("%s: %q is gone", f.Name(), line)
				}
			}
			if strings.Count(string(got), "\n") != strings.Count(string(got), eol) {
				t.Errorf("%s: mixed line endings", f.Name())
			}
			doc, err := document(got)
			if err != nil {
				t.Fatal(err)
			}
			for _, k := range keyNodes(topMapping(doc)) {
				want := currentSample.comments[k.path]
				if len(want) > 0 && indexLines(lines[:k.node.Line-1], want) < 0 {
					t.Errorf("%s: %s has no present explanation", f.Name(), k.path)
				}
			}
			if again, err := UpdateComments(path, commentsTime); again != "" || err != nil {
				t.Errorf("%s: second run: %q, %v", f.Name(), again, err)
			}
		}
	}
}

func TestUpdateCommentsKeepsTheRest(t *testing.T) {
	t.Parallel()
	log, days := present(t, "log_level", ""), present(t, "reminder_days", "")
	for name, tc := range map[string]struct{ content, want string }{
		"around it":           {"# above\n" + formerLog + "# below\nlog_level: info\n", "# above\n" + log + "# below\nlog_level: info\n"},
		"two":                 {formerLog + "log_level: info\n" + formerDays + "reminder_days: 9\n", log + "log_level: info\n" + days + "reminder_days: 9\n"},
		"deeper in a block":   {"argon2:\n    time: 3\ndifferential:\n    # Older differentials\n    enabled: false\n" + formerLog + "log_level: info", "argon2:\n    time: 3\ndifferential:\n    # Older differentials\n    enabled: false\n" + log + "log_level: info"},
		"spaces":              {strings.ReplaceAll(formerLog, "\n", "  \n") + "\"log_level\": info\n", log + "\"log_level\": info\n"},
		"changed by the user": {strings.Replace(formerDays, "365", "365, mine 9", 1) + "reminder_days: 9\n", ""},
		"a line taken out":    {strings.Replace(formerDays, "# background.\n", "", 1) + "reminder_days: 9\n", ""},
		"none":                {"reminder_days: 9\n", ""},
		"only the user's":     {"# mine\nreminder_days: 9\n", ""},
		"not above the key":   {formerDays + "\nreminder_days: 9\n", ""},
		"of another setting":  {formerLog + "reminder_days: 9\n", ""},
		"present":             {days + "reminder_days: 9\n", ""},
		"of a newer version":  {strings.Replace(days, "# 0 = no reminder\n", "# 0 = never\n", 1) + "reminder_days: 9\n", ""},
		"retired":             {"# Modes 2 and 3: register a second YubiKey as spare when new keys are created.\nyubikey_spare: false\n", ""},
		"block in flow style": {formerLog + "log_level: info\nargon2: {time: 3,\n# passes\nthreads: 4}\n", log + "log_level: info\nargon2: {time: 3,\n# passes\nthreads: 4}\n"},
	} {
		path := textFile(t, minimalConfig+tc.content)
		want, saved := minimalConfig+tc.want, 1
		if tc.want == "" {
			want, saved = minimalConfig+tc.content, 0
		}
		if backup, err := UpdateComments(path, commentsTime); err != nil || (backup != "") != (saved == 1) {
			t.Errorf("%s: %q, %v", name, backup, err)
		}
		hasText(t, path, want)
		if got := copies(t, path); len(got) != saved {
			t.Errorf("%s: copies %q", name, got)
		}
	}
}

// An explanation gets the indentation of its setting. None in a block has
// changed in a release yet, so the former one is made up.
func TestUpdateCommentsInABlock(t *testing.T) {
	released := releasedSamples
	t.Cleanup(func() { releasedSamples = released })
	releasedSamples = func() []sample {
		return []sample{
			{comments: map[string][]string{"differential.enabled": {"  # old"}}},
			{comments: map[string][]string{"differential.enabled": {"  # old", "  # and longer"}}},
			{comments: map[string][]string{"differential.enabled": {"  # longer"}}},
		}
	}
	const block = "differential:\n    max_size_percent: 40\n"
	path := textFile(t, minimalConfig+block+"    # mine\n    # old\n    # and longer\n    enabled: false\n")
	if _, err := UpdateComments(path, commentsTime); err != nil {
		t.Fatal(err)
	}
	hasText(t, path, minimalConfig+block+"    # mine\n"+present(t, "differential.enabled", "    ")+"    enabled: false\n")
}

func TestUpdateCommentsLeavesAlone(t *testing.T) {
	t.Parallel()
	for name, content := range map[string]string{
		"doesn't load": minimalConfig + formerLog + "log_level: loud\n",
		"broken":       formerLog + "log_level: [\n",
		"empty":        "",
		"flow style":   "{source_directories: [\"C:/Docs\"], backup_directory: \"C:/Backup\",\n" + formerLog + "log_level: info}\n",
	} {
		path := textFile(t, content)
		if backup, err := UpdateComments(path, commentsTime); backup != "" || err != nil {
			t.Errorf("%s: %q, %v", name, backup, err)
		}
		hasText(t, path, content)
		if got := copies(t, path); len(got) > 0 {
			t.Errorf("%s: copies %q", name, got)
		}
	}
	if backup, err := UpdateComments(filepath.Join(t.TempDir(), "none.yaml"), commentsTime); backup != "" || err != nil {
		t.Errorf("no file: %q, %v", backup, err)
	}
}

// A file that can't be written stays as it is, without a copy at each start.
func TestUpdateCommentsReadOnly(t *testing.T) {
	t.Parallel()
	content := minimalConfig + formerLog + "log_level: info\n"
	path := textFile(t, content)
	if err := os.Chmod(path, 0o400); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(path, 0o600) }) //nolint:errcheck // so that the folder can be deleted
	backup, err := UpdateComments(path, commentsTime)
	if backup != "" || err == nil || !strings.Contains(err.Error(), "The explanations in config.yaml can't be updated: ") {
		t.Fatalf("%q, %v", backup, err)
	}
	hasText(t, path, content)
	if got := copies(t, path); len(got) > 0 {
		t.Errorf("left %q", got)
	}
}

func TestUpdateCommentsWhenItFails(t *testing.T) {
	content := minimalConfig + formerLog + "log_level: info\n"
	for _, step := range []string{"copied", "write", "rename"} {
		path := textFile(t, content)
		atStep(t, step, func(string) error { return windows.ERROR_DISK_FULL })
		if backup, err := UpdateComments(path, commentsTime); backup != "" || !errors.Is(err, windows.ERROR_DISK_FULL) {
			t.Errorf("%s: %q, %v", step, backup, err)
		}
		hasText(t, path, content)
		if got := copies(t, path); len(got) > 0 {
			t.Errorf("%s: left %q", step, got)
		}
	}
}

// What another program saves meanwhile stays; it is read again anyway.
func TestUpdateCommentsOfAFileThatChanges(t *testing.T) {
	path := textFile(t, minimalConfig+formerLog+"log_level: info\n")
	changed := minimalConfig + formerLog + "log_level: debug\n"
	atStep(t, "copied", func(string) error { return os.WriteFile(path, []byte(changed), 0o600) })
	if backup, err := UpdateComments(path, commentsTime); backup != "" || err != nil {
		t.Errorf("%q, %v", backup, err)
	}
	hasText(t, path, changed)
	if got := copies(t, path); len(got) > 0 {
		t.Errorf("left %q", got)
	}
}

// Two updates in the same second keep both copies.
func TestSaveCopyOverwritesNothing(t *testing.T) {
	t.Parallel()
	path := textFile(t, "now")
	first, err1 := saveCopy(path, []byte("one"), commentsTime)
	second, err2 := saveCopy(path, []byte("two"), commentsTime)
	if err := errors.Join(err1, err2); err != nil || second != path+".2027-01-02_090001.bak" {
		t.Fatalf("%q, %q, %v", first, second, err)
	}
	hasText(t, first, "one")
	hasText(t, second, "two")
	if _, err := saveCopy(filepath.Join(t.TempDir(), "none", "config.yaml"), nil, commentsTime); err == nil {
		t.Error("saved into a folder that isn't there")
	}
}

// FuzzUpdateComments: whatever the file holds, only comment lines change, its
// settings and values stay, and a second run finds nothing to do. The seeds
// are short, as Go spends most of the time on making long inputs shorter.
func FuzzUpdateComments(f *testing.F) {
	f.Add([]byte(minimalConfig + formerLog + "log_level: info\r\n" + formerDays + "reminder_days: 9"))
	f.Add([]byte(minimalConfig + "# a\n" + formerLog + "# b\n\"log_level\": info\nargon2:\n  # c\n  time: 3\n"))
	f.Add([]byte(minimalConfig + "exclude:\n  - \"a\n" + formerLog + "log_level: b\"\n"))
	rest := func(data []byte) []string {
		return slices.DeleteFunc(strings.Split(string(data), "\n"), func(l string) bool { return strings.HasPrefix(strings.TrimSpace(l), "#") })
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		text, err := withPresentComments(data)
		if err != nil || text == nil {
			return
		}
		before, err := parse(data)
		if err != nil {
			t.Fatalf("a file that doesn't load was changed: %v", err)
		}
		after, err := parse(text)
		if err != nil || !reflect.DeepEqual(effective(before), effective(after)) {
			t.Fatalf("before %+v, after %+v, %v", before, after, err)
		}
		if !slices.Equal(rest(data), rest(text)) {
			t.Fatalf("more than comments changed:\n%s", text)
		}
		if again, err := withPresentComments(text); again != nil || err != nil {
			t.Fatalf("second run: %q, %v", again, err)
		}
	})
}
