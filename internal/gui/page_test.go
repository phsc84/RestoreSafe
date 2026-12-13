package gui

import (
	"testing"

	"github.com/phsc84/restoresafe/internal/gui/widget"
	"github.com/phsc84/restoresafe/internal/gui/win32"
)

// GUI spec 3.3: a page's content keeps its width when the scroll bar comes and goes,
// so that nothing jumps, and the scroll bar never covers it.
func TestScrollAreaKeepsTheContentsWidth(t *testing.T) {
	theme, win := testTheme(t)
	page, err := widget.NewPanel(theme, win, 0, widget.PanelStyle{Back: theme.Palette.Surface})
	if err != nil {
		t.Fatal(err)
	}
	win32.SetWindowPos(page.HWND(), win32.Rect{Right: 400, Bottom: 300})
	view := viewHeight(theme, page.HWND())

	fits := scrollArea(theme, page, view)
	if got := win32.ClientRect(page.HWND()).Width(); got != 400 {
		t.Fatalf("content that just fits: client width %d, want no scroll bar", got)
	}
	scrolls := scrollArea(theme, page, view+1)
	client := win32.ClientRect(page.HWND()).Width()
	if client >= 400 {
		t.Fatal("content a pixel too high: no scroll bar")
	}
	if fits.R.Left != scrolls.R.Left || fits.R.Right != scrolls.R.Right || fits.R.Width() != contentWidth(theme, page.HWND()) {
		t.Fatalf("the content moved: %+v without, %+v with the scroll bar", fits.R, scrolls.R)
	}
	if gap := client - scrolls.R.Right; gap < scrollBarGap {
		t.Fatalf("%d px between the content and the scroll bar, want at least %d", gap, scrollBarGap)
	}

	page.ScrollTo(1)
	if a := scrollArea(theme, page, view+1); a.R.Top != scrolls.R.Top-1 {
		t.Fatalf("scrolled by 1: top %d, was %d", a.R.Top, scrolls.R.Top)
	}
}
