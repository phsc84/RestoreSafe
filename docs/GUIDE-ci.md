# Guide: CI of RestoreSafe

| | |
|---|---|
| Status | Living |
| Covers | The CI jobs of RestoreSafe: what each checks, and what is RestoreSafe's own. The branch and pull request rules around it are in [CONTRIBUTING.md](CONTRIBUTING.md) |
| General part | [GUIDE-ci.md of safekit](https://github.com/phsc84/safekit/blob/main/docs/GUIDE-ci.md), with the same sections: how to read a result, run a job on the PC, and fix a failure. RestoreSafe, TidySafe and DeskSafe share it, because they share the CI runner |

## 1. Overview

GitHub runs these jobs on every push to a branch ([.github/workflows/ci.yml](../.github/workflows/ci.yml)). A pull request into `main` can be merged only when all of them are green ([.github/rulesets/release-branch.json](../.github/rulesets/release-branch.json)).

| Job | Checks | On the PC | Section |
|---|---|---|---|
| `static` | formatting, `go vet`, the release build, staticcheck, known vulnerabilities, dead code, the list of third-party code, size of functions and files | `go tool ci static` | 3 |
| `test` | `go test`, the coverage floor of each package, every benchmark once | `go tool ci test` | 4 |
| `race` | `go test -race` | `go tool ci race` | 5 |
| `fuzz` | every fuzz target for 30 seconds | `go tool ci fuzz` | 6 |
| `gui` | backups, a restore and a verification through the real window, and every status of the Create backup page | `go tool ci gui` | 7 |

Before a push: `go tool ci fast` (`static` and `test`). Logs and artifacts are in `sandbox\ci\<job>\`. On GitHub, the artifacts are `coverage`, `fuzz-failures`, `gui-screenshots` and `gui-coverage`. What the runner and `ci.yml` must do is in [SPEC-ci.md](SPEC-ci.md).

## 2. Fixing a failure: the routine

Find the failing step, reproduce it on the PC, fix the cause and not the check: the [general guide](https://github.com/phsc84/safekit/blob/main/docs/GUIDE-ci.md), section 2. A job can also turn red on `dev` without a change of yours; a release can't be merged into `main` until it is green.

## 3. static: format, vet, build, analysis

- **The tools** are pinned in the `tool` block of `go.mod`. One package alone: `go tool staticcheck ./internal/<package>`; more about a vulnerability: `go tool govulncheck -show verbose ./...`.
- **staticcheck:** the checks that are turned off, and why, are in [staticcheck.conf](../staticcheck.conf).
- **govulncheck:** the update that fixes a finding gets an entry under **Dependencies** in CHANGELOG.md (CONTRIBUTING.md section 5).
- **deadcode** also reports a function that only tests call, outside the packages for tests. A helper for tests goes into a `_test.go` file of the package that uses it, or into `testutil` when several packages need it (RF-70).
- **licences:** a new Go module in the program also gets its line in [THIRD_PARTY_LICENSES](../THIRD_PARTY_LICENSES), and one that is gone loses it. The programs of a release are in `scripts/licences.json`.
- **size:** a function more complex than 20 or longer than 100 lines, a file longer than 500 lines, or one that already was got worse ([SPEC-quality.md](SPEC-quality.md) section 3).

## 4. test: tests and coverage

- **Coverage floors** are in [scripts/ci/test-coverage-floors.txt](../scripts/ci/test-coverage-floors.txt), one line per package. A lower floor needs a reason in the plan ([PLAN.md](PLAN.md), under *Refactoring*).
- **Benchmarks** are in `bench_test.go` in cryptox, archive, manifest and catalog; CI runs each once. How to compare them: [GUIDE-development.md](GUIDE-development.md) section 4.
- **Test file names.** A test file is named after the file it tests (`keys_test.go` for `keys.go`), or after the behaviour or tool it covers when its tests span several files or none (`refuse_test.go`, `fuzz_test.go`, `bench_test.go`, `race_test.go`).
- A test must not need a YubiKey: the runner has none.

## 5. race: race detector

Nothing of its own. Without a gcc, the job is skipped on the PC and runs on GitHub.

## 6. fuzz: fuzzing

What fuzzing does, and the steps when a target fails: the [general guide](https://github.com/phsc84/safekit/blob/main/docs/GUIDE-ci.md), section 6.

Every parser of bytes that can come from a backup directory or a file has a fuzz target: the container header, trailer and set, the chunk stream, the manifest and its paths, part and log file names, YubiKey challenge data, recovery codes, and `config.yaml`. A new parser of such bytes gets a target in the same commit. One target alone:

```powershell
go test -run '^$' -fuzz '^FuzzOpen$' -fuzztime 5m ./internal/format/container
```

## 7. gui: smoke test

[scripts/ci/gui-smoke.ps1](../scripts/ci/gui-smoke.ps1) builds `RestoreSafe.exe` with its resources, makes a fresh setup (two source folders, a password-only configuration with a recovery code), and runs three scripts of [scripts/gui-test](../scripts/gui-test/README.md) on the runner's desktop:

- `Smoke-BackupRestore.ps1`: two backups through the Create backup window, a restore of one folder through the wizard, a verification; compares the restored folder with its source and checks that no label lies over a control.
- `Check-Interactions.ps1`: on those backups, **Full backup instead** and **Back to plan**, Cancel in the plan, a wrong password and then the right one, a return to the window after a valid and after an invalid change of `config.yaml`, **Back up now…** after both while the window stays in front, and a backup moved away and back while the window is in the background (checklist rows BP-4, BP-6, CR-1, ST-2, OV-8).
- `Check-States.ps1`: makes each condition of GUI spec 3.5 and 11.8 (backup missing, directory unreachable, damaged set, ...), starts RestoreSafe, and compares the title and primary action of the Create backup page with the expected ones.

It fails when a step of the smoke test or a check of the interactions fails, or a condition shows the wrong title or action. On failure it uploads the screenshots as the `gui-screenshots` artifact: `shots\` with one screenshot per smoke test step (and `desktop.png` when the window did not show), `states\` with one per condition. The program is built with coverage; what the scripts reached is the artifact `gui-coverage`, which the quality measurement reads (SPEC-quality section 7).

**Locally**, with hands off mouse and keyboard while it runs (the runner waits 5 seconds first, so you can cancel with Ctrl+C):

```powershell
go tool ci gui
```

It runs `gui-smoke.ps1` with `-Work sandbox\ci\gui\work` and writes only there; the screenshots are in `shots\` and `states\` below it. To check only some conditions, run `Check-States.ps1` with `-Only` on that setup (see its README).

**Finding the cause.** The log names the failing step; for a condition it prints the title and action it found, and below them the expected ones. Then look at the screenshot of that step.

- **A text or title changed on purpose.** Update the expected values in `$expected` of `Check-States.ps1` in the same commit; they are those of the Go view tests (`internal/gui/view`), which change with the code.
- **A control cannot be found.** The scripts find controls by their ID (`$Ids` in `GuiDriver.ps1`). A changed or new ID goes into that table; `internal/gui/ids_test.go` fails when the table and the code differ, so `go test` shows this first.
- **The window did not show.** The log prints diagnostics: whether RestoreSafe runs or exited with an error code, its windows, and `shots\desktop.png`. A missing `rsrc_windows_amd64.syso` (the manifest) shows an error instead of the window.
- **A step waited too long.** `Wait-Until` gives each step a timeout (30 seconds by default). A step that is slow on the runner but not locally has become slower in the code; find out why before raising the timeout.

## 8. Maintenance

- **RestoreSafe's own settings** are in `scripts/ci/ci.json` ([SPEC-ci.md](SPEC-ci.md) section 2). Everything else, also a new job, a new name or a new version of the runner: the [general guide](https://github.com/phsc84/safekit/blob/main/docs/GUIDE-ci.md), section 8.
- **A new Go version** gets an entry under **Dependencies** in CHANGELOG.md (CONTRIBUTING.md sections 5 and 7).
