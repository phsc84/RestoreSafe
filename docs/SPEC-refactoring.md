# Specification: Refactoring rounds

| | |
|---|---|
| Status | Living; the current round is in [PLAN.md](PLAN.md) |
| Applies to | Every refactoring round of RestoreSafe: structure, dead and legacy code, performance, security hardening, tests, tooling, build, and docs |
| Not for | New features and changes to what the program does for the user; those get their own spec |

## 1. Purpose and cadence

Technical debt grows with every feature. A refactoring round pays it down on purpose instead of in passing: measure the code, review it against a fixed checklist, write down what is worth changing, change it in a safe order, and measure again.

The goal of the rounds is a level of [SPEC-quality.md](SPEC-quality.md): level 3 for a release that counts as proven, level 4 in the long run. Its report shows what is open, and the rounds stop when the level is reached.

This document says how a round works. The plan of the current round is the part "Refactoring" of `docs/PLAN.md` ([SPEC-docs.md](SPEC-docs.md) section 3), next to the changes of the same release; the plan of the next release replaces it, and git history keeps the earlier rounds (up to 2.2.0 in `docs/PLAN-refactoring.md`). Item IDs (`RF-n`) count on across rounds, so an ID cited in code or a commit never means two things: the next round starts at the number after the last one used. The plan holds the findings and their state; this document holds what stays the same from round to round.

**When to start a round:**

- after each major or minor release (2.0.0, 2.1.0, ...): the plan is created right after the release, with the previous round's carried-over items (section 8), so nothing waits in a deleted plan; the review and the work follow once the release fixes are out;
- earlier when a signal says so: CI got noticeably slower, a coverage floor was lowered to let a change through, `deadcode` or staticcheck report new findings, a file passed the size limits of section 5.1, or a feature took much longer than it should because of the code around it.

At most one round is open at a time. A round that can't finish before the next release is cut down to what it finished; the rest moves to the next round (section 8).

## 2. Standing constraints

Every round keeps these. A change that would break one is out of scope, not a trade-off. A round's plan may add constraints, never remove one.

1. **The backup format of the current major version is frozen.** Every backup written by any x.0.0 release restores unchanged with every later x.y build. This includes fields that look like leftovers. The format-fixture tests (`internal/format/testdata/`) enforce it; a round never edits existing fixtures, it only adds new ones.
2. **Behaviour is preserved.** The GUI's texts, the log file format, the order of questions, and the exit behaviour stay the same unless an item says otherwise and names the user-visible change for the CHANGELOG.
3. **The layer rules stay and get stricter, never looser.** `internal/architecture` is the reference; a new package is added to its test in the same commit.
4. **No unattended operation.** No item may introduce scheduling, background backups, or stored credentials (SPEC-core section 1.3).
5. **The build and all tests pass after every commit.** A phase may leave an improvement unfinished, never something broken.
6. **Delete, don't keep.** Replaced code goes in the same commit. No compatibility shims inside the program, no commented-out code, no "old" copies of files.
7. **Measure before claiming.** A performance item records the numbers before and after; a "simplification" that adds lines or indirection needs a reason in the item.

## 3. A round, step by step

1. **Branch.** The round works towards `dev`, after the release, with a branch and a pull request for each item or small group (CONTRIBUTING.md section 1). Each phase ends in a state that builds and passes CI.
2. **Baseline.** Run the measurements of section 4 and copy the previous round's baseline table into the new plan with a column for each round, so trends are visible.
3. **Review.** Go through the checklist of section 5, area by area. Write down only findings with evidence: a file and line, or a tool's output. "Could be nicer" without a cost is not a finding. What section 5.8 decided against isn't raised again unless the change it names has happened.
4. **Carry over.** Add the items the previous round moved on (section 8), re-checked: some will have gone away by themselves.
5. **Write the plan** from the template in section 9: items (section 6), phases (section 7), open questions, and what is not part of the round.
6. **Decide.** The owner answers the open questions and confirms the plan; its status becomes "Agreed <date>".
7. **Work** phase by phase. Mark each item done in the plan in the commit that finishes it ("Done in <commit>"), or dropped with a reason.
8. **Close** the round (section 8).

## 4. Baseline

Run on a clean checkout of the round's starting commit and record the results in the plan. Where CI runs a measure, its output for that commit is the baseline. The tools are pinned in `go.mod`. `go tool ci all` runs formatting, vet, the build, staticcheck, govulncheck, both deadcode passes, the tests with coverage, the race detector (with a gcc) and fuzzing in one go ([SPEC-ci.md](SPEC-ci.md)); the table names the single commands. The throughput benchmarks run alone on the machine, nothing else at the same time, with the SSD data outside `%TEMP%`: a test run beside them, or a folder the virus scanner watches more closely, changed the numbers by a third (RF-75).

| Measure | Command | Record |
|---|---|---|
| Quality | `go tool quality check`; mutants as in SPEC-quality section 7 | the level, and what `quality/REPORT.md` shows as open |
| Size | `git ls-files \| wc -l`; Go lines with `wc -l` over `git ls-files '*.go'` | files, Go lines, the 5 largest production files |
| Toolchain and dependencies | `go version`; `go list -m all`; `go list -m -u all` | Go version, direct dependencies, which have updates |
| Vet | `go vet ./...` | findings |
| Tests and coverage | `go test -count=1 -coverprofile=cover.out ./...`; `go tool cover -func=cover.out` | pass or fail, total and per-package coverage |
| Races | `go test -race ./...` with `CGO_ENABLED=1` and a gcc | pass or fail |
| Static analysis | `go tool staticcheck ./...` (project configuration) | findings by check |
| Dead code | `go tool deadcode -test ./...`; `go tool deadcode ./...` | unreachable functions; without `-test`, also the production functions only tests call (outside the test-support packages `testutil` and `interacttest`) |
| Vulnerabilities | `go tool govulncheck -show verbose ./...` | called, imported, and required-only findings |
| Formatting | `gofmt -l .` | files listed |
| Fuzzing | each fuzz target for 30 s | crashes |
| Throughput | the opt-in benchmarks of GUIDE-development.md section 11, SSD and network share | median MiB/s, backup and restore |
| Markers | `git grep -n -E "TODO\|FIXME\|XXX\|HACK"` | count and where |
| Docs | the index in `docs/README.md` against the files in `docs/` | missing or stale documents |

## 5. Review checklist

For each area: what to look at, and how to find it. Not every point yields an item every round; every point is looked at.

### 5.1 Structure and modularity

- Layering: `internal/architecture` passes, and no rule was loosened since the last round (`git log -p internal/architecture`).
- Package boundaries: a package that every change touches, or two packages that always change together (`git log --name-only` since the last round).
- File size: production files over 500 lines, and in `internal/gui` over 500 lines per page file. A split is a commit of moves only, and it is checked by comparing the file's lines outside its import blocks before and after with the new files': the same lines, only in other files (refactoring 2.2 RF-133).
- Function size and signatures: functions over ~80 lines; more than 6 parameters, or several parameters of the same type in a row; `context.Context` kept in a struct instead of passed first.
- Global state: package-level variables that hold state (not constants, tables or lazy DLL procs).
- Duplication: the same sequence of steps in two workflows, or two places that compute the same fact (the UI must show what the workflow does, by construction).
- Plans and specs: target structures in plans that the code no longer matches.

### 5.2 Dead and legacy code

- `deadcode` with and without `-test`, and staticcheck U1000 findings. `-test` counts tests as callers, so it misses production code only tests call (RF-70): delete it, or move it into the tests that need it. Struct fields that only keep a Windows ABI layout are not dead; they carry a `//lint:ignore U1000` with the reason and a layout test.
- Write-only state: fields, buffers and writers that are filled but never read. `deadcode` and staticcheck don't see them, because writing counts as a use. Follow each `strings.Builder`, `bytes.Buffer` and `io.Writer` a workflow or the GUI is given to where it is read; a sink that nothing reads is dead, and so is everything that writes into it. Before deleting it, check that no message reaches the user only that way (refactoring after 2.1.0 RF-108, RF-109: `app.logText` was the end of all workflow output, including the logger's own problems).
- The same for struct fields, and for the parameters that carry them: a value handed from a workflow to the window can lose its last reader when the window changes. Look also for parameters that get the same constant from every caller, parameters the body never uses, exported constants without a use, and methods only tests call: `deadcode` doesn't report constants, and takes every method of a type as used once a value of it is stored in an interface. A small program finds the candidates: load the module with `golang.org/x/tools/go/packages` (`LoadSyntax`), and count for each field, name and parameter the uses in `TypesInfo`, leaving out assignments and test files. It can't tell fields of Windows structures, fields that JSON or a template reads, and structs compared with `==`; check each candidate by removing it and compiling with the tests (refactoring before 2.4.0 RF-190 to RF-193).
- Work done for a result nobody looks at: a report built in full of which the window shows only the problems (RF-189), a checksum computed for a field without a reader (RF-190).
- Fallbacks for a value that production code always sets: only tests reach them, and no tool reports them. Follow the field to where it is filled (refactoring 2.3 RF-168).
- Functions of the toolkit in safekit that none of the three programs calls (its SPEC-toolkit TK-8).
- Conversions that undo each other (a value turned into flags and back).
- Wording and comments of an older version: file kinds, formats or screens that no longer exist (e.g. 1.x `.challenge` files, the first GUI).
- Protocols that rely on text: code that parses or matches text meant for people (prompts, log lines) to decide what to do.
- Package documentation that describes steps the package no longer performs.

### 5.3 Performance and efficiency

- Profile the throughput benchmarks (`-cpuprofile`, `-memprofile`) and list the top functions in the plan before proposing any change.
- Count how often a backup and a restore walk each source and open each file. A second walk or open shows in the profile as Windows calls (`runtime.cgocall`), not as a function of RestoreSafe: follow them with `go tool pprof -peek` to the code that makes them. The benchmark's 2,000 files hide the cost of a walk, so time one on a large folder too. On a network share each open is a round trip and saves more than on the SSD (refactoring 2.2 RF-143: the source was walked three times; RF-144: each restored file opened twice, 11 % of a restore to the NAS). A test that counts the calls of one function doesn't see a walk made through another: search for every `WalkDir` and `ReadDir` a workflow can reach (SF-33 found a second walk that RF-143 had missed).
- Allocations per chunk, per file, or per manifest entry in the backup and restore paths (`testing.B` with `b.ReportAllocs`).
- Memory that grows with the number of files (manifest, maps) against the limits in SPEC-core section 5.3.
- Blocking calls on the UI thread; snapshot and file-system work that can hang on a network drive.
- Compare with the previous round's throughput; a drop of more than 10 % is a P1 finding. Before it is put down to the code, run the previous release and the current commit alternately on the same data: the machine changes too (a Windows or virus scanner update), and then both are slower (RF-75). The network share varies as much: a first run there was 21 % slower, and the alternating runs right after showed no difference (refactoring 2.2, B.2). Change the order too: the build that always ran second looked up to 10 % slower (refactoring before 2.4.0, C.2). Discard the rounds right after the benchmark created its source: the virus scanner is still reading it, and both builds came out at half their speed.
- A change that relies on how a file system or a file server behaves (times, locks, flushes) is measured there with a small tool before it is built, and the tool reads back from another process once the SMB client's cache has expired (refactoring 2.2 RF-144).

### 5.4 Security hardening

- Untrusted input: every parser of bytes from the backup directory or the configuration (header, key set, trailer, chunk framing, manifest, file names, challenge JSON, recovery code, config.yaml) has a fuzz target and bounds on what it allocates.
- Restore safety: paths from a backup can't leave the destination (lexical check, reparse points, `O_EXCL`).
- Secrets: passwords, recovery codes and derived keys live in `[]byte` and are zeroed; no secret passes through a `string`, a log line, an error text, or the clipboard history.
- Concurrency between RestoreSafe processes: what the backup-directory lock covers, and what happens without it. Readers share the lock, so a restore and a verification of one backup run at once and write the same log file (RF-95).
- Windows specifics: DLL search order, file and directory permissions of what RestoreSafe writes, the application manifest.
- Cryptography: algorithms, KDF bounds and defaults against current guidance (OWASP, RFC 9106); a change to defaults is a feature with its own spec, not a refactoring item.
- Dependencies and supply chain: `govulncheck`, tool versions pinned, release checksums (and signing, if decided).
- Documentation of what is plaintext and what is encrypted matches the format.

### 5.5 Quality assurance and testing

- Per-package coverage against the floors in CI; packages that decide whether damage is detected (format, restorepoint) first.
- Coverage counts only a package's own tests: code that only the tests of another package reach is not covered, and a split or a new method can lower a package that was not touched. Before a push, `go tool ci fast` checks every floor, not only those of the changed packages (RF-96). It can't show a floor that only breaks in CI: with a YubiKey connected or used before, this PC runs code of `security/yubikey` that a CI machine never reaches (61 % there was 71 % here). Removing covered code there needs a look at what a machine without the device covers (refactoring before 2.4.0, C.6).
- The rules of [SPEC-test.md](SPEC-test.md) section 4 hold; no test is flaky or slow (over 10 s per package).
- The fault-injection matrix in `internal/e2e/doc.go` (damaged, missing, truncated parts; full disk; cancel in every phase) has a test per row and operation, and no row reads "not simulated".
- A test that something is absent can fail: a search for a name or text the code no longer uses always passes. Break the code once, or check that the same search finds the thing where it is present (refactoring before 2.4.0 RF-189).
- The format fixtures restore bit-exact.
- The GUI scripts in `scripts/gui-test` still find every control (`ids_test.go`) and run.
- The manual checklist (`docs/GUIDE-test.md`) has no row that a script could cover instead.
- Elevated and not elevated: code whose behaviour depends on the process's privileges (backup semantics, file locks, ACLs) is tested both ways. The CI runner is elevated, users usually are not; refactoring 2.0 RF-59 was found only by that difference. A test that needs a permission to be denied (an ACL deny entry) did not take effect on every runner; such a test skips with the reason, and a second test reaches the same code in a way that works everywhere, so the floor does not depend on the runner (RF-68).

### 5.6 Tooling, build and CI

- CI runs every measurement of section 4 that is cheap enough, and fails on regressions.
- Go version and dependencies: update to the current Go release and dependency versions (`go get -u ./...`, then `go mod tidy`), unless an item says why not.
- `scripts/build-release.ps1` changes no tracked file and gives the same exe for the same commit.
- Line endings: `.gitattributes` covers every file type in the repository.

### 5.7 Documentation

- README, CHANGELOG, `config-SAMPLE.yaml`, and the specs against the code: defaults, option names, screenshots, statuses.
- `docs/README.md` lists every document with its status; finished plans are deleted after their release.
- Code comments cite specs as "core spec n" or "GUI spec n"; a cited section still says what the comment claims.

### 5.8 Decided against

Looked at in a round and decided against for good, so that later rounds don't review them again. Each stays out until the change named in its row has happened; then a round may raise it as a finding with that evidence.

| Item | Why not | Reopened only if |
|---|---|---|
| Splitting long functions that are one sequence of steps (`operation.run`, `backupDirectory` and the like) | Moves lines without making a step easier to find or test | A function gets a second job, or a step needs a test of its own |
| One junction check per folder instead of per file during a restore | Gives up the protection against a folder swapped for a junction during the restore (`TestRestoreRefusesFolderSwappedForJunction`) | Windows offers a check that keeps that protection more cheaply, such as opening below a folder handle |
| Faster cryptography | AES-GCM and SHA-256 already run on the processor's own instructions | A profile shows the cryptography itself, not the drives, limiting a backup |
| Splitting `gui/view/strings.go` | Only texts; one place keeps them consistent and easy to review. It is the exception to the 500-line limit of 5.1 | The texts are translated, or the file holds more than texts |
| The Restore backup window on the shared plan window | It is sized by the user, checks while the user types and has its own destination field; sharing more would put options for all three windows on one | The three windows come to work alike |
| One registry for all window procedures | Would put Go objects into `win32`, or top-level windows into `widget`, of safekit, for about 40 lines | — |
| A common core of the three plan views | Couples three views that are tested on their own, for a few lines | Their fields come to match |
| Merging `gui/view` into `gui` | The window's logic would leave its tested package | — |
| Generated Win32 bindings; merging the `win32` wrappers with one caller | Generated code counts too; the wrappers keep `unsafe` in one package | — |

Recorded 2026-12-19, from the rounds after 2.1.0 and 2.2.0; decided by the owner.

## 6. Items

Every finding becomes one item in the plan:

```markdown
**RF-n (P1|P2|P3) Short title.** Evidence: what is wrong, with file:line links or tool output.
Change: what to do (where the work is, not a full design).
Acceptance: how to see it is done (a command, a test, a measurement).
```

- **P1** fixes a defect, a security gap, or something that blocks the other work.
- **P2** removes real cost: duplication, legacy protocol, measurable slowness, missing tests on code that decides correctness.
- **P3** is cleanup worth doing while the code is open anyway.

IDs count on from the last round (section 1) and are grouped by area in blocks of five from the round's first free number (e.g. RF-65 structure, RF-70 dead code, RF-80 tests), leaving gaps for items found later; a carried-over item keeps its ID. Outside its plan, cite an item with its round: "refactoring 2.0 RF-26". An item is never renumbered; a dropped item keeps its ID with "Dropped: <reason>".

## 7. Phases

- **Tooling first.** CI, formatting and broken test tooling come before anything that needs them to be checked.
- **Safety net before change.** Tests that pin current behaviour (fixtures, missing coverage on code the round will change) come before the change.
- **Release fixes early, large diffs late.** User-visible fixes go in a phase that can ship with the next patch release; renames and moves that touch many files come last, so they don't conflict with everything else.
- **Each phase is a series of small commits,** each building and passing, each with one purpose. A phase ends with the baseline commands of section 4 run again and their results added to the plan.

## 8. Closing a round

A round is done when every P1 and P2 item is done or dropped with a reason, and the round's own "Done when" list holds. Then:

1. Run the baseline (section 4) once more and record it as the round's result in the plan.
2. Copy the unfinished items (P3, and parts of P1 or P2 items that were explicitly deferred), with their evidence re-checked, into a "Carried over" section at the end of the plan; the next round starts from there.
3. Update this document with what the round taught: a new checklist point for a kind of finding the checklist missed, a new standing constraint, a better command.
4. Mark the plan "Done <date>" in `docs/README.md`.
5. Right after the next release, put into the new `PLAN.md` the next round's plan from the template (section 9), with this round's result as its first baseline column and its carried-over items, which keep their IDs.

## 9. Template for a round's plan

```markdown
# Refactoring: <goal of the round>

| | |
|---|---|
| Status | Proposed <date> |
| Follows | [SPEC-refactoring.md](SPEC-refactoring.md) |
| Baseline | `<branch>` at `<commit>` |
| Branch | `dev` |
| Scope | <areas; what is explicitly not touched> |

## 1. Purpose
<state of the code in two sentences; what this round is after>

## 2. Baseline (measured <date>)
<the table of section 4, one column per round>

## 3. Constraints
The standing constraints of SPEC-refactoring section 2 apply. <added constraints, if any>

## 4.-n. Items by area
<RF items in the format of section 6>

## n. Found during the work
<items found after the plan was agreed, with IDs from the next free number; a defect found by a test of the round is a P1 or P2 item like any other>

## Phases
| Phase | Items | When | Why then |

## Open questions
<decisions for the owner; the plan works with either answer>

## Not part of this round

## Done when

## Carried over (filled in when the round closes)
```
