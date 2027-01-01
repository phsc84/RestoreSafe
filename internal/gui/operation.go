package gui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/phsc84/restoresafe/internal/format/catalog"
	"github.com/phsc84/restoresafe/internal/format/naming"
	"github.com/phsc84/restoresafe/internal/gui/flow"
	"github.com/phsc84/restoresafe/internal/gui/view"
	"github.com/phsc84/restoresafe/internal/logging"
	"github.com/phsc84/restoresafe/internal/workflow/backup"
	"github.com/phsc84/restoresafe/internal/workflow/deletion"
	"github.com/phsc84/restoresafe/internal/workflow/interact"
	"github.com/phsc84/restoresafe/internal/workflow/restore"
	"github.com/phsc84/restoresafe/internal/workflow/verify"

	"github.com/phsc84/safekit/win32"
)

// runState is the worker of the operation in progress; a.machine holds its
// stage.
type runState struct {
	b      *flow.Bridge
	cancel context.CancelFunc
	doneCh chan workerEnd
}

// workerEnd is how the worker ended: the workflow's error and the facts of
// its log.
type workerEnd struct {
	err   error
	facts logging.RunFacts
}

// runFacts reads the facts of the run's log; it runs on the worker, as the
// log may be on a slow network share. Without a log (the run failed before
// it opened one) there are none.
func runFacts(logPath string) logging.RunFacts {
	if logPath == "" {
		return logging.RunFacts{}
	}
	facts, _ := logging.ReadFacts(logPath) //nolint:errcheck // the result card does without
	return facts
}

// opRequest is an operation and what the user chose for it.
type opRequest struct {
	op flow.Op
	// sets are the sets to restore, verify or delete; destination is where
	// to restore them.
	sets        []naming.BackupEntry
	destination string
	// deleting is the list the Delete window showed, which a deletion
	// deletes (core spec 9.1).
	deleting []catalog.SetInfo
	// deleteLog is, for a deletion without sets, the run whose log it deletes.
	deleteLog naming.BackupID
}

// startOperation runs req in a worker goroutine. A backup opens its plan
// dialog and shows its progress on Create backup; a verification shows its
// progress on Restore backup; a restore runs in the Restore backup window, which
// started it, and shows its progress on Restore backup too.
func (a *app) startOperation(req opRequest) {
	op := req.op
	// The YubiKey test holds the one worker slot (GUI spec YK-6).
	if a.yk.testing || !a.machine.Start(op) {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	r := &runState{cancel: cancel, doneCh: make(chan workerEnd, 1)}
	r.b = flow.NewBridge(func(kind int) {
		win32.PostMessage(a.hwnd, msgBridge, uintptr(kind), 0) //nolint:errcheck
	})
	a.run = r
	u := flow.NewUI(r.b, questions{a})

	switch op {
	case flow.OpBackup:
		a.showPage(view.PageCreate)
		a.refreshRun()
		a.openPlanDialog()
	case flow.OpVerify:
		a.machine.Current().What, a.machine.Current().Whole = a.verifyWhat, a.verifyWhole
		a.showPage(view.PageRestore)
		a.refreshRun()
		a.openVerifyDialog(a.verifyWhat, a.verifyHidden)
	case flow.OpDelete:
		// The Delete window was its confirmation (BK-10).
		a.machine.Confirmed(time.Now())
		a.showPage(view.PageRestore)
		a.refreshRun()
	}
	a.updateTaskbar()

	cfg, exeDir := a.opts.Config, a.opts.ExeDir
	go func() {
		var err error
		defer func() {
			if p := recover(); p != nil {
				err = fmt.Errorf("Internal error: %v", p)
			}
			// The run's lines, also when they stayed in TEMP (RF-109).
			r.doneCh <- workerEnd{err, runFacts(r.b.RunLog())}
			win32.PostMessage(a.hwnd, msgWorkerDone, 0, 0) //nolint:errcheck
		}()
		switch op {
		case flow.OpBackup:
			err = backup.Run(ctx, u, cfg, exeDir)
		case flow.OpRestore:
			err = restore.Run(ctx, u, cfg, exeDir, restore.Request{Sets: req.sets, Destination: req.destination})
		case flow.OpVerify:
			err = verify.Run(ctx, u, cfg, exeDir, verify.Request{Sets: req.sets})
		case flow.OpDelete:
			err = deletion.Run(ctx, u, cfg, exeDir, deletion.Request{Sets: req.sets, Confirmed: req.deleting, Log: req.deleteLog})
		}
	}()
}

// runStarted records that the user started the operation in its plan,
// Restore or Verify window.
func (a *app) runStarted() {
	a.machine.Confirmed(time.Now())
	a.refreshRun()
	a.focusPage()
}

// runShown is what decides which card an operation has on its page.
type runShown struct {
	run  *flow.Run
	busy bool
	done bool
}

// cardChanged says whether the operation needs another card than the one that
// was shown last.
func (a *app) cardChanged() bool {
	now := runShown{run: a.machine.Current(), busy: a.machine.Busy(), done: a.machine.Stage() == flow.StageFinished}
	changed := now != a.shownRun
	a.shownRun = now
	return changed
}

// refreshRun shows the state of the operation on its page, and on the
// taskbar button. A progress report changes a few texts in place; another
// card changes the page at once.
func (a *app) refreshRun() {
	if !a.shellWaits() {
		if a.cardChanged() {
			defer a.atOnce()()
		}
		a.shell.create.updateRun()
		a.shell.restore.updateRun()
	}
	a.updateTaskbar()
}

// onProgress shows the latest progress report.
func (a *app) onProgress() {
	if a.run == nil {
		return
	}
	p := a.run.b.TakeProgress()
	a.machine.Progressed(p, time.Now())
	if a.machine.Stage() != flow.StageRunning {
		return
	}
	a.refreshRun()
}

// confirmCancel handles Cancel while an operation runs: it asks first once
// the operation has started (figure 6.3).
func (a *app) confirmCancel() {
	switch a.machine.CancelRequested() {
	case flow.CancelNow:
		a.cancelRun()
	case flow.CancelAsk:
		if a.confirm(a.dialogOwner(), view.CancelConfirm(a.machine.Current().Op, false)) {
			a.cancelRun()
		}
	}
}

// cancelRun cancels the operation: the context stops the running work, and
// the bridge answers pending and later questions with their cancel answers.
func (a *app) cancelRun() {
	r := a.run
	if r == nil || a.machine.Stage() == flow.StageCancelling {
		return
	}
	a.machine.Cancelling()
	r.cancel()
	r.b.Close()
	a.closeModal()
	if a.plan != nil {
		a.plan.close()
	}
	if a.verify != nil {
		a.verify.close()
	}
	a.refreshRun()
}

// onWorkerDone shows the result, or closes the window when that was
// requested while the operation ran.
func (a *app) onWorkerDone() {
	r := a.run
	if r == nil {
		return
	}
	end := <-r.doneCh
	r.cancel()
	a.run = nil
	replan := a.replan && a.plan != nil // not when the user has closed it since
	a.replan = false
	if a.plan != nil && !replan {
		// The plan blocked the start: the result card says why.
		a.plan.close()
	}
	if a.machine.Done(flow.End{Result: r.b.FinalResult(), Err: end.err, Facts: end.facts, LogPath: r.b.LogPath(), LogFailure: r.b.LogFailure()}, time.Now()) {
		win32.UnblockShutdown(a.hwnd)
		win32.DestroyWindow(a.hwnd)
		return
	}
	if cfg := a.deferredConfig; cfg != nil && !a.machine.Busy() {
		a.useConfig(cfg)
	}
	if replan {
		a.planAgain()
		return
	}
	// What changed in the file during the operation counts from now on.
	a.followConfig()
	a.offerPostponedUpdate()
	if run := a.machine.Current(); run.Op == flow.OpRestore && a.restore != nil && a.restore.workerDone() {
		// The restore ended before it started; the Restore backup window shows why.
		a.refreshRun()
		return
	}
	if run := a.machine.Current(); run.Op == flow.OpVerify && a.verify != nil && a.verify.workerDone() {
		// The verification ended before it started; the Verify window shows why.
		a.refreshRun()
		return
	}
	shown := a.atOnce()
	a.startCheck()
	a.refreshRun()
	a.focusPage()
	shown()
	a.updateTaskbar()
	if !win32.IsForeground(a.hwnd) {
		win32.FlashUntilActive(a.hwnd)
	}
}

// dismiss ends the shown result: the Create backup page shows the state again.
func (a *app) dismiss() {
	defer a.atOnce()()
	a.machine.Dismiss()
	a.refreshShell()
	a.updateTaskbar()
	a.focusPage()
}

// runLogPath returns the file with the operation's log lines: its copy in
// TEMP when they could not be added to the log file (RF-109), else the log
// file; "" when none.
func (a *app) runLogPath() string {
	if a.run != nil {
		return a.run.b.RunLog()
	}
	if r := a.machine.Current(); r != nil {
		if f := r.LogFailure; f != nil && f.Kind == interact.LogKept {
			return f.Kept
		}
		return r.LogPath
	}
	return ""
}

// showRunLog shows the log of the operation in the log window (GUI spec
// BR-7), as it is when opened: while it runs, its lines are still in TEMP.
func (a *app) showRunLog() {
	if a.run != nil && a.run.b.LogFailure() == nil {
		path, live := a.run.b.LiveLog()
		a.showLiveLog(a.hwnd, path, live, "", a.runGoesOn)
		return
	}
	a.showLog(a.hwnd, a.runLogPath(), "")
}

// runGoesOn reports whether an operation runs, and since when, for the log
// window that follows it (GUI spec BR-7).
func (a *app) runGoesOn() (bool, time.Time) {
	r := a.machine.Current()
	if a.run == nil || r == nil {
		return false, time.Time{}
	}
	return true, r.Started
}

// showResultDetails shows the workflow's message of the result card: the
// plan's preflight when the plan blocked the start.
func (a *app) showResultDetails() {
	r := a.machine.Current()
	if r == nil {
		return
	}
	if r.Started.IsZero() && r.Plan != nil {
		a.showDetails(a.hwnd, view.PlanDetailsTitle, r.Plan.Details)
		return
	}
	if c := view.ResultCardOf(r); c != nil {
		a.showText(a.hwnd, view.DetailsOfResult, c.Detail)
	}
}

// onClose handles closing the window (GUI spec 6.4, 12.4).
func (a *app) onClose() {
	if a.editor != nil { // from the taskbar: it asks about changes
		a.editor.command(win32.IDCANCEL)
		return
	}
	switch a.machine.CloseRequested() {
	case flow.CloseNow:
		win32.DestroyWindow(a.hwnd)
	case flow.CloseAfterCancel:
		a.cancelRun()
	case flow.CloseAsk:
		if a.confirm(a.hwnd, view.CancelConfirm(a.machine.Current().Op, true)) {
			a.machine.CloseConfirmed()
			a.cancelRun()
		}
	}
}

// onQueryEndSession cancels a running operation when Windows ends the
// session and asks Windows to wait until it has cleaned up. It reports
// whether the session may end now.
func (a *app) onQueryEndSession() bool {
	if a.run == nil {
		return true
	}
	a.machine.CloseConfirmed()
	a.cancelRun()
	win32.BlockShutdown(a.hwnd, fmt.Sprintf("RestoreSafe is stopping the %s and cleaning up.", strings.ToLower(opName(a.machine.Current().Op))))
	return false
}

// onEndSession waits (bounded) for the worker when the session ends anyway.
func (a *app) onEndSession() {
	r := a.run
	if r == nil {
		return
	}
	a.cancelRun()
	select {
	case end := <-r.doneCh:
		r.doneCh <- end
	case <-time.After(20 * time.Second):
	}
}

// updateTaskbar shows the operation on the taskbar button (GUI spec BR-5):
// progress while it runs, red after a failure, amber after warnings.
func (a *app) updateTaskbar() {
	tb := a.taskbar
	if tb == nil {
		return
	}
	r := a.machine.Current()
	switch {
	case r == nil || r.Stage == flow.StagePlanning:
		tb.SetState(win32.TaskbarNoProgress)
	case r.Stage == flow.StageCancelling:
		tb.SetState(win32.TaskbarPaused)
	case r.Stage == flow.StageRunning:
		if f := r.Progress.StepFraction(); f >= 0 && r.Progress.Phase != interact.PhaseUnlocking {
			tb.SetState(win32.TaskbarNormal)
			tb.SetValue(uint64(f*1000), 1000)
		} else {
			tb.SetState(win32.TaskbarIndeterminate)
		}
	default:
		c := view.ResultCardOf(r)
		switch {
		case c == nil || c.Tone == view.ToneSuccess || c.Tone == view.ToneNeutral:
			tb.SetState(win32.TaskbarNoProgress)
		case c.Tone == view.ToneError:
			tb.SetState(win32.TaskbarError)
			tb.SetValue(1000, 1000)
		default:
			tb.SetState(win32.TaskbarPaused)
			tb.SetValue(1000, 1000)
		}
	}
}

// opName returns the operation's name as the workflows use it in messages.
func opName(o flow.Op) string {
	switch o {
	case flow.OpRestore:
		return "Restore"
	case flow.OpVerify:
		return "Verification"
	case flow.OpDelete:
		return "Deletion"
	}
	return "Backup"
}

// deleteBackup opens the Delete window on the selection bar of Restore
// backup, with the snapshot the page shows, and starts the deletion when
// the user confirms it (GUI spec BK-10).
func (a *app) deleteBackup(bar view.ActionBar) {
	if a.machine.Busy() {
		return
	}
	if bar.DeleteLog != "" {
		if !a.confirm(a.hwnd, view.DeleteLogConfirm(bar)) || a.machine.Busy() {
			return
		}
		a.startDeletion(opRequest{op: flow.OpDelete, deleteLog: bar.DeleteLog}, bar.What, flow.DeletePlan{LogOnly: true})
		return
	}
	d, ok := view.DeleteDialogOf(a.snapshot, bar, time.Now())
	if !ok || !a.confirmDelete(d) || a.machine.Busy() {
		return
	}
	a.startDeletion(opRequest{op: flow.OpDelete, sets: d.Sets, deleting: d.List}, d.What, flow.DeletePlan{Sets: len(d.List), Bytes: d.Bytes, Alone: d.Alone})
}

// startDeletion starts the deletion req; what and p word its progress and
// its result.
func (a *app) startDeletion(req opRequest, what string, p flow.DeletePlan) {
	a.startOperation(req)
	if r := a.machine.Current(); r != nil && r.Op == flow.OpDelete {
		r.What, r.Delete = what, &p
		a.refreshRun()
	}
}
