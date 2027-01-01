package gui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/phsc84/restoresafe/internal/config"
	"github.com/phsc84/restoresafe/internal/gui/view"

	"github.com/phsc84/safekit/widget"
	"github.com/phsc84/safekit/win32"
)

const editedConfig = "source_directories:\n  - \"C:/Data\"\nbackup_directory: \"C:/Backups\"\nlog_level: info\n"

// testConfigEditor opens the editor on a file of its own, without its message
// loop.
func testConfigEditor(t *testing.T) (e *configEditor, path string) {
	t.Helper()
	return testConfigEditorOf(t, &config.Config{})
}

// testConfigEditorOf is testConfigEditor for a file that was read as cfg.
func testConfigEditorOf(t *testing.T, cfg *config.Config) (e *configEditor, path string) {
	t.Helper()
	theme, win := testTheme(t)
	if err := win32.LoadRichEdit(); err != nil {
		t.Fatal(err)
	}
	path = filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(editedConfig), 0o600); err != nil {
		t.Fatal(err)
	}
	a := &app{hwnd: win, theme: theme, opts: Options{Config: cfg, ConfigPath: path}}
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
	e.waitSaved(t)
}

func (e *configEditor) waitSaved(t *testing.T) {
	t.Helper()
	for end := time.Now().Add(10 * time.Second); e.saving; time.Sleep(5 * time.Millisecond) {
		if e.a.worked(); time.Now().After(end) {
			t.Fatal("the file is still being saved")
		}
	}
}

// ST-12, ST-13: a text that doesn't load isn't saved, and its line is selected; a
// right one is written, and the window stays open.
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
	holds := func(what, want string) {
		t.Helper()
		if data, err := os.ReadFile(path); err != nil || string(data) != want || e.ended || e.edit.Changed() {
			t.Errorf("%s: ended %t, unsaved %t, the file holds %q, %v", what, e.ended, e.edit.Changed(), data, err)
		}
	}
	holds("a right value", strings.Replace(editedConfig, "info", "debug", 1))
	if !strings.HasPrefix(e.message.Text, "Saved.") {
		t.Errorf("message %q", e.message.Text)
	}
	e.saved(t)
	if !strings.Contains(e.message.Text, "nothing to save") {
		t.Errorf("saved without a change: %q", e.message.Text)
	}
	e.replace(t, "debug", "info")
	if e.message != nil {
		t.Errorf("the message stays when the text changes: %q", e.message.Text)
	}
	e.saved(t) // a second time, over what it has saved itself
	holds("saved again", editedConfig)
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
	for name, closeIt := range map[string]func(e *configEditor){
		"Close":            func(e *configEditor) { e.command(idEditorClose) },
		"the close button": func(e *configEditor) { e.command(win32.IDCANCEL) },
		"Esc":              func(e *configEditor) { e.key(win32.VK_ESCAPE) },
		"the main window":  func(e *configEditor) { e.a.onClose() }, // Close window on its taskbar button
	} {
		e, _ := testConfigEditor(t)
		e.ask = func(view.Unsaved) unsavedAnswer { t.Errorf("%s asks without a change", name); return keepEditing }
		if closeIt(e); !e.ended {
			t.Errorf("%s doesn't close the window", name)
		}
	}
}

// ST-14: with changes, the window asks whether to save them.
func TestConfigEditorAsksBeforeItCloses(t *testing.T) {
	right := strings.Replace(editedConfig, "info", "debug", 1)
	for _, c := range []struct {
		name, value string
		answer      unsavedAnswer
		ended       bool
		file        string
	}{
		{"cancel", "debug", keepEditing, false, editedConfig},
		{"don't save", "debug", dontSave, true, editedConfig},
		{"save", "debug", saveFirst, true, right},
		{"save a wrong value", "loud", saveFirst, false, editedConfig},
	} {
		e, path := testConfigEditor(t)
		asked := 0
		e.ask = func(view.Unsaved) unsavedAnswer { asked++; return c.answer }
		e.replace(t, "info", c.value)
		e.command(idEditorClose)
		e.waitSaved(t)
		data, err := os.ReadFile(path)
		if asked != 1 || e.ended != c.ended || string(data) != c.file || err != nil {
			t.Errorf("%s: asked %d times, ended %t, the file holds %q, %v", c.name, asked, e.ended, data, err)
		}
	}
	// Save after a refused close keeps the window open again.
	e, _ := testConfigEditor(t)
	e.ask = func(view.Unsaved) unsavedAnswer { return saveFirst }
	e.replace(t, "info", "loud")
	e.command(idEditorClose)
	e.waitSaved(t)
	e.replace(t, "loud", "debug")
	if e.saved(t); e.ended {
		t.Error("Save closes the window")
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
			if text.Bottom > message.Top || message.Bottom > row.Top || row.Bottom > area.Bottom || message.Height() != e.win.theme.Scale.Px(configEditorMessage) {
				t.Errorf("%d px, message %t: text %v, message %v, buttons %v", width, broken, text, message, row)
			}
			left := area.Left
			for _, h := range []win32.HWND{e.check, e.save, e.close} {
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

// Nothing moves when a message comes, changes or goes; one that is longer than
// its room can be scrolled to its end.
func TestConfigEditorKeepsItsPlaces(t *testing.T) {
	e, _ := testConfigEditor(t)
	const scrolls = 0x00200000 // WS_VSCROLL
	places := func() (all [3]win32.Rect) {
		for i, h := range []win32.HWND{e.edit.Field(), e.msgPanel.HWND(), e.save} {
			all[i] = win32.WindowRect(h)
		}
		return all
	}
	want := places()
	text := strings.Repeat("A message that is much longer than its room. ", 20)
	for _, c := range []struct {
		message *view.EditorMessage
		long    bool
	}{
		{&view.EditorMessage{Text: "One line."}, false},
		{&view.EditorMessage{Text: text, Tone: view.ToneError, Glyph: view.GlyphError}, true},
		{nil, false},
	} {
		e.message = c.message
		e.showMessage()
		if got := places(); got != want {
			t.Errorf("%+v: the text, the message and Save are at %v, before at %v", c.message, got, want)
		}
		if got := win32.Style(e.msgPanel.HWND())&scrolls != 0; got != c.long {
			t.Errorf("%+v: scrolls %t", c.message, got)
		}
		if !c.long {
			continue
		}
		e.msgPanel.ScrollTo(1 << 20)
		room := win32.ClientRect(e.msgPanel.HWND()).Height()
		if end := e.msgStack.height() - e.msgPanel.ScrollOffset(); end != room || e.msgStack.width != win32.ClientRect(e.msgPanel.HWND()).Width() {
			t.Errorf("at the end of the message, it ends at %d of %d", end, room)
		}
	}
}

// ST-17: a file that is out of date has its explanations beside the text, in
// a room that stays when they are gone; other files have none.
func TestConfigEditorHints(t *testing.T) {
	if e, _ := testConfigEditor(t); e.hintPanel != nil {
		t.Error("explanations for a file that is up to date")
	}
	cfg := &config.Config{RetiredKeys: []config.Retired{{Key: "io_diagnostics", Line: 4}}, MissingKeys: []string{
		"split_size_mb", "retention_keep", "differential", "exclude", "on_unreadable_file", "log_level", "reminder_days", "argon2"}}
	e, _ := testConfigEditorOf(t, cfg)
	for _, width := range []int32{configEditorMinWidth + configEditorHints, 1200} {
		e.win.resize(width, configEditorMinHeight, false)
		area, text, hints := win32.WindowRect(e.win.panel.HWND()), win32.WindowRect(e.edit.HWND()), win32.WindowRect(e.hintPanel.HWND())
		if text.Right > hints.Left || hints.Right > area.Right || hints.Bottom > win32.WindowRect(e.msgPanel.HWND()).Top || text.Width() < hints.Width() {
			t.Errorf("%d px: text %v, explanations %v in %v", width, text, hints, area)
		}
	}
	e.hintPanel.ScrollTo(1 << 20)
	room := win32.ClientRect(e.hintPanel.HWND())
	if end := e.hintStack.height() - e.hintPanel.ScrollOffset(); end != room.Height() || e.hintStack.width > room.Width() {
		t.Errorf("at the end, the explanations end at %d, %d wide; the room is %v", end, e.hintStack.width, room)
	}
	before, long := win32.WindowRect(e.edit.HWND()), e.hintStack.height()
	e.a.opts.Config = &config.Config{}
	e.showHints()
	if win32.WindowRect(e.edit.HWND()) != before || e.hintStack.height() >= long || e.hintPanel.ScrollOffset() != 0 {
		t.Errorf("up to date: the text moved, or %d px of explanations at %d", e.hintStack.height(), e.hintPanel.ScrollOffset())
	}
}
