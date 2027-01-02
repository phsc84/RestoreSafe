package config

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	restoresafe "github.com/phsc84/restoresafe"
)

// TestSampleHasTheDefaults: a file with only the required settings does the
// same as config-SAMPLE.yaml, so Update can copy a missing setting from there
// without changing what RestoreSafe does. There is no exception: a sample
// that kept 3 chains would delete backups of whoever has no retention_keep.
func TestSampleHasTheDefaults(t *testing.T) {
	t.Parallel()
	full, err := parse(restoresafe.ConfigSample)
	if err != nil {
		t.Fatalf("config-SAMPLE.yaml doesn't load: %v", err)
	}
	minimal, err := parse([]byte(minimalConfig))
	if err != nil {
		t.Fatal(err)
	}
	minimal.SourceDirectories, minimal.BackupDirectory = full.SourceDirectories, full.BackupDirectory
	if got, want := effective(full), effective(minimal); !reflect.DeepEqual(got, want) {
		t.Errorf("config-SAMPLE.yaml has\n%+v, the defaults are\n%+v", got, want)
	}
	if !full.ExcludeMatcher.Empty() {
		t.Error("config-SAMPLE.yaml leaves files out")
	}
	if len(full.Argon2.Findings()) > 0 {
		t.Errorf("config-SAMPLE.yaml has argon2 values that aren't recommended: %+v", full.Argon2.Findings())
	}
}

func TestReadSample(t *testing.T) {
	t.Parallel()
	const text = "# head\n\n# folders\nsource_directories:\n  - a\n# one\n# two\nlog_level: \"info\"\n# block\nargon2:\n  # passes\n  time: 2\nexclude: []\n"
	for name, data := range map[string]string{"lf": text, "crlf": strings.ReplaceAll(text, "\n", "\r\n")} {
		s, err := readSample([]byte(data))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if want := []setting{{"log_level", `"info"`}, {"argon2.time", "2"}, {"exclude", "[]"}}; !slices.Equal(s.settings, want) {
			t.Errorf("%s: settings %q, want %q", name, s.settings, want)
		}
		for key, want := range map[string][]string{
			"source_directories": {"# folders"}, "log_level": {"# one", "# two"},
			"argon2": {"# block"}, "argon2.time": {"  # passes"}, "exclude": {},
		} {
			if got := s.comments[key]; !slices.Equal(got, want) {
				t.Errorf("%s: comment of %s %q, want %q", name, key, got, want)
			}
		}
	}

	for data, want := range map[string]string{
		"a: [":               "config-SAMPLE.yaml is invalid",
		"- a\n":              "isn't a mapping",
		"":                   "config-SAMPLE.yaml is invalid",
		"exclude:\n  - a\n":  "exclude has no value on its line",
		"argon2:\n  time:\n": "argon2.time has no value on its line",
	} {
		if _, err := readSample([]byte(data)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: got %v, want an error with %q", data, err, want)
		}
	}
}

func TestMustSamplePanics(t *testing.T) {
	t.Parallel()
	defer func() {
		if recover() == nil {
			t.Error("no panic for an invalid sample")
		}
	}()
	mustSample([]byte("- a\n"))
}

// TestReleasedSamplesUpdate: every config-SAMPLE.yaml that was released loads
// as a config.yaml, and an update keeps what it does, retention_keep 3 too,
// except for the argon2 block, which gets the present values.
func TestReleasedSamplesUpdate(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob(filepath.Join("samples", "*.yaml"))
	if err != nil || len(files) < 6 {
		t.Fatalf("samples %v, %v", files, err)
	}
	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			t.Parallel()
			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), "config.yaml")
			if err := os.WriteFile(path, data, 0o600); err != nil {
				t.Fatal(err)
			}
			before, err := Load(path)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := Update(path, time.Now()); err != nil {
				t.Fatal(err)
			}
			want := effective(before)
			want.Argon2 = Argon2{Time: 2, MemoryMB: 4096, Threads: 4}
			after, err := Load(path)
			if err != nil || len(after.MissingKeys) > 0 || len(after.RetiredKeys) > 0 {
				t.Fatalf("after the update: %+v, %v", after, err)
			}
			if got := effective(after); !reflect.DeepEqual(got, want) || got.RetentionKeep != 3 {
				t.Errorf("after %+v, want %+v", got, want)
			}
		})
	}
}
