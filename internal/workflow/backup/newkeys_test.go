package backup

import (
	"errors"
	"strings"
	"testing"

	"github.com/phsc84/restoresafe/internal/config"
	"github.com/phsc84/restoresafe/internal/format/catalog"
	"github.com/phsc84/restoresafe/internal/testutil"
	"github.com/phsc84/restoresafe/internal/workflow/interact"
	"github.com/phsc84/restoresafe/internal/workflow/interact/interacttest"
	"github.com/phsc84/restoresafe/internal/workflow/plan"
)

// KDF spec 5.1: what the plan of a backup that creates keys says about the
// argon2 settings, and what blocks it.
func TestNewKeyIssues(t *testing.T) {
	prev := enrollErrorFn
	defer func() { enrollErrorFn = prev }()
	tooSmall := errors.New("too small")
	for _, tc := range []struct {
		name   string
		argon2 config.Argon2
		small  bool
		want   []interact.Code
		blocks bool
	}{
		{"defaults", config.Argon2{Time: 2, MemoryMB: 4096, Threads: 4}, false, nil, false},
		{"old sample", config.Argon2{Time: 3, MemoryMB: 512, Threads: 4}, false, []interact.Code{interact.CodeArgon2NotAdvised}, false},
		{"out of range", config.Argon2{Time: 99, MemoryMB: 512, Threads: 4}, true, []interact.Code{interact.CodeArgon2OutOfRange, interact.CodeArgon2NotAdvised}, true},
		{"more than the default", config.Argon2{Time: 2, MemoryMB: 8192, Threads: 4}, false, []interact.Code{interact.CodeNewKeysMemory}, false},
		{"more than this PC has", config.Argon2{Time: 2, MemoryMB: 8192, Threads: 4}, true, []interact.Code{interact.CodeMemoryInsufficient}, true},
	} {
		enrollErrorFn = func(int) error {
			if tc.small {
				return tooSmall
			}
			return nil
		}
		issues, err := newKeyIssues(&config.Config{Argon2: tc.argon2})
		if len(issues) != len(tc.want) || (err != nil) != tc.blocks {
			t.Errorf("%s: %+v, %v", tc.name, issues, err)
			continue
		}
		for i, issue := range issues {
			if issue.Code != tc.want[i] || issue.Text == "" {
				t.Errorf("%s: issue %d is %+v, want %s", tc.name, i, issue, tc.want[i])
			}
		}
		if tc.name == "more than the default" && issues[0].Text != "New keys need 8 GB of memory on every PC that restores these backups." {
			t.Errorf("%q", issues[0].Text)
		}
	}
}

// Settings out of range block only a backup that creates keys.
func TestArgon2OutOfRangeBlocksOnlyNewKeys(t *testing.T) {
	env := newPreviewEnv(t, 1, 0)
	env.writeLargeFull(t, "AAA001", "2026-09-01")
	cfg := *env.cfg
	cfg.BackupDirectory = env.dir
	cfg.Argon2.MemoryMB = 99999
	infos, err := catalog.Inventory(env.dir)
	if err != nil {
		t.Fatal(err)
	}
	sources := plan.ResolveSources(cfg.SourceDirectories, "")

	ui := &interacttest.Script{Starts: []interact.BackupStart{interact.BackupAsPlanned}}
	if _, _, start, err := choosePlan(ui, &cfg, env.dir, sources, infos, ""); err != nil || !start {
		t.Fatalf("with the current keys: start %v, %v", start, err)
	}
	ui = &interacttest.Script{Starts: []interact.BackupStart{interact.BackupNewKeys, interact.BackupCancel}}
	if _, _, start, err := choosePlan(ui, &cfg, env.dir, sources, infos, ""); err != nil || start {
		t.Fatalf("new keys: start %v, %v", start, err)
	}
	if o := ui.Questions[1].(interact.BackupStartOptions); !o.Blocked || !ui.BackupPlans[1].HasErrors() {
		t.Fatalf("new keys must be blocked: %+v", o)
	}
	if _, _, err := enrollKeySet(&interacttest.Script{}, &cfg, nil); err == nil || !strings.Contains(err.Error(), "argon2.memory_mb is 99999") {
		t.Fatalf("no keys with such a setting, got %v", err)
	}
}

// The plan says that the current keys are weaker than new ones, unless the
// configuration would make new ones as weak.
func TestPlanNamesWeakKeys(t *testing.T) {
	t.Parallel()
	ks, _ := testutil.NewPasswordKeySet(t, []byte("pw")) // 64 MiB
	for _, tc := range []struct {
		memory int
		want   uint64
	}{{4096, 64 << 20}, {2048, 0}} {
		cfg := &config.Config{Argon2: config.Argon2{Time: 2, MemoryMB: tc.memory, Threads: 4}}
		if got := keyPlanFor(cfg, plan.Keys{Existing: ks}).WeakMemory; got != tc.want {
			t.Errorf("configured %d MiB: weak memory %d, want %d", tc.memory, got, tc.want)
		}
	}
}
