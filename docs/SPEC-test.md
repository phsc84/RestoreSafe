# Specification: Tests

| | |
|---|---|
| Status | Living. Section 9 is planned, not built |
| Covers | What RestoreSafe's tests must catch, which kinds there are, when each runs, and the rules for writing them |
| How to | Run and fix a CI job: [GUIDE-ci.md](GUIDE-ci.md). Test the window by hand: [GUIDE-gui-test.md](GUIDE-gui-test.md). Drive the window by script: [scripts/gui-test](../scripts/gui-test/README.md). Measure throughput: [GUIDE-development.md](GUIDE-development.md) section 11 |

## 1. What the tests are for

RestoreSafe is worth nothing when a backup can't be restored. The tests focus on these risks, in this order:

1. **A backup is lost or wrong:** damage that isn't noticed, a restore that differs from its source, retention that deletes too much, a format that a later version can't read.
2. **The window says something that isn't true:** a green hero while a full backup is missing, a plan that promises a differential where the run writes a full.
3. **A secret leaks, or something stays half done:** a password in a Go string, parts left behind by a cancelled run, a question answered twice.
4. **It is hard to use:** missing states, controls the keyboard doesn't reach, layouts that break at other scalings.

## 2. Kinds of tests

| Kind | Where | Finds |
|---|---|---|
| Unit tests | next to the code | Rules and limits of one package |
| End-to-end tests | `internal/e2e` | Whole workflows on real files, without the window |
| Format fixtures | `internal/format/testdata` | A change that breaks backups already written |
| Fault matrix | `internal/e2e/doc.go` | Damage, full disk and cancel in every phase, a test per fault and operation |
| Fuzzing | `fuzz_test.go` | Crashes on bytes from a backup directory or a file |
| Race detector | all Go tests, in CI | Unsafe access from two goroutines |
| View tests | `internal/gui/view`, `internal/gui/flow` | What each page and dialog shows, without a window |
| Rule tests | `internal/architecture` and others | Broken layers, messages against the writing rules, unsafe pointers |
| GUI scripts | `scripts/gui-test` | The real window: backup, restore, verify, the hero of each condition |
| Comparison of two builds | `tools/ci visual` (section 6) | Every visible change, wanted or not |
| Throughput | opt-in benchmarks | A backup or restore that became slower |
| Manual tests | GUIDE-gui-test | What only a person or real hardware can judge |

## 3. What runs when

| When | What |
|---|---|
| While working | The tests of the changed package |
| Every push | `go run ./tools/ci fast` (static analysis, tests, coverage floors), by the pre-push hook; then all five CI jobs on GitHub: also race, fuzzing and the GUI scripts at 100 % |
| A change of the window | The GUI scripts, the comparison with the last commit, the rows of the checklist it touches |
| A release | The release gate (section 8) |
| A refactoring round | The baseline of [SPEC-refactoring.md](SPEC-refactoring.md) section 4, with throughput against the last release |

## 4. Rules for Go tests

**Always covered**

- The fixtures of the format restore bit-exact. They are added to, never edited.
- Every field and rule of core spec 4 and 5: a flipped bit, a swapped section or slot, a missing, extra or truncated part fails with an error that names it. A parser of untrusted bytes has a fuzz target.
- Full and differential restores equal the source in content, times and attributes after every kind of change (core spec 6.8), also with a recovery code and, with fake FIDO2 functions, in the YubiKey modes.
- Each rule of type selection (core spec 6.1) and retention (core spec 9) at its limits, above all what holds retention back. A deletion by hand (core spec 9.1) deletes exactly the list the user confirmed, a full backup with its chain, and never leaves a differential without its full backup, also when it fails or is cancelled.
- A cancelled, failed or killed run leaves no set that counts as complete and no restored folder under its final name (core spec 7.2.1).
- What the plan shows is what happens: the planned type per folder equals the sets written, the retention preview the sets deleted, the Delete window the sets a deletion deletes.
- Key material and passwords are zeroed on every path. A manifest of a million entries stays within the memory of core spec 5.3.

**How tests are written**

- A test that covers a requirement names its ID (`// OV-3`). A new problem code gets a condition in `internal/testutil/scenario`, which builds a backup directory from real sets and damages it. A new text passes `checkWriting` or `testutil.CheckMessage`.
- What the window shows is computed by plain functions in `gui/view`, the lifecycle of an operation in `gui/flow`; tests call them directly. The window code only renders and forwards input.
- `now` is a parameter. No test sleeps, depends on today's date, or changes process-global state while running in parallel. Inputs that decide which branch runs are fixed, not random.
- No test depends on the machine: the CI runner is elevated and has no YubiKey, the development PC the opposite. Code that behaves differently with other rights or without a device is tested both ways.
- Coverage counts only a package's own tests. The floors in `scripts/ci/test-coverage-floors.txt` follow the CI numbers and aren't lowered to let a change through.

## 5. GUI scripts

`Smoke-BackupRestore.ps1`, `Check-Interactions.ps1` and `Check-States.ps1` drive the real window as a user does and find controls by their ID, not their text. CI runs them at 100 %, the development PC at 150 %. Clicks alone don't show everything: a change behind an open dialog, and what happens when the focus leaves and returns, need a check of their own.

## 6. Comparing two builds

`go run ./tools/ci visual` builds **A** (`-base`, default the newest release) and **B** (`-head`, default the working tree), takes the same screenshots of both in one run on the same machine, and reports what differs. A release without visible changes so needs no visual review. Comparing with the previous build instead of stored images avoids false alarms from a Windows update, fonts or another machine, which affect A and B alike.

It takes over mouse and keyboard for about 4 minutes and isn't part of `ci.yml`. It reports FAIL whenever something visible changed; a person decides from `<out>/visual/report/report.html`, which shows A, B and the difference.

**Screenshots.** A shot has a stable name with its scaling, e.g. `shots/plan-1@144`, so a step inserted later doesn't rename the others. It is a PNG in physical pixels, cropped to the visible frame. An unchanged build has to give identical pixels: `Save-StableShot` parks the mouse, draws the title bar inactive, hides focus outlines and access-key underlines, and repeats until two shots in a row are equal. Both builds run in the same directory, since its path shows in the windows.

**Comparison** (`tools/visualdiff`):

| # | Requirement |
|---|---|
| VD-1 | Each shot is identical, changed (also in size), added, removed or unstable. |
| VD-2 | Identical means equal pixels, without a tolerance: GDI on one machine is exact, and a tolerance would hide shifts of one pixel, which are what scaling defects look like. |
| VD-3 | Masks: rectangles in DIP that are left out, in `testdata/visual/masks.txt` with a reason each. |
| VD-4 | A changed shot gets an image of the difference, its bounding box and the number of changed pixels. |
| VD-5 | Shots of the same screen with the same difference are one group in the report. |
| VD-6 | Exit code 0: all identical; 1: something differs; 2: error. |

**Noise baseline.** The times in the windows ("today, 18:26") differ between any two runs. So A runs twice; what differs between its two runs is noise, widened by 40 DIP sideways and 3 DIP up and down, and left out of the comparison with B. The report shows it in blue with its number of pixels, so a large area is noticed. Two things it can't catch: the title bar, which Windows draws by the real activation state (masked), and the free space of the drive when it crosses a rounding step between A and B.

## 7. Manual tests

[GUIDE-gui-test.md](GUIDE-gui-test.md) holds what automation can't judge: real YubiKeys and Windows Security prompts, Narrator, high contrast, changing the scaling, pulling a drive or network cable, logging off during a backup, and the usability session. It is a guide of what to test, not a record of results. A row that a script could cover gets a script.

A check that needs a person or hardware for one item of a plan names who does it and before which release, in the item itself.

## 8. Release gate

A release ships only when all five CI jobs are green and every dependency and tool is up to date (CONTRIBUTING section 7). One that changes the window also needs:

- the GUI scripts pass at 100 % and 150 %;
- the rows of the checklist that the changes touch are tested by hand (all rows for a major release or a redesign of the window), or accepted with a reason;
- the usability session, when one is due (GUIDE-gui-test section 10), found no task that failed.

After the build, the ZIP is downloaded from the draft release and tested before it is published ([GUIDE-development.md](GUIDE-development.md) section 13).

## 9. Planned

### 9.1 Gallery

A test-only program that opens every page and dialog directly from view models, without running a workflow. It reaches states that are slow or impossible to reach by clicking (a run at 43 %, a damaged set, two YubiKeys), needs no masks, and can render every scaling on one monitor. Estimated at 4 to 6 evenings.

| # | Requirement |
|---|---|
| VC-1 | It lives in `cmd/rsgallery` and in files with the build tag `gallery`; a test fails when the release build contains any of it. No environment variable, hidden flag or fake clock in the release binary: RestoreSafe handles keys and passwords. |
| VC-2 | The window code gets one seam that opens a page or dialog with a given view, behind the same tag. First check how much code that needs: over about 200 lines, drive the window through the flow bridge with fake workflows instead. |
| VC-3 | The catalog is a Go table: screen, state, fixture, actions. `now`, sizes, free space and speed are fixed. |
| VC-4 | A test compares the catalog with the view constructors of `gui/view` and fails on a screen without a shot. |
| VC-5 | With the tag, `win32.DpiForWindow` returns the scaling the gallery sets: 96, 120, 144, 168, 192 and 240 dpi, default and minimum window size, and dialogs on a work area of 1366 × 768. |

Limits: check boxes, scroll bars, the title bar and task dialogs follow the real scaling, and high contrast is a setting of the system, so a gallery can only give RestoreSafe's own drawing those colors. Changing the scaling by hand with the main window and a dialog open (GUIDE-gui-test section 8) stays; it takes the same path as moving to another monitor. Virtual monitors, a VM or scripted scaling changes aren't worth their cost: scaling defects are cosmetic and can't affect a backup.

### 9.2 Structure snapshots

A text file per shot that says *what* changed: one line per control with its role, name, `AutomationId`, access key, state and bounds in DIP, and the Tab order of the page. `Accessibility.ps1` already reads these facts, and `visualdiff` compares text files as it does images.

- Within one build, the files of a screen must be equal at every scaling, up to 1 DIP of rounding.
- At every scaling, no control lies outside its window or over another, and no text is cut off.
