package plan

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/phsc84/restoresafe/internal/fsx"
)

// A drive has no folder name for the names of the backup files (SF-56).
func TestResolveSourcesRefusesAWholeDrive(t *testing.T) {
	drive := filepath.VolumeName(os.Getenv("SystemRoot")) + `\`
	for _, s := range ResolveSources([]string{drive, os.Getenv("SystemRoot")}, t.TempDir(), "") {
		refused := s.Err != nil && strings.Contains(s.Err.Error(), "whole drive")
		if want := s.Resolved == drive; refused != want {
			t.Errorf("%s: %v", s.Resolved, s.Err)
		}
	}
	for _, path := range []string{`\\server\share`, `\\server\share\`} {
		if checkSourceName(path) == nil {
			t.Errorf("%s was accepted", path)
		}
	}
}

// Paths that differ only in case are one folder, unless Windows says that
// they are two (SF-57).
func TestMarkIdenticalSourceDuplicatesAsksForTheFolder(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
	for _, d := range []string{a, b} {
		if err := os.Mkdir(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		final []string
		skip  bool
	}{{[]string{a, strings.ToUpper(a)}, true}, {[]string{a, b}, false}} {
		key := fsx.NormalizePathKey(a)
		sources := []Source{{Resolved: a, normalizedPath: key}, {Resolved: b, normalizedPath: key}}
		markIdenticalSourceDuplicates(sources, c.final)
		if sources[0].Skip || sources[1].Skip != c.skip {
			t.Errorf("%v: %+v", c.final, sources)
		}
	}
}
