package backup

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/phsc84/restoresafe/internal/format/archive"
	"github.com/phsc84/restoresafe/internal/testutil"
	"github.com/phsc84/restoresafe/internal/workflow/interact"
	"github.com/phsc84/restoresafe/internal/workflow/interact/interacttest"
)

// A backup measures each source once, for its plan, and takes the total of
// the progress bar from that measurement instead of walking the source once
// more (refactoring 2.2 RF-143). Not parallel: it replaces measureSourceFn.
func TestRunMeasuresEachSourceOnce(t *testing.T) {
	var walks atomic.Int32
	measureSourceFn = func(opts archive.BuildOptions, since time.Time) (archive.SourceMeasure, error) {
		walks.Add(1)
		return archive.MeasureSource(opts, since)
	}
	t.Cleanup(func() { measureSourceFn = archive.MeasureSource })

	e := newPreviewEnv(t, 0, 0)
	cfg := *e.cfg
	cfg.BackupDirectory = e.dir
	var reports []interact.Progress
	ui := recordProgress{Script: &interacttest.Script{Starts: startAnswers("y"), Secrets: []string{"walks only once, please", "walks only once, please"}}, reports: &reports}
	if err := Run(context.Background(), ui, &cfg, ""); err != nil {
		t.Fatalf("backup failed: %v", err)
	}
	if n := walks.Load(); n != 1 {
		t.Fatalf("the source was measured %d times, want 1 (the plan's)", n)
	}
	total := int64(len("current content"))
	for _, p := range reports {
		if p.Phase == interact.PhaseBackingUp && (p.Total != total || p.StepTotal != total) {
			t.Fatalf("progress total %d, step %d, want the plan's measurement %d: %+v", p.Total, p.StepTotal, total, p)
		}
	}
	if len(reports) == 0 {
		t.Fatal("no progress was reported")
	}
}

// Without the plan's totals, as when the operation is driven directly, the
// backup measures the source itself: the bar still has its end.
func TestOperationRunMeasuresASourceWithoutATotal(t *testing.T) {
	t.Parallel()
	env := newOperationEnv(t, "operation payload")
	var reports []interact.Progress
	ks, master := testutil.NewPasswordKeySet(t, []byte("op-pw"))
	op := &operation{cfg: env.cfg, log: env.logger, logPath: env.logPath, backupDir: env.backupDir, date: "2026-05-31", runID: "OPS020", keySet: ks, master: master}
	defer env.logger.Close()
	if err := op.run(context.Background(), recordProgress{Script: &interacttest.Script{}, reports: &reports}, env.sources, nil); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, p := range reports {
		if p.Phase == interact.PhaseBackingUp {
			found = true
			if p.Total != int64(len("operation payload")) {
				t.Fatalf("progress total %d: %+v", p.Total, p)
			}
		}
	}
	if !found {
		t.Fatal("no progress of the backup step")
	}
}
