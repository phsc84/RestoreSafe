package gui

import (
	"testing"
	"time"

	"github.com/phsc84/restoresafe/internal/gui/flow"
	"github.com/phsc84/restoresafe/internal/gui/view"

	"github.com/phsc84/safekit/win32"
)

// OV-9: the window stays covered until the last of the nested changes is
// done, and a second change can be covered again.
func TestAtOnceCoversUntilAllIsDone(t *testing.T) {
	_, win := testTheme(t)
	a := &app{hwnd: win}
	a.atOnce()() // nobody sees the window: no cover, and nothing fails
	win32.ShowWindow(win, win32.SW_SHOWNOACTIVATE)
	for range 2 {
		outer := a.atOnce()
		cover := a.cover
		if cover == nil {
			t.Fatal("no cover")
		}
		a.atOnce()()
		if a.cover != cover {
			t.Fatal("a change within another one took the cover away")
		}
		outer()
		if a.cover != nil {
			t.Fatal("the cover stays")
		}
	}
}

// OV-9: another card is shown at once; a progress report is not covered, as
// it only changes texts.
func TestOnlyAnotherCardIsNewToTheWindow(t *testing.T) {
	a := &app{page: view.PageRestore}
	if a.cardChanged() {
		t.Error("nothing ran, and the card is another one")
	}
	a.machine.Start(flow.OpVerify)
	a.machine.Confirmed(time.Now())
	if !a.cardChanged() {
		t.Error("a verification started, and the card is the same")
	}
	if a.cardChanged() {
		t.Error("the same state counts as another card")
	}
}
