package archive

import (
	"archive/tar"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/phsc84/restoresafe/internal/format/manifest"
	"github.com/phsc84/restoresafe/internal/fsx"
	"github.com/phsc84/restoresafe/internal/problem"
	"golang.org/x/sys/windows"
)

// copyBufferSize is the size of the reads from source files and the writes of
// restored files. Restoring to an SMB share is more than twice as fast with
// 1 MB writes than with the 32 KB of io.Copy; reads are served by the Windows
// read-ahead either way.
const copyBufferSize = 1 << 20

// sourceReader records read errors so they can be told apart from errors
// writing the backup.
type sourceReader struct {
	r   io.Reader
	err error
}

func (s *sourceReader) Read(p []byte) (int, error) {
	n, err := s.r.Read(p)
	if err != nil && err != io.EOF {
		s.err = err
	}
	return n, err
}

// Test hooks, nil outside tests: testHookOpen runs before a source file is
// opened, testHookCopy after its size was read and before it is copied, so
// that a test can delete, shrink, or grow the file at that moment.
var testHookOpen, testHookCopy func(path string)

// writeFile copies one file into the TAR stream and returns its manifest
// entry. The file must keep its size while it is copied. Problems reading the
// file are returned as *unreadableError; when the TAR header was already
// written, the entry is completed with zeros so the stream stays valid, and
// the caller marks it void.
func (b *tarBuilder) writeFile(path, rel string) (manifest.Entry, error) {
	if testHookOpen != nil {
		testHookOpen(path)
	}
	f, err := openSource(path)
	if err != nil {
		return manifest.Entry{}, newUnreadable(path, err, false)
	}
	defer f.Close()

	meta, err := basicInfoFromHandle(windows.Handle(f.Fd()))
	if err != nil {
		return manifest.Entry{}, newUnreadable(path, err, false)
	}
	fi, err := f.Stat()
	if err != nil {
		return manifest.Entry{}, newUnreadable(path, err, false)
	}
	size := fi.Size()
	if testHookCopy != nil {
		testHookCopy(path)
	}

	// Flush the padding of the previous entry so the counter points exactly
	// at this entry's header.
	if err := b.tw.Flush(); err != nil {
		return manifest.Entry{}, problem.Errorf("The backup can't be written: %w.", err)
	}
	offset := b.written.Load()
	hdr := &tar.Header{Name: rel, Size: size, Mode: 0o600, Typeflag: tar.TypeReg, Format: tar.FormatPAX}
	if err := b.tw.WriteHeader(hdr); err != nil {
		return manifest.Entry{}, problem.Errorf("%s can't be written to the backup: %w.", problem.Path(path), err)
	}

	hasher := sha256.New()
	src := &sourceReader{r: &fsx.CountingReader{R: f, Total: b.opts.Progress}}
	copied, err := io.CopyBuffer(io.MultiWriter(b.tw, hasher), io.LimitReader(src, size), b.buf)
	if err == nil && copied < size {
		err = io.EOF
	}
	if err != nil {
		readFailed := src.err != nil || errors.Is(err, io.EOF)
		if !readFailed {
			return manifest.Entry{}, problem.Errorf("%s can't be written to the backup: %w.", problem.Path(path), err)
		}
		if _, padErr := io.CopyN(b.tw, zeroReader{}, size-copied); padErr != nil {
			return manifest.Entry{}, problem.Errorf("The backup can't be written: %w.", padErr)
		}
		cause := src.err
		if cause == nil {
			cause = fmt.Errorf("it became smaller while it was backed up (%d of %d bytes)", copied, size)
		}
		return manifest.Entry{}, newUnreadable(path, cause, true)
	}
	var probe [1]byte
	if n, _ := f.Read(probe[:]); n > 0 {
		return manifest.Entry{}, newUnreadable(path, errors.New("it grew while it was backed up"), true)
	}
	// A program that rewrites the file in place while it is copied leaves a
	// mixture of old and new content of the same size (core spec 6.5).
	if err := checkUnchangedWhileCopied(f, size, meta); err != nil {
		return manifest.Entry{}, newUnreadable(path, err, true)
	}

	return manifest.Entry{
		Path:         rel,
		Type:         manifest.TypeFile,
		Size:         size,
		ModTime:      meta.ModTime,
		ChangeTime:   meta.ChangeTime,
		CreationTime: meta.CreationTime,
		Attributes:   meta.Attributes,
		Hash:         hex.EncodeToString(hasher.Sum(nil)),
		Origin:       b.origin,
		Offset:       &offset,
	}, nil
}

// errChangedWhileCopied is why a file that changed during its copy isn't
// backed up.
var errChangedWhileCopied = errors.New("it changed while it was backed up")

// checkUnchangedWhileCopied reads the size, the last-write time and the
// change time of the open file f again and compares them with size and
// before, read before the first byte was copied.
func checkUnchangedWhileCopied(f *os.File, size int64, before basicInfo) error {
	after, err := basicInfoFromHandle(windows.Handle(f.Fd()))
	if err != nil {
		return err
	}
	fi, err := f.Stat()
	if err != nil {
		return err
	}
	if fi.Size() != size || after.ModTime != before.ModTime || after.ChangeTime != before.ChangeTime {
		return errChangedWhileCopied
	}
	return nil
}

type zeroReader struct{}

func (zeroReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 0
	}
	return len(p), nil
}
