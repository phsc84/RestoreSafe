package config

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// A value that changes in config-SAMPLE.yaml needs a decision: whether files
// that have the former one get it. What Update writes needs a text in the
// notice; TestEverySettingIsExplained of gui/view checks that.
func TestEveryChangedValueIsDecided(t *testing.T) {
	t.Parallel()
	changed := make(map[string]bool)
	for _, released := range releasedSamples() {
		for _, s := range released.settings {
			if now := currentSample.value(s.key); now != "" && now != s.value {
				changed[s.key] = true
			}
		}
	}
	for key := range changed {
		if _, ok := changedValues[key]; !ok {
			t.Errorf("%s has changed in config-SAMPLE.yaml: say in changedValues whether files with the former value get the new one", key)
		}
	}
	for key, rule := range changedValues {
		if !changed[key] || rule.with != "" && !changed[rule.with] {
			t.Errorf("changedValues has %s with %q, which hasn't changed", key, rule.with)
		}
	}
}

func TestNewValues(t *testing.T) {
	t.Parallel()
	memory, passes := NewValue{"argon2.memory_mb", "512", "4096"}, NewValue{"argon2.time", "3", "2"}
	for content, want := range map[string][]NewValue{
		"argon2:\n  time: 3\n  memory_mb: 512\n  threads: 4\n": {passes, memory},
		"argon2: {memory_mb: 512, time: 3}\n":                  {passes, memory},
		"argon2:\n  time: 2\n  memory_mb: 512\n":               {memory},
		"argon2:\n  time: 8\n  memory_mb: 512\n":               {memory}, // chosen passes stay
		"argon2:\n  memory_mb: 512\n":                          {memory},
		"argon2:\n  time: 3\n  memory_mb: 4096\n":              nil, // 2 would be weaker
		"argon2:\n  time: 3\n  memory_mb: 1024\n":              nil, // chosen memory
		"argon2:\n  time: 3\n":                                 nil, // the default memory
		"argon2:\n  memory_mb: 0512\n":                         nil, // written by the user
		"argon2:\n  memory_mb: &m 512\n":                       nil,
		"argon2:\n  time: 3\n  memory_mb: 512 # keep\n":        nil, // the user's choice
		"argon2:\n  memory_mb: 512   # keep: this PC is old\n": nil,
		"argon2: {time: 3, memory_mb: 512} # keep\n":           nil,
		"argon2:\n  memory_mb: 512 # mine # keep\n":            {memory},
		"argon2:\n  memory_mb: 512 # mine\n":                   {memory},
		"argon2:\n  # keep\n  memory_mb: 512\n":                {memory},
		"argon2:\n":                                            nil,
		"retention_keep: 3\n":                                  nil, // still a good choice
		"":                                                     nil,
	} {
		cfg, err := loadConfigText(t, content)
		if err != nil {
			t.Fatalf("%q: %v", content, err)
		}
		if !slices.Equal(cfg.NewValues, want) {
			t.Errorf("%q: %+v, want %+v", content, cfg.NewValues, want)
		}
	}
}

// Update writes the new values and changes nothing else on their lines.
func TestUpdateWritesNewValues(t *testing.T) {
	t.Parallel()
	full := sampleWithout(t, "argon2")
	for name, tc := range map[string]struct{ old, want string }{
		"block": {"argon2:\n  time: 3 # passes\n  # mine\n  memory_mb: 512   # MiB, 512\n  threads: 4\n",
			"argon2:\n  time: 2 # passes\n  # mine\n  memory_mb: 4096   # MiB, 512\n  threads: 4\n"},
		"chosen passes": {"argon2:\n    threads: 8\n    memory_mb: 512\n    time: 8\n", "argon2:\n    threads: 8\n    memory_mb: 4096\n    time: 8\n"},
		"flow style":    {"argon2: {time: 3, memory_mb: 512, threads: 4} # ä\n", "argon2: {time: 2, memory_mb: 4096, threads: 4} # ä\n"},
		"other order":   {"argon2: {\"threads\": 4, memory_mb: 512, time: 3}\n", "argon2: {\"threads\": 4, memory_mb: 4096, time: 2}\n"},
		"and retired":   {"yubikey_spare: false\nargon2:\n  time: 3\n  memory_mb: 512\n  threads: 4\n", "argon2:\n  time: 2\n  memory_mb: 4096\n  threads: 4\n"},
	} {
		for _, eol := range []string{"\n", "\r\n"} {
			text := func(s string) string {
				return strings.ReplaceAll(strings.Replace(full, "retention_keep: 0", "retention_keep: 3", 1)+s, "\n", eol)
			}
			path := textFile(t, text(tc.old))
			before, err := Load(path)
			if err != nil {
				t.Fatal(err)
			}
			backup, err := Update(path, time.Now())
			if err != nil || backup == "" {
				t.Fatalf("%s: %q, %v", name, backup, err)
			}
			hasText(t, path, text(tc.want))
			hasText(t, backup, text(tc.old))
			after, err := Load(path)
			if err != nil || len(after.NewValues) > 0 || after.Argon2.MemoryMB != 4096 || after.Argon2.Threads != before.Argon2.Threads || after.RetentionKeep != 3 {
				t.Errorf("%s: after %+v, %v", name, after, err)
			}
			if again, err := Update(path, time.Now()); again != "" || err != nil {
				t.Errorf("%s: second run: %q, %v", name, again, err)
			}
		}
	}
}

// sampleWithout returns config-SAMPLE.yaml without comments, up to a block.
func sampleWithout(t *testing.T, block string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "config-SAMPLE.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	text, _, found := strings.Cut(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n"+block+":")
	if !found {
		t.Fatalf("no block %s", block)
	}
	lines := slices.DeleteFunc(strings.Split(text, "\n"), func(l string) bool { return strings.HasPrefix(strings.TrimSpace(l), "#") || l == "" })
	return strings.Join(lines, "\n") + "\n"
}

// UpdateKeeping marks the values, and nobody is asked again until the mark is
// gone. The rest is updated as by Update.
func TestUpdateKeeping(t *testing.T) {
	t.Parallel()
	full := sampleWithout(t, "argon2")
	for name, tc := range map[string]struct{ old, want string }{
		"block": {"argon2:\n  time: 3\n  memory_mb: 512   # MiB, it's old\n  threads: 4\n",
			"argon2:\n  time: 3 # keep\n  memory_mb: 512 # keep # MiB, it's old\n  threads: 4\n"},
		"flow style":  {"argon2: {time: 3, memory_mb: 512, threads: 4}\n", "argon2: {time: 3, memory_mb: 512, threads: 4} # keep\n"},
		"quotes":      {"argon2: {memory_mb: 512, \"threads\": 4, 'time': 2} # \"a\n", "argon2: {memory_mb: 512, \"threads\": 4, 'time': 2} # keep # \"a\n"},
		"and retired": {"yubikey_spare: false\nargon2:\n  memory_mb: 512\n  time: 2\n  threads: 4\n", "argon2:\n  memory_mb: 512 # keep\n  time: 2\n  threads: 4\n"},
	} {
		for _, eol := range []string{"\n", "\r\n"} {
			text := func(s string) string { return strings.ReplaceAll(full+s, "\n", eol) }
			path := textFile(t, text(tc.old))
			before, err := Load(path)
			if err != nil || len(before.NewValues) == 0 {
				t.Fatalf("%s: %+v, %v", name, before, err)
			}
			backup, err := UpdateKeeping(path, time.Now())
			if err != nil || backup == "" {
				t.Fatalf("%s: %q, %v", name, backup, err)
			}
			hasText(t, path, text(tc.want))
			after, err := Load(path)
			if err != nil || len(after.NewValues) > 0 || len(after.RetiredKeys) > 0 || !reflect.DeepEqual(effective(before), effective(after)) {
				t.Errorf("%s: after %+v, %v", name, after, err)
			}
			for _, again := range []func(string, time.Time) (string, error){Update, UpdateKeeping} {
				if copied, err := again(path, time.Now()); copied != "" || err != nil {
					t.Errorf("%s: second run: %q, %v", name, copied, err)
				}
			}
			if err := os.WriteFile(path, []byte(strings.ReplaceAll(text(tc.want), " # keep", "")), 0o600); err != nil {
				t.Fatal(err)
			}
			if asked, err := Load(path); err != nil || !slices.Equal(asked.NewValues, before.NewValues) {
				t.Errorf("%s: without the mark: %+v, %v", name, asked, err)
			}
		}
	}
}

// Lines that yaml counts in another way aren't touched.
func TestWithNewValuesRefuses(t *testing.T) {
	t.Parallel()
	doc, err := document([]byte("argon2:\n  memory_mb: 512\n"))
	if err != nil {
		t.Fatal(err)
	}
	values := newValues(topMapping(doc), []string{"argon2:", "  memory_mb: 512"})
	for _, lines := range [][]string{{"argon2:"}, {"argon2:", ""}, {"argon2:", "  memory_mb:  512"}} {
		for _, keep := range []bool{false, true} {
			if got, err := withNewValues(topMapping(doc), lines, values, keep); err == nil {
				t.Errorf("%q: %q", lines, got)
			}
		}
	}
}

func TestConfigWith(t *testing.T) {
	t.Parallel()
	enabled := false
	c := Config{RetentionKeep: 3, Argon2: Argon2{Time: 3, MemoryMB: 512, Threads: 8}, Differential: Differential{Enabled: &enabled, MaxSizePercent: 40}}
	got, err := c.with([]NewValue{{Key: "argon2.memory_mb", Now: "4096"}, {Key: "retention_keep", Now: "0"}, {Key: "differential.max_size_percent", Now: "50"}})
	want := c
	want.RetentionKeep, want.Argon2.MemoryMB, want.Differential.MaxSizePercent = 0, 4096, 50
	if err != nil || !reflect.DeepEqual(got, want) || c.Argon2.MemoryMB != 512 {
		t.Errorf("%+v, %v, want %+v", got, err, want)
	}
	if _, err := c.with([]NewValue{{Key: "retention_keep", Now: "many"}}); err == nil {
		t.Error("no error for a value that doesn't fit")
	}
}
