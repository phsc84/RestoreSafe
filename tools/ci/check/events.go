// Package check holds the logic of the CI runner that needs no command to
// run: reading go test -json events, coverage floors, the deadcode filter,
// fuzz target lists, GitHub annotations, job groups and the summary (SPEC-ci
// section 3.1).
package check

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
)

// Event is one event of go test -json (and of the build output go test
// reports with it).
type Event struct {
	Action      string
	Package     string
	Test        string
	Output      string
	OutputType  string
	ImportPath  string // of build-output and build-fail events
	FailedBuild string // of a package's fail event when its build failed
}

// Failure is a failed test, a package that failed outside its tests, or a
// package whose build failed.
type Failure struct {
	Package string
	// Test is the failed test ("TestX/case" for a subtest); "" for a package.
	Test string
	// Build is set when the package did not build.
	Build bool
	// Output is what the test, the package or the build printed, without
	// the framing lines (=== RUN, --- PASS).
	Output []string
}

// Title names the failure: "<package> <test>", or the package alone.
func (f Failure) Title() string {
	if f.Test != "" {
		return f.Package + " " + f.Test
	}
	if f.Build {
		return f.Package + " [build failed]"
	}
	return f.Package
}

// TestRun is what a go test -json stream reported.
type TestRun struct {
	// Coverage is the coverage of each package, in percent, by import path.
	Coverage map[string]float64
	// Failures are in the order they were reported; a test that failed
	// only because a subtest failed is not listed apart from the subtest.
	Failures []Failure
}

var coverageLine = regexp.MustCompile(`coverage: ([0-9.]+)% of statements`)

// testKey identifies a test's output.
type testKey struct{ pkg, test string }

// ReadTest reads a go test -json stream from r and writes to w what
// go test ./... without -v prints (SPEC-ci 6.2): the package lines, the
// output of each failing test, and build errors. It returns what the stream
// reported, or an error for a line that is not an event.
func ReadTest(r io.Reader, w io.Writer) (*TestRun, error) {
	t := testReader{
		w:           w,
		run:         &TestRun{Coverage: make(map[string]float64)},
		testOut:     make(map[testKey][]string),
		pkgOut:      make(map[string][]string),
		open:        make(map[string]bool),
		buildOut:    make(map[string][]string),
		failedTests: make(map[string]bool),
	}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := sc.Bytes()
		if len(strings.TrimSpace(string(line))) == 0 {
			continue
		}
		var e Event
		if err := json.Unmarshal(line, &e); err != nil {
			return nil, fmt.Errorf("not a go test -json event: %q: %w", line, err)
		}
		if e.Test != "" {
			t.testEvent(e)
		} else {
			t.packageEvent(e)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return t.run, nil
}

// testReader is the state of ReadTest.
type testReader struct {
	w           io.Writer
	run         *TestRun
	testOut     map[testKey][]string
	pkgOut      map[string][]string // a package's own output, for a failure outside its tests
	open        map[string]bool     // packages whose printed line has no newline yet
	buildOut    map[string][]string // by ImportPath
	failedTests map[string]bool     // packages with a failed test
}

// testEvent handles an event of one test.
func (t *testReader) testEvent(e Event) {
	k := testKey{e.Package, e.Test}
	switch e.Action {
	case "output":
		if e.OutputType != "frame" || !isRunFrame(e.Output) {
			t.testOut[k] = append(t.testOut[k], strings.TrimRight(e.Output, "\r\n"))
		}
	case "fail":
		out := t.testOut[k]
		delete(t.testOut, k)
		t.failedTests[e.Package] = true
		if hasFailedSubtest(t.run.Failures, e.Package, e.Test) {
			return
		}
		printLines(t.w, out)
		t.run.Failures = append(t.run.Failures, Failure{Package: e.Package, Test: e.Test, Output: withoutFrames(out)})
	case "pass", "skip":
		delete(t.testOut, k)
	}
}

// packageEvent handles an event of a package or of its build.
func (t *testReader) packageEvent(e Event) {
	switch e.Action {
	case "build-output":
		fmt.Fprint(t.w, e.Output)
		t.buildOut[e.ImportPath] = append(t.buildOut[e.ImportPath], strings.TrimRight(e.Output, "\r\n"))
	case "output":
		t.packageOutput(e)
	case "fail":
		t.endLine(e.Package)
		if e.FailedBuild != "" {
			t.run.Failures = append(t.run.Failures, Failure{Package: e.Package, Build: true, Output: t.buildOut[e.FailedBuild]})
		} else if !t.failedTests[e.Package] {
			t.run.Failures = append(t.run.Failures, Failure{Package: e.Package, Output: t.pkgOut[e.Package]})
		}
	case "pass", "skip":
		t.endLine(e.Package)
	}
}

func (t *testReader) packageOutput(e Event) {
	if m := coverageLine.FindStringSubmatch(e.Output); m != nil {
		if v, err := strconv.ParseFloat(m[1], 64); err == nil {
			t.run.Coverage[e.Package] = v
		}
	}
	if printPackageLine(e.Output) || t.open[e.Package] {
		fmt.Fprint(t.w, e.Output)
		t.open[e.Package] = !strings.HasSuffix(e.Output, "\n")
	}
	if e.OutputType != "frame" && !strings.HasPrefix(e.Output, "coverage: ") {
		t.pkgOut[e.Package] = append(t.pkgOut[e.Package], strings.TrimRight(e.Output, "\r\n"))
	}
}

// endLine ends a printed package line that has no newline yet.
func (t *testReader) endLine(pkg string) {
	if t.open[pkg] {
		fmt.Fprintln(t.w)
		t.open[pkg] = false
	}
}

// isRunFrame reports whether a framing line only announces a test (=== RUN,
// PAUSE, CONT, NAME); go test without -v does not print those.
func isRunFrame(s string) bool {
	return strings.HasPrefix(s, "=== ")
}

// printPackageLine reports whether go test without -v prints a package's own
// output line: everything but the PASS frame and the separate coverage line
// (the "ok" line carries the coverage).
func printPackageLine(s string) bool {
	return s != "PASS\n" && !strings.HasPrefix(s, "coverage: ")
}

// hasFailedSubtest reports whether a subtest of test in pkg is among the
// failures already: then the test failed because of it.
func hasFailedSubtest(failures []Failure, pkg, test string) bool {
	for _, f := range failures {
		if f.Package == pkg && strings.HasPrefix(f.Test, test+"/") {
			return true
		}
	}
	return false
}

func printLines(w io.Writer, lines []string) {
	for _, l := range lines {
		fmt.Fprintln(w, l)
	}
}

// withoutFrames drops the "--- FAIL" and "--- PASS" lines from a test's
// output; what remains is what the test printed.
func withoutFrames(lines []string) []string {
	var out []string
	for _, l := range lines {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "--- FAIL: ") || strings.HasPrefix(t, "--- PASS: ") || strings.HasPrefix(t, "--- SKIP: ") {
			continue
		}
		out = append(out, l)
	}
	return out
}
