package gui

import (
	"github.com/phsc84/restoresafe/internal/gui/view"
	"github.com/phsc84/restoresafe/internal/gui/win32"
	"github.com/phsc84/restoresafe/internal/workflow/interact"
	"github.com/phsc84/restoresafe/internal/workflow/restore"
)

// startCheck checks the choices after delayMs, or now.
func (w *restoreDialog) startCheck(delayMs uint32) {
	w.choices.Plan, w.choices.Err, w.planErr = nil, nil, nil
	w.choices.Checking = true
	w.checkSeq++
	if delayMs > 0 {
		win32.SetTimer(w.win.hwnd, checkTimerID, delayMs)
		w.update()
		return
	}
	w.runCheck()
}

// runCheck checks the choices on a worker goroutine: the folders and the
// free space may be on a slow drive.
func (w *restoreDialog) runCheck() {
	a := w.a
	unchecked := w.choices
	unchecked.Plan, unchecked.Err, unchecked.Checking = nil, nil, false
	if v := view.RestoreViewOf(unchecked); v.Hint != "" && !v.Checking {
		// Nothing to check yet: no folder checked, an empty or relative path.
		w.choices.Checking = false
		w.update()
		return
	}
	seq, dest, sets := w.checkSeq, w.choices.Dest, view.Chosen(w.choices.Folders, w.choices.Checked)
	cfg, backupDir, infos := a.opts.Config, a.backupDir, a.snapshot.Sets
	go func() {
		plan, err := restore.PlanDestination(cfg, backupDir, infos, sets, dest)
		a.mu.Lock()
		a.pendingDest = &destCheck{seq: seq, plan: plan, err: err}
		a.mu.Unlock()
		win32.PostMessage(a.hwnd, msgDestChecked, 0, 0) //nolint:errcheck
	}()
	w.update()
}

// destCheck is the result of a check of the choices.
type destCheck struct {
	seq  int
	plan interact.RestorePlan
	err  error
}

// destChecked shows a check, unless the choices changed since or the
// restore started.
func (w *restoreDialog) destChecked(c *destCheck) {
	if c == nil || c.seq != w.checkSeq || w.starting {
		return
	}
	w.choices.Checking = false
	if c.err != nil {
		w.choices.Plan, w.choices.Err = nil, c.err
	} else {
		plan := c.plan
		w.choices.Plan, w.choices.Err = &plan, nil
	}
	w.update()
}

// setPlan shows the workflow's plan, made after Start; it replaces the
// check.
func (w *restoreDialog) setPlan(p interact.RestorePlan) {
	w.checkSeq++ // a check still running is older
	w.choices.Plan, w.choices.Err, w.choices.Checking = &p, nil, false
	w.lockWait = ""
	w.update()
}

// setLockWait shows that the restore started with Start waits for the
// lock.
func (w *restoreDialog) setLockWait(text string) {
	w.lockWait = text
	w.update()
}
