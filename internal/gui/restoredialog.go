package gui

import (
	"os"
	"path/filepath"
	"time"

	"github.com/phsc84/restoresafe/internal/format/naming"
	"github.com/phsc84/restoresafe/internal/gui/flow"
	"github.com/phsc84/restoresafe/internal/gui/view"
	"github.com/phsc84/restoresafe/internal/security/yubikey"

	"github.com/phsc84/safekit/widget"
	"github.com/phsc84/safekit/win32"
)

// Control IDs of the Restore backup window.
const (
	idRestoreStart = 701 + iota
	idRestoreCancel
	idRestoreList
	idRestoreDest
	idRestoreBrowse
	idRestoreIntoBackupDir
	idRestoreDetails
)

// Sizes of the Restore backup window, in DIPs; it is as wide as the Create backup window.
const (
	restoreWidth     = planWidth
	restoreHeight    = 560
	restoreMinWidth  = 560
	restoreMinHeight = 360
	restoreMargin    = planMargin
	restoreHeading   = 24
	browseButton     = 100
)

const (
	restoreClass = "RestoreSafeRestore"
	// checkTimerID delays the check until typing stops (RW-6a).
	checkTimerID = 2
	checkDelayMs = 300
)

// restoreDialog is the Restore backup window (GUI spec 8): the restore's plan, as
// the Create backup window is the backup's. It checks the choices with
// restore.PlanDestination while the user makes them; Start runs the restore
// workflow, which checks again and asks to start, and the window answers
// yes itself, because Start was the confirmation. Then it closes and the
// progress card on Restore backup takes over, as for a verification.
type restoreDialog struct {
	a   *app
	win *dialogWindow

	// choices are the folders, the destination and their check; after
	// Start, its Plan is the workflow's plan. planErr is why the workflow
	// ended before it started.
	choices  view.RestoreChoices
	planErr  error
	checkSeq int
	// starting is set from Start until the workflow asks to start or ends.
	starting bool
	// lockWait is the text of the workflow's wait for the lock, after
	// Start; "" otherwise.
	lockWait string
	view     view.RestoreView
	// listHeight is the table's height, kept over rebuilds; listTop is
	// its top in pixels.
	listHeight tableHeight
	listTop    int32
	// userSized is set once the user sizes the window; until then it fits
	// its content, as the Create backup window does. fitting is set while it does.
	userSized, fitting bool

	// Controls of the window.
	heading, toLabel win32.HWND
	destEdit, browse win32.HWND
	intoBackupDir    win32.HWND
	table            *table
	split            *widget.Splitter
	lines            *widget.Panel
	linesSt          *stack
	start, cancel    win32.HWND
	filling          bool
}

// openRestore opens the Restore backup window on the run runID with sets checked.
func (a *app) openRestore(runID naming.BackupID, sets []naming.BackupEntry) {
	if a.restore != nil || a.snapshot == nil || a.machine.Busy() || a.yk.testing {
		return
	}
	win, err := newDialogWindow(a.theme, a.hwnd, restoreClass, view.RestoreTitle)
	if err != nil {
		return
	}
	win32.SetStyle(win.hwnd, win32.Style(win.hwnd)|win32.WS_THICKFRAME)
	w := &restoreDialog{a: a, win: win, choices: view.RestoreChoices{Dest: a.lastDestination}}
	w.listHeight = tableHeight{theme: win.theme, rows: func(n int) int32 { return w.table.heightOf(n) }, count: func() int { return len(w.choices.Folders) }}
	if w.choices.Dest == "" {
		if home, err := os.UserHomeDir(); err == nil {
			w.choices.Dest = filepath.Join(home, "Restore")
		}
	}
	w.choices.When = view.RestorePointOf(a.snapshot, runID, time.Now())
	w.choices.Folders = view.RestoreFoldersOf(a.snapshot, runID)
	w.choices.Checked = view.Preselected(w.choices.Folders, sets)
	win.onCommand = func(id uint16) { w.command(id, win32.BN_CLICKED) }
	win.defID = func() uint16 {
		if w.start != 0 && win32.IsEnabled(w.start) {
			return idRestoreStart
		}
		return 0
	}
	win.onMessage = w.message
	win.onDpi = func(widget.Scale) { w.build() }
	win.panel.OnCommand = w.command
	win.panel.OnNotify = func(hdr *win32.NMHdr) uintptr {
		if w.table == nil {
			return 0
		}
		r, _ := w.table.notify(hdr)
		return r
	}
	a.restore = w
	yubikey.SetParentWindow(uintptr(win.hwnd))
	s := win.theme.Scale
	win.resize(s.Px(restoreWidth), s.Px(restoreHeight), true)
	win32.Enable(a.hwnd, false)
	w.build()
	w.startCheck(0)
	win32.ShowWindow(win.hwnd, win32.SW_SHOWNORMAL)
	w.focus()
}

// build creates the controls.
func (w *restoreDialog) build() {
	t := w.win.theme
	pal := t.Palette
	p := w.win.panel
	win32.KillTimer(w.win.hwnd, checkTimerID)
	p.Clear()
	w.heading, w.toLabel, w.destEdit, w.browse, w.intoBackupDir = 0, 0, 0, 0, 0
	w.start, w.cancel = 0, 0
	w.table, w.split, w.lines, w.linesSt = nil, nil, nil, nil

	w.view = w.viewOf()
	w.heading = p.Label(w.view.Heading, widget.TextStrong, pal.Text)
	w.toLabel = p.Label(view.RestoreTo, widget.TextSmall, pal.TextSecondary)
	w.destEdit = w.child("EDIT", win32.WS_TABSTOP|win32.WS_BORDER|win32.ES_AUTOHSCROLL, idRestoreDest)
	win32.SetAccessibleName(w.destEdit, view.RestoreTo)
	w.filling = true
	win32.SetText(w.destEdit, w.choices.Dest)
	w.filling = false
	w.browse = p.Button(view.RestoreBrowse, idRestoreBrowse)
	w.intoBackupDir = p.Link(view.RestoreIntoBackupDir, idRestoreIntoBackupDir)
	// Created here, not kept over rebuilds, so that Tab reaches it between
	// the destination and the buttons.
	w.table = newTable(t, p.HWND(), idRestoreList)
	p.Adopt(w.table.hwnd)
	w.table.checkable(w.folderChecked)
	if sp, err := widget.NewSplitter(t, p.HWND(), pal.Surface); err == nil {
		p.Adopt(sp.HWND())
		sp.OnMove, sp.Fit = w.splitMoved, w.fitHeight
		w.split = sp
	}
	if lp, err := widget.NewPanel(t, p.HWND(), 0, widget.PanelStyle{Back: pal.Surface}); err == nil {
		p.Adopt(lp.HWND())
		lp.OnCommand = w.command
		w.lines = lp
	}
	w.start = p.PrimaryButton(w.view.Start.Text, idRestoreStart)
	w.cancel = p.Button(w.view.Cancel.Text, idRestoreCancel)
	w.update()
}

// child creates a standard control on the page with the body font.
func (w *restoreDialog) child(class string, style uint32, id uintptr) win32.HWND {
	p := w.win.panel
	h, err := win32.CreateWindow(0, class, "", win32.WS_CHILD|win32.WS_VISIBLE|style, 0, 0, 0, 0, p.HWND(), id)
	if err != nil {
		return 0
	}
	p.Adopt(h)
	win32.SetFont(h, w.win.theme.Fonts.Get(widget.TextBody))
	return h
}

// viewOf words the choices and their check.
func (w *restoreDialog) viewOf() view.RestoreView {
	v := view.RestoreViewOf(w.choices)
	if w.planErr != nil && (w.choices.Plan == nil || !w.choices.Plan.HasErrors()) {
		v.Issues = append(v.Issues, view.IssueLine{Text: view.ErrorText(w.planErr), Tone: view.ToneError, Glyph: view.GlyphError})
	}
	if w.starting && w.lockWait != "" {
		v.Issues = append(v.Issues, view.IssueLine{Text: w.lockWait, Tone: view.ToneInfo, Glyph: view.GlyphInfo})
	}
	return v
}

// update shows the state of the choices: the heading, the checks, the
// lines below the table and Start.
func (w *restoreDialog) update() {
	if w.table == nil {
		return // sized before it is built
	}
	w.view = w.viewOf()
	win32.SetText(w.heading, w.view.Heading)
	w.table.set(w.view.Folders)
	win32.Enable(w.start, w.view.Start.Enabled && !w.starting)
	w.buildLines()
	w.fitHeight()
	w.layout()
}

// folderChecked checks or clears folder i and checks the choices again.
func (w *restoreDialog) folderChecked(i int, checked bool) {
	w.choices.Checked[w.choices.Folders[i].Set] = checked
	w.startCheck(0)
}

// buildLines rebuilds the lines below the table, as the Create backup window lays
// out its own (BP-2, RW-6): Space, Unlock, the note, the issues, Show
// details.
func (w *restoreDialog) buildLines() {
	if w.lines == nil {
		return
	}
	t := w.win.theme
	pal := t.Palette
	s := t.Scale
	v := w.view
	w.lines.Clear()
	width := win32.ClientRect(w.win.panel.HWND()).Width() - 2*s.Px(restoreMargin)
	st := newStack(t, w.lines, max(width, s.Px(300)))
	if v.Hint != "" {
		st.para(v.Hint, widget.TextBody, toneColor(pal, v.HintTone), view.GlyphNone)
		st.gap(4)
	} else {
		for _, line := range []view.PlanLine{v.Space, v.Unlock} {
			color := pal.Text
			if line.Tone != view.ToneNeutral && line.Tone != view.ToneSuccess {
				color = toneColor(pal, line.Tone)
			}
			st.labeled(line.Label, line.Text, color, line.Glyph)
			st.gap(4)
		}
	}
	st.gap(8)
	st.para(v.Note, widget.TextSmall, pal.TextSecondary, view.GlyphInfo)
	for _, issue := range v.Issues {
		st.gap(6)
		st.para(issue.Text, widget.TextBody, toneColor(pal, issue.Tone), issue.Glyph)
	}
	if v.Details.Enabled {
		st.gap(8)
		st.row(stackLineHeight, cell{hwnd: w.lines.Link(v.Details.Text, idRestoreDetails), dip: 120})
	}
	w.linesSt = st
}

// focus puts the keyboard focus on the table.
func (w *restoreDialog) focus() {
	if w.table.hwnd != 0 {
		win32.SetFocus(w.table.hwnd)
	}
}

func (w *restoreDialog) command(id, code uint16) {
	a := w.a
	switch {
	case id == idRestoreDest && code == win32.EN_CHANGE:
		if !w.filling {
			w.choices.Dest = win32.Text(w.destEdit)
			w.startCheck(checkDelayMs)
		}
	case code != win32.BN_CLICKED && code != 0:
	case id == idRestoreStart:
		w.startRestore()
	case id == idRestoreCancel || id == win32.IDCANCEL:
		w.cancelPressed()
	case id == idRestoreBrowse:
		if path, ok, err := win32.PickFolder(w.win.hwnd, view.RestoreTitle, w.choices.Dest); err == nil && ok {
			win32.SetText(w.destEdit, path) // EN_CHANGE checks it
		}
	case id == idRestoreIntoBackupDir:
		win32.SetText(w.destEdit, view.Path(a.backupDir)) // the configuration may use slashes
	case id == idRestoreDetails:
		if w.choices.Plan != nil {
			a.showDetails(w.win.hwnd, view.RestoreDetailsTitle, w.choices.Plan.Details)
		}
	}
}

// startRestore starts the restore workflow with the choices (RW-6b); it
// checks again, shows its plan and asks to start, which ask answers.
func (w *restoreDialog) startRestore() {
	a := w.a
	if w.starting || !win32.IsEnabled(w.start) {
		return
	}
	a.lastDestination = w.choices.Dest
	w.starting, w.planErr, w.lockWait = true, nil, ""
	w.update()
	a.startOperation(opRequest{op: flow.OpRestore, sets: view.Chosen(w.choices.Folders, w.choices.Checked), destination: w.choices.Dest})
}

// cancelPressed handles Cancel, Esc and the close button: it closes
// without writing anything, and ends the workflow when Start began it.
func (w *restoreDialog) cancelPressed() {
	if w.starting {
		w.a.cancelRun()
	}
	w.close()
}

// ask answers the workflow's start question: yes after Start, which was
// the confirmation (RW-6b). The window closes, the credential dialogs
// follow and the progress card on Restore backup takes over (RW-9), as for
// a verification (BK-8).
func (w *restoreDialog) ask(answer func(bool, error)) {
	if !w.starting {
		answer(false, nil)
		return
	}
	w.starting = false
	w.close()
	w.a.runStarted()
	answer(true, nil)
}

// workerDone keeps the window open when the restore ended before it
// started (Cancel, a blocked plan): it shows why in place of the check. It
// reports whether it took care of the end.
func (w *restoreDialog) workerDone() bool {
	a := w.a
	r := a.machine.Current()
	if r == nil || !r.Started.IsZero() {
		w.close()
		return false
	}
	a.machine.Dismiss()
	w.starting = false
	w.planErr = r.Err
	w.update()
	return true
}

// message handles the window's own messages: the check timer, resizing and
// the minimum size.
func (w *restoreDialog) message(msg uint32, wparam, lparam uintptr) (uintptr, bool) {
	switch msg {
	case win32.WM_TIMER:
		if wparam == checkTimerID {
			win32.KillTimer(w.win.hwnd, checkTimerID)
			w.runCheck()
			return 0, true
		}
	case win32.WM_SIZING:
		w.userSized = true
		return 0, false
	case win32.WM_SIZE:
		win32.SetWindowPos(w.win.panel.HWND(), win32.ClientRect(w.win.hwnd))
		if !w.fitting { // else who fits it places the controls too
			w.update() // the lines wrap to the new width
		}
		return 0, true
	case win32.WM_GETMINMAXINFO:
		s := widget.Scale(win32.DpiForWindow(w.win.hwnd))
		r := win32.WindowRectForClient(win32.Rect{Right: s.Px(restoreMinWidth), Bottom: s.Px(restoreMinHeight)}, win32.Style(w.win.hwnd), dialogExStyle, uint32(s))
		win32.MinMaxInfoParam(lparam).MinTrackSize = win32.Point{X: r.Width(), Y: r.Height()}
		return 0, true
	}
	return 0, false
}

// close closes the window.
func (w *restoreDialog) close() {
	a := w.a
	if a.restore != w {
		return
	}
	a.restore = nil
	win32.KillTimer(w.win.hwnd, checkTimerID)
	yubikey.SetParentWindow(uintptr(a.hwnd))
	win32.Enable(a.hwnd, true)
	w.win.destroy()
	a.focusPage()
	a.followConfig()
	a.offerPostponedUpdate()
}
