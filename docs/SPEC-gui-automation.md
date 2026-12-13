# Specification: GUI test automation

| | |
|---|---|
| Status | Agreed 2026-12-11. Built: the comparison of two builds by the screenshots of the GUI scripts (sections 2 to 4). Not built: the gallery (section 5) and structure snapshots (section 6) |
| Builds on | [SPEC-gui.md](SPEC-gui.md) 16, [SPEC-ci.md](SPEC-ci.md), [scripts/gui-test](../scripts/gui-test/README.md) |
| Dependencies | Go standard library and Windows PowerShell 5.1; nothing in the release binary |

## 1. Goal

Looking at every page and dialog in every state, at several scalings, is the most expensive part of a release. A release without visible changes should need no visual review; one with visible changes, a review of the changed screenshots only. Whether a change is *right* stays for a person, as do YubiKey and Windows Security prompts, how Narrator sounds, and the usability session.

## 2. Principle

`go run ./tools/ci visual` builds two binaries, **A** (base, e.g. the last release) and **B** (the working tree), takes the same screenshots of both in one run on the same machine, and reports what differs. Comparing with the previous build instead of stored images removes the usual false alarms (a Windows update, fonts, ClearType, another machine), which affect A and B alike.

| Flag | Default | Meaning |
|---|---|---|
| `-base` | newest release tag | Build A |
| `-head` | working tree | Build B |

It takes over mouse and keyboard for about 4 minutes and isn't part of `ci.yml`. It reports FAIL whenever something visible changed; a person decides from `<out>/visual/report/report.html`, which shows A, B and the difference of each changed shot.

## 3. Screenshots

- A shot has a stable ID, its file name: `<source>/<screen>@<dpi>`, e.g. `shots/plan-1@144` (`-ShotNames stable`), so a step inserted later doesn't rename the others.
- **VP-1:** PNG in physical pixels, cropped to the visible frame, taken with `PrintWindow(PW_RENDERFULLCONTENT)`.
- An unchanged build has to give identical pixels. `Save-StableShot` therefore parks the mouse, draws the title bar inactive, hides focus outlines and access-key underlines, and repeats until two shots in a row are equal. Both builds run in the same directory, since its path shows in the windows.

## 4. Comparison: `tools/visualdiff`

| # | Requirement |
|---|---|
| VD-1 | Each ID is identical, changed (also in size), added, removed or unstable. |
| VD-2 | Identical means equal pixels, without a tolerance: GDI on one machine is exact, and a tolerance would hide shifts of one pixel, which are what scaling defects look like. |
| VD-3 | Masks: rectangles in DIP that are left out, in `testdata/visual/masks.txt` with a reason each. |
| VD-4 | A changed shot gets an image of the difference, its bounding box and the number of changed pixels. |
| VD-5 | Shots of the same screen with the same difference are one group in the report. |
| VD-6 | Exit code 0: all identical; 1: something differs; 2: error. |

**Noise baseline.** The times shown in the windows ("today, 18:26") differ between any two runs. So A runs twice; what differs between its two runs is noise, widened by 40 DIP sideways and 3 DIP up and down, and left out of the comparison with B. The report shows it in blue with its number of pixels, so a large area is noticed. Two things it can't catch: the title bar, which Windows draws by the real activation state (masked), and the free space of the drive when it crosses a rounding step between A and B (seen in the report as such).

## 5. Not built: the gallery

A test-only program that opens every page and dialog directly from view models, without running a workflow. It reaches states that are slow or impossible to reach by clicking (a run at 43 %, a damaged set, two YubiKeys), needs no masks, and can render every scaling on one monitor. Estimated at 4 to 6 evenings.

| # | Requirement |
|---|---|
| VC-1 | It lives in `cmd/rsgallery` and in files with the build tag `gallery`; a test fails when the release build contains any of it. No environment variable, hidden flag or fake clock in the release binary: RestoreSafe handles keys and passwords. |
| VC-2 | The window code gets one seam that opens a page or dialog with a given view, behind the same tag. First check how much code that needs: over about 200 lines, drive the window through the flow bridge with fake workflows instead. |
| VC-3 | The catalog is a Go table: screen, state, fixture, actions. `now`, sizes, free space and speed are fixed. |
| VC-4 | A test compares the catalog with the view constructors of `gui/view` and fails on a screen without a shot. |
| DP-1 | With the tag, `win32.DpiForWindow` returns the scaling the gallery sets: 96, 120, 144, 168, 192 and 240 dpi, default and minimum window size, and dialogs on a work area of 1366 × 768. |

Limits: check boxes, scroll bars, the title bar and task dialogs follow the real scaling, and high contrast is a setting of the system, so a gallery can only give RestoreSafe's own drawing those colors. The check by hand stays: change the scaling in Windows Settings with the main window and a dialog open ([GUIDE-gui-test.md](GUIDE-gui-test.md) section 8), which takes the same path as moving to another monitor. Virtual monitors, a VM or scripted scaling changes aren't worth their cost: scaling defects are cosmetic and can't affect a backup.

A base build made before the gallery exists gives script shots only; gallery shots then count as added.

## 6. Not built: structure snapshots

A text file per shot that says *what* changed: one line per control with its role, name, `AutomationId`, access key, state and bounds in DIP, and the Tab order of the page. `Accessibility.ps1` already reads these facts, and `visualdiff` compares text files as it does images.

- Within one build, the files of a screen must be equal at every scaling, up to 1 DIP of rounding: a difference is a scaling defect.
- At every scaling, no control lies outside its window or over another, and no text is cut off.
