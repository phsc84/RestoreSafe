package gui

import (
	"github.com/phsc84/restoresafe/internal/gui/view"

	"github.com/phsc84/safekit/widget"
	"github.com/phsc84/safekit/win32"
)

// Sizes of the plan windows, in DIPs.
const (
	planWidth  = 680
	planMargin = 18
)

// planWindow is the frame the Create backup window (GUI spec 6.1) and the
// Verify window (figure 7.3) share: a dialog sized to its content, with
// the folder table and its splitter, a waiting state with a marquee until
// the workflow sends its plan, buttons at the left and the right of the
// bottom row, and Start as the default button. Each window keeps its own
// content, commands and answer; it builds itself with begin, waiting and
// finish. The window is modal to the main window but runs in the main
// message loop.
type planWindow struct {
	a   *app
	win *dialogWindow
	// table lists the folders, with the splitter that sets its height; it
	// outlives the rebuilds, so the widths the user gives its columns stay.
	table *dialogTable
	// rebuild builds the window anew for its current state.
	rebuild func(place bool)
	// lockWait is the text of the wait for the lock, shown instead of the
	// marquee's "Preparing" until the plan arrives.
	lockWait string

	// The last build: the stack, Start (0 when there is none) and the
	// buttons at the left and the right.
	st          *stack
	start       win32.HWND
	left, right []win32.HWND
}

// newPlanWindow creates a plan window of class, not shown yet.
func (a *app) newPlanWindow(class, title string) (*planWindow, error) {
	win, err := newDialogWindow(a.theme, a.hwnd, class, title)
	if err != nil {
		return nil, err
	}
	w := &planWindow{a: a, win: win}
	w.table = newDialogTable(win.theme, win.panel.HWND(), w.arrange, func() { w.size(false) })
	win.panel.OnNotify = func(hdr *win32.NMHdr) uintptr {
		r, _ := w.table.notify(hdr)
		return r
	}
	return w, nil
}

// show builds the window with build, which command answers the commands
// of and startID is Start of, and shows it modal to the main window, in its
// waiting state.
func (w *planWindow) show(build func(place bool), command func(id uint16), startID uint16) {
	w.rebuild = build
	w.win.onDpi = func(widget.Scale) {
		w.table.restyle()
		build(false)
	}
	w.win.onCommand = command
	w.win.defID = func() uint16 {
		if w.start != 0 && win32.IsEnabled(w.start) {
			return startID
		}
		return 0
	}
	build(true)
	win32.Enable(w.a.hwnd, false)
	win32.ShowWindow(w.win.hwnd, win32.SW_SHOWNORMAL)
	w.focus()
}

// setLockWait shows that the operation waits for the lock.
func (w *planWindow) setLockWait(text string) {
	w.lockWait = text
	w.rebuild(false)
}

// begin clears the window for a build and returns the stack for its
// content; withTable says whether the folder table is part of it.
func (w *planWindow) begin(withTable bool) *stack {
	t := w.win.theme
	w.win.panel.Clear()
	w.start = 0
	st := newStack(t, w.win.panel, t.Scale.Px(planWidth-2*planMargin))
	w.st = st
	w.table.begin(st, withTable)
	return st
}

// waiting adds the waiting state: what the workflow does, over a marquee.
func (w *planWindow) waiting(st *stack) {
	panel := w.win.panel
	text := view.PlanWaitingText(w.lockWait)
	st.para(text, widget.TextBody, w.win.theme.Palette.Text, view.GlyphNone)
	st.gap(8)
	if bar, err := widget.NewProgressBar(panel.HWND()); err == nil {
		panel.Adopt(bar.HWND())
		win32.SetAccessibleName(bar.HWND(), text)
		bar.Set(-1)
		st.row(10, cell{hwnd: bar.HWND(), fill: true})
	}
}

// button creates b; disabled keeps it greyed while the workflow works.
func (w *planWindow) button(b view.Button, id uint16, primary, disabled bool) win32.HWND {
	var h win32.HWND
	if primary {
		h = w.win.panel.PrimaryButton(b.Text, uintptr(id))
	} else {
		h = w.win.panel.Button(b.Text, uintptr(id))
	}
	win32.Enable(h, b.Enabled && !disabled)
	return h
}

func (w *planWindow) link(b view.Button, id uint16) win32.HWND {
	h := w.win.panel.Link(b.Text, uintptr(id))
	win32.Enable(h, b.Enabled)
	return h
}

// finish puts the buttons, left at the left and right at the right of the
// bottom row, and sizes the window; place centers it over the main window.
func (w *planWindow) finish(left, right []win32.HWND, place bool) {
	w.left, w.right = left, right
	w.layout(place)
}

// layout sizes the window to its content, at most the height of the
// screen, and places the controls; place centers it over the main window.
func (w *planWindow) layout(place bool) {
	w.size(place)
	w.arrange()
}

// height returns the height of the client area that fits the content.
func (w *planWindow) height() int32 {
	s := w.win.theme.Scale
	return w.table.fit(3*s.Px(planMargin) + w.st.height() + s.Px(widget.ButtonHeight))
}

// size gives the window the size that fits its content.
func (w *planWindow) size(place bool) {
	w.win.resize(w.win.theme.Scale.Px(planWidth), w.height(), place)
}

// arrange gives the page that size, which the window may still have to get, and
// places the controls on it.
func (w *planWindow) arrange() {
	t := w.win.theme
	s := t.Scale
	st := w.st
	margin := s.Px(planMargin)
	buttonsH := s.Px(widget.ButtonHeight)
	width, h := s.Px(planWidth), w.height()
	win32.SetWindowPos(w.win.panel.HWND(), win32.Rect{Right: width, Bottom: h})
	st.place(margin, margin, st.width)
	row := widget.NewArea(s, win32.Rect{Left: margin, Top: h - margin - buttonsH, Right: width - margin, Bottom: h - margin})
	for i := len(w.right) - 1; i >= 0; i-- {
		win32.SetWindowPos(w.right[i], row.RightPx(buttonWidth(t, w.right[i])))
		row.Right(8)
	}
	x := margin
	for _, b := range w.left {
		bw := buttonWidth(t, b)
		win32.SetWindowPos(b, win32.Rect{Left: x, Top: h - margin - buttonsH, Right: x + bw, Bottom: h - margin})
		x += bw + s.Px(8)
	}
}

// focus puts the focus on Start, or on the window while the workflow works.
func (w *planWindow) focus() {
	if w.start != 0 && win32.IsEnabled(w.start) {
		win32.SetFocus(w.start)
		return
	}
	win32.SetFocus(w.win.hwnd)
}

// destroy closes the window and gives the main window back its input.
func (w *planWindow) destroy() {
	win32.Enable(w.a.hwnd, true)
	w.win.destroy()
	w.a.focusPage()
}
