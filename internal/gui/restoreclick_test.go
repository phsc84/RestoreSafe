package gui

import (
	"testing"
	"time"
	"unsafe"

	"github.com/phsc84/restoresafe/internal/format/naming"
	"github.com/phsc84/restoresafe/internal/gui/view"

	"github.com/phsc84/safekit/guitest"
	"github.com/phsc84/safekit/win32"

	"golang.org/x/sys/windows"
)

// BK-4: a click anywhere on a run's header selects the run, whether the runs
// are collapsed or expanded and whatever was clicked before. The arrow on the
// header still collapses and expands it.
func TestClickOnRunHeaderSelectsIt(t *testing.T) {
	guitest.Thread(t)
	theme, win := testTheme(t)
	win32.SetWindowPos(win, win32.Rect{Right: 900, Bottom: 900})
	b, err := newRestorePage(&app{theme: theme, hwnd: win, page: view.PageRestore})
	if err != nil {
		t.Fatal(err)
	}
	win32.SetWindowPos(b.panel.HWND(), win32.Rect{Right: 900, Bottom: 900})
	b.update()
	win32.SetWindowPos(b.list, win32.Rect{Right: 880, Bottom: 850})
	win32.ShowWindow(win, win32.SW_SHOWNOACTIVATE)
	runs := []naming.BackupID{"AAA111", "BBB222", "CCC333", "DDD444"}
	for i, id := range runs {
		b.view.Groups = append(b.view.Groups, view.RunGroup{RunID: id, Header: "Yesterday, 16:46 - 2 folders", LogPath: "run.log", Expanded: i%2 == 0,
			Rows: []view.BackupRow{{Set: string(id) + "a", Folder: "Docs"}, {Set: string(id) + "b", Folder: "Music"}}})
	}
	// Unfinished backups, which belong to no run (SF-100, SF-102).
	for _, set := range []string{"first", "second"} {
		b.view.Groups = append(b.view.Groups, view.RunGroup{Header: "Unfinished backup of Docs from 2026-12-30", Expanded: true, Rows: []view.BackupRow{{Set: set, Folder: "Docs"}}})
	}
	b.fillList()

	peek := windows.NewLazySystemDLL("user32.dll").NewProc("PeekMessageW")
	settle := func() {
		var m win32.Msg
		for range 2000 {
			if r, _, _ := peek.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0, 1); r == 0 {
				return
			}
			switch m.Message { // what the main window does with them
			case msgListFocus:
				b.focusChanged()
			default:
				win32.TranslateAndDispatch(&m)
			}
		}
	}
	click := func(x, y int32) {
		at := uintptr(uint32(y)<<16 | uint32(x))
		for _, msg := range []uint32{win32.WM_MOUSEMOVE, win32.WM_LBUTTONDOWN, win32.WM_LBUTTONUP} {
			if err := win32.PostMessage(b.list, msg, 0, at); err != nil {
				t.Fatal(err)
			}
		}
		for end := time.Now().Add(20 * time.Millisecond); time.Now().Before(end); time.Sleep(time.Millisecond) {
			settle()
		}
	}
	header := func(g int, x int32) {
		t.Helper()
		r := win32.ListGroupHeaderRect(b.list, int32(g))
		click(x, (r.Top+r.Bottom)/2)
		if b.selRun != runs[g] || b.selSet != "" {
			t.Errorf("header %d at %d: selected %q %q, want %q", g, x, b.selRun, b.selSet, runs[g])
		}
		if got := win32.ListFocusedGroup(b.list); got != int32(g) {
			t.Errorf("header %d at %d: the arrow keys go on from group %d", g, x, got)
		}
	}
	settle()
	for _, g := range []int{0, 1, 2, 3, 2, 1, 0, 0} {
		header(g, 60)
		header(g, 400)
	}
	for _, g := range []int{0, 1, 3} { // after a row, which selects its run
		row := win32.ListSubItemRect(b.list, 4, 0) // Docs of the third run
		click(60, (row.Top+row.Bottom)/2)
		if b.selRun != runs[2] {
			t.Errorf("a row selected %q, want %q", b.selRun, runs[2])
		}
		header(g, 60)
	}
	// Every selection shows on its header alone, never on a row.
	onlyHeader := func(what string, want int) {
		t.Helper()
		for g := range b.view.Groups {
			if got := b.groupSelected(g); got != (g == want) {
				t.Errorf("%s: header %d painted selected: %v", what, g, got)
			}
		}
		for i := range win32.ListItemCount(b.list) {
			if win32.ListIsSelected(b.list, i) {
				t.Errorf("%s: row %d is highlighted", what, i)
			}
		}
	}
	unfinished := func(what string, g int, want string) {
		t.Helper()
		if b.selRun != "" || b.selSet != want || b.bar.DeleteSet != want || !b.bar.Delete.Enabled {
			t.Errorf("%s: selected %q %q, bar %+v; want %q", what, b.selRun, b.selSet, b.bar, want)
		}
		onlyHeader(what, g)
	}
	onlyHeader("a run", 3)
	for i, set := range []string{"first", "second"} {
		r := win32.ListGroupHeaderRect(b.list, int32(4+i))
		click(60, (r.Top+r.Bottom)/2)
		unfinished("the header of "+set, 4+i, set)
		header(0, 60)
		row := win32.ListSubItemRect(b.list, 8+i, 0)
		click(60, (row.Top+row.Bottom)/2)
		unfinished("the row of "+set, 4+i, set)
	}
	b.listSig = "" // rebuilt after the backup directory was read again
	b.fillList()
	settle()
	unfinished("after a rebuild", 5, "second")
	header(0, 60)
	was, toggled := win32.ListGroupCollapsed(b.list, 1), 0
	for x := int32(4); x < 870; x += 8 {
		header(1, x)
		if now := win32.ListGroupCollapsed(b.list, 1); now != was {
			was = now
			toggled++
		}
	}
	if toggled == 0 {
		t.Error("a click on the arrow neither collapses nor expands the run")
	}
}
