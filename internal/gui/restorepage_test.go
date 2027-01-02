package gui

import (
	"testing"
	"time"

	"github.com/phsc84/restoresafe/internal/gui/flow"
	"github.com/phsc84/restoresafe/internal/gui/view"
	"github.com/phsc84/restoresafe/internal/workflow/interact"

	"github.com/phsc84/safekit/win32"

	"golang.org/x/sys/windows"
)

// BR-1: a progress report leaves the folder filter where it is. Placing it
// painted what its open list would cover anew, and Show log on the run card
// flickered.
func TestProgressLeavesTheFilterInPlace(t *testing.T) {
	theme, win := testTheme(t)
	a := &app{theme: theme, hwnd: win, page: view.PageRestore}
	b, err := newRestorePage(a)
	if err != nil {
		t.Fatal(err)
	}
	win32.SetWindowPos(b.panel.HWND(), win32.Rect{Right: 900, Bottom: 700})
	a.machine.Start(flow.OpVerify)
	a.machine.Confirmed(time.Now())
	b.update()

	const windowPosChanging = 0x0046 // WM_WINDOWPOSCHANGING
	placed := 0
	win32.Subclass(b.filter, func(_ win32.HWND, msg uint32, _, _ uintptr, def func() uintptr) uintptr {
		if msg == windowPosChanging {
			placed++
		}
		return def()
	})
	for i := range int64(3) {
		a.machine.Progressed(interact.Progress{Phase: interact.PhaseVerifying, Index: 1, Count: 2, Item: "Docs", Done: i << 28, Total: 100 << 30}, time.Now())
		b.update()
	}
	if placed != 0 {
		t.Fatalf("three reports placed the filter %d times", placed)
	}
	win32.SetWindowPos(b.panel.HWND(), win32.Rect{Right: 800, Bottom: 700})
	b.layout()
	if placed == 0 {
		t.Fatal("a narrower window left the filter where it was")
	}
}

// OV-9: a progress report sets the texts of the page again. A label that clears itself in the window before it
// writes, or a button that Windows draws first, was seen as flicker.
func TestProgressDrawsNoControlInTheWindow(t *testing.T) {
	theme, win := testTheme(t)
	win32.ShowWindow(win, win32.SW_SHOWNOACTIVATE)
	a := &app{theme: theme, hwnd: win, page: view.PageRestore}
	b, err := newRestorePage(a)
	if err != nil {
		t.Fatal(err)
	}
	win32.SetWindowPos(win, win32.Rect{Left: 40, Top: 40, Right: 940, Bottom: 740})
	win32.SetWindowPos(b.panel.HWND(), win32.Rect{Right: 900, Bottom: 700})
	a.machine.Start(flow.OpVerify)
	a.machine.Confirmed(time.Now())
	b.update()
	win32.UpdateAll(win)

	const memoryDC = 10 // OBJ_MEMDC
	objectType := windows.NewLazySystemDLL("gdi32.dll").NewProc("GetObjectType")
	labels, inWindow, buttons := 0, 0, 0
	for _, p := range []win32.HWND{b.panel.HWND(), b.run.card.panel.HWND()} {
		win32.Subclass(p, func(_ win32.HWND, msg uint32, wparam, _ uintptr, def func() uintptr) uintptr {
			switch msg {
			case win32.WM_CTLCOLORSTATIC:
				labels++
				if kind, _, _ := objectType.Call(wparam); kind != memoryDC {
					inWindow++
				}
			case win32.WM_CTLCOLORBTN:
				buttons++
			}
			return def()
		})
	}
	for i := range int64(3) {
		a.machine.Progressed(interact.Progress{Phase: interact.PhaseVerifying, Index: 1, Count: 2, Item: "Docs", StepDone: i << 30, StepTotal: 100 << 30}, time.Now())
		b.update()
		win32.UpdateAll(win)
	}
	if labels == 0 || inWindow > 0 || buttons > 0 {
		t.Errorf("three reports drew %d labels, %d of them in the window, and the look of Windows for %d buttons", labels, inWindow, buttons)
	}
}
