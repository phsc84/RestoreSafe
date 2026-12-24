package fsx

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"

	"github.com/phsc84/restoresafe/internal/testutil/drive"
)

func TestFlusher(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	f, err := os.Create(filepath.Join(dir, "a"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("content"); err != nil {
		t.Fatal(err)
	}
	flushers := []*Flusher{NewFlusher(dir), {dir: dir}, {dir: dir, together: true}}
	for _, fl := range flushers {
		if err := errors.Join(fl.File(f), fl.Finish()); err != nil {
			t.Errorf("%+v: %v", *fl, err)
		}
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	// What can't be flushed doesn't pass for done.
	for _, fl := range flushers {
		if fl.File(f) == nil {
			t.Errorf("%+v: a closed file was flushed", *fl)
		}
	}
	for _, bad := range []string{filepath.Join(dir, "missing"), "a\x00b"} {
		if (&Flusher{dir: bad, together: true}).Finish() == nil {
			t.Errorf("%q was flushed", bad)
		}
	}
	// A server has what was closed.
	if fl := (&Flusher{dir: filepath.Join(dir, "missing"), onServer: true}); fl.File(f) != nil || fl.Finish() != nil {
		t.Error("a file on a server was flushed from here")
	}
}

func TestFlushedAcceptsADriveWithoutFlushes(t *testing.T) {
	t.Parallel()

	for err, want := range map[error]error{
		nil:                            nil,
		windows.ERROR_INVALID_FUNCTION: nil,
		windows.ERROR_NOT_SUPPORTED:    nil,
		windows.ERROR_NO_SUCH_DEVICE:   windows.ERROR_NO_SUCH_DEVICE,
		windows.ERROR_DISK_FULL:        windows.ERROR_DISK_FULL,
	} {
		if got := flushed(err); got != want {
			t.Errorf("%v: got %v", err, got)
		}
	}
}

func TestOnNetwork(t *testing.T) {
	t.Parallel()

	if root, _ := drive.Map(t, t.TempDir()); onNetwork(t.TempDir()) || onNetwork(root) || onNetwork("a\x00b") {
		t.Error("a folder of this PC counts as a network drive")
	}
	const share = `\\localhost\C$\Windows`
	if _, err := os.Stat(share); err != nil {
		t.Skip("this PC has no share to test with")
	}
	if fl := NewFlusher(share); !fl.onServer {
		t.Error("a share doesn't count as a network drive")
	}
}
