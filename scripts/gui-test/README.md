# GUI test scripts

PowerShell tools that drive the RestoreSafe window like a user: they click buttons, fill dialogs, read control texts, and take screenshots (section 5 of [docs/SPEC-test.md](../../docs/SPEC-test.md)). They support the manual checklist in [docs/GUIDE-test.md](../../docs/GUIDE-test.md); they are not part of `go test`.

Controls are found by their control ID, which is also their UI Automation `AutomationId` (table `$Ids` in `GuiDriver.ps1`; a Go test in `internal/gui` keeps it equal to the code). Windows are found by class: `RestoreSafeMainWindow`, `RestoreSafePlan`, `RestoreSafeVerify`, `RestoreSafeRestore`, `RestoreSafeInputDialog`, `RestoreSafeDetails`, `RestoreSafeConfigEditor`, `RestoreSafeConfigNotice`, and `#32770` for task dialogs.

| Script | Use |
|---|---|
| `GuiDriver.ps1` | Helpers, dot-sourced by the other scripts: find windows and controls, click, switch pages, select list items and read their rows (MSAA), read labels, fill and answer credential dialogs, click task-dialog buttons, save a screenshot. |
| `Smoke-BackupRestore.ps1` | Two backups through the Create backup window (a full, then differentials), a restore of one folder of the newest run through the wizard, a verification of the newest run; compares the restored folder with its source. Checks that no label lies over a control of a result card. Exit code 0 on success. Password-only configurations (it cannot answer YubiKey prompts); it handles new-key setup and a recovery code. `-ShotNames stable` names the shots by step instead of numbering them, and takes them with `Save-StableShot` (see below). |
| `Check-Interactions.ps1` | On the setup the smoke test leaves: **Full backup instead** and **Back to plan** in the Create backup window (BP-4), Cancel there writes no backup file (BP-6), a wrong password and then the right one through a verification (CR-1), a return to the window after a valid and after an invalid change of `config.yaml`, which it puts back afterwards (ST-2), a wrong and a right value saved in the configuration editor (ST-12, ST-13), and a backup moved away and back while the window is in the background (OV-8). Exit code 0 when every check passes. |
| `Check-LiveLog.ps1` | Show log while a backup runs (BR-7): the log window opens at the end of the log, gets the lines of the next folder and stays at the end, and its title counts the time of the run. Needs a password-only configuration with at least two source folders, the one before the last large enough to open the log while it is backed up (the README demo's Pictures, with a backup directory of its own). Writes a backup. Exit code 0 when every check passes. |
| `New-TestCondition.ps1` | Copies a smoke-test setup and turns the copy into a condition of spec 3.5 and 11.8 (`-Condition BaseMissing`, ...; the names of the Go fixtures). |
| `Check-States.ps1` | For every condition: makes it, starts RestoreSafe, compares the hero's title and primary action with the expected ones, saves a screenshot. Exit code 0 when all match. |
| `Accessibility.ps1` | Library: `Show-Accessibility` (role, name, AutomationId, access key of every control, as screen readers see them), `Test-AccessKeys`. As a check: walks the pages, the Create backup window and the wizard and reports buttons without access keys and duplicate access keys, and labels that lie over a control (a label with a tooltip takes the clicks of a button under it). |
| `README-Screenshots.ps1` | The five screenshots of the README in `docs\images`, cropped to the visible frame and scaled by 0.667 (taken at 150 %): a full backup (screenshot while it runs), then the differentials (screenshot of their Create backup window; each source folder gets a copy of its newest file, removed at the end), then the Create backup page, the Restore backup page and the Restore backup window. Needs a password-only configuration whose backup directory doesn't exist yet; restores nothing. |

## Examples

Run them from Windows PowerShell 5.1 in an interactive session. Use a test configuration and directories, never your real backups: a password-only `config.yaml` with two small source folders, e.g. in `sandbox\gui-test\`.

```powershell
cd scripts\gui-test
$exe = "C:\dev\RestoreSafe\sandbox\RestoreSafe.exe"
$cfg = "C:\dev\RestoreSafe\sandbox\gui-test\config.yaml"

# Smoke test with screenshots of every step (the restore destination must not exist).
.\Smoke-BackupRestore.ps1 -Exe $exe -Config $cfg -Password "correct horse battery" `
    -RestoreTo C:\dev\RestoreSafe\sandbox\gui-test\restored -ScreenshotDir C:\dev\RestoreSafe\sandbox\gui-test\shots

# Full backup instead, a wrong password and the returns to the window, on the smoke test's backups.
.\Check-Interactions.ps1 -Exe $exe -Config $cfg -Password "correct horse battery"

# Show log follows a running backup (a copy of the README demo's config.yaml
# with a backup directory of its own).
.\Check-LiveLog.ps1 -Exe $exe -Config C:\dev\RestoreSafe\sandbox\livelog\config.yaml -Password "correct horse battery"

# Every status condition, from the smoke test's backups.
.\Check-States.ps1 -Exe $exe -Config $cfg -Out C:\dev\RestoreSafe\sandbox\gui-test\states

# Access keys of all pages and dialogs.
.\Accessibility.ps1 -Exe $exe -Config $cfg

# The README screenshots, from a configuration whose backup directory
# doesn't exist yet and with a source folder of about 1 GB. Build with
# build-dev.ps1 -ReleaseVersion first: the window title shows the version.
.\README-Screenshots.ps1 -Exe $exe -Config C:\dev\RestoreSafe\sandbox\readme-demo\config.yaml `
    -Password "correct horse battery"
```

The release gate (SPEC-test 8) runs `Smoke-BackupRestore.ps1`, `Check-Interactions.ps1` and `Check-States.ps1` at 100 % and 150 % display scaling.

## Shots for the visual comparison

`go run ./tools/visual` runs build A and build B through `scripts/ci/gui-smoke.ps1` and compares their shots with `tools/visualdiff` ([SPEC-test.md](../../docs/SPEC-test.md) section 6). For a comparison to show only what the build changed, every shot is taken with `Save-StableShot` and `-ParkMouse` (`GuiDriver.ps1`): the mouse parked in the screen's corner, focus outlines and access-key underlines hidden, the title bar drawn inactive, the window repainted, and shots taken until two in a row are equal; a shot that never settles is marked `<name>.unstable`. The file name gets the window's DPI (`plan-1@144.png`). What still differs between two runs of the same build is the time of the run that the windows show ("today, 18:26"); `visual` runs build A twice and masks what differed. Outside the comparison, the scripts leave the mouse where it is, so a shot can show the control under it in its hover state.
