package gui

import (
	"github.com/phsc84/restoresafe/internal/gui/flow"
	"github.com/phsc84/restoresafe/internal/gui/view"
	"github.com/phsc84/restoresafe/internal/gui/widget"
	"github.com/phsc84/restoresafe/internal/gui/win32"

	"golang.org/x/sys/windows"
)

// message handles the messages of the main window.
func (a *app) message(hwnd win32.HWND, msg uint32, wparam, lparam uintptr) uintptr {
	if a.taskbarCreated != 0 && msg == a.taskbarCreated {
		a.taskbar.Release()
		a.taskbar, _ = win32.NewTaskbar(hwnd) //nolint:errcheck // the taskbar shows no progress then
		a.updateTaskbar()
		return 0
	}
	if a.ownMessage(msg, wparam) {
		return 0
	}
	if result, ok := a.closeMessage(hwnd, msg, wparam); ok {
		return result
	}
	switch msg {
	case win32.WM_GETMINMAXINFO:
		s := widget.Scale(win32.DpiForWindow(hwnd))
		minRect := win32.WindowRectForClient(win32.Rect{Right: s.Px(widget.WindowMinWidth), Bottom: s.Px(widget.WindowMinHeight)}, windowStyle, windowExStyle, uint32(s))
		win32.MinMaxInfoParam(lparam).MinTrackSize = win32.Point{X: minRect.Width(), Y: minRect.Height()}
		return 0
	case win32.WM_SIZE:
		a.layout()
		return 0
	case win32.WM_DPICHANGED:
		a.dpi = uint32(win32.HiWord(wparam))
		a.createFonts() //nolint:errcheck // keeps the previous font on failure
		a.restyle()
		win32.SetWindowPos(hwnd, *win32.RectParam(lparam))
		a.layout()
		return 0
	case win32.WM_SETTINGCHANGE, win32.WM_SYSCOLORCHANGE:
		a.paletteChanged()
		return win32.DefWindowProc(hwnd, msg, wparam, lparam)
	case win32.WM_ACTIVATEAPP:
		if wparam != 0 {
			a.returned()
		}
		return 0
	case win32.WM_COMMAND:
		if a.enterInList(wparam) {
			return 0
		}
	case win32.WM_DEVICECHANGE:
		if wparam == win32.DBT_DEVNODES_CHANGED {
			a.deviceChanged()
		}
		return 1
	case win32.WM_TIMER:
		if wparam == yubiKeyTimerID {
			a.devicesSettled()
			return 0
		}
	}
	return win32.DefWindowProc(hwnd, msg, wparam, lparam)
}

// closeMessage handles the messages about the end of the window and of the
// Windows session, and reports whether msg is one.
func (a *app) closeMessage(hwnd win32.HWND, msg uint32, wparam uintptr) (result uintptr, ok bool) {
	switch msg {
	case win32.WM_CLOSE:
		a.onClose()
	case win32.WM_QUERYENDSESSION:
		if a.onQueryEndSession() {
			return 1, true
		}
	case win32.WM_ENDSESSION:
		if wparam != 0 {
			a.onEndSession()
		}
	case win32.WM_DESTROY:
		for _, f := range []windows.Handle{a.font, a.monoFont} {
			win32.DeleteObject(f)
		}
		a.theme.Fonts.Close()
		a.taskbar.Release()
		delete(handlers, hwnd)
		win32.PostQuitMessage(0)
	default:
		return 0, false
	}
	return 0, true
}

// ownMessage handles the messages RestoreSafe posts to its main window, most
// of them from its workers, and reports whether msg is one.
func (a *app) ownMessage(msg uint32, wparam uintptr) bool {
	switch msg {
	case msgSnapshot:
		a.snapshotDone()
	case msgBridge:
		a.bridgeNote(wparam)
	case msgRunLog:
		a.shell.restore.showRunLog(int(int32(wparam)))
	case msgListFocus:
		a.shell.restore.focusChanged()
	case msgWorkerDone:
		a.onWorkerDone()
	case msgReloaded:
		a.reloadDone()
	case msgAskUpdate:
		a.askConfigUpdate()
	case msgConfigStat:
		a.configStatDone()
	case msgYubiKeyDiagnosed:
		a.yubiKeyDiagnosed()
	case msgYubiKeyTested:
		a.yubiKeyTested()
	case msgDestChecked:
		a.mu.Lock()
		c := a.pendingDest
		a.pendingDest = nil
		a.mu.Unlock()
		if a.restore != nil {
			a.restore.destChecked(c)
		}
	default:
		return false
	}
	return true
}

// bridgeNote handles a note of the running operation.
func (a *app) bridgeNote(note uintptr) {
	if a.run == nil {
		return
	}
	switch note {
	case flow.NoteQuestion:
		a.run.b.ShowNext()
	case flow.NoteProgress:
		a.onProgress()
	}
}

// enterInList restores the selection when WM_COMMAND is Enter in the list of
// backups (GUI spec BK-4), and reports whether it is.
func (a *app) enterInList(wparam uintptr) bool {
	if win32.LoWord(wparam) != win32.IDOK || a.page != view.PageRestore || win32.Focus() != a.shell.restore.list {
		return false
	}
	if a.shell.restore.bar.Restore.Enabled {
		a.do(view.ActionRestore)
	}
	return true
}
