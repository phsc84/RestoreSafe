package fsx

import (
	"errors"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

var procNtFlushBuffersFileEx = windows.NewLazySystemDLL("ntdll.dll").NewProc("NtFlushBuffersFileEx")

// flushDataOnly is FLUSH_FLAGS_FILE_DATA_ONLY: Windows writes the data of
// the file, but neither its metadata nor the cache of the drive.
const flushDataOnly = 1

// Flusher brings files that were written into a folder from the memory of
// this PC to the drive, so that a power cut can't take their content.
type Flusher struct {
	dir string
	// onServer is set on a network drive: a closed file is with the server
	// then, out of reach of a power cut here.
	onServer bool
	// together is set on NTFS and ReFS: File writes only the data, and
	// Finish does the rest once for all files, which takes much less time.
	together bool
}

// NewFlusher returns the Flusher for files below dir, which exists.
func NewFlusher(dir string) *Flusher {
	if onNetwork(dir) {
		return &Flusher{dir: dir, onServer: true}
	}
	name, err := FileSystemName(dir)
	return &Flusher{dir: dir, together: err == nil && (name == "NTFS" || name == "ReFS")}
}

// File flushes f, which is open for writing.
func (fl *Flusher) File(f *os.File) error {
	if fl.onServer {
		return nil
	}
	if fl.together {
		var status windows.IO_STATUS_BLOCK
		if r, _, _ := procNtFlushBuffersFileEx.Call(f.Fd(), flushDataOnly, 0, 0, uintptr(unsafe.Pointer(&status))); uint32(r) == 0 {
			return nil
		}
	}
	return flushed(f.Sync()) // a drive that is gone fails here, with a reason
}

// Finish completes the flushes of all files: it writes the journal of the
// file system and empties the cache of the drive.
func (fl *Flusher) Finish() error {
	if !fl.together {
		return nil
	}
	fail := func(err error) error { return &os.PathError{Op: "flush", Path: fl.dir, Err: err} }
	p, err := windows.UTF16PtrFromString(fl.dir)
	if err != nil {
		return fail(err)
	}
	// The right to write a file into the folder is enough.
	const share = windows.FILE_SHARE_READ | windows.FILE_SHARE_WRITE | windows.FILE_SHARE_DELETE
	h, err := windows.CreateFile(p, windows.FILE_WRITE_DATA|windows.SYNCHRONIZE, share, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return fail(err)
	}
	defer windows.CloseHandle(h) //nolint:errcheck
	if err := flushed(windows.FlushFileBuffers(h)); err != nil {
		return fail(err)
	}
	return nil
}

// flushed returns err, the result of a flush, unless the file system doesn't
// know flushes, as some virtual drives don't.
func flushed(err error) error {
	if errors.Is(err, windows.ERROR_INVALID_FUNCTION) || errors.Is(err, windows.ERROR_NOT_SUPPORTED) {
		return nil
	}
	return err
}

// onNetwork reports whether path, which exists, is on a network drive.
func onNetwork(path string) bool {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return false
	}
	root := make([]uint16, windows.MAX_LONG_PATH)
	if err := windows.GetVolumePathName(p, &root[0], uint32(len(root))); err != nil {
		return false
	}
	return windows.GetDriveType(&root[0]) == windows.DRIVE_REMOTE
}
