package gui

import (
	"runtime"
	"testing"

	"github.com/phsc84/restoresafe/internal/gui/view"
	"github.com/phsc84/restoresafe/internal/gui/widget"
	"github.com/phsc84/restoresafe/internal/gui/win32"
)

// testTheme returns a theme at 96 dpi and a hidden window of 400 × 300 px to
// put controls on.
func testTheme(t *testing.T) (*widget.Theme, win32.HWND) {
	t.Helper()
	runtime.LockOSThread()
	t.Cleanup(runtime.UnlockOSThread)
	// COM as Run sets it up: the table sets its accessible name.
	if err := win32.InitCOM(); err != nil {
		t.Fatal(err)
	}
	fonts, err := widget.NewFonts(96)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(fonts.Close)
	win, err := win32.CreateWindow(0, "STATIC", "", win32.WS_POPUP, 0, 0, 400, 300, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { win32.DestroyWindow(win) })
	return &widget.Theme{Palette: widget.Light, Fonts: fonts, Scale: 96}, win
}

// RW-5: a check box the user changes reaches onCheck, one the table sets
// itself doesn't, and a disabled row can't be checked.
func TestTableCheckBoxes(t *testing.T) {
	theme, win := testTheme(t)
	panel, err := widget.NewPanel(theme, win, 0, widget.PanelStyle{Back: theme.Palette.Surface})
	if err != nil {
		t.Fatal(err)
	}
	tb := newTable(theme, panel.HWND(), 0)
	panel.OnNotify = func(hdr *win32.NMHdr) uintptr {
		r, _ := tb.notify(hdr)
		return r
	}
	type change struct {
		row     int
		checked bool
	}
	var got []change
	tb.checkable(func(i int, checked bool) { got = append(got, change{i, checked}) })
	rows := func(docs, pics bool) view.Table {
		return view.Table{Name: "Folder", Columns: []view.Column{{Title: "Folder", Fill: true}}, Rows: []view.TableRow{
			{Cells: []view.TableCell{{Text: "Docs"}}, Checked: docs},
			{Cells: []view.TableCell{{Text: "Pics"}}, Checked: pics},
			{Cells: []view.TableCell{{Text: "Old"}}, Disabled: true},
		}}
	}

	tb.set(rows(true, false))
	tb.set(rows(true, true))
	if len(got) != 0 {
		t.Fatalf("the table's own changes were reported: %v", got)
	}
	if !win32.ListChecked(tb.hwnd, 0) || !win32.ListChecked(tb.hwnd, 1) || win32.ListChecked(tb.hwnd, 2) {
		t.Fatal("the check boxes don't follow the rows")
	}

	win32.ListSetChecked(tb.hwnd, 0, false) // as a click or Space does
	if len(got) != 1 || got[0] != (change{0, false}) {
		t.Fatalf("cleared Docs: %v", got)
	}
	win32.ListSetChecked(tb.hwnd, 2, true)
	if len(got) != 1 || win32.ListChecked(tb.hwnd, 2) {
		t.Fatalf("a disabled row was checked: %v", got)
	}
}
