package gui

import (
	"os"
	"os/exec"
	"runtime"
	"testing"
	"time"
	"unsafe"

	"github.com/phsc84/restoresafe/internal/gui/view"
	"github.com/phsc84/restoresafe/internal/workflow/interact"

	"github.com/phsc84/safekit/guitest"
	"github.com/phsc84/safekit/win32"
	"golang.org/x/sys/windows"
)

var (
	testUser32          = windows.NewLazySystemDLL("user32.dll")
	procCreateStation   = testUser32.NewProc("CreateWindowStationW")
	procSetStation      = testUser32.NewProc("SetProcessWindowStation")
	procCreateDesktop   = testUser32.NewProc("CreateDesktopW")
	procSetDesktop      = testUser32.NewProc("SetThreadDesktop")
	procFindWindow      = testUser32.NewProc("FindWindowW")
	procOpenClipboard   = testUser32.NewProc("OpenClipboard")
	procCloseClipboard  = testUser32.NewProc("CloseClipboard")
	procFormatAvailable = testUser32.NewProc("IsClipboardFormatAvailable")
	procDlgItem         = testUser32.NewProc("GetDlgItem")
)

// ownClipboard gives the test a window station of its own, and with it a
// clipboard of its own: that of the user is never touched. It returns what
// brings another thread there. A thread that had a window can't change its
// desktop, so this works only in a process without other tests, and the test's
// thread ends with the test.
func ownClipboard(t *testing.T) (enter func()) {
	t.Helper()
	const allAccess = 0x10000000 // GENERIC_ALL
	runtime.LockOSThread()
	station, _, err := procCreateStation.Call(0, 0, allAccess, 0)
	if station == 0 {
		t.Fatalf("CreateWindowStation: %v", err)
	}
	if r, _, err := procSetStation.Call(station); r == 0 {
		t.Fatalf("SetProcessWindowStation: %v", err)
	}
	name, err := windows.UTF16PtrFromString("dialogs")
	if err != nil {
		t.Fatal(err)
	}
	desktop, _, err := procCreateDesktop.Call(uintptr(unsafe.Pointer(name)), 0, 0, 0, allAccess, 0)
	if desktop == 0 {
		t.Fatalf("CreateDesktop: %v", err)
	}
	enter = func() {
		runtime.LockOSThread()
		if r, _, err := procSetDesktop.Call(desktop); r == 0 {
			t.Errorf("SetThreadDesktop: %v", err)
		}
	}
	enter()
	return enter
}

// await returns the first window that find finds; what names it.
func await(t *testing.T, what string, find func() uintptr) win32.HWND {
	t.Helper()
	for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if h := find(); h != 0 {
			return win32.HWND(h)
		}
	}
	panic("no " + what) // t.Fatal can't end the test from here, and it would wait forever
}

// titled returns the top-level window with title, 0 for none.
func titled(title string) uintptr {
	name, _ := windows.UTF16PtrFromString(title) //nolint:errcheck // no NUL
	h, _, _ := procFindWindow.Call(0, uintptr(unsafe.Pointer(name)))
	return h
}

// GUI spec 13.3: Continue takes the copied code off the clipboard. When
// another program keeps the clipboard open, a message says that the code is
// still there; otherwise there is none.
func TestRecoveryCodeLeftOnTheClipboard(t *testing.T) {
	const ownProcess = "RESTORESAFE_TEST_OWN_CLIPBOARD"
	if os.Getenv(ownProcess) == "" {
		cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v", "-test.timeout=60s")
		cmd.Env = append(os.Environ(), ownProcess+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("%v\n%s", err, out)
		}
		return
	}
	t.Run("free", func(t *testing.T) { testCopiedCode(t, false) })
	t.Run("in use", func(t *testing.T) { testCopiedCode(t, true) })
}

// testCopiedCode copies the code and goes on, while the clipboard is in use
// or not.
func testCopiedCode(t *testing.T, busy bool) {
	const (
		unicodeText = 13           // CF_UNICODETEXT
		clickButton = 0x0400 + 102 // TDM_CLICK_BUTTON
	)
	hasText := func() bool {
		r, _, _ := procFormatAvailable.Call(unicodeText)
		return r != 0
	}
	enter := ownClipboard(t)
	guitest.Thread(t)
	theme, win := testTheme(t)
	a := &app{hwnd: win, theme: theme}

	copied := make(chan bool, 1)
	done := make(chan struct{})
	go func() { // the user, and the other program
		defer close(done)
		enter()
		// Copy is the control the dialog creates last.
		copyButton := await(t, "recovery code dialog", func() uintptr {
			for _, panel := range win32.ChildWindows(win32.HWND(titled("Your recovery code"))) {
				if h, _, _ := procDlgItem.Call(uintptr(panel), idCredentialCopy); h != 0 {
					return h
				}
			}
			return 0
		})
		panel := win32.Parent(copyButton)
		// As the buttons send it: BM_CLICK needs the active window. A posted one
		// also ends GetMessage, so that the dialog sees that it was closed.
		send := func(id uintptr) { win32.SendMessage(panel, win32.WM_COMMAND, id, 0) }
		goOn := func() {
			if err := win32.PostMessage(panel, win32.WM_COMMAND, idCredentialOK, 0); err != nil {
				t.Error(err)
			}
		}
		send(idCredentialCopy)
		copied <- hasText()
		check, _, _ := procDlgItem.Call(uintptr(panel), idCredentialCheck)
		win32.SetChecked(win32.HWND(check), true)
		if !busy {
			goOn()
			return
		}
		if r, _, err := procOpenClipboard.Call(0); r == 0 {
			t.Errorf("OpenClipboard: %v", err)
		}
		defer procCloseClipboard.Call()
		goOn()
		// The message waits for its button, so the dialog's answer does too.
		message := await(t, "message about the clipboard", func() uintptr { return titled("RestoreSafe") })
		win32.SendMessage(message, clickButton, win32.IDOK, 0)
	}()
	res := a.runCredentialDialog(view.RecoveryCodeDialogOf([]byte("K7QF-9M2D-XW4P"), interact.KeyPlan{}))
	<-done
	if !res.ok {
		t.Error("Continue must go on")
	}
	if !<-copied {
		t.Error("Copy put nothing on the clipboard")
	}
	if left := hasText(); left != busy {
		t.Errorf("the code is on the clipboard: %v, want %v", left, busy)
	}
}
