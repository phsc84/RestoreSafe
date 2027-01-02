package gui

import (
	"testing"
	"time"

	"github.com/phsc84/restoresafe/internal/format/naming"
	"github.com/phsc84/restoresafe/internal/gui/view"
	"github.com/phsc84/restoresafe/internal/workflow/interact"

	"github.com/phsc84/safekit/win32"
)

var splitFolders = []string{"Docs", "Pictures", "Music", "Videos", "Projects"}

// testPlanWindow shows the Create backup window with a plan, as splitFolders.
func testPlanWindow(t *testing.T) *planDialog {
	t.Helper()
	theme, win := testTheme(t)
	a := &app{theme: theme, hwnd: win}
	a.openPlanDialog()
	p := a.plan
	if p == nil {
		t.Fatal("no window")
	}
	t.Cleanup(p.win.destroy)
	plan := interact.BackupPlan{BackupDir: "D:/Backups", FreeBytes: 1 << 40}
	for _, n := range splitFolders {
		plan.Folders = append(plan.Folders, interact.FolderPlan{Name: n, Path: "C:/" + n, BaseCreated: time.Now()})
	}
	p.setPlan(plan)
	return p
}

// testRestoreWindow shows the Restore backup window with splitFolders.
func testRestoreWindow(t *testing.T) *restoreDialog {
	t.Helper()
	theme, owner := testTheme(t)
	win, err := newDialogWindow(theme, owner, restoreClass, view.RestoreTitle)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(win.destroy)
	w := &restoreDialog{a: &app{theme: theme, hwnd: owner}, win: win, choices: view.RestoreChoices{Dest: `C:\Restore`, Checked: map[naming.BackupEntry]bool{}}}
	for _, n := range splitFolders {
		set := naming.BackupEntry{DirectoryName: n}
		w.choices.Folders = append(w.choices.Folders, view.FolderChoice{Folder: n, Set: set, Enabled: true})
		w.choices.Checked[set] = true
	}
	w.listHeight = tableHeight{theme: theme, rows: func(n int) int32 { return w.table.heightOf(n) }, count: func() int { return len(splitFolders) }}
	win.onMessage = w.message
	win.resize(restoreWidth, restoreHeight, true)
	w.build()
	win32.ShowWindow(win.hwnd, win32.SW_SHOWNOACTIVATE)
	return w
}

// BP-1, BK-7a, RW-5: the dialog grows and shrinks with its table. When its edge moves, every control has its place
// already; otherwise the user sees the controls follow the edge one by one, as flicker.
func TestSplitterPlacesTheControlsBeforeTheEdge(t *testing.T) {
	check := func(t *testing.T, win *dialogWindow, split win32.HWND, controls map[string]win32.HWND) {
		places := func() map[string]win32.Rect {
			m := map[string]win32.Rect{}
			for name, h := range controls {
				m[name] = win32.WindowRect(h)
			}
			return m
		}
		var atEdge map[string]win32.Rect
		win32.Subclass(win.hwnd, func(_ win32.HWND, msg uint32, _, _ uintptr, def func() uintptr) uintptr {
			if msg == win32.WM_SIZE {
				atEdge = places()
			}
			return def()
		})
		margin := win32.WindowRect(win.hwnd).Bottom - win32.WindowRect(controls["cancel"]).Bottom
		drag := func(msg uint32, y int32) { win32.SendMessage(split, msg, 1, uintptr(uint16(y))<<16) }
		drag(win32.WM_LBUTTONDOWN, 4)
		for _, by := range []int32{40, 20, -30, -10, 25} {
			before, old := win32.ClientRect(win.hwnd).Height(), places()
			atEdge = nil
			drag(win32.WM_MOUSEMOVE, 4+by)
			if got := win32.ClientRect(win.hwnd).Height() - before; got != by {
				t.Errorf("by %d the window changed by %d", by, got)
			}
			if panel := win32.ClientRect(win.panel.HWND()); panel != win32.ClientRect(win.hwnd) {
				t.Errorf("by %d the page is %v in a window of %v", by, panel, win32.ClientRect(win.hwnd))
			}
			for name, r := range places() {
				if atEdge[name] != r {
					t.Errorf("by %d: when the edge moved, %s was at %v, in the end at %v", by, name, atEdge[name], r)
				}
				if name != "table" && r.Top-old[name].Top != by {
					t.Errorf("by %d: %s moved by %d", by, name, r.Top-old[name].Top)
				}
			}
			if got := win32.WindowRect(win.hwnd).Bottom - win32.WindowRect(controls["cancel"]).Bottom; got != margin {
				t.Errorf("by %d: %d below Cancel, want %d", by, got, margin)
			}
		}
		drag(win32.WM_LBUTTONUP, 4)
	}
	t.Run("plan", func(t *testing.T) {
		p := testPlanWindow(t)
		check(t, p.win, p.table.split.HWND(), map[string]win32.HWND{"cancel": p.right[len(p.right)-1], "table": p.table.hwnd, "splitter": p.table.split.HWND()})
	})
	t.Run("restore", func(t *testing.T) {
		w := testRestoreWindow(t)
		check(t, w.win, w.split.HWND(), map[string]win32.HWND{"cancel": w.cancel, "start": w.start, "table": w.table.hwnd, "splitter": w.split.HWND(), "lines": w.lines.HWND()})
	})
}

// RW-5: once the user has sized the Restore backup window, it keeps its size, and the table takes what there is.
func TestSplitterOfARestoreWindowTheUserSized(t *testing.T) {
	w := testRestoreWindow(t)
	w.userSized = true
	size := win32.WindowRect(w.win.hwnd)
	cancel := win32.WindowRect(w.cancel)
	table := win32.WindowRect(w.table.hwnd).Height()
	drag := func(msg uint32, y int32) { win32.SendMessage(w.split.HWND(), msg, 1, uintptr(uint16(y))<<16) }
	drag(win32.WM_LBUTTONDOWN, 4)
	drag(win32.WM_MOUSEMOVE, 4-20)
	drag(win32.WM_LBUTTONUP, 4)
	if win32.WindowRect(w.win.hwnd) != size || win32.WindowRect(w.cancel) != cancel {
		t.Error("the window or Cancel moved with the splitter")
	}
	if got := win32.WindowRect(w.table.hwnd).Height(); got != table-20 {
		t.Errorf("the table is %d high, want %d", got, table-20)
	}
}
