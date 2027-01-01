package gui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/phsc84/restoresafe/internal/gui/view"

	"github.com/phsc84/safekit/win32"
)

// While a run lasts, its lines are in a file in TEMP and the log file may
// not exist yet (a backup) or hold only earlier runs' lines (a restore):
// Show log reads both, in that order.
func TestReadLogReadsTheLogFileThenTheLiveLines(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path, live := filepath.Join(dir, "2026-12-10_X1PCDB.log"), filepath.Join(dir, "restoresafe-1-2026-12-10_X1PCDB.log")
	if err := os.WriteFile(live, []byte("this run\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if text, err := readLog(path, live); err != nil || text != "this run\n" {
		t.Fatalf("during a backup: %q, %v", text, err)
	}
	if err := os.WriteFile(path, []byte("earlier run\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if text, err := readLog(path, live); err != nil || text != "earlier run\nthis run\n" {
		t.Fatalf("during a restore: %q, %v", text, err)
	}
	if err := os.Remove(live); err != nil {
		t.Fatal(err)
	}
	if text, err := readLog(path, live); err != nil || text != "earlier run\n" {
		t.Fatalf("after the run: %q, %v", text, err)
	}
	if _, err := readLog(filepath.Join(dir, "missing.log"), ""); err == nil {
		t.Fatal("a log that doesn't exist must be reported")
	}
}

// The message names the file once, as Windows writes paths, with the
// reason but without the path Go's error repeats.
func TestCannotOpenNamesThePathOnce(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "2026-12-10_X1PCDB.log")
	_, err := os.ReadFile(path)
	msg := cannotOpen(filepath.ToSlash(path), err)
	if strings.Count(msg, "X1PCDB") != 1 || !strings.Contains(msg, path) || strings.Contains(msg, "/") {
		t.Fatalf("message %q", msg)
	}
}

// BK-5: the checkbox of the log window shows only warnings and errors while
// it is on.
func TestLogCheckboxFilters(t *testing.T) {
	_, win := testTheme(t)
	box, err := win32.CreateWindow(0, "BUTTON", "", win32.WS_CHILD|win32.BS_AUTOCHECKBOX, 0, 0, 10, 10, win, idViewerWarnings)
	if err != nil {
		t.Fatal(err)
	}
	var got []view.LogFilter
	d := &detailsDialog{hwnd: win, onlyWarnings: box, refilter: func(_ win32.HWND, f view.LogFilter) { got = append(got, f) }}
	for _, on := range []bool{true, false} {
		win32.SetChecked(box, on)
		d.message(win, win32.WM_COMMAND, idViewerWarnings, uintptr(box))
	}
	if len(got) != 2 || got[0] != view.LogWarnings || got[1] != view.LogAll {
		t.Errorf("filters %v", got)
	}
}
