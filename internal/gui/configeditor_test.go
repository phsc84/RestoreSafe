package gui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/phsc84/safekit/widget"
	"github.com/phsc84/safekit/win32"
)

const editedConfig = "source_directories:\n  - \"C:/Data\"\nbackup_directory: \"C:/Backups\"\nlog_level: info\n"

// testConfigEditor opens the editor on a file of its own, without its message
// loop.
func testConfigEditor(t *testing.T) (e *configEditor, path string) {
	t.Helper()
	theme, win := testTheme(t)
	if err := win32.LoadRichEdit(); err != nil {
		t.Fatal(err)
	}
	path = filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(editedConfig), 0o600); err != nil {
		t.Fatal(err)
	}
	a := &app{hwnd: win, theme: theme, opts: Options{ConfigPath: path}}
	e, err := a.newConfigEditor(editedConfig)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(e.win.destroy)
	a.editor = e
	return e, path
}

// replace replaces old, which is in the text once, as typing would.
func (e *configEditor) replace(t *testing.T, old, with string) {
	t.Helper()
	at := strings.Index(e.edit.Text(), old)
	if at < 0 {
		t.Fatalf("%q isn't in the text", old)
	}
	win32.SelectRange(e.edit.Field(), at, at+len(old))
	win32.ReplaceSelection(e.edit.Field(), with)
}

// saved presses Save and waits for the worker.
func (e *configEditor) saved(t *testing.T) {
	t.Helper()
	e.command(idEditorSave)
	for end := time.Now().Add(10 * time.Second); e.saving; time.Sleep(5 * time.Millisecond) {
		if e.a.worked(); time.Now().After(end) {
			t.Fatal("the file is still being saved")
		}
	}
}

// ST-12, ST-13: a text that doesn't load isn't saved, and its line is selected; a
// right one is written and closes the window.
func TestConfigEditorSaves(t *testing.T) {
	e, path := testConfigEditor(t)
	if e.message != nil {
		t.Errorf("a message at the start: %q", e.message.Text)
	}
	e.command(idEditorCheck)
	if e.message == nil || !strings.Contains(e.message.Text, "is correct") {
		t.Errorf("Check: %+v", e.message)
	}
	e.replace(t, "info", "loud")
	e.saved(t)
	if e.ended || !strings.Contains(e.message.Text, "'log_level'") || !strings.Contains(e.message.Text, "Nothing was saved.") {
		t.Errorf("a wrong value: ended %t, %+v", e.ended, e.message)
	}
	if from, to := win32.TextRange(e.edit.Field()); editedConfig[:from] != editedConfig[:strings.Index(editedConfig, "log_level")] || to-from != len("log_level: loud") {
		t.Errorf("selected %d–%d, want the line of log_level", from, to)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != editedConfig {
		t.Errorf("the file holds %q, %v", data, err)
	}
	e.replace(t, "loud", "debug")
	e.saved(t)
	if data, err := os.ReadFile(path); err != nil || string(data) != strings.Replace(editedConfig, "info", "debug", 1) || !e.ended || e.thenOpen {
		t.Errorf("a right value: ended %t, the file holds %q, %v", e.ended, data, err)
	}
}

// ST-13: what another program saved meanwhile is not overwritten.
func TestConfigEditorKeepsTheChangesOfOthers(t *testing.T) {
	e, path := testConfigEditor(t)
	const others = editedConfig + "retention_keep: 3\n"
	if err := os.WriteFile(path, []byte(others), 0o600); err != nil {
		t.Fatal(err)
	}
	e.replace(t, "info", "debug")
	e.saved(t)
	if data, err := os.ReadFile(path); err != nil || string(data) != others || e.ended {
		t.Errorf("ended %t, the file holds %q, %v", e.ended, data, err)
	}
	if !strings.Contains(e.message.Text, "Another program") {
		t.Errorf("message %q", e.message.Text)
	}
}

func TestConfigEditorCloses(t *testing.T) {
	for id, open := range map[uint16]bool{idEditorCancel: false, win32.IDCANCEL: false, idEditorOpen: true} {
		e, _ := testConfigEditor(t)
		if e.command(id); !e.ended || e.thenOpen != open {
			t.Errorf("command %d: ended %t, opens another program %t", id, e.ended, e.thenOpen)
		}
	}
	e, _ := testConfigEditor(t)
	if !e.key(win32.VK_ESCAPE) || !e.ended {
		t.Error("Esc doesn't close the window")
	}
	e, _ = testConfigEditor(t)
	e.a.onClose() // Close window on the taskbar button of the main window
	if !e.ended {
		t.Error("closing the main window doesn't close the editor first")
	}
}

// Nothing overlaps or sticks out, with and without a message, small and wide.
func TestConfigEditorLayout(t *testing.T) {
	e, _ := testConfigEditor(t)
	for _, width := range []int32{configEditorMinWidth, 1200} {
		for _, broken := range []bool{false, true} {
			if broken {
				e.failed("", os.ErrPermission)
			} else {
				e.message = nil
			}
			e.win.resize(width, configEditorMinHeight, false)
			area := win32.WindowRect(e.win.panel.HWND())
			if got := area.Width(); got != width {
				t.Errorf("the panel is %d px wide, the window %d", got, width)
			}
			text, message := win32.WindowRect(e.edit.HWND()), win32.WindowRect(e.msgPanel.HWND())
			row := win32.WindowRect(e.save)
			if text.Bottom > message.Top || message.Bottom > row.Top || row.Bottom > area.Bottom || (message.Height() > 0) != broken {
				t.Errorf("%d px, message %t: text %v, message %v, buttons %v", width, broken, text, message, row)
			}
			left := area.Left
			for _, h := range []win32.HWND{e.other, e.check, e.save, e.cancel} {
				r := win32.WindowRect(h)
				if r.Left < left || r.Right > area.Right || r.Width() < buttonWidth(e.win.theme, h) {
					t.Errorf("%d px: the button %q is at %v", width, win32.Text(h), r)
				}
				left = r.Right
			}
			if h := win32.ClientRect(e.edit.Field()).Height(); h < widget.EditHeight {
				t.Errorf("%d px: the text is %d px high", width, h)
			}
		}
	}
}
