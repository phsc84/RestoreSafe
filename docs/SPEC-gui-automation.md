# Specification: GUI test automation — visual A/B comparison, structure snapshots, DPI coverage

| | |
|---|---|
| Status | Agreed 2026-12-11 with the review notes of section 7. P1 done except the structure snapshots themselves (SS-1, SS-2): `tools/visualdiff` (V.5, V.6, SS-3), stable shot names (VC-5), `tools/ci visual` (V.7); spike SP-1 for flow shots in 7.1, their noise in 7.2. P2 (gallery, forced DPI) not started. |
| Target | Test tooling only; no change to what RestoreSafe does or shows |
| Builds on | [SPEC-gui.md](SPEC-gui.md) 16 (test plan), [SPEC-ci.md](SPEC-ci.md) (CI runner), [GUIDE-gui-test.md](GUIDE-gui-test.md) (manual checklist), `scripts/gui-test` |
| Dependencies | None new in the release binary. Test side: Go standard library (`image/png`), Windows PowerShell 5.1 (existing). No additional hardware, VM or driver |

## 0. Summary

The manual checklist ([GUIDE-gui-test.md](GUIDE-gui-test.md), about 110 rows) is the most expensive part of a release. Most of its effort goes into two things: **looking** at every page and dialog in every state to see whether something changed, and **setting up displays** at several scaling levels.

This spec adds three building blocks:

| Part | What | Replaces |
|---|---|---|
| **V — Visual A/B** | The same catalog of screenshots is taken from the base build (A, e.g. the last release) and the changed build (B) in the same run on the same machine; a diff tool reports only what changed, as an HTML report. A person reviews the differences, not every screen. | Section 8 "screenshot of every page and dialog reviewed", most "looks right" rows, repeated review at 100/125/150/200 % |
| **S — Structure snapshots** | A text snapshot per page and dialog: UI Automation tree (role, name, AutomationId, access key, enabled, bounds in DIP), Tab order and access keys; diffed A/B like the screenshots. | Parts of section 9 (Tab order, access keys, what Narrator reads), and a readable explanation of many pixel differences |
| **D — DPI coverage** | Every screen rendered at every scaling level from 100 to 250 % with forced DPI inside the test build, on any single monitor; plus one manual scaling change per release for the real `WM_DPICHANGED` path. | Section 8 rows on scaling levels; the move between monitors is reduced to the manual scaling change |

Principle: **automation decides "changed or not"; a person decides "right or wrong", only for what changed.** A release without GUI changes then needs no visual review at all: an empty report is the result.

### 0.1 Already in place (no work)

| Item | Where |
|---|---|
| View models without windows, layout test at 96/120/144/192 dpi, access key test | SPEC-gui 16.3, `internal/gui/view` |
| Window driver by AutomationId, screenshots with `PrintWindow(PW_RENDERFULLCONTENT)` | `scripts/gui-test/GuiDriver.ps1` (`Shot`, `Save-Shot`) |
| Smoke flow with numbered screenshots, every hero state with a screenshot | `Smoke-BackupRestore.ps1 -ScreenshotDir`, `Check-States.ps1` |
| Fixtures for every condition of SPEC-gui 3.5 and 11.8 | `internal/testutil/scenario`, `New-TestCondition.ps1` |
| UIA dump of every control | `Accessibility.ps1` (`Show-Accessibility`) |
| CI job `gui` on the runner (1024 × 768, 100 %) | `tools/ci`, `scripts/ci/gui-smoke.ps1` |
| The DPI of a window is read in one wrapper | `win32.DpiForWindow` (used by `app.go`, `dialogwin.go`, `details.go`, `restoredialog.go`) |

## 1. Goals and non-goals

| # | Goal |
|---|---|
| G1 | A release without visible changes needs no manual visual review. |
| G2 | A release with visible changes needs a review of the changed shots only, at every scaling level and theme, in one report. |
| G3 | Every scaling level is covered without additional monitors or other hardware. |
| G4 | Everything runs locally with one command (`go run ./tools/ci visual …`); GitHub Actions is optional, not required. |
| G5 | Nothing of this ends up in the release binary. |

Non-goals: judging whether a change is *right* (stays human); automated tests of real scaling changes and of setups with several monitors (see D.3); YubiKey and Windows Security prompts (system UI, real hardware, stays manual); Narrator's speech output (the UIA snapshot covers what it reads, not how it sounds); a usability session (16.6); pixel-exact golden images in the repo (see decision X1).

## Part V — Visual A/B comparison

### V.1 Principle

A run builds two binaries, **A** (base: a tag, a commit or `main`) and **B** (head: the working tree or a commit), with `git worktree` into the output directory. Both go through the same shot catalog on the same machine, one after the other, with the same fixtures, theme and scaling. Then each pair of shots is compared.

Comparing against the previous build in the same run, instead of against stored reference images, removes the usual causes of false alarms: a Windows update that changes font rendering, ClearType settings, another machine, another theme. Those affect A and B alike.

### V.2 Shot catalog

A shot has a stable ID: `<source>/<screen>/<state>@<dpi>[+<theme>][+<size>]`, e.g. `gallery/create/BaseMissing@144`, `gallery/plan/new-keys@192+aquatic`, `flow/smoke/07-restore-window@96`. The ID is the file name and the key for the comparison. Two sources:

| Source | How | Covers |
|---|---|---|
| **Gallery** (new, main source) | A test-only program renders every page and dialog directly from view-model fixtures, without running a workflow: it builds the view with `internal/gui/view` from a `scenario` fixture, opens the real window class with that view, waits for paint, takes the shot, closes it. | Every hero variant, every page per condition, the Create backup window per plan variant (BP-4 matrix), the Restore backup window per check result, every credential dialog state (empty, wrong password with attempts left, recovery code shown), progress at fixed values (0 %, mid-step, warnings), every result card, the YubiKey page per diagnosis, log viewer, expanded/collapsed Technical details, tooltips (opened by message, not by hover) |
| **Flow** (existing scripts) | `Smoke-BackupRestore.ps1` and `Check-States.ps1` save their shots with fixed names instead of running numbers. | The real integration: windows reached by clicking, as a user does |

The gallery is the core: it reaches states that are hard or slow to reach by clicking (a run at 43 %, a damaged set, two YubiKeys), and it is deterministic because no workflow runs.

| # | Requirement |
|---|---|
| VC-1 | The gallery lives in `cmd/rsgallery` and in files with the build tag `gallery`. Without the tag, nothing of it is compiled. A test in `internal/architecture` fails if a package of the release build (`go list -deps ./cmd/restoresafe`) imports gallery code. |
| VC-2 | The window code gets one seam to open a page or dialog with a given view instead of one computed from the workflow. Where the seam needs code in the window packages, that code is behind the `gallery` tag as well. |
| VC-3 | The catalog is a Go table (screen, state, fixture, actions such as "expand Technical details", "show tooltip of row 2"). `rsgallery -list` prints the IDs; `rsgallery -run <pattern> -out <dir> -dpi <n> -theme <light\|aquatic\|desert>` takes the shots. |
| VC-4 | Every page, every dialog and every view variant that a test in `internal/gui/view` covers has at least one shot. A Go test compares the catalog with the list of view constructors and fails on a screen without a shot. |
| VC-5 | `Smoke-BackupRestore.ps1` and `Check-States.ps1` get `-ShotNames stable`: file names from the step (`plan-first-backup.png`), not a counter, so that inserting a step doesn't shift every later name. |

### V.3 Determinism

A diff is only useful if an unchanged build produces identical pixels. Sources of noise and how each is removed:

| Source | Measure |
|---|---|
| Current time ("2 hours ago", "Verified 10:42") | The gallery passes a fixed clock (2026-01-15 10:00 local) to the view functions; fixtures use creation times relative to it. Flow shots: shots with dates are masked (V.5) or replaced by gallery shots. |
| Sizes, free space, speed | Fixed in the fixtures (`Storage` with fixed values, progress from a recorded sequence, speed fixed). |
| Caret blink, focus rectangle | Caret hidden (`HideCaret`) before the shot; focus is set explicitly by the catalog entry, never left to chance. Keyboard-cue state (focus outline after keyboard use) is a catalog action, not inherited. |
| Hover | Cursor parked outside the window before each shot; hover states are their own catalog entries, triggered by message. |
| Window position and size | Default size or the minimum size (`+min`), placed at a fixed position on the target monitor. |
| Paint timing | Shot after `RedrawWindow(RDW_UPDATENOW)` and an empty message queue, then a second shot 100 ms later; if they differ, the shot is marked **unstable** (V.5) instead of taking a random state. |
| Fonts, ClearType, theme | Same machine for A and B (V.1). The run records OS build, scaling, ClearType and high contrast state in the report header. |

### V.4 Capture

| # | Requirement |
|---|---|
| VP-1 | Shots are PNG in physical pixels, cropped to the visible frame (`DWMWA_EXTENDED_FRAME_BOUNDS`, as `Save-Shot` does), with the title bar (Part B of SPEC-modernization changes it). |
| VP-2 | Capture with `PrintWindow(PW_RENDERFULLCONTENT)`, which works for windows behind others and partly off screen (large windows at 250 % on a small desktop). |
| VP-3 | The gallery captures in Go (same wrappers as the app, `gallery` tag); the flow scripts keep `GuiDriver.ps1`. Both write the same PNG format (8-bit RGBA, no metadata with times), so equal pixels give equal files. |

### V.5 Comparison: `tools/visualdiff`

A Go program, standard library only.

| # | Requirement |
|---|---|
| VD-1 | Input: directories A and B. Each ID is classified **identical**, **changed**, **added** (only in B), **removed** (only in A), **unstable** (V.3, in A or B) or **size changed** (counts as changed). |
| VD-2 | Identical means byte-equal pixel data. There is no tolerance by default: the renderer is GDI on the same machine, so an unchanged build is pixel-exact. A per-shot tolerance exists only for shots listed in `testdata/visual/tolerance.txt` with a reason. |
| VD-3 | Masks: a shot may have rectangles (in DIP, scaled to its DPI) that are ignored, listed in the catalog with a reason. Goal is zero masks in the gallery; flow shots with times may need them. |
| VD-4 | For each changed shot: a diff image (unchanged pixels greyed out, changed pixels red), the bounding box of the change, and the number of changed pixels. |
| VD-5 | Grouping: shots whose diff is identical across DPIs or themes of the same screen are shown as one group ("Settings page, 15 shots, same change"), so one change appears once and not twenty times. |
| VD-6 | Exit code 0 if everything is identical, 1 if anything changed, was added, removed or is unstable, 2 on error. |

### V.6 Report

A single static HTML file (`<out>/visual/report.html`, images next to it, no external resources, opens offline):

- Header: A and B (ref and commit), date, machine, OS build, displays and their scaling, number of shots per class.
- Filters: class, screen, DPI, theme.
- Per changed shot: A, B and diff side by side; a toggle that alternates A and B in place (the fastest way to see a 1-px shift); zoom to 200/400 % with nearest-neighbour scaling.
- The structure snapshot diff (Part S) of the same screen right below, so a moved button shows "Bounds 120,40 → 120,48" next to the pixels.
- At the bottom: a review list (one line per changed group) that can be copied into the pull request as the record of the review.

### V.7 Command line

`go run ./tools/ci visual [-base <ref>] [-head <ref>] [-matrix quick|full]`

| Flag | Default | Meaning |
|---|---|---|
| `-base` | newest release tag | Build A |
| `-head` | working tree | Build B |
| `-matrix` | `quick` | `quick`: 96 and 144 dpi, light. `full`: 96, 120, 144, 168, 192, 240 dpi; light, Aquatic, Desert; default and minimum size. |

The job is not part of `ci.yml` at first (G4). It joins the release gate (SPEC-gui 16.7) as "`visual -matrix full` against the last release; every changed group reviewed".

## Part S — Structure snapshots

Pixels say *that* something changed; a structure snapshot says *what*. It is also robust against rendering noise and readable in a text diff.

| # | Requirement |
|---|---|
| SS-1 | For every gallery and flow shot, a text file with the same ID (`.uia.txt`): one line per UI Automation element in tree order: control type, name, AutomationId, access key, enabled/disabled, focusable, bounding rectangle in DIP (physical pixels divided by scale, so the files for different DPIs are equal when the layout scales correctly). |
| SS-2 | Per page and dialog, the Tab order as a list of AutomationIds, found by sending Tab from the first control until the focus returns. |
| SS-3 | `visualdiff` diffs the text files like the PNGs and shows a unified diff in the report. |
| SS-4 | **Cross-DPI check** (no A/B needed): within build B, the `.uia.txt` of a screen must be equal across all DPIs, except bounds that differ by at most 1 DIP from rounding. A difference is a scaling defect (a control that doesn't scale, a text cut differently) and fails the run. |
| SS-5 | **Geometry checks** in build B, at every DPI of the matrix: every visible control inside the client area of its window and inside the work area of its monitor; no two interactive controls overlapping; no static text whose UIA bounds are narrower than its measured text (clipped). This is the layout test of SPEC-gui 16.3, now on real windows and real DPIs. |

SS-1 to SS-3 build on `Show-Accessibility` (`Accessibility.ps1`); the gallery writes the same format through its own UIA client in Go or by calling the script.

## Part D — DPI coverage

### D.1 Forced DPI in the gallery

The gallery renders every screen at any DPI on any monitor: in the `gallery` build, `win32.DpiForWindow` returns a value set by the gallery instead of the monitor's DPI. Fonts, `widget.Scale` and layout follow it, so one 100 % or 150 % desktop produces shots for 100, 125, 150, 175, 200 and 250 %.

| # | Requirement |
|---|---|
| DP-1 | The override exists only with the `gallery` tag (VC-1); the release build calls `GetDpiForWindow` as today. |
| DP-2 | The window is created large enough for the forced DPI (default and minimum size in physical pixels at that DPI), even if it extends past the desktop; VP-2 captures it in full. |
| DP-3 | The matrix includes small screens: minimum window size, and the plan and restore dialogs at a work area of 1366 × 768 at 125 % (the "up to the height of the screen" rule of BP-1 and BK-7a), simulated by the work area the gallery passes to the layout. |
| DP-4 | SS-4 (equal structure across DPIs) and SS-5 (geometry) run over all forced DPIs. |

**Limits:** comctl32 and uxtheme draw some parts (check boxes, scroll bars, the title bar, `TaskDialog`) from the real DPI of the window, and system metrics come from the real DPI. Forced-DPI shots are exact for RestoreSafe's own painting and layout, approximate for those system parts. The manual step D.2 covers them at one other scaling level.

### D.2 Manual step per release

One check by hand, already in [GUIDE-gui-test.md](GUIDE-gui-test.md) section 8, stays: with the main window and a dialog open, change the scaling in Windows Settings (e.g. 150 % → 100 % → 200 % → back) and look at both windows after each change. Windows sends the same `WM_DPICHANGED` as when a window moves to a monitor with another DPI, so this one check also stands in for the move between monitors. About two minutes.

### D.3 Not done, with reasons

| Option | Why not |
|---|---|
| Changing the scaling by script (`DisplayConfigSetDeviceInfo`, undocumented) | Tests the same code path as D.2; a tool to build and maintain for a two-minute manual step. |
| Virtual monitors (indirect display driver) in a VM or on the development PC, for setups with several monitors and mixed DPI | The remaining risks (window half on each monitor, dialog on another monitor than its owner, a monitor disconnected) are rare and cosmetic, are fixed by moving the window or restarting, and can't affect a backup. Not worth a driver, a VM and a spike. |
| Additional hardware (second or high-DPI monitor) | The development PC's 4K monitor at 150 % is the daily real-hardware check; D.1 and D.2 cover the other levels. |

## 2. What remains manual

Rows of [GUIDE-gui-test.md](GUIDE-gui-test.md) after this spec, by section:

| Section | Automated by this spec | Stays manual |
|---|---|---|
| 1 Status and Create backup page | Look of every hero and card (V, gallery); layout at every DPI (S, D.1) | Behaviour that needs time or hardware: Overdue with a real day, USB/NAS pulled, OV-8 after 5 minutes, YubiKey rows |
| 2 Backup | Look of plan, credential dialogs, progress, result cards (V) | Clipboard history (Win+V), YubiKey, taskbar progress and flashing (BR-5, BR-8: shell UI) |
| 3 Restore backup page | Look of every set status, log window, Verify window (V); RW-1/BK-7a "same width and order" becomes a cross-window check in S | — mostly covered |
| 4 Restore | Look of every check result (V) | Timestamps and attributes (could move into the smoke test's comparison; separate change) |
| 5 Cancel and close | — | Log off during a backup, disconnect during a backup (behaviour, not look) |
| 6 Settings | Look per configuration (V) | Editor opening |
| 7 YubiKey page | Look of every diagnosis and test result from fixtures (V) | Everything with a real key |
| 8 Display | Every scaling level, minimum size, small screens, high contrast themes: review of changed shots only (V, D.1) | The scaling change by hand (D.2); judging a changed high contrast shot |
| 9 Keyboard and screen reader | Tab order, access keys, element names and order (S) | Listening with Narrator after a change in S |
| 10 Usability session | — | All |

Expected effect: section 8 and the "looks right" parts of 1–7 go from a full pass to "review the report", which is empty when nothing visible changed (G1).

## 3. Phases and effort

| Phase | Content | Effort | Value on its own |
|---|---|---|---|
| P1 | `visualdiff` + report; stable shot names in the two flow scripts; `tools/ci visual` building A and B with `git worktree`; S snapshots from `Accessibility.ps1` | 2–3 evenings | A/B of the existing ~40 flow shots at 100 % and 150 % |
| P2 | Gallery (`cmd/rsgallery`, seam VC-2, fixed clock, catalog, VC-4 test), forced DPI (D.1), high contrast themes, SS-4/SS-5 | 4–6 evenings | Every screen and state at every DPI and theme; the main gain |

## 4. Spikes before implementation

| # | Question | Exit |
|---|---|---|
| SP-1 | Is an unchanged build pixel-exact between two runs (A = B = same commit), for gallery and flow shots, at 96 and 144 dpi? | Yes → VD-2 without tolerance. Unstable shots → find and remove the cause (V.3) before P2 continues. |
| SP-2 | How much window code does VC-2 need, and can it stay behind the `gallery` tag? | Under ~200 lines and tag-only → as specified. More → reconsider building gallery views through the flow bridge with fake workflows instead. |

## 5. Decisions

| # | Topic | Decision | Reasons |
|---|---|---|---|
| X1 | A/B in the same run vs. golden images in the repo | A/B in the same run. | No binary churn in Git; no false alarms from Windows updates, fonts or another machine; works on any PC without "blessing" baselines first. Cost: building twice (seconds) and running the catalog twice (minutes). |
| X2 | Test hooks in the release binary (env variables, hidden flags) | No; build tag `gallery` only, enforced by a test (VC-1). | RestoreSafe handles keys and passwords; a release binary with a "render anything" mode or a fake clock is attack surface and a source of confusion. |
| X3 | Pixel tolerance | None by default (VD-2). | GDI rendering on one machine is deterministic; a tolerance would hide 1-px shifts, which are exactly the defects that DPI bugs produce. |
| X4 | Third-party tools in the repo (image diff libraries, Playwright-like frameworks) | No. Own small Go tools. | Same reasons as for the rest of RestoreSafe: few dependencies, everything readable. |
| X5 | Display lab (scripted scaling changes, virtual monitors, VM) | No. Forced DPI in the gallery plus one manual scaling change per release (D.2). | Decided 2026-12-11: DPI defects are cosmetic and can't affect a backup; the lab's cost (driver, VM, tools, spikes) is out of proportion. See D.3. |

## 6. Documentation updates

| File | Change |
|---|---|
| `docs/SPEC-gui.md` | 16.4: add the gallery and `visual`. 16.7 release gate: "`visual -matrix full` against the last release, every changed group reviewed". |
| `docs/GUIDE-gui-test.md` | Mark rows covered by the report as "review in the visual report"; section 8 reduced to the report review and the scaling change by hand (D.2). |
| `docs/SPEC-ci.md` | New job `visual` (local; optional in CI after P2). |
| `scripts/gui-test/README.md` | Stable shot names. |

## 7. Review notes (2026-12-11)

Points found when the spec was checked before implementation; they refine the parts named, and the implementation follows them.

| # | Part | Note |
|---|---|---|
| R1 | V.7 `-base` | A base build without the gallery (every release up to and including 2.1.3) produces flow shots only. Until a release contains the gallery, A/B of gallery shots needs a base commit after it, which is the case for the refactoring of the window (PLAN-refactoring phase 5): A is the commit before the item. `visual` reports the shots a base can't produce as "added", not as an error. |
| R2 | V.3, VP-1 | The title bar is drawn differently for the active and an inactive window, and which window is active depends on timing and on what the person does meanwhile. Every window is shown without activation (`SW_SHOWNOACTIVATE`) and captured inactive, in A and B alike. The same holds for a button that has the focus or the mouse: the first comparison of two existing smoke runs showed **Start** drawn differently for that reason alone. |
| R3 | V.2 themes, D.1 | High contrast is a system setting: a process can't render itself in Aquatic or Desert. The gallery can give RestoreSafe's own drawing the colors of a high contrast theme (`widget/contrast.go` reads them from `GetSysColor`), but edits, lists, buttons drawn by comctl32 and the scroll bars keep the real system colors. `+aquatic` and `+desert` shots are therefore partial, a stronger limit than the one D.1 names for DPI; judging high contrast stays a manual check after a change in those shots. |
| R4 | V.3, V.5 | Flow shots contain the time of the run ("today, 20:22"), durations, speeds and free space, and A and B run minutes apart. Either masks (VD-3) or a flow mode that works on copies of the same backups, made once before A and B run. The gallery avoids both, which is why it, not the flow, is the main source for the window's refactoring. |
| R5 | Part S | A UI Automation client in Go means COM (`IUIAutomation`) without a library. `Accessibility.ps1` already reads the same facts through MSAA; Part S starts with it (SS-1 to SS-3 allow it) and moves to Go only if the gallery needs it in process. |

### 7.1 Spike SP-1, flow shots (2026-12-11)

`go run ./tools/ci -base HEAD -head HEAD visual` (A and B the same commit; the two binaries are byte-identical, the build is reproducible) on the development PC, 144 dpi, 28 flow shots:

| Run | Identical | Cause of the differences, and the measure |
|---|---|---|
| 1 | 0 of 12 | The work directory's path (`…\visual\A\backups`) is shown in the windows: both builds now run in the same directory, moved to `A` or `B` afterwards. An owner-drawn button missing from a shot taken while it painted: `Save-StableShot` repaints and shoots until two shots in a row are equal (V.3). |
| 2 | 4 of 28 | The title bar drawn active in one run and inactive in the other (R2): `WM_NCACTIVATE` draws it inactive for the shot. |
| 3 | 9 of 28 | Focus outlines and access-key underlines in one run only, depending on keys pressed before: `WM_CHANGEUISTATE` hides them for the shot. |
| 4 | 9 of 28 | Only the time of the run remains: the minutes of "today, 18:26" in 19 shots, at most 1,400 pixels each (R4). |

Result: rendering is pixel-exact; the flow's only noise is the clock. Also found: `Check-Interactions.ps1` lost a click on **Reload** when a health check started between the script seeing the button enabled and the button getting the click; it now clicks again after 5 s (up to three times).

### 7.2 Noise of flow shots (2026-12-11)

Decided by the owner: the flow's run times are masked by a **noise baseline**, not by hand. `visual` runs build A twice (`A`, `A-noise`) before B; whatever differs between the two runs of A is noise, widened by 40 DIP sideways and 3 DIP up and down (a time like "18:26" whose runs differ in the last digit only), and left out of the comparison of A and B. The report names the number of noise pixels of each shot and shows them blue in the diff, so a large noise area is seen. Masks need no coordinates and follow each build's layout.

What the baseline can't catch, because it doesn't change between the two runs of A but can before B:

| Source | Measure |
|---|---|
| The title bar, drawn by DWM from the window's real activation state, which drawing it inactive for the shot doesn't always override | Masked for flow shots in `testdata/visual/masks.txt`; the gallery covers the title bar. |
| Free space of the drive the run works on (the Go build cache and other programs write to it), shown as "307 GB free" and in the storage bar | Not masked. When it crosses a rounding step between A and B, the report shows a few small differences in those places, recognisable as such. The gallery uses fixed storage values. |

Shot IDs of the flow carry the DPI of the window (`shots/plan-1@144`), so that masks given in DIP scale to it. With A and B the same commit, the 28 flow shots were then all identical.
