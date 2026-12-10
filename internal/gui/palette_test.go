package gui

import (
	"runtime"
	"testing"

	"github.com/phsc84/restoresafe/internal/gui/widget"
	"github.com/phsc84/restoresafe/internal/gui/win32"
)

// A badge is drawn on the background the list paints its row with, so it
// shows on a selected row too: white on a row that isn't selected, or
// whose list neither has the focus nor shows its selection always; the face
// color on a selected row of a list that shows it always.
func TestRowBackFollowsTheListsSelection(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pal := widget.Light
	for _, tc := range []struct {
		style uint32
		want  widget.Color
	}{
		{0, pal.Surface},
		{win32.LVS_SHOWSELALWAYS, widget.Color(win32.SysColor(win32.COLOR_BTNFACE))},
	} {
		lv, err := win32.CreateWindow(0, win32.WC_LISTVIEW, "", win32.WS_POPUP|win32.LVS_REPORT|win32.LVS_SINGLESEL|tc.style, 0, 0, 300, 200, 0, 0)
		if err != nil {
			t.Fatal(err)
		}
		win32.ListSetupPlain(lv, false)
		win32.ListInsertColumn(lv, 0, "Type", 100, false)
		win32.ListAddItem(lv, "FULL", 1)
		win32.ListAddItem(lv, "DIFF 1", 2)
		win32.ListSelect(lv, 1)
		if got := rowBack(lv, 0, pal); got != pal.Surface {
			t.Errorf("style 0x%x: a row that isn't selected: 0x%06x", tc.style, got)
		}
		if got := rowBack(lv, 1, pal); got != tc.want {
			t.Errorf("style 0x%x: the selected row without the focus: 0x%06x, want 0x%06x", tc.style, got, tc.want)
		}
		win32.DestroyWindow(lv)
	}
}
