# Specification: CI

| | |
|---|---|
| Status | Living. Since 2026-12-25 the runner is shared; the specification before: `git show daa80e4:docs/SPEC-ci.md` |
| Readers | Whoever changes `ci.yml` or `scripts/ci`. How to use CI and fix a failing job is in [GUIDE-ci.md](GUIDE-ci.md). |

## 1. The runner

The checks of CI are defined once, in the program `ci` of [safekit](https://github.com/phsc84/safekit), which RestoreSafe, TidySafe and DeskSafe share. It runs a job the same way on a developer's machine and on the CI runner. Its specification, with the steps of every job and the requirements CI-1 to CI-23, is [docs/SPEC-ci.md](https://github.com/phsc84/safekit/blob/main/docs/SPEC-ci.md) there. The version in use is in `go.mod`; `go tool ci` runs it.

No check becomes weaker: an update of safekit that leaves out a check says why.

## 2. What is RestoreSafe's own

| File | Holds |
|---|---|
| `scripts/ci/ci.json` | the settings: floors and benchmarks are on, functions only tests call are a failure, 30 s per fuzz target, and the step of the job `gui` |
| `scripts/ci/test-coverage-floors.txt` | the coverage floors |
| `scripts/ci/gui-smoke.ps1` | the job `gui` (section 3) |
| `docs/quality/project.json` | the systems, the versions of the tools (`go tool`: pinned in `go.mod`), and the packages for tests (`support`) |

## 3. gui

Runs `scripts\ci\gui-smoke.ps1 -Work <out>\gui\work`; the script writes its screenshots to `<out>\gui\work\shots` and `...\states`, and the coverage of the window to `<out>\gui\work\gui.cover`: it builds the program with `-cover` and closes it by its window, because a process that is ended writes no coverage.

## 4. ci.yml

- **Job IDs and names are fixed.** The keys `static`, `test`, `race`, `fuzz`, `gui` and their `name:` values are the required checks of [release-branch.json](../.github/rulesets/release-branch.json); renaming one means changing the ruleset in the same commit and applying it (GUIDE-ci.md section 8).
- **Trigger:** `push` to any branch (`branches: ["**"]`, so no tag), and no `pull_request`. Each commit runs once; a pull request shows the checks of its newest commit, and the ruleset of `main` requires them by name on that commit, whichever event ran them. With both triggers, every job ran twice for the release pull request from `dev`. Skipping the `pull_request` runs with a job-level `if` is not an option: a skipped job reports Success under the same name as the push run, which could hide a failure from the ruleset.
- The steps run in the runner's default shell, PowerShell 7; no `defaults.run.shell`.
- Artifacts: `coverage` from `ci/test/cover.out` (always); `fuzz-failures` from `internal/**/testdata/fuzz/` (on failure); `gui-coverage` from `ci/gui/work/gui.cover` (when the smoke test wrote it); `gui-screenshots` from `ci/gui/work/shots` and `ci/gui/work/states` (on failure).

## 5. The pre-push hook

| Requirement | |
|---|---|
| CI-30 | `.githooks/pre-push` runs `go tool ci fast` from the repository root and passes its exit code on; a non-zero code stops the push. It is a two-line `sh` script, which Git for Windows runs with its own `sh`. |
| CI-31 | `.gitattributes` gives the hook LF line endings on Windows. |
| CI-32 | The hook is turned on per clone with `git config core.hooksPath .githooks` (Git does not take hooks from a clone by itself). GUIDE-development.md says so, and that `git push --no-verify` skips it once, e.g. for a docs-only push. |
| CI-33 | GUIDE-development.md notes that the hook checks the working tree, not the pushed commits: uncommitted changes are checked along with them. |

## 6. Decisions

Decided by the owner:

1. **Race without a gcc, locally: skipped** (2026-10-14). The development machine has no gcc; the race detector runs on the CI runner on every push and stays a required check for `main`. There, a missing gcc fails the job.
2. **Pre-push hook: yes** (2026-10-14, settled on 2026-10-18). Commits stay unchecked; pushes are checked, so pushing less often (several commits at once) keeps the wait small.
3. **One runner for three programs** (2026-12-25), in a module of its own, independent of GitHub, because the programs move to Gitea.
