package gui

import (
	"time"

	"github.com/phsc84/restoresafe/internal/config"
	"github.com/phsc84/restoresafe/internal/fsx"
	"github.com/phsc84/restoresafe/internal/gui/view"

	"github.com/phsc84/safekit/win32"
)

// reloaded is the result of reading the configuration file again. updating
// is set when the file was brought up to date first; copyPath is the copy
// of the previous file that it saved, "" when there was nothing to do.
// comments is set when its explanations were to be updated; commentsCopy and
// commentsErr are the result.
type reloaded struct {
	cfg      *config.Config
	err      error
	updating bool
	copyPath string

	comments     bool
	commentsCopy string
	commentsErr  error

	// stamp is the file as it was read; nil when an update failed before.
	stamp *config.Stamp
}

// reload reads and validates the configuration file again on a worker
// goroutine (GUI spec ST-2, 11.6): the same checks as at start.
func (a *app) reload() { a.reloadWith(nil) }

// updateConfig brings the configuration file up to date and reads it again
// (GUI spec ST-10) with update: config.Update or config.UpdateKeeping.
func (a *app) updateConfig(update updateFunc) { a.reloadWith(update) }

// updateFunc brings the configuration file at path up to date and returns the
// path of the copy it saved.
type updateFunc func(path string, now time.Time) (string, error)

func (a *app) reloadWith(update updateFunc) {
	if a.reloading || a.machine.Busy() || a.yk.testing {
		return
	}
	a.reloading = true
	a.refreshShell()
	path := a.opts.ConfigPath
	// The editor saves only over the text it has opened.
	comments := a.editor == nil && !a.openingEditor
	go func() {
		r := readConfig(path, update, comments)
		a.mu.Lock()
		a.pendingReload = r
		a.mu.Unlock()
		win32.PostMessage(a.hwnd, msgReloaded, 0, 0) //nolint:errcheck
	}()
}

// readConfig reads the configuration file at path. Before, it brings the file
// up to date with update if it isn't nil, and its explanations if comments is set.
func readConfig(path string, update updateFunc, comments bool) *reloaded {
	r := &reloaded{updating: update != nil}
	if update != nil {
		if r.copyPath, r.err = update(path, time.Now()); r.err != nil {
			return r
		}
	}
	if comments {
		r.comments = true
		r.commentsCopy, r.commentsErr = config.UpdateComments(path, time.Now())
	}
	stamp := config.StampOf(path)
	r.stamp = &stamp
	r.cfg, r.err = config.Load(path)
	return r
}

// commentsUpdated keeps the result of config.UpdateComments for the Settings
// page (GUI spec ST-1).
func (a *app) commentsUpdated(copyPath string, err error) {
	if copyPath != "" {
		a.configChanged = view.CommentsUpdated(copyPath)
	}
	a.commentsErr = err
}

// reloadDone uses the configuration read again, or keeps the previous one
// and shows why the file did not load. A configuration that arrives while
// an operation runs is used once it has finished. An update that failed is
// told in a dialog, not on the Settings page: the file wasn't changed.
func (a *app) reloadDone() {
	a.mu.Lock()
	r := a.pendingReload
	a.pendingReload = nil
	a.mu.Unlock()
	if r == nil {
		return
	}
	a.reloading = false
	if r.comments {
		a.commentsUpdated(r.commentsCopy, r.commentsErr)
	}
	if r.stamp != nil {
		a.configStamp = *r.stamp
	}
	defer a.resumeAfterReload()
	if r.err != nil {
		if r.updating {
			a.refreshShell()
			a.inform(view.ConfigNotUpdated(a.opts.ConfigPath, r.err), win32.TD_ERROR_ICON)
			return
		}
		a.reloadErr = r.err
		a.refreshShell()
		return
	}
	a.reloadErr = nil
	if a.machine.Busy() {
		a.deferredConfig = r.cfg
		a.refreshShell()
		return
	}
	if r.copyPath != "" {
		a.configChanged = view.ConfigUpdated(r.copyPath)
	}
	a.useConfig(r.cfg)
}

// statConfig calls then with whether the configuration file has changed
// since it was read. The file is looked at on a worker goroutine: it can be
// on an unreachable network drive.
func (a *app) statConfig(then func(changed bool)) {
	path := a.opts.ConfigPath
	a.work(func() func() {
		stamp := config.StampOf(path)
		return func() { then(stamp != a.configStamp) }
	})
}

// withCurrentConfig calls then once the configuration in use is the one in
// the file (GUI spec ST-2): right away when the file is unchanged since it
// was read, else after reading it again. ok is false when the file doesn't
// load, and the previous configuration stays in use. While an operation
// runs, nothing is read again.
func (a *app) withCurrentConfig(then func(ok bool)) {
	a.statConfig(func(changed bool) {
		if changed && !a.reloading {
			a.reload()
		}
		if a.reloading {
			a.afterReload = append(a.afterReload, then)
			return
		}
		then(a.reloadErr == nil)
	})
}

// resumeAfterReload continues what waited for the reload. It looks at the
// file once more, which may have changed since that reload began.
func (a *app) resumeAfterReload() {
	waiting := a.afterReload
	a.afterReload = nil
	for _, then := range waiting {
		a.withCurrentConfig(then)
	}
}

// followConfig reads the configuration file again when it has changed and
// nothing uses the configuration: no operation and no Restore backup window.
// A backup that still shows its plan is planned again.
func (a *app) followConfig() {
	switch {
	case a.snapshot == nil || a.restore != nil:
	case a.run == nil:
		a.withCurrentConfig(func(bool) {})
	case a.plan != nil:
		a.plan.ifCurrent(func() {})
	}
}

// useConfig swaps the configuration and checks the backups with it.
func (a *app) useConfig(cfg *config.Config) {
	a.opts.Config = cfg
	a.backupDir = fsx.ResolveDir(cfg.BackupDirectory, a.opts.ExeDir)
	a.deferredConfig = nil
	a.recheck = a.checking
	a.startCheck()
	// The YubiKey is checked again too; a test result may be of other keys
	// (GUI spec YK-3, YK-6).
	a.clearYubiKeyTest()
	if a.yubiKeyVisible() {
		a.diagnoseYubiKey()
	}
	a.refreshShell()
	if a.editor != nil {
		a.editor.showHints()
	}
	a.offerConfigUpdate()
}

// offerConfigUpdate asks, once the current message is handled, to bring the
// configuration file up to date when it lacks settings, or has retired ones or
// former recommended values (GUI spec ST-10): at start and with each
// configuration read again, until the file is up to date.
func (a *app) offerConfigUpdate() {
	if view.ConfigNoticeOf(a.opts.Config, a.opts.ConfigPath) != nil {
		win32.PostMessage(a.hwnd, msgAskUpdate, 0, 0) //nolint:errcheck
	}
}

// offerPostponedUpdate makes up for an offer that came while an operation
// ran or the Restore backup window was open.
func (a *app) offerPostponedUpdate() {
	if a.askLater {
		a.askLater = false
		a.offerConfigUpdate()
	}
}

// askConfigUpdate shows the dialog of offerConfigUpdate and updates the
// file, or opens it in the editor, when the user chooses to. It never covers
// an open plan: an operation that is being started comes first.
func (a *app) askConfigUpdate() {
	n := view.ConfigNoticeOf(a.opts.Config, a.opts.ConfigPath)
	if n == nil || a.askingUpdate {
		return
	}
	if a.starting || a.machine.Busy() || a.restore != nil || a.editor != nil {
		a.askLater = true
		return
	}
	a.askingUpdate = true
	choice := a.askConfigNotice(n)
	a.askingUpdate = false
	switch choice {
	case idNoticeUpdate:
		a.updateConfig(config.Update)
	case idNoticeKeep:
		a.updateConfig(config.UpdateKeeping)
	case idNoticeEdit:
		a.editConfig()
	}
}

// inform shows m in a task dialog with icon and one button, m.Yes.
func (a *app) inform(m view.Confirm, icon uintptr) {
	a.taskDialog(a.dialogOwner(), win32.TaskDialog{
		Instruction: m.Instruction,
		Content:     m.Content,
		Icon:        icon,
		Buttons:     []win32.TaskButton{{ID: win32.IDOK, Text: m.Yes}},
		Default:     win32.IDOK,
	})
}

// returned follows what changed elsewhere while the user was in another
// application (GUI spec OV-8, ST-2): config.yaml is read again when it has
// changed, or when its last reading failed, so a file that was locked or
// broken needs no Reload; and the backups are checked again, so a drive
// that came back or backups deleted in Explorer show without Refresh.
// Nothing happens while an operation runs, the Restore backup window is
// open or the YubiKey test runs.
func (a *app) returned() {
	if a.snapshot == nil {
		return // the first check is still running
	}
	if a.run != nil || a.restore != nil || a.yk.testing {
		a.followConfig()
		return
	}
	if a.reloadErr != nil && !a.reloading {
		// Read again as it is; a reading that succeeds checks the backups
		// with the new configuration (useConfig).
		a.reload()
	} else {
		a.followConfig()
	}
	a.startCheck()
}
