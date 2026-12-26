package gui

import (
	"testing"
	"time"

	"github.com/phsc84/restoresafe/internal/gui/flow"
	"github.com/phsc84/restoresafe/internal/gui/view"
	"github.com/phsc84/restoresafe/internal/workflow/interact"

	"github.com/phsc84/safekit/win32"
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
