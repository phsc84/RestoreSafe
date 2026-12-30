package deletion

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/phsc84/restoresafe/internal/format/catalog"
	"github.com/phsc84/restoresafe/internal/format/naming"
	"github.com/phsc84/restoresafe/internal/fsx"
	"github.com/phsc84/restoresafe/internal/logging"
	"github.com/phsc84/restoresafe/internal/testutil"
	"github.com/phsc84/restoresafe/internal/testutil/filelock"
	"github.com/phsc84/restoresafe/internal/workflow/interact"
	"github.com/phsc84/restoresafe/internal/workflow/interact/interacttest"
	"github.com/phsc84/restoresafe/internal/workflow/plan"
)

// chainFixture is a backup directory with the fixture's full backup, two
// differentials of it from later runs, and the full backup of another
// folder.
type chainFixture struct {
	*testutil.BackupFixture
	diffs []naming.BackupEntry
	other naming.BackupEntry
}

func newChainFixture(t *testing.T) chainFixture {
	t.Helper()
	fx := testutil.NewBackupFixture(t, []byte("pw"))
	c := chainFixture{BackupFixture: fx}
	for n, date := range []string{"2026-03-15", "2026-03-16"} {
		c.diffs = append(c.diffs, testutil.WriteDiffSet(t, fx.SrcDir, fx.BackupDir, fx.Entry, n+1, date, fx.KeySet, fx.Master))
	}
	c.other = naming.BackupEntry{DirectoryName: "Pics", ChainID: "PIC001", Date: "2026-03-14"}
	fx.CreateBackupInDir(t, c.other)
	return c
}

// confirmed is the list the Delete window shows for sets.
func confirmed(t *testing.T, backupDir string, sets ...naming.BackupEntry) Request {
	t.Helper()
	infos, err := catalog.Inventory(backupDir)
	if err != nil {
		t.Fatal(err)
	}
	list, err := plan.Deletion(sets, infos)
	if err != nil {
		t.Fatal(err)
	}
	return Request{Sets: sets, Confirmed: list}
}

// left returns the names of the sets in backupDir, sorted.
func left(t *testing.T, backupDir string) []string {
	t.Helper()
	infos, err := catalog.Inventory(backupDir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, info := range infos {
		out = append(out, info.Entry.String())
	}
	slices.Sort(out)
	return out
}

// TestRunDeletesAFullBackupWithItsChain: the full backup takes its
// differentials of later runs with it; the other folder stays; the log of
// the run keeps the deletion and its fact (core spec 9.1, SF-17).
func TestRunDeletesAFullBackupWithItsChain(t *testing.T) {
	t.Parallel()
	c := newChainFixture(t)
	u := &interacttest.Script{}
	if err := Run(context.Background(), u, c.Config(), "", confirmed(t, c.BackupDir, c.Entry)); err != nil {
		t.Fatal(err)
	}
	if got := left(t, c.BackupDir); !slices.Equal(got, []string{c.other.String()}) {
		t.Fatalf("left %v, want only %s", got, c.other.String())
	}
	if len(u.Results) != 1 {
		t.Fatalf("expected one result, got %v", u.Results)
	}
	logPath := naming.LogFileName(c.BackupDir, c.Entry.Date, c.Entry.ChainID)
	if u.LogPath != logPath {
		t.Fatalf("the deletion must append to the log of the run, got %q", u.LogPath)
	}
	facts, err := logging.ReadFacts(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if f := facts.Delete; f == nil || f.Result != logging.ResultOK || f.Removed != 3 || f.Bytes <= 0 {
		t.Fatalf("expected a delete fact for 3 sets, got %+v", f)
	}
	text, _ := os.ReadFile(logPath)
	// The differentials first, the highest number first, the full backup last.
	order := []string{c.diffs[1].String(), c.diffs[0].String(), c.Entry.String()}
	last := 0
	for _, name := range order {
		i := strings.Index(string(text[last:]), "Deleted: ["+c.Entry.DirectoryName+"]_"+string(c.Entry.ChainID)+"_"+strings.SplitN(name, "_", 3)[2])
		if i < 0 {
			t.Fatalf("%s not deleted after the sets before it:\n%s", name, text)
		}
		last += i
	}
}

// TestRunDeletesOneFolderOfARun: the other folder of the same run, whose
// chain has the same ID, stays complete, and the run stays in the list with
// its log (core spec 9.1, SF-86).
func TestRunDeletesOneFolderOfARun(t *testing.T) {
	t.Parallel()
	c := newChainFixture(t)
	sibling := naming.BackupEntry{DirectoryName: "Music", ChainID: c.Entry.ChainID, Date: c.Entry.Date}
	c.CreateBackupInDir(t, sibling)
	if err := Run(context.Background(), &interacttest.Script{}, c.Config(), "", confirmed(t, c.BackupDir, c.Entry)); err != nil {
		t.Fatal(err)
	}
	want := []string{sibling.String(), c.other.String()}
	slices.Sort(want)
	if got := left(t, c.BackupDir); !slices.Equal(got, want) {
		t.Fatalf("left %v, want %v", got, want)
	}
	infos, err := catalog.Inventory(c.BackupDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, info := range infos {
		if !info.Complete() {
			t.Errorf("%s is no longer complete", info.Entry.String())
		}
	}
	if _, err := os.Stat(naming.LogFileName(c.BackupDir, c.Entry.Date, c.Entry.ChainID)); err != nil {
		t.Errorf("the log of the run: %v", err)
	}
}

// TestRunDeletesADifferentialAlone: the other differential and the full
// backup stay.
func TestRunDeletesADifferentialAlone(t *testing.T) {
	t.Parallel()
	c := newChainFixture(t)
	if err := Run(context.Background(), &interacttest.Script{}, c.Config(), "", confirmed(t, c.BackupDir, c.diffs[0])); err != nil {
		t.Fatal(err)
	}
	want := []string{c.Entry.String(), c.diffs[1].String(), c.other.String()}
	slices.Sort(want)
	if got := left(t, c.BackupDir); !slices.Equal(got, want) {
		t.Fatalf("left %v, want %v", got, want)
	}
}

// TestRunDeletesNothingWhenTheListChanged: a differential written after the
// window showed the list would go with the full backup without having been
// named.
func TestRunDeletesNothingWhenTheListChanged(t *testing.T) {
	t.Parallel()
	c := newChainFixture(t)
	req := confirmed(t, c.BackupDir, c.Entry)
	testutil.WriteDiffSet(t, c.SrcDir, c.BackupDir, c.Entry, 3, "2026-03-17", c.KeySet, c.Master)
	before := left(t, c.BackupDir)

	err := Run(context.Background(), &interacttest.Script{}, c.Config(), "", req)
	if !errors.Is(err, interact.ErrDeletionChanged) {
		t.Fatalf("expected the changed list to stop the deletion, got %v", err)
	}
	if got := left(t, c.BackupDir); !slices.Equal(got, before) {
		t.Fatalf("nothing may be deleted, left %v of %v", got, before)
	}

	// A set that is gone since says the same.
	gone := req
	gone.Sets = []naming.BackupEntry{{DirectoryName: "Gone", ChainID: "GON001", Date: "2026-03-14"}}
	if err := Run(context.Background(), &interacttest.Script{}, c.Config(), "", gone); !errors.Is(err, interact.ErrDeletionChanged) {
		t.Fatalf("expected a gone set to stop the deletion, got %v", err)
	}
}

// TestRunWaitsForTheExclusiveLock: a restore, verification or backup holds
// the lock; the deletion doesn't start beside it (core spec 14).
func TestRunWaitsForTheExclusiveLock(t *testing.T) {
	t.Parallel()
	c := newChainFixture(t)
	before := left(t, c.BackupDir)
	lock, err := fsx.AcquireReadLock(c.BackupDir)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Release()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	u := &interacttest.Script{OnLockWait: cancel}
	err = Run(ctx, u, c.Config(), "", confirmed(t, c.BackupDir, c.Entry))
	if !errors.Is(err, context.Canceled) || len(u.LockWaits) != 1 {
		t.Fatalf("expected the deletion to wait for the lock until Cancel, got %v, waits %q", err, u.LockWaits)
	}
	if got := left(t, c.BackupDir); !slices.Equal(got, before) {
		t.Fatalf("nothing may be deleted, left %v", got)
	}
}

// TestRunStopsAtAPartThatCantBeDeleted: the differentials are gone, the
// full backup stays complete, the fact says how many went.
func TestRunStopsAtAPartThatCantBeDeleted(t *testing.T) {
	t.Parallel()
	c := newChainFixture(t)
	req := confirmed(t, c.BackupDir, c.Entry)
	full := req.Confirmed[len(req.Confirmed)-1]
	release := filelock.Hold(t, full.Parts[0])
	defer release()

	u := &interacttest.Script{}
	err := Run(context.Background(), u, c.Config(), "", req)
	if err == nil || !strings.Contains(err.Error(), "can't be deleted") || !strings.Contains(err.Error(), c.Entry.String()) {
		t.Fatalf("expected the full backup to be named, got %v", err)
	}
	release()
	want := []string{c.Entry.String(), c.other.String()}
	slices.Sort(want)
	if got := left(t, c.BackupDir); !slices.Equal(got, want) {
		t.Fatalf("left %v, want %v", got, want)
	}
	infos, _ := catalog.Inventory(c.BackupDir)
	for _, info := range infos {
		if !info.Complete() {
			t.Fatalf("%s must stay complete: %v", info.Entry.String(), info.Err)
		}
	}
	facts, _ := logging.ReadFacts(naming.LogFileName(c.BackupDir, c.Entry.Date, c.Entry.ChainID))
	if f := facts.Delete; f == nil || f.Result != logging.ResultFailed || f.Removed != 2 || f.Error == "" {
		t.Fatalf("expected a failed delete fact for 2 sets, got %+v", f)
	}
}

// TestRunCancelsBetweenTwoSets: a cancel takes effect before the next set.
// It sets testHookBeforeSet, so it doesn't run in parallel.
func TestRunCancelsBetweenTwoSets(t *testing.T) {
	c := newChainFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	testHookBeforeSet = func(n int) {
		if n == 0 {
			cancel()
		}
	}
	t.Cleanup(func() { testHookBeforeSet = nil })

	err := Run(ctx, &interacttest.Script{}, c.Config(), "", confirmed(t, c.BackupDir, c.Entry))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected the cancel, got %v", err)
	}
	want := []string{c.Entry.String(), c.diffs[0].String(), c.other.String()}
	slices.Sort(want)
	if got := left(t, c.BackupDir); !slices.Equal(got, want) {
		t.Fatalf("only the highest differential goes before the cancel: left %v, want %v", got, want)
	}
}

// TestRunDeletesAnIncompleteSet: an incomplete set has no run; it is
// deleted alone, into a log of its own when its run is unknown.
func TestRunDeletesAnIncompleteSet(t *testing.T) {
	t.Parallel()
	c := newChainFixture(t)
	infos, _ := catalog.Inventory(c.BackupDir)
	var diff catalog.SetInfo
	for _, info := range infos {
		if info.Entry == c.diffs[1] {
			diff = info
		}
	}
	last := diff.Parts[len(diff.Parts)-1]
	data, err := os.ReadFile(last)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(last, data[:len(data)/2], 0o600); err != nil { // no trailer
		t.Fatal(err)
	}
	u := &interacttest.Script{}
	if err := Run(context.Background(), u, c.Config(), "", confirmed(t, c.BackupDir, c.diffs[1])); err != nil {
		t.Fatal(err)
	}
	want := []string{c.Entry.String(), c.diffs[0].String(), c.other.String()}
	slices.Sort(want)
	if got := left(t, c.BackupDir); !slices.Equal(got, want) {
		t.Fatalf("left %v, want %v", got, want)
	}
	if u.LogPath == "" || filepath.Dir(u.LogPath) != c.BackupDir || strings.Contains(u.LogPath, string(c.Entry.ChainID)) {
		t.Fatalf("expected a log of its own in the backup directory, got %q", u.LogPath)
	}
}

// TestRunDeletesTheLogOfARunWithoutSets: a cancelled run left only its log
// (core spec 9.1, SF-101). Nothing else goes, a run that has a backup keeps
// its log, and a log that is gone or in use is no success.
func TestRunDeletesTheLogOfARunWithoutSets(t *testing.T) {
	t.Parallel()
	c := newChainFixture(t)
	before := left(t, c.BackupDir)
	cancelled := naming.LogFileName(c.BackupDir, "2026-03-20", "CANCEL")
	kept := naming.LogFileName(c.BackupDir, c.Entry.Date, c.Entry.ChainID)
	for _, path := range []string{cancelled, kept} {
		if err := os.WriteFile(path, []byte("log"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	run := func(id naming.BackupID) (*interacttest.Script, error) {
		u := &interacttest.Script{}
		return u, Run(context.Background(), u, c.Config(), "", Request{Log: id})
	}

	if u, err := run(c.Entry.ChainID); !errors.Is(err, interact.ErrDeletionChanged) || len(u.Results) != 0 {
		t.Errorf("a run with a backup: %v, %v", err, u.Results)
	}
	release := filelock.Hold(t, cancelled)
	if u, err := run("CANCEL"); err == nil || len(u.Results) != 0 {
		t.Errorf("a log in use: %v, %v", err, u.Results)
	}
	release()
	if u, err := run("CANCEL"); err != nil || len(u.Results) != 1 || u.LogPath != "" {
		t.Errorf("the cancelled run: %v, %v, log %q", err, u.Results, u.LogPath)
	}
	if _, err := os.Stat(cancelled); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("its log is still there: %v", err)
	}
	if _, err := os.Stat(kept); err != nil {
		t.Errorf("the log of a run with a backup: %v", err)
	}
	if got := left(t, c.BackupDir); !slices.Equal(got, before) {
		t.Errorf("backups left %v, want %v", got, before)
	}
	if _, err := run("CANCEL"); !errors.Is(err, interact.ErrDeletionChanged) {
		t.Errorf("a log that is gone: %v", err)
	}
}
