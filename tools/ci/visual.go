package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// visual: the visual A/B comparison (SPEC-gui-automation V.1, V.7). Build
// A (base) and B (head) are built and run through the same flow, with the
// scripts of the working tree, one after the other on this machine; then
// tools/visualdiff compares their shots and writes the report.
func (r *runner) visual() {
	if runtime.GOOS != "windows" {
		r.setup(fmt.Errorf("visual: the visual comparison runs on Windows only"))
		r.failed = append(r.failed, "visual")
		return
	}
	base := r.base
	if base == "" {
		tag, err := r.output("git", "describe", "--tags", "--abbrev=0", "--match", "v*")
		if err != nil {
			r.setup(err)
			r.failed = append(r.failed, "visual")
			return
		}
		base = strings.TrimSpace(tag)
	}
	if !r.github {
		fmt.Println("The visual comparison runs RestoreSafe three times (A twice, then B) and takes over mouse and keyboard meanwhile. Starting in 5 s, Ctrl+C to cancel.")
		time.Sleep(5 * time.Second)
	}

	builds := []struct{ name, ref string }{{"A", base}, {"B", r.head}}
	facts := []string{"-fact", "date=" + time.Now().Format("2006-01-02 15:04")}
	for _, b := range builds {
		exe := filepath.Join(r.jobDir, b.name+".exe")
		if !r.step(fmt.Sprintf("build %s (%s)", b.name, r.refLabel(b.ref)), func() bool { return r.buildAt(b.ref, exe) }) {
			return
		}
		facts = append(facts, "-fact", b.name+"="+r.refLabel(b.ref))
	}
	if ver, err := r.output("cmd", "/c", "ver"); err == nil {
		facts = append(facts, "-fact", "Windows="+strings.TrimSpace(ver))
	}
	// All runs use the same directory, so that the paths the windows show
	// are equal; each run's directory is then moved to its name. A runs
	// twice: what differs between its two runs is noise (the time of the
	// run), which visualdiff masks (SPEC-gui-automation 7.2).
	work := filepath.Join(r.jobDir, "work")
	runs := []struct{ name, exe string }{{"A", "A"}, {"A-noise", "A"}, {"B", "B"}}
	for _, b := range runs {
		r.step("run "+b.name, func() bool {
			cmd := r.command(false, "powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", filepath.Join("scripts", "ci", "gui-smoke.ps1"),
				"-Work", work, "-Binary", filepath.Join(r.jobDir, b.exe+".exe"), "-ShotNames", "stable")
			cmd.Env = withoutVar(cmd.Env, "PSModulePath")
			out, ok := r.stream(cmd)
			if err := os.Rename(work, filepath.Join(r.jobDir, b.name)); err != nil {
				r.setup(fmt.Errorf("visual: %w", err))
				return r.failStep("run "+b.name, err.Error())
			}
			// The run's output stays next to its shots, so that a check
			// that failed once can be looked at afterwards.
			if err := os.WriteFile(filepath.Join(r.jobDir, b.name, "run.log"), []byte(out), 0o600); err != nil {
				r.setup(fmt.Errorf("visual: %w", err))
			}
			if !ok {
				return r.failStep("run "+b.name, out)
			}
			return true
		})
	}
	report := filepath.Join(r.jobDir, "report")
	r.step("compare", func() bool {
		args := append([]string{"run", "./tools/visualdiff", "-a", filepath.Join(r.jobDir, "A"), "-b", filepath.Join(r.jobDir, "B"), "-noise", filepath.Join(r.jobDir, "A-noise"), "-masks", filepath.Join("testdata", "visual", "masks.txt"), "-out", report}, facts...)
		out, ok := r.stream(r.command(false, "go", args...))
		r.notes = append(r.notes, "report: "+filepath.Join(report, "report.html"))
		if !ok {
			return r.failStep("compare", out)
		}
		return true
	})
}

// refLabel names a ref for the report: the ref and its commit, or the
// working tree with HEAD's commit.
func (r *runner) refLabel(ref string) string {
	rev := ref
	if rev == "" {
		rev = "HEAD"
	}
	commit, err := r.output("git", "rev-parse", "--short", rev)
	commit = strings.TrimSpace(commit)
	switch {
	case err != nil:
		return ref
	case ref == "":
		return "working tree (on " + commit + ")"
	}
	return ref + " (" + commit + ")"
}

// buildAt builds RestoreSafe.exe of ref into exe: from the working tree
// when ref is "", else from a git worktree of ref under the job directory,
// removed afterwards.
func (r *runner) buildAt(ref, exe string) bool {
	dir := r.root
	if ref != "" {
		dir = filepath.Join(r.jobDir, "src-"+strings.TrimSuffix(filepath.Base(exe), ".exe"))
		// A worktree left by an interrupted run is pruned first.
		if _, err := r.output("git", "worktree", "prune"); err != nil {
			return r.failStep("git worktree prune", err.Error())
		}
		if out, err := r.output("git", "worktree", "add", "--detach", dir, ref); err != nil {
			return r.failStep("git worktree add "+ref, out+err.Error())
		}
		defer func() {
			if _, err := r.output("git", "worktree", "remove", "--force", dir); err != nil {
				fmt.Fprintln(os.Stderr, "visual: the worktree stays:", dir, err)
			}
		}()
	}
	for _, args := range [][]string{
		// The manifest in the resources selects Common Controls 6, as in
		// gui-smoke.ps1.
		{"tool", "goversioninfo", "-64", "-o", filepath.Join("cmd", "restoresafe", "resource.syso"), filepath.Join("build", "versioninfo.json")},
		{"build", "-trimpath", "-ldflags=-H=windowsgui", "-o", exe, "./cmd/restoresafe"},
	} {
		cmd := r.command(false, "go", args...)
		cmd.Dir = dir
		if out, ok := r.stream(cmd); !ok {
			return r.failStep("go "+args[0], out)
		}
	}
	return true
}
