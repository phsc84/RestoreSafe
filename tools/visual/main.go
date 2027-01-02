// Command visual compares the window of two builds: it takes the same
// screenshots of both on this machine and reports what differs (SPEC-test 6).
//
//	go run ./tools/visual [-base REF] [-head REF] [-out DIR]
//
// It moves the mouse and opens windows for about 4 minutes. Like every tool, it
// imports nothing of RestoreSafe.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

func main() {
	base := flag.String("base", "", "the git ref of build A; default the newest release tag")
	head := flag.String("head", "", "the git ref of build B; default the working tree")
	out := flag.String("out", filepath.Join("sandbox", "ci", "visual"), "folder for builds, shots and report, relative to the module root")
	flag.Parse()
	if err := run(*base, *head, *out); err != nil {
		fmt.Fprintln(os.Stderr, "visual:", err)
		os.Exit(1)
	}
}

// comparison is one run of the program.
type comparison struct {
	root string // the module root
	dir  string // -out, absolute
}

func run(base, head, out string) error {
	if runtime.GOOS != "windows" {
		return errors.New("the comparison runs on Windows only")
	}
	c := &comparison{root: "."}
	gomod, err := c.output("go", "env", "GOMOD")
	if err != nil {
		return err
	}
	c.root = filepath.Dir(gomod)
	if c.dir = out; !filepath.IsAbs(out) {
		c.dir = filepath.Join(c.root, out)
	}
	if err := os.RemoveAll(c.dir); err != nil {
		return err
	}
	if err := os.MkdirAll(c.dir, 0o750); err != nil {
		return err
	}
	if base == "" {
		if base, err = c.output("git", "describe", "--tags", "--abbrev=0", "--match", "v*"); err != nil {
			return err
		}
	}
	fmt.Println("The visual comparison runs RestoreSafe three times (A twice, then B) and moves the mouse. Leave mouse and keyboard alone until it ends. Starting in 5 s, Ctrl+C to cancel.")
	time.Sleep(5 * time.Second)

	facts := []string{"-fact", "date=" + time.Now().Format("2006-01-02 15:04")}
	for _, b := range []struct{ name, ref string }{{"A", base}, {"B", head}} {
		label := c.refLabel(b.ref)
		fmt.Printf("\n== build %s (%s)\n", b.name, label)
		if err := c.buildAt(b.ref, filepath.Join(c.dir, b.name+".exe")); err != nil {
			return err
		}
		facts = append(facts, "-fact", b.name+"="+label)
	}
	if ver, err := c.output("cmd", "/c", "ver"); err == nil {
		facts = append(facts, "-fact", "Windows="+ver)
	}
	// Every run and the comparison take place even when one before failed:
	// the report shows more than the first failure.
	return errors.Join(c.shoot("A", "A"), c.shoot("A-noise", "A"), c.shoot("B", "B"), c.compare(facts))
}

// shoot runs a build through the flow and keeps its shots as name. All runs
// use the same directory, so that the paths the windows show are equal; each
// run's directory is then moved to its name. A runs twice: what differs
// between its two runs is noise (the time of the run), which visualdiff masks.
func (c *comparison) shoot(name, build string) error {
	fmt.Printf("\n== run %s\n", name)
	work := filepath.Join(c.dir, "work")
	cmd := c.command("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", filepath.Join("scripts", "ci", "gui-smoke.ps1"),
		"-Work", work, "-Binary", filepath.Join(c.dir, build+".exe"), "-ShotNames", "stable")
	// Started from PowerShell 7, Windows PowerShell would inherit its module
	// path and miss its own modules.
	cmd.Env = slices.DeleteFunc(cmd.Env, func(kv string) bool { return strings.HasPrefix(strings.ToUpper(kv), "PSMODULEPATH=") })
	out, runErr := stream(cmd)
	if err := os.Rename(work, filepath.Join(c.dir, name)); err != nil {
		return errors.Join(runErr, err)
	}
	// The run's output stays next to its shots, so that a check that failed
	// once can be looked at afterwards.
	return errors.Join(runErr, os.WriteFile(filepath.Join(c.dir, name, "run.log"), []byte(out), 0o600))
}

// compare writes the report; it fails when something visible changed.
func (c *comparison) compare(facts []string) error {
	fmt.Printf("\n== compare\n")
	report := filepath.Join(c.dir, "report")
	args := append([]string{"run", "./tools/visualdiff", "-a", filepath.Join(c.dir, "A"), "-b", filepath.Join(c.dir, "B"), "-noise", filepath.Join(c.dir, "A-noise"),
		"-masks", filepath.Join("testdata", "visual", "masks.txt"), "-out", report}, facts...)
	_, err := stream(c.command("go", args...))
	fmt.Println("report:", filepath.Join(report, "report.html"))
	return err
}

// refLabel names a ref for the report: the ref and its commit, or the
// working tree with HEAD's commit.
func (c *comparison) refLabel(ref string) string {
	rev := ref
	if rev == "" {
		rev = "HEAD"
	}
	commit, err := c.output("git", "rev-parse", "--short", rev)
	switch {
	case err != nil:
		return ref
	case ref == "":
		return "working tree (on " + commit + ")"
	}
	return ref + " (" + commit + ")"
}

// buildAt builds RestoreSafe.exe of ref into exe: from the working tree
// when ref is "", else from a git worktree of ref under the output directory,
// removed afterwards.
func (c *comparison) buildAt(ref, exe string) error {
	dir := c.root
	if ref != "" {
		dir = filepath.Join(c.dir, "src-"+strings.TrimSuffix(filepath.Base(exe), ".exe"))
		// A worktree left by an interrupted run is pruned first.
		if _, err := c.output("git", "worktree", "prune"); err != nil {
			return err
		}
		if _, err := c.output("git", "worktree", "add", "--detach", dir, ref); err != nil {
			return err
		}
		defer func() {
			if _, err := c.output("git", "worktree", "remove", "--force", dir); err != nil {
				fmt.Fprintln(os.Stderr, "visual: the worktree stays:", dir, err)
			}
		}()
	}
	resources, err := resourceCommand(dir)
	if err != nil {
		return err
	}
	for _, args := range [][]string{
		resources,
		{"build", "-trimpath", "-ldflags=-H=windowsgui", "-o", exe, "./cmd/restoresafe"},
	} {
		cmd := c.command("go", args...)
		cmd.Dir = dir
		if _, err := stream(cmd); err != nil {
			return err
		}
	}
	return nil
}

// resourceCommand makes the Windows resources of the source in dir: the
// manifest selects Common Controls 6, as in gui-smoke.ps1. Until 2.3.0
// another tool did it, which the go.mod of that source still names.
func resourceCommand(dir string) ([]string, error) {
	folder := filepath.Join("cmd", "restoresafe")
	s, err := os.ReadFile(filepath.Join(dir, "winres", "winres.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return []string{"tool", "goversioninfo", "-64", "-o", filepath.Join(folder, "resource.syso"), filepath.Join("build", "versioninfo.json")}, nil
	}
	if err != nil {
		return nil, err
	}
	var settings struct{ Version string }
	if err := json.Unmarshal(s, &settings); err != nil {
		return nil, err
	}
	return []string{"tool", "winres", "make", "-version=" + settings.Version, "-o", filepath.Join(folder, "rsrc_windows_amd64.syso")}, nil
}

// command returns a command that runs in the module root, without cgo.
func (c *comparison) command(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	cmd.Dir = c.root
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	return cmd
}

// output returns what a command prints, without the line end.
func (c *comparison) output(name string, args ...string) (string, error) {
	cmd := c.command(name, args...)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), named(cmd, err)
}

// stream runs a command, shows its output as it comes and returns it too.
func stream(cmd *exec.Cmd) (string, error) {
	var buf bytes.Buffer
	w := io.MultiWriter(os.Stdout, &buf)
	cmd.Stdout, cmd.Stderr = w, w
	err := cmd.Run()
	return buf.String(), named(cmd, err)
}

// named adds the command to its error.
func named(cmd *exec.Cmd, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", strings.Join(cmd.Args, " "), err)
}
