package plan

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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
