package gui

import (
	"github.com/phsc84/restoresafe/internal/gui/view"
	"github.com/phsc84/restoresafe/internal/gui/widget"
	"github.com/phsc84/restoresafe/internal/gui/win32"
)

// layout places the controls.
func (w *restoreDialog) layout() {
	t := w.win.theme
	s := t.Scale
	p := w.win.panel
	area := widget.NewArea(s, win32.ClientRect(p.HWND()))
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

// fitHeight sizes the window to its content, as the Create backup window does,
// until the user sizes it; at most the height of the screen.
func (w *restoreDialog) fitHeight() {
	if w.userSized {
		return
	}
	s := w.win.theme.Scale
	want, _ := w.listHeights()
	// Margins, Start and Cancel, heading, To, the link, the gaps (layout).
	fixed := s.Px(2*restoreMargin+widget.ButtonHeight+12+restoreHeading+10+widget.ButtonHeight+4+stackLineHeight+12) + s.Px(widget.SplitterHeight)
	h := max(fixed+want+w.linesHeight(), s.Px(restoreMinHeight))
	h = min(h, win32.SystemMetric(win32.SM_CYFULLSCREEN, uint32(s))*9/10)
	cur := win32.ClientRect(w.win.hwnd)
	if cur.Height() == h {
		return
	}
	w.fitting = true
	w.win.resize(cur.Width(), h, false)
	w.fitting = false
}

// splitMoved sets the table's height for the splitter's new top.
func (w *restoreDialog) splitMoved(top int32) {
	w.listHeight.drag(top - w.listTop)
	w.fitHeight() // a window that fits its content grows with the table
	w.layout()
	w.listHeight.reached(win32.WindowRect(w.table.hwnd).Height()) // as far as it got
}
