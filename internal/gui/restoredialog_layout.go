package gui

import (
	"github.com/phsc84/restoresafe/internal/gui/view"

	"github.com/phsc84/safekit/widget"
	"github.com/phsc84/safekit/win32"
)

// layout places the controls.
func (w *restoreDialog) layout() { w.layoutIn(win32.ClientRect(w.win.panel.HWND())) }

// layoutIn places the controls for a client area r, which the window may
// still have to get.
func (w *restoreDialog) layoutIn(r win32.Rect) {
	t := w.win.theme
	s := t.Scale
	area := widget.NewArea(s, r)
	area.Inset(restoreMargin, restoreMargin, restoreMargin, restoreMargin)

	// Start and Cancel at the bottom right, as in the Create backup window.
	row := widget.NewArea(s, area.Bottom(widget.ButtonHeight))
	win32.SetWindowPos(w.cancel, row.RightPx(buttonWidth(t, w.cancel)))
	row.Right(8)
	win32.SetWindowPos(w.start, row.RightPx(buttonWidth(t, w.start)))
	area.Bottom(12)

	win32.SetWindowPos(w.heading, area.Top(restoreHeading))
	area.Top(10)
	to := widget.NewArea(s, area.Top(widget.ButtonHeight))
	label := to.Left(stackLabelWidth)
	label.Top += (label.Height() - s.Px(stackLineHeight)) / 2
	label.Bottom = label.Top + s.Px(stackLineHeight)
	win32.SetWindowPos(w.toLabel, label)
	win32.SetWindowPos(w.browse, to.Right(browseButton))
	to.Right(8)
	edit := to.Rest()
	edit.Top += (edit.Height() - s.Px(widget.EditHeight)) / 2
	edit.Bottom = edit.Top + s.Px(widget.EditHeight)
	win32.SetWindowPos(w.destEdit, edit)
	area.Top(4)
	link := area.Top(stackLineHeight)
	link.Left += s.Px(stackLabelWidth)
	lw, _ := t.Fonts.Measure(view.RestoreIntoBackupDir, widget.TextSmall)
	link.Right = min(link.Left+lw+s.Px(linkPadding), link.Right)
	win32.SetWindowPos(w.intoBackupDir, link)
	area.Top(12)

	// The table as high as its rows (or as dragged), the splitter, the
	// lines; the table gives way when the lines need the room.
	split := s.Px(widget.SplitterHeight)
	want, least := w.listHeights()
	h := max(min(want, area.Height()-split-w.linesHeight()), least)
	w.listTop = area.R.Top
	w.table.place(area.TopPx(h))
	if w.split != nil {
		win32.SetWindowPos(w.split.HWND(), area.TopPx(split))
	}
	if w.lines != nil {
		win32.SetWindowPos(w.lines.HWND(), area.Rest())
		if w.linesSt != nil {
			w.linesSt.place(0, 0, w.linesSt.width)
		}
	}
}

// listHeights returns the table's height in pixels as its rows (up to
// tableMaxRows) or the splitter want it, and the least it shows.
func (w *restoreDialog) listHeights() (want, least int32) {
	s := w.win.theme.Scale
	return s.Px(w.listHeight.want()), s.Px(w.listHeight.least())
}

// linesHeight returns the height of the lines below the table in pixels.
func (w *restoreDialog) linesHeight() int32 {
	if w.linesSt == nil {
		return 0
	}
	return w.linesSt.height()
}

// fitted returns the client area that fits the content, at most as high as
// the screen; once the user has sized the window, the one it has.
func (w *restoreDialog) fitted() win32.Rect {
	r := win32.ClientRect(w.win.hwnd)
	if w.userSized {
		return r
	}
	s := w.win.theme.Scale
	want, _ := w.listHeights()
	// Margins, Start and Cancel, heading, To, the link, the gaps (layout).
	fixed := s.Px(2*restoreMargin+widget.ButtonHeight+12+restoreHeading+10+widget.ButtonHeight+4+stackLineHeight+12) + s.Px(widget.SplitterHeight)
	h := max(fixed+want+w.linesHeight(), s.Px(restoreMinHeight))
	r.Bottom = r.Top + min(h, win32.SystemMetric(win32.SM_CYFULLSCREEN, uint32(s))*9/10)
	return r
}

// fitHeight sizes the window to its content, as the Create backup window does,
// until the user sizes it.
func (w *restoreDialog) fitHeight() {
	r := w.fitted()
	if r == win32.ClientRect(w.win.hwnd) {
		return
	}
	w.fitting = true
	w.win.resize(r.Width(), r.Height(), false)
	w.fitting = false
}

// splitMoved sets the table's height for the splitter's new top. A window
// that fits its content then grows or shrinks with the table (fitHeight).
func (w *restoreDialog) splitMoved(top int32) {
	w.listHeight.drag(top - w.listTop)
	r := w.fitted()
	win32.SetWindowPos(w.win.panel.HWND(), r)
	w.layoutIn(r)
	w.listHeight.reached(win32.WindowRect(w.table.hwnd).Height()) // as far as it got
}
