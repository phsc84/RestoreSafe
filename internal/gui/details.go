package gui

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/phsc84/restoresafe/internal/gui/view"
	"github.com/phsc84/restoresafe/internal/problem"
	"github.com/phsc84/restoresafe/internal/workflow/interact"

	"github.com/phsc84/safekit/widget"
	"github.com/phsc84/safekit/win32"
)

// detailsDialog shows a report ("Show details" of a plan or result) in a
// resizable modal window with a Close button.
type detailsDialog struct {
	hwnd, report, close win32.HWND
	open                bool
	// onlyWarnings is the checkbox that filters a log, checkWidth its width;
	// refilter shows the log with a filter. All are unset for a report.
	onlyWarnings win32.HWND
	checkWidth   int32
	refilter     func(re win32.HWND, f view.LogFilter)
	// openButton opens the log file in an editor with openFile; both are
	// nil for a report.
	openButton win32.HWND
	openFile   func()
	// follow is set while the window follows a run.
	follow *logFollow
}

// Control IDs of the log filter and Open in Editor.
const (
	idViewerWarnings = 101 + iota
	idViewerOpen
)

const detailsClass = "RestoreSafeDetails"

// Size of the details dialog, in DIPs.
const (
	detailsWidth  = 640
	detailsHeight = 520
	detailsMargin = 12
	closeWidth    = 96
	// checkBoxSpace is the room of a checkbox's box and the gap to its text.
	checkBoxSpace = 24
)

// showDetails shows the report r modal to owner until the user closes it.
func (a *app) showDetails(owner win32.HWND, title string, r interact.Report) {
	a.showViewer(owner, title, func(re win32.HWND) { win32.SetRichText(re, reportRTF(r, a.fontFace, a.fontPt)) })
}

// showText shows plain text (a log) modal to owner, scrolled to its end.
func (a *app) showText(owner win32.HWND, title, text string) {
	a.showViewer(owner, title, func(re win32.HWND) {
		win32.SendMessage(re, win32.EM_SETTEXTMODE, win32.TM_PLAINTEXT, 0)
		win32.SendMessage(re, win32.EM_EXLIMITTEXT, 0, 64<<20)
		win32.SetFont(re, a.monoFont)
		win32.SetText(re, strings.ReplaceAll(text, "\n", "\r\n"))
		win32.SendMessage(re, win32.WM_VSCROLL, win32.SB_BOTTOM, 0)
	})
}

// showLog shows the log file at path modal to owner, with a filter and
// Open in Editor (GUI spec BK-5, RW-8); when names the run in the title.
func (a *app) showLog(owner win32.HWND, path, when string) {
	a.showLiveLog(owner, path, "", when, nil)
}

// showLiveLog shows the log of a run that may still be going on: the lines
// in the log file at path, which may not exist yet or holds earlier runs'
// lines, followed by this run's lines in live, the file in TEMP they stay
// in until the run ends ("" when it has ended). Open in Editor opens live
// while it exists, since path doesn't have its lines yet. With running, the
// window follows the run while running reports it goes on (GUI spec BR-7).
func (a *app) showLiveLog(owner win32.HWND, path, live, when string, running func() (bool, time.Time)) {
	if path == "" {
		return
	}
	text, err := readLog(path, live)
	if err != nil && running == nil {
		win32.MessageBox(owner, cannotOpen(path, err), "RestoreSafe", win32.MB_OK|win32.MB_ICONERROR)
		return
	}
	editor := path
	if _, err := os.Stat(live); live != "" && err == nil {
		editor = live
	}
	f := &logFollow{path: path, live: live, text: text, running: running, title: view.LogWindowTitle(when, filepath.Base(path)), rtf: func(lines []view.LogLine) string { return logRTF(lines, a.fontPt) }}
	show := func(re win32.HWND, filter view.LogFilter) {
		f.filter = filter
		f.showAll(re)
	}
	a.openViewer(owner, f.title, func(re win32.HWND) { show(re, view.LogAll) }, show, func() { a.open(editor, true) }, f)
}

// logFollow is a log window that follows a run while it goes on (GUI spec
// BR-7): once a second it reads the log again and adds the new lines, and
// its title says how long the run has been going on.
type logFollow struct {
	path, live string
	// text is the log as read last, shown the lines of it that filter
	// keeps.
	text   string
	shown  []view.LogLine
	filter view.LogFilter
	// running reports whether the run goes on, and since when; nil for a
	// log that is complete.
	running func() (bool, time.Time)
	title   string
	rtf     func([]view.LogLine) string
}

// followTimerID is the timer of a log window that follows a run.
const followTimerID = 1

// showAll shows every line of the text with the filter, scrolled to the end.
func (f *logFollow) showAll(re win32.HWND) {
	f.shown = view.LogLinesOf(f.text, f.filter)
	win32.SetRichText(re, f.rtf(f.shown))
	win32.SendMessage(re, win32.WM_VSCROLL, win32.SB_BOTTOM, 0)
}

// tick reads the log again and adds its new lines; it reports false once
// the run has ended, after the window showed the whole log at its end.
func (f *logFollow) tick(hwnd, re win32.HWND) bool {
	going, since := f.running()
	if text, err := readLog(f.path, f.live); err == nil {
		f.text = text
	}
	if !going {
		win32.SetText(hwnd, f.title)
		f.showAll(re)
		return false
	}
	all, added, rebuilt := view.LogUpdate(f.shown, f.text, f.filter)
	switch {
	case rebuilt:
		f.showAll(re)
	case len(added) > 0:
		win32.AppendRichText(re, f.rtf(added))
		f.shown = all
	}
	win32.SetText(hwnd, view.LogRunningTitle(f.title, time.Since(since)))
	return true
}

// readLog returns the lines of the log file at path followed by those in
// live; a file that doesn't exist (yet, or any more) adds nothing. The
// error is the first one, when neither file could be read.
func readLog(path, live string) (string, error) {
	var b strings.Builder
	var first error
	read := false
	for _, p := range []string{path, live} {
		if p == "" {
			continue
		}
		data, err := os.ReadFile(p)
		if err != nil {
			if first == nil {
				first = err
			}
			continue
		}
		b.Write(data)
		read = true
	}
	if !read {
		return "", first
	}
	return b.String(), nil
}

// cannotOpen words a file that couldn't be opened.
func cannotOpen(path string, err error) string {
	return problem.Format("%s can't be opened: %v.", problem.Path(path), err)
}

// showViewer shows a read-only rich edit that fill fills, modal to owner,
// with a Close button.
func (a *app) showViewer(owner win32.HWND, title string, fill func(re win32.HWND)) {
	a.openViewer(owner, title, fill, nil, nil, nil)
}

// openViewer shows the viewer; refilter, when set, adds the log filter, and
// open the button that opens the file in an editor.
func (a *app) openViewer(owner win32.HWND, title string, fill func(re win32.HWND), refilter func(re win32.HWND, f view.LogFilter), open func(), follow *logFollow) {
	if err := registerClass(win32.WndClassEx{}, detailsClass); err != nil {
		return
	}
	s := widget.Scale(a.dpi)
	const style = win32.WS_POPUP | win32.WS_CAPTION | win32.WS_SYSMENU | win32.WS_THICKFRAME
	const exStyle = win32.WS_EX_DLGMODALFRAME | win32.WS_EX_CONTROLPARENT
	frame := win32.WindowRectForClient(win32.Rect{Right: s.Px(detailsWidth), Bottom: s.Px(detailsHeight)}, style, exStyle, a.dpi)
	ownerRect := win32.WindowRect(owner)
	x := ownerRect.Left + (ownerRect.Width()-frame.Width())/2
	y := ownerRect.Top + (ownerRect.Height()-frame.Height())/3
	hwnd, err := win32.CreateWindow(exStyle, detailsClass, title, style, x, y, frame.Width(), frame.Height(), owner, 0)
	if err != nil {
		return
	}
	d := &detailsDialog{hwnd: hwnd, open: true, refilter: refilter, openFile: open, follow: follow}
	d.report, _ = win32.CreateWindow(0, win32.MSFTEDIT_CLASS, title,
		win32.WS_CHILD|win32.WS_VISIBLE|win32.WS_TABSTOP|win32.WS_VSCROLL|win32.WS_BORDER|win32.ES_MULTILINE|win32.ES_READONLY|win32.ES_AUTOVSCROLL,
		0, 0, 0, 0, hwnd, 0)
	widget.ScrollAtOnce(d.report)
	d.close, _ = win32.CreateWindow(0, "BUTTON", view.ButtonClose, win32.WS_CHILD|win32.WS_VISIBLE|win32.WS_TABSTOP|win32.BS_DEFPUSHBUTTON, 0, 0, 0, 0, hwnd, win32.IDOK)
	win32.SetFont(d.close, a.font)
	if refilter != nil {
		label := view.LogViewerOf().OnlyWarnings
		d.onlyWarnings, _ = win32.CreateWindow(0, "BUTTON", label, win32.WS_CHILD|win32.WS_VISIBLE|win32.WS_TABSTOP|win32.BS_AUTOCHECKBOX, 0, 0, 0, 0, hwnd, idViewerWarnings)
		win32.SetFont(d.onlyWarnings, a.font)
		text, _ := a.theme.Fonts.Measure(label, widget.TextBody)
		d.checkWidth = text + s.Px(checkBoxSpace)
	}
	buttons := []win32.HWND{d.close}
	if open != nil {
		d.openButton, _ = win32.CreateWindow(0, "BUTTON", view.LogViewerOf().Open, win32.WS_CHILD|win32.WS_VISIBLE|win32.WS_TABSTOP, 0, 0, 0, 0, hwnd, idViewerOpen)
		win32.SetFont(d.openButton, a.font)
		buttons = append(buttons, d.openButton)
	}
	for _, h := range buttons {
		widget.StyleButton(a.theme, h, widget.Color(win32.SysColor(win32.COLOR_WINDOW)), false)
	}
	win32.SendMessage(d.report, win32.EM_SETBKGNDCOLOR, 0, uintptr(win32.SysColor(win32.COLOR_WINDOW)))
	win32.SendMessage(d.report, win32.EM_SETZOOM, uintptr(a.dpi), uintptr(win32.DpiForSystem()))
	// Lay out before fill: a rich edit without a size can't scroll to its
	// end, so a log would open at its first line.
	d.layout(s)
	fill(d.report)
	win32.SetAccessibleName(d.report, title)
	addWindow(hwnd, d)
	if follow != nil && follow.running != nil && follow.tick(hwnd, d.report) {
		win32.SetTimer(hwnd, followTimerID, 1000)
	}

	win32.Enable(owner, false)
	win32.ShowWindow(hwnd, win32.SW_SHOWNORMAL)
	win32.SetFocus(d.close)
	var msg win32.Msg
	for d.open {
		more, err := win32.GetMessage(&msg)
		if err != nil || !more {
			win32.PostQuitMessage(int32(msg.WParam))
			break
		}
		if !win32.IsDialogMessage(hwnd, &msg) {
			win32.TranslateAndDispatch(&msg)
		}
	}
	// Re-enable the owner before the dialog disappears, so the activation
	// returns to it.
	win32.Enable(owner, true)
	win32.SetForeground(owner)
	win32.DestroyWindow(hwnd)
	delete(handlers, hwnd)
}

func (d *detailsDialog) layout(s widget.Scale) {
	area := widget.NewArea(s, win32.ClientRect(d.hwnd))
	area.Inset(detailsMargin, detailsMargin, detailsMargin, detailsMargin)
	buttons := widget.NewArea(s, area.Bottom(widget.ButtonHeight))
	win32.SetWindowPos(d.close, buttons.Right(closeWidth))
	if d.openButton != 0 {
		buttons.Right(6)
		win32.SetWindowPos(d.openButton, buttons.Right(int32(1.5*closeWidth)))
	}
	if d.onlyWarnings != 0 {
		r := buttons.Rest()
		r.Right = min(r.Right, r.Left+d.checkWidth)
		win32.SetWindowPos(d.onlyWarnings, r)
	}
	area.Bottom(detailsMargin)
	win32.SetWindowPos(d.report, area.Rest())
}

// message handles the messages of the viewer window.
func (d *detailsDialog) message(hwnd win32.HWND, msg uint32, wparam, lparam uintptr) uintptr {
	switch msg {
	case win32.WM_COMMAND:
		if id := win32.LoWord(wparam); id == win32.IDOK || id == win32.IDCANCEL {
			d.open = false
			return 0
		}
		switch win32.LoWord(wparam) {
		case idViewerWarnings:
			filter := view.LogAll
			if win32.IsChecked(d.onlyWarnings) {
				filter = view.LogWarnings
			}
			d.refilter(d.report, filter)
			return 0
		case idViewerOpen:
			d.openFile()
			return 0
		}
	case win32.WM_CTLCOLORSTATIC:
		if win32.HWND(lparam) == d.onlyWarnings { // else it is gray on the white window
			win32.SetBkModeTransparent(wparam)
			return uintptr(win32.SysColorBrush(win32.COLOR_WINDOW))
		}
	case win32.WM_TIMER:
		if wparam == followTimerID && d.follow != nil && !d.follow.tick(hwnd, d.report) {
			win32.KillTimer(hwnd, followTimerID)
		}
		return 0
	case win32.WM_CLOSE:
		d.open = false
		return 0
	case win32.WM_SIZE:
		d.layout(widget.Scale(win32.DpiForWindow(hwnd)))
		return 0
	}
	return win32.DefWindowProc(hwnd, msg, wparam, lparam)
}
