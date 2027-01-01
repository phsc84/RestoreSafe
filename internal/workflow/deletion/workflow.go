// Package deletion deletes a backup by hand (core spec 9.1): the sets of
// one backup run or of one of its folders, or one incomplete set, and with
// a full backup the rest of its chain; or the log of a run without sets.
package deletion

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/phsc84/restoresafe/internal/config"
	"github.com/phsc84/restoresafe/internal/format/catalog"
	"github.com/phsc84/restoresafe/internal/format/naming"
	"github.com/phsc84/restoresafe/internal/fsx"
	"github.com/phsc84/restoresafe/internal/logging"
	"github.com/phsc84/restoresafe/internal/problem"
	"github.com/phsc84/restoresafe/internal/workflow/interact"
	"github.com/phsc84/restoresafe/internal/workflow/job"
	"github.com/phsc84/restoresafe/internal/workflow/plan"
)

// Request is what the user chose to delete.
type Request struct {
	// Sets are the selected sets: those of one backup run or of one of its
	// folders, or one incomplete set.
	Sets []naming.BackupEntry
	// Confirmed is the list the user confirmed, plan.Deletion of the
	// inventory the window showed; the workflow deletes only that list.
	Confirmed []catalog.SetInfo
	// Log is, instead of both, a run without a complete set, whose log is
	// deleted.
	Log naming.BackupID
}

// testHookBeforeSet, nil outside tests, runs before the parts of the n-th
// set (from 0) are deleted.
var testHookBeforeSet func(n int)

// Run deletes the sets of req under the exclusive lock of the backup
// directory, as a backup takes it. It first computes the list again; when
// it differs from req.Confirmed, nothing is deleted and the error matches
// interact.ErrDeletionChanged. Cancelling ctx stops the deletion between two
// sets, and the error then matches context.Canceled; what is left is never
// a differential without its full backup.
func Run(ctx context.Context, u interact.UI, cfg *config.Config, exeDir string, req Request) error {
	backupDir := fsx.ResolveDir(cfg.BackupDirectory, exeDir)
	lock, err := job.Lock(ctx, u, func() (*fsx.BackupLock, error) { return fsx.AcquireBackupLock(backupDir) })
	if err != nil {
		return err
	}
	defer lock.Release()

	infos, err := catalog.Inventory(backupDir)
	if err != nil {
		return err
	}
	if req.Log != "" {
		return deleteLog(u, backupDir, req.Log, infos)
	}
	sets, err := plan.Deletion(req.Sets, infos)
	if err != nil {
		return fmt.Errorf("%w %w", interact.ErrDeletionChanged, err)
	}
	if len(sets) == 0 || !plan.SameDeletion(sets, req.Confirmed) {
		return interact.ErrDeletionChanged
	}

	logPath, err := logFile(backupDir, req.Sets[0], infos)
	if err != nil {
		return err
	}
	log := job.OpenLogger(cfg, logPath, u)
	warnings := 0
	if log.HasFile() {
		u.LogStarted(logPath, log.LivePath())
	} else {
		warnings++
	}
	defer job.CloseLog(u, log)

	log.Info("Deletion started: %d backup(s), by hand on Restore backup", len(sets))
	for _, s := range sets {
		log.Info("  %s", s.Entry.String())
	}
	done := logging.Fact{Kind: logging.FactDelete, Result: logging.ResultOK}
	var total int64
	for _, s := range sets {
		total += s.SizeBytes
	}
	for i, s := range sets {
		if ctx.Err() != nil {
			done.Result = logging.ResultCancelled
			log.Warn("Deletion cancelled: %d of %d backup(s) deleted. Every differential that's left still has its full backup.", done.Removed, len(sets))
			log.Fact(done)
			return job.Cancelled("Deletion")
		}
		u.Progress(interact.Progress{Item: s.Entry.DirectoryName, Set: s.Entry, Phase: interact.PhaseDeleting, Index: i + 1, Count: len(sets), Done: done.Bytes, Total: total})
		if testHookBeforeSet != nil {
			testHookBeforeSet(i)
		}
		deleted, err := job.DeleteParts(s.Parts)
		for _, name := range deleted {
			log.Info("  Deleted: %s", name)
		}
		if err != nil {
			err = problem.Errorf("The backup %s can't be deleted: %w.", s.Entry.String(), err).WithRemedy("Check that you may delete files in the backup directory and that no program uses them, then delete again.")
			log.Error("%v", err)
			log.Warn("Deletion stopped: %d of %d backup(s) deleted. Every differential that's left still has its full backup.", done.Removed, len(sets))
			done.Result, done.Error = logging.ResultFailed, err.Error()
			log.Fact(done)
			return err
		}
		done.Removed++
		done.Bytes += s.SizeBytes
	}
	log.Info("Deletion completed: %d backup(s), %s", done.Removed, fsx.FormatBytesBinary(uint64(max(done.Bytes, 0))))
	log.Fact(done)
	if job.CloseLog(u, log) {
		warnings++
	}
	u.ShowResult(interact.Result{Warnings: warnings, LogPath: logPath})
	return nil
}

// deleteLog deletes the log of the run id, all that is left of a run that
// wrote no backup or whose backups are deleted (2.4.0 SF-101). It writes no
// log itself, but keeps what that log says of the backups that are still
// there. A run that has a complete set again, copied back since the page
// showed it, keeps its log.
func deleteLog(u interact.UI, backupDir string, id naming.BackupID, infos []catalog.SetInfo) error {
	for _, info := range infos {
		if info.Complete() && naming.BackupID(info.Header.RunID) == id {
			return interact.ErrDeletionChanged
		}
	}
	entries, err := os.ReadDir(backupDir)
	if err != nil {
		return problem.Errorf("The backup directory %s can't be read: %w.", problem.Path(backupDir), err).WithRemedy("Check that its drive is connected.")
	}
	verifications, err := job.ReadVerifications(backupDir, infos)
	if err != nil {
		return err
	}
	if err := verifications.KeepResults(backupDir, infos, id); err != nil {
		e := problem.Errorf("The log wasn't deleted, because what it says about another backup can't be kept: %w.", err)
		if e.Remedy == "" {
			e = e.WithRemedy("Check that you may write to the backup directory and that no program uses its logs, then delete again.")
		}
		return e
	}
	found := false
	for _, e := range entries {
		if _, run, ok := naming.ParseLogFileName(e.Name()); !ok || run != id || e.IsDir() {
			continue
		}
		if err := os.Remove(filepath.Join(backupDir, e.Name())); err != nil {
			return problem.Errorf("The log %s can't be deleted: %w.", e.Name(), err).WithRemedy("Check that you may delete files in the backup directory and that no program uses the log, then delete again.")
		}
		found = true
	}
	if !found {
		return interact.ErrDeletionChanged
	}
	u.ShowResult(interact.Result{})
	return nil
}

// logFile is the log the deletion appends to: that of the run of first, the
// first selected set. A set whose header can't be read (an incomplete one)
// still names its run when it is a full backup, whose chain ID is the ID of
// the run that wrote it; otherwise the deletion writes a log of its own,
// dated today.
func logFile(backupDir string, first naming.BackupEntry, infos []catalog.SetInfo) (string, error) {
	for _, info := range infos {
		if info.Entry == first && info.Header != nil {
			return naming.LogFileName(backupDir, info.Header.Date, naming.BackupID(info.Header.RunID)), nil
		}
	}
	if !first.IsDiff() {
		return naming.LogFileName(backupDir, first.Date, first.ChainID), nil
	}
	id, err := naming.NewBackupID()
	if err != nil {
		return "", err
	}
	return naming.LogFileName(backupDir, naming.DateString(), id), nil
}
