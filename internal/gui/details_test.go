package gui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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
