package deletion

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/phsc84/restoresafe/internal/format/catalog"
	"github.com/phsc84/restoresafe/internal/format/naming"
	"github.com/phsc84/restoresafe/internal/logging"
	"github.com/phsc84/restoresafe/internal/security/cryptox"
	"github.com/phsc84/restoresafe/internal/testutil/filelock"
	"github.com/phsc84/restoresafe/internal/workflow/interact/interacttest"
	"github.com/phsc84/restoresafe/internal/workflow/job"
)

// The verification of a differential found its full backup damaged, and the
// log of the differential's run says so. The user deletes the differential
// and then that log: the full backup stays a damaged one, or the next backup
// would be a differential of it (SF-113).
func TestDeletingALogKeepsWhatItSaysOfOtherBackups(t *testing.T) {
	t.Parallel()
	c := newChainFixture(t)
	marked := func() (catalog.SetInfo, logging.Fact) {
		t.Helper()
		infos, err := catalog.Inventory(c.BackupDir)
		if err != nil {
			t.Fatal(err)
		}
		v, err := job.ReadVerifications(c.BackupDir, infos)
		if err != nil {
			t.Fatal(err)
		}
		v.Mark(infos)
		for _, info := range infos {
			if info.Entry == c.Entry {
				return info, v.Newest[c.Entry.String()]
			}
		}
		t.Fatal("the full backup is gone")
		return catalog.SetInfo{}, logging.Fact{}
	}
	path := naming.LogFileName(c.BackupDir, "2026-03-20", "GONE01")
	log, err := logging.NewLogger(path, "info")
	if err != nil {
		t.Fatal(err)
	}
	full, _ := marked()
	job.NewVerifications([]catalog.SetInfo{full}).RecordFailed(log, c.Entry, full.Header, cryptox.ErrCorrupted)
	log.Close()
	before, fact := marked()
	if !before.VerifyFailed {
		t.Fatal("the full backup isn't marked as damaged to start with")
	}

	// As long as its own log can't take the result, the other one stays.
	own := naming.LogFileName(c.BackupDir, full.Header.Date, naming.BackupID(full.Header.RunID))
	if log, err = logging.NewLogger(own, "info"); err != nil {
		t.Fatal(err)
	}
	log.Info("Backup completed")
	log.Close()
	release := filelock.Hold(t, own)
	if err := Run(context.Background(), &interacttest.Script{}, c.Config(), "", Request{Log: "GONE01"}); err == nil {
		t.Error("the log was deleted although its result couldn't be kept")
	}
	release()
	if after, _ := marked(); !after.VerifyFailed {
		t.Error("the result is lost after a deletion that failed")
	}

	// A full backup whose files are just being moved has no log that can take
	// the result (SF-117).
	last := full.Parts[len(full.Parts)-1]
	if err := os.Rename(last, last+".away"); err != nil {
		t.Fatal(err)
	}
	if err := Run(context.Background(), &interacttest.Script{}, c.Config(), "", Request{Log: "GONE01"}); err == nil || !strings.Contains(err.Error(), "incomplete now") {
		t.Errorf("the log was deleted although the damaged backup is incomplete: %v", err)
	}
	if err := os.Rename(last+".away", last); err != nil {
		t.Fatal(err)
	}

	if err := Run(context.Background(), &interacttest.Script{}, c.Config(), "", Request{Log: "GONE01"}); err != nil {
		t.Fatal(err)
	}
	after, kept := marked()
	if !after.VerifyFailed || !kept.Time.Equal(fact.Time) || kept.Error != fact.Error {
		t.Errorf("damaged %v, result %+v, want %+v", after.VerifyFailed, kept, fact)
	}
}
