package fsx

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

func TestRenameNoReplaceNeverReplaces(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	from, to := filepath.Join(dir, "Docs (incomplete)"), filepath.Join(dir, "Docs")
	if err := os.MkdirAll(filepath.Join(from, "sub"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(to, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := RenameNoReplace(from, to); !errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		t.Fatalf("renaming onto an existing folder: got %v, want ERROR_ALREADY_EXISTS", err)
	}
	if err := os.Remove(to); err != nil {
		t.Fatal(err)
	}
	if err := RenameNoReplace(from, to); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(to, "sub")); err != nil {
		t.Fatalf("the folder's content didn't move: %v", err)
	}
}

func TestRenameNoReplaceRefusesAPathWindowsDoesntAllow(t *testing.T) {
	t.Parallel()
	if RenameNoReplace("a\x00", "b") == nil || RenameNoReplace("a", "b\x00") == nil {
		t.Fatal("a path with a NUL byte must be refused")
	}
}
