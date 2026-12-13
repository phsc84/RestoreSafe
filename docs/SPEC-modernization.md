# Specification: RestoreSafe — Win32 pointer fix, title bar color, GUI technology decisions

| | |
|---|---|
| Status | Agreed 2026-12-04. Part A: [PLAN-refactoring](PLAN-refactoring.md) RF-129 (phase 2b), implemented 2026-12-10, not released. Part B: RF-130 (phase 6, after the window's restructuring), implemented 2026-12-12, not released. Part C: recorded in SPEC-gui on 2026-12-04. |
| Target | Part A: the next release after 2.1.2 (2.1.3 or 2.2.0). Part B: the release after phase 6. |
| Builds on | [SPEC-gui.md](SPEC-gui.md) 3.1 (Theme), 3.3 (visual language), decision 4 (dark mode), 18.2 G1 (own Win32 wrapper) |
| Dependencies | None new: Win32 through `golang.org/x/sys/windows`, no cgo. New DLL import: `dwmapi.dll` (part B) |

## 0. Summary

A review of the GUI (2026-12-04) asked whether RestoreSafe's Win32 frontend is still current, whether it should move to WinUI 3, and what is left to modernize. Result: the frontend is already current; RestoreSafe stays as it is in features. This spec holds everything that came out of the review:

- **Part A, bug fix (required):** the in-house Win32 wrappers pass Go pointers to Windows as `uintptr` without telling the compiler. That is undefined behaviour under Go's `unsafe.Pointer` rules. One compiler directive per wrapper fixes every call site. Found while reviewing leantools, which already does this.
- **Part B, cosmetic (small):** the title bar takes the color SPEC-gui 3.3 already specifies.
- **Part C, decisions:** no WinUI 3, no dark mode, no Mica, fixed accent color, with the reasons, and the edits to SPEC-gui that record them.

Part A is a correctness fix, not a change of the application, so it fits the goal of keeping RestoreSafe unchanged. It comes before the restructuring of the window (PLAN-refactoring phase 5), which moves and adds calls to these wrappers; the test of A.4 then guards them. Part B comes after it, since phase 5 gathers the creation of the windows in fewer places.

### 0.1 Already in place (no work)

| Item | Where |
|---|---|
| Common controls 6 | `build/RestoreSafe.manifest` |
| Per-monitor DPI awareness v2, rescaling on `WM_DPICHANGED` | manifest, `internal/gui/app.go`, `dialogwin.go` |
| Segoe UI Variable Text, Segoe Fluent Icons glyphs, Consolas | `internal/gui/widget/theme.go`, `fonts.go` |
| Fluent-style visual language: cards, 8/4 px radii, accent button, sidebar with accent bar, focus outline after keyboard use | SPEC-gui 3.3, `widget/` |
| Owner-painted buttons, custom-drawn list views and header | `widget/button.go`, `widget/header.go`, `table.go` |
| High contrast mode with system colors, switched live | `widget/contrast.go`, `app.go` (`WM_SETTINGCHANGE`) |
| Rounded window corners | Provided by Windows 11 for every top-level window |

## Part A — Pointer arguments in Win32 wrappers

### A.1 Problem

Go allows converting an `unsafe.Pointer` to `uintptr` in a call argument only when the callee is `syscall.Syscall*`, `(*LazyProc).Call` or another function marked `//go:uintptrescapes` (rule 4 of the `unsafe.Pointer` documentation). Only then does the compiler keep the object alive and in place until the call returns.

RestoreSafe's wrappers take plain `uintptr` parameters and call `Proc.Call` / `syscall.SyscallN` themselves. At the call site, the conversion goes into the wrapper, not into the system call, so the rule doesn't apply:

```go
// internal/gui/win32/win32.go
func SendMessage(hwnd HWND, msg uint32, wparam, lparam uintptr) uintptr {
	r, _, _ := procSendMessageW.Call(uintptr(hwnd), uintptr(msg), wparam, lparam)
	return r
}

// internal/gui/win32/menu.go:197
SendMessage(cb, CB_ADDSTRING, 0, uintptr(unsafe.Pointer(UTF16(e))))
```

From the conversion on, the compiler sees only an integer. Two things can then go wrong before Windows reads or writes the memory:

| Case | Example | What can happen |
|---|---|---|
| Temporary heap object, nothing else refers to it | `UTF16(e)` in `ComboSet` (`menu.go:197`), `UTF16(title)` in the folder dialog | The garbage collector may free it; Windows reads freed memory. |
| Local variable on the stack (`&localStruct`) | `LVITEM`, `RECT`, `options`, `item`, `name` out parameters | Calling the wrapper may grow the stack, which copies it; the `uintptr` still points to the old copy. Windows reads stale data or writes into freed stack memory. |

It is rare in practice (small stacks, short window), which is why the tests never caught it, but it is undefined behaviour, and in the worst case it corrupts memory in a process that handles keys and passwords.

### A.2 Affected wrappers

Counted on 2026-12-04 (`dev` at `1f8cb45`):

| Wrapper | File | Call sites with `unsafe.Pointer` |
|---|---|---|
| `SendMessage` | `internal/gui/win32/win32.go:331` | 22 (list views, combo box, edit, rich edit, header, tooltip) |
| `PostMessage` | `internal/gui/win32/win32.go:323` | none today; fixed anyway so a future call is safe |
| `comObject.call` (COM vtable call, variadic) | `internal/gui/win32/folder.go:61` | 5 calls with 6 pointers: folder picker (`GetOptions`, `SetTitle`, `GetResult`, `GetDisplayName`), `access.go:41` (`SetHwndPropStr`, two pointers) |

### A.3 Requirements

| # | Requirement |
|---|---|
| PA-1 | `SendMessage`, `PostMessage` and `comObject.call` get the directive `//go:uintptrescapes` on the line directly before `func` (after the doc comment, no blank line in between). It also covers the variadic `args ...uintptr` of `comObject.call`. |
| PA-2 | No call site changes. The pointed-to objects now escape to the heap; the extra allocation per message is negligible. |
| PA-3 | Any other function in `internal/...` that takes a `uintptr` which callers fill with `uintptr(unsafe.Pointer(...))` gets the same directive. The implementation checks all exported and internal wrappers in `internal/gui/win32` (about 45 functions with `uintptr` parameters) and lists the result in the item's status in PLAN-refactoring. |
| PA-4 | Rule for new code, added to [CONTRIBUTING.md](CONTRIBUTING.md) section 6 (rules of the code): a function that receives a pointer as `uintptr` and passes it to Windows has `//go:uintptrescapes`; otherwise it takes `unsafe.Pointer` and converts inside the call to `Proc.Call`. |

### A.4 Tests

| Test | Requirement |
|---|---|
| A test in `internal/gui/win32` parses the package with `go/parser` and fails if `SendMessage`, `PostMessage` or `comObject.call` lacks `//go:uintptrescapes`. The same test fails for any function whose callers pass `uintptr(unsafe.Pointer(` (found with `go/ast` across `internal/...`) unless it is a `Proc.Call`/`syscall` function or carries the directive. This test is what shows the fix: no run can show that a pointer was freed or moved in time. | PA-1, PA-3 |
| Existing tests and e2e pass unchanged, also with `-race`. `-race` turns on `checkptr`, which checks conversions to `unsafe.Pointer` but not how long the object behind a `uintptr` lives, so it guards against new mistakes of another kind, not this one. | PA-2 |
| Manual: combo box entries, folder picker title and result, list views and the log show correct text (GUIDE-gui-test, existing cases; the CI GUI scripts cover the list views, the plan and the result cards). | PA-2 |

### A.5 Changelog

Under Unreleased: `Fixed: text and data passed to Windows controls could in rare cases be read from memory that was already freed or moved.`

## Part B — Title bar color

SPEC-gui 3.3 puts the title bar on *Surface, secondary* (`#F0F2F5`), like the sidebar. The code sets no DWM attribute, so every window shows the Windows default title bar.

### B.1 Requirements

| # | Requirement |
|---|---|
| TB-1 | Every top-level window sets `DWMWA_CAPTION_COLOR` (35) to the palette's *Surface, secondary* and `DWMWA_TEXT_COLOR` (36) to the palette's `Text`, right after `CreateWindowEx` and before it is shown, so it never appears with the default title bar first. Windows: main window, Create backup and Restore backup windows, plan, verify and credential dialogs, details window, and every other window made through `dialogwin.go`. |
| TB-2 | In high contrast mode both attributes are `DWMWA_COLOR_DEFAULT` (`0xFFFFFFFF`), so Windows draws the title bar in system colors. |
| TB-3 | When the palette changes (high contrast on or off, the existing `WM_SETTINGCHANGE` path in `app.go` and `shell.go`), TB-1 or TB-2 is applied again to every open top-level window. |
| TB-4 | `DWMWA_BORDER_COLOR` (34) is not set, so the window border keeps the Windows setting (accent color on borders, or none). |
| TB-5 | A failing `DwmSetWindowAttribute` call is ignored (debug log only). The window works as before with the default title bar. |
| TB-6 | `TaskDialog` windows keep the Windows default title bar; they are owned by comctl32 and not changed. |

### B.2 Code changes

| Package | Change |
|---|---|
| `internal/gui/win32` | `dwmapi.dll` with `DwmSetWindowAttribute` (pointer to the value converted directly in the `Proc.Call`, see PA-4); constants `DWMWA_BORDER_COLOR`, `DWMWA_CAPTION_COLOR`, `DWMWA_TEXT_COLOR`, `DWMWA_COLOR_DEFAULT`. Colors are `COLORREF` (`0x00BBGGRR`), the same layout as `widget.Color`. |
| `internal/gui/widget` | `ApplyFrame(hwnd, palette, highContrast)`: one place for TB-1, TB-2, TB-5. |
| `internal/gui` | Call `ApplyFrame` where the windows are created, which phase 5 of PLAN-refactoring gathers (today `app.go`, `dialogwin.go` and `details.go`), and for every open top-level window in the palette-change path (TB-3). |

### B.3 Tests

| Test | Kind | Requirement |
|---|---|---|
| `ApplyFrame` passes the palette colors in light and `DWMWA_COLOR_DEFAULT` in high contrast (through a fake of the DWM call). | Automated | TB-1, TB-2 |
| Every window opens with the light-gray title bar, without a flash of the default color. | Manual | TB-1 |
| High contrast on and off while RestoreSafe is open, with the main window and a dialog open: title bars follow. | Manual | TB-2, TB-3 |
| With "Show accent color on title bars and window borders" turned on in Windows: the title bar stays light gray, the border shows the accent. | Manual | TB-1, TB-4 |
| 100 %, 150 % and 200 %, and moving between monitors: title bar text stays sharp and readable. | Manual | TB-1 |

Add the manual tests to [GUIDE-gui-test.md](GUIDE-gui-test.md).

### B.4 Changelog

Under Unreleased: `Changed: the title bar has the color of the sidebar.`

## Part C — Decisions

| # | Topic | Decision | Reasons |
|---|---|---|---|
| C1 | WinUI 3 | No. Native Win32 stays (SPEC-gui G1). | Win32 is not being retired: WinUI 3 desktop apps run on the Win32 app model themselves, and Windows can't drop it without breaking most desktop software. Microsoft's push for WinUI 3 (and whatever Windows 11 27H2 brings, which Microsoft hasn't announced) concerns its own shell, not whether Win32 apps keep working. WinUI 3 officially supports only C# and C++; Go has no supported projection, and the community bridges are immature. A switch would mean a new C# or C++ frontend, an interop layer to the Go core (c-shared DLL or IPC), two toolchains in CI and shipping the Windows App SDK runtime: several weeks of work, a larger app, and secrets in strings of another runtime instead of zeroable buffers (SPEC-gui 13). |
| C2 | Dark mode | Not planned; light only. Replaces SPEC-gui decision 4 ("later"). | RestoreSafe is opened now and then for a backup, restore or verification, not looked at for hours, so a light window in a dark Windows costs little. Win32 common controls have no supported dark mode: it would take custom drawing of check boxes, links and the progress bar, replacing every `TaskDialog` (about 10, no dark mode at all) with own dialogs, including the password and recovery-code prompts, and undocumented `uxtheme.dll` exports for menus and scroll bars, which a Windows update can break. About 7 to 10 evenings of work and a regression risk in security-critical dialogs, for a cosmetic gain, against the goal of a small application that stays unchanged. High contrast stays supported. |
| C3 | Mica / Acrylic backdrop | No. | The client area is painted opaque with GDI, so Mica would only show in the title bar, where Part B already sets the color. A real Mica window needs a transparent, composited client area, which GDI and the common controls don't support. |
| C4 | Windows accent color | No; the accent stays the fixed value of SPEC-gui 3.3. | Its contrast with white text isn't guaranteed, and the primary button must always be readable. |

## Documentation updates

| File | Change | When |
|---|---|---|
| `docs/SPEC-gui.md` | **Status table:** "Planned" row becomes "Later: editing the configuration (decision 1). Dark mode is not planned (decision 4, 2026-12-04)." **3.1 Theme row:** "Light only (decision 4). High contrast mode uses system colors only." **3.3:** remove the "Dark (later)" column and the dark accent text value `#6CB0F5`; remove the sentence allowing the Windows accent color (C4). **Decision 4:** "Dark mode (revised 2026-12-04): not planned, light only", with the reasons of C2. **18.2 G1:** add "WinUI 3 was reviewed on 2026-12-04 and rejected (SPEC-modernization.md, C1)." | Done 2026-12-04 (Part C) |
| `docs/SPEC-gui.md` | **3.1 Theme row:** add "The title bar takes the secondary surface color (SPEC-modernization.md)." | With Part B |
| `docs/CONTRIBUTING.md` | Rule PA-4. | Done with Part A (RF-129) |
| `docs/GUIDE-gui-test.md` | Manual tests of B.3. | With Part B |
| `CHANGELOG.md` | A.5 and B.4, under Unreleased. | With each part |

When both parts have shipped, the status line says so; like a plan, the spec can then be deleted, its decisions being in SPEC-gui.

## Effort

Part A: about an hour, most of it the AST test. Part B: a few hours. Part C: documentation only.
