package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTexts(t *testing.T) {
	dir := t.TempDir()
	write := func(m, name, text string) module {
		d := filepath.Join(dir, m)
		os.MkdirAll(d, 0o755)
		os.WriteFile(filepath.Join(d, name), []byte(text), 0o600)
		return module{Path: m, Version: "v1", Dir: d}
	}
	a := write("a", "LICENSE.md", "text A\r\nmore")
	write("a", "NOTICE", "notice A")
	b, err := texts([]module{a, write("b", "copying", "text B")})
	if s := string(b); err != nil || !strings.Contains(s, "a v1: LICENSE.md\n================\n\ntext A\nmore") ||
		!strings.Contains(s, "notice A") || !strings.Contains(s, "text B") {
		t.Errorf("%s, %v", b, err)
	}
	if _, err := texts([]module{a, write("c", "README", "x")}); err == nil || !strings.Contains(err.Error(), "c has no licence") {
		t.Errorf("without a licence: %v", err)
	}
}

// TestListed: THIRD_PARTY_LICENSES names every module in RestoreSafe.exe and
// no other, and the word list with its licence; the release build uses both
// the list and this command.
func TestListed(t *testing.T) {
	t.Chdir(filepath.Join("..", ".."))
	mods, err := modules()
	if err != nil {
		t.Fatal(err)
	}
	built := map[string]bool{}
	for _, m := range mods {
		built[m.Path] = true
	}
	if !built["golang.org/x/crypto"] {
		t.Fatalf("the modules are incomplete: %v", built)
	}
	read := func(path ...string) string {
		b, err := os.ReadFile(filepath.Join(path...))
		if err != nil {
			t.Fatal(err)
		}
		return strings.ReplaceAll(string(b), "\r\n", "\n")
	}
	list := read("THIRD_PARTY_LICENSES")
	listed := map[string]bool{}
	for line := range strings.Lines(list) {
		if f := strings.Fields(line); len(f) > 1 && strings.Contains(f[0], "/") && !strings.Contains(f[0], ":") && line[0] != ' ' {
			listed[f[0]] = true
		}
	}
	for m := range built {
		if !listed[m] {
			t.Errorf("%s isn't in THIRD_PARTY_LICENSES", m)
		}
	}
	for m := range listed {
		if !built[m] {
			t.Errorf("%s is in THIRD_PARTY_LICENSES, but not in RestoreSafe.exe", m)
		}
	}

	// The licence in the head of the word list, without the comment signs.
	var licence []string
	for line := range strings.Lines(read("internal", "security", "password", "common.txt")) {
		text, comment := strings.CutPrefix(line, "#")
		if !comment {
			break
		}
		if text = strings.TrimSpace(text); text == "MIT License" || licence != nil {
			licence = append(licence, text)
		}
	}
	if s := strings.TrimSpace(strings.Join(licence, "\n")); s == "" || !strings.Contains(list, s) {
		t.Error("the licence of the word list isn't in THIRD_PARTY_LICENSES")
	}

	for _, s := range []string{"THIRD_PARTY_LICENSES", "./tools/licences"} {
		if !strings.Contains(read("scripts", "build-common.ps1"), s) {
			t.Errorf("build-common.ps1 doesn't use %s", s)
		}
	}
	if !strings.Contains(read("scripts", "build-release.ps1"), "New-Licenses") {
		t.Error("build-release.ps1 doesn't add the licences")
	}
}
