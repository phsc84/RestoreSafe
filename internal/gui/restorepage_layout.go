package gui

import (
	"github.com/phsc84/safekit/widget"
	"github.com/phsc84/safekit/win32"
)

// headHeight returns the height in pixels of the title, the run card and
// the lines above the list, with their gaps, at a content width.
func (b *restorePage) headHeight(width int32) int32 {
	s := b.a.theme.Scale
	h := s.Px(pageTitleHeight) + s.Px(8)
	if b.run.mode != runHidden {
		h += b.run.height(width) + s.Px(widget.CardGap)
	}
	if win32.IsWindowVisible(b.lines.panel.HWND()) {
		h += b.lines.height() + s.Px(widget.CardGap)
	}
	return h
}

// layout places the page's controls. The list fills the page above its
// action bar; the page scrolls when it leaves the list less than
// minListHeight.
func (b *restorePage) layout() {
	t := b.a.theme
	s := t.Scale
	width := contentWidth(t, b.panel.HWND())
	bar := s.Px(actionBarHeight)
	fixed := b.headHeight(width) + bar
	listH := max(viewHeight(t, b.panel.HWND())-fixed, s.Px(minListHeight))
	area := scrollArea(t, b.panel, fixed+listH)
	top := widget.NewArea(s, area.Top(pageTitleHeight))
	f := top.Right(filterWidth)
	f.Bottom = f.Top + s.Px(filterDropHeight)
	// The height is that of the open list; Windows shrinks the closed box again
	// each time it is placed, and what lies below it is painted anew. Every
	// progress report comes here, and the run card's link flickered.
	if f != b.filterAt {
		win32.SetWindowPos(b.filter, f)
		b.filterAt = f
	}
	top.Right(12)
	win32.SetWindowPos(b.title, top.Rest())
	area.Top(8)
	if b.run.mode != runHidden {
		b.run.place(area.TopPx(b.run.height(width)))
		area.Top(widget.CardGap)
	}

	if win32.IsWindowVisible(b.lines.panel.HWND()) {
		b.lines.place(area.TopPx(b.lines.height()))
		area.Top(widget.CardGap)
	}

	// The list and its action bar.
	bottom := area.Rest()
	y := bottom.Top
	win32.SetWindowPos(b.list, win32.Rect{Left: bottom.Left, Top: y, Right: bottom.Right, Bottom: y + listH})
	y += listH
	barArea := widget.NewArea(s, win32.Rect{Left: bottom.Left, Top: y, Right: bottom.Right, Bottom: y + bar})
	barArea.Inset(0, 4, 0, 4)
	win32.SetWindowPos(b.del, barArea.RightPx(buttonWidth(t, b.del)))
	barArea.Right(8)
	win32.SetWindowPos(b.verify, barArea.RightPx(buttonWidth(t, b.verify)))
	barArea.Right(8)
	win32.SetWindowPos(b.restore, barArea.RightPx(buttonWidth(t, b.restore)))
	barArea.Right(12)
	win32.SetWindowPos(b.barText, barArea.Rest())
}
