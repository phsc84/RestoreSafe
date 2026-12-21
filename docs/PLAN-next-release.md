# Plan: The release after 2.2.0

| | |
|---|---|
| Status | Prepared 2026-12-13, right after 2.2.0; Part A built 2026-12-19; Part B done 2026-12-19; owner tests of both done 2026-12-19 and their findings fixed (A.5); SF-20 again 2026-12-21; owner's final test passed 2026-12-21; released as 2.3.0 |
| Part A | Features and gaps: what users will notice (SF items) |
| Part B | The refactoring round ([SPEC-refactoring.md](SPEC-refactoring.md)): what they won't (RF items, from RF-133) |
| Earlier plans | Refactoring round after 2.1.0 (RF-98 to RF-132): `git show v2.2.0:docs/PLAN-refactoring.md`; earlier rounds: the same file at `v2.1.0` and `v2.0.0` |

One commit does one item, and no commit mixes the two parts: Part A changes behaviour on purpose, Part B must not.

# Part A: Features and gaps

SF-1 to SF-13 are what the specification review of 2026-10-24 put into [SPEC-core.md](SPEC-core.md) and [SPEC-gui.md](SPEC-gui.md) and the code doesn't do yet; from SF-16, wishes of the owner. SF-14 and SF-15 shipped with 2.2.0; their numbers aren't reused.

## A.1 Rules

- None of the items changes the backup format; every backup of 2.x stays readable.
- Each item is a commit of its own with its tests and a CHANGELOG entry, since each changes what a user can meet.
- The living specs mark what isn't built with "(not built yet: SF-n)". The commit that finishes an item removes its marks.

## A.2 At a glance

| Item | P | What | Size | Status |
|---|---|---|---|---|
| SF-1 | P2 | A backup proves the key set before it reuses it | Small | Done |
| SF-2 | P2 | Backup sets dated in the future | Medium | Done |
| SF-3 | P2 | A recovery code is checked as it is displayed | Small | Done |
| SF-4 | P2 | A file that changes while it is copied | Small | Done |
| SF-5 | P2 | A restore checks the destination's file system | Medium | Done; owner test 2026-12-19: exFAT passed; FAT32 only by test (A.5) |
| SF-6 | P2 | A verification result belongs to one set, not to a name | Small | Done |
| SF-7 | P3 | Folders that overlap | Small | Done |
| SF-8 | P3 | Creation time and attributes count as a change | Small | Done |
| SF-9 | P3 | A differential restore checks its references first | Small | Done |
| SF-10 | P3 | Retention deletes a chain's full backup last, whatever the clock said | Small | Done |
| SF-11 | P3 | A warning about wrong PINs from the second refusal on | Small | Done |
| SF-12 | P3 | A hint for passwords that are hard to type elsewhere | Small | Done, without the character (GUI 13.1) |
| SF-13 | P3 | A known-answer test for the recovery code | Small, test only | Done |
| SF-16 | P3 | The log window follows a running operation | Small | Done; the window now opens at the end (A.5); script check passed 2026-12-19 |
| SF-17 | P3 | Delete a backup on Restore backup | Large | Done; owner test 2026-12-19 passed (NAS); the window grouped by folder (A.5) |
| SF-18 | P3 | Check on every return, without Refresh and Reload | Medium | Done; screenshots, NAS and scripts 2026-12-19 (A.5) |
| SF-19 | P2 | Say how long a copied recovery code stays on the clipboard | Small | Done; owner test 2026-12-19 passed |
| SF-20 | P2 | Every dependency and tool up to date | Small | Done 2026-12-17; again 2026-12-20 and 2026-12-21 |
| SF-21 | P3 | A restore to a share that keeps no times or attributes | Small | Done; owner test 2026-12-19 passed (NAS) |

SF-16 to SF-19 need their requirements in SPEC-gui first.

P2: a backup or restore can be worse than the user believes. P3: rare, or only a hint.

## A.3 Order

1. **SF-13**, then **SF-1** and **SF-3**: keys and recovery code, the same files.
2. **SF-2** and **SF-10**: how sets are ranked.
3. **SF-4** and **SF-8**: how a source is read.
4. **SF-5**, **SF-9**: restore.
5. **SF-6**, **SF-7**, **SF-11**, **SF-12**, **SF-16**: what the window says.
6. **SF-17**, after SF-10, with its section in the specs first.
7. **SF-18**, on its own: it changes three pages, the screenshots and the scripts.

**SF-19** is small and protects from losing a code: it can go first. **SF-20** goes before everything else, so the items are tested with the new tools, and is checked once more right before the release.

Before the work starts, compare the living specs with the code once more: this list holds the follow-ups the review wrote down, and doesn't prove that there are no others.

## A.4 Items

**SF-1 (P2) A backup proves the key set before it reuses it.** Core 4.4.1, 6.3. Evidence: `obtainKeys` ([keys.go](../internal/workflow/backup/keys.go)) takes the key set of the newest complete set and only unlocks it. The header is plaintext, and a slot that unlocks proves only itself. Someone who can write to the backup directory, but doesn't know the password, can damage the recovery slot in the newest set; every later backup copies it, and the owner learns of it when they need the recovery code. They can't read backups this way, nor add a slot of their own.
Change: after the unlock, decrypt the first manifest chunk of the set the key set was read from. If it fails, stop before anything is written, name the set, and offer **New keys + full backup**.
Acceptance: a test that changes the recovery slot in the newest header: the next backup stops and writes nothing; an untouched set passes; no extra password, YubiKey touch or derivation.

**SF-2 (P2) Backup sets dated in the future.** Core 6.1.1, 9; GUI 11.8 `SET_FUTURE_DATE`. Evidence: nothing in the code compares `created_utc` with the clock. A set written while the PC's clock was wrong ranks as the newest until that date: it stays the source of the keys and the base of the differentials, and retention counts its chain as the newest and deletes good ones.
Change: a set more than 24 hours ahead is neither key source nor base, is reported with its date, and retention neither deletes nor ranks it.
Acceptance: `plan`, `catalog` and `health` tests with a set two days ahead; one 23 hours ahead counts as usual.

**SF-3 (P2) A recovery code is checked as it is displayed.** Core 6.3 step 4. Evidence: `enrollKeySet` proves the recovery slot with the code's bytes in memory, not with the text the user writes down. A fault between the two would show only when the code is needed.
Change: parse the displayed text with the input rules, derive from it, and unlock the slot. It replaces the present check of that slot, so it costs no further derivation.
Acceptance: a test whose display differs from the code by one character: enrollment stops and nothing is written.

**SF-4 (P2) A file that changes while it is copied.** Core 6.5. Evidence: `writeFile` ([build.go](../internal/format/archive/build.go)) notices only a file that shrinks or grows. A program that rewrites a file in place during the copy leaves a mixture of old and new content, with a checksum that matches it.
Change: read size, last-write time and change time from the open handle again after the last byte; a difference makes the file unreadable (`on_unreadable_file`).
Acceptance: a test that rewrites a file of the same size at `testHookCopy`: refused with `fail`, listed with `skip`. The throughput benchmark stays within the variance.
Watch for: log files and databases in use are now reported where they were backed up silently; the CHANGELOG has to say so.

**SF-5 (P2) A restore checks the destination's file system.** Core 7.2. Evidence: nothing reads the file system of the destination. On FAT32, a file of 4 GiB or more fails in the middle of the restore.
Change: FAT32 with a file of 4 GiB or more is an error before anything is written; FAT32 and exFAT get a warning that times are rounded.
Acceptance: tests with a faked file system name. **Owner:** a restore to a FAT32 and an exFAT stick.

**SF-6 (P2) A verification result belongs to one set, not to a name.** GUI 11.4. Evidence: `logging.Fact` has no nonce; facts attach by set name. When the user deletes the newest differential by hand, the next one gets the same number, and can show "Verified" without having been verified.
Change: `set` and `verify` facts carry the first 16 hex digits of the set's nonce; a fact with a nonce counts only for that set, one without (older logs) by name as today.
Acceptance: `health` tests for both; logs of 2.0 to 2.2 read as before.

**SF-7 (P3) Folders that overlap.** Core 6.4.2. Evidence: the backup directory inside a source is left out, but the plan doesn't say so; a source inside the backup directory is accepted and backs up the backups; a source inside another source is backed up twice without a word.
Change: say the first, refuse the second (`SOURCE_INVALID`), report the third as information.
Acceptance: `plan` tests for the three cases, case-insensitive and through a junction.

**SF-8 (P3) Creation time and attributes count as a change.** Core D6, 6.8. Evidence: `unchanged` compares size, last-write time and change time. On NTFS, the change time covers the rest; on FAT and exFAT sources, which have none, a file that only became hidden or read-only keeps its old attributes in the differential.
Change: compare creation time and attributes too.
Acceptance: a test with a change time of 0. The first differential after the update can store such files again; the CHANGELOG says so.

**SF-9 (P3) A differential restore checks its references first.** Core 7.5 step 1. Evidence: an entry that refers to the full backup without a match there is found by `Finish`, after everything was extracted.
Change: check the references after both file lists are read, before the first folder is created.
Acceptance: a test with such an entry: refused, nothing written.

**SF-10 (P3) Retention deletes a chain's full backup last, whatever the clock said.** Core 9. Evidence: `retentionCandidates` ([retention.go](../internal/workflow/plan/retention.go)) returns a chain's sets in the order of the inventory, newest first by creation time. With correct clocks, the full backup comes last; after a clock was set back, it can come first, and an interrupted cleanup leaves differentials that can't be restored.
Change: sort by differential number, highest first, the full backup last.
Acceptance: a test with a differential dated before its full backup. Goes well with SF-2.

**SF-11 (P3) A warning about wrong PINs from the second refusal on.** GUI CR-5. Evidence: `interact.YubiKeyRefusal` has no count, so the dialog can't know. After 8 wrong PINs, the YubiKey can only be reset, which makes the keys unusable.
Change: the question carries the number of refusals in a row; from the second on, the dialog adds the sentence of CR-5.
Acceptance: a `backup` test for the count, a `gui/view` test for the text.

**SF-12 (P3) A hint for passwords that are hard to type elsewhere.** Core 6.6. Evidence: no such hint in the enrollment dialog.
Change: when a new password has a character outside printable ASCII, the dialog says "Make sure you can type é on the PC you'll restore on" and accepts it.
Acceptance: a `gui/view` test. The character is shown, so check it against GUI 13.1 first: a hint without it may be the better choice.

**SF-13 (P3) A known-answer test for the recovery code.** Core 4.4.2. Evidence: the tests of `recovery` compute what they compare with. The alphabet, the checksum and the secret are part of the frozen format.
Change: a test with a fixed code, its check group and its secret, worked out independently of the code.

**SF-16 (P3) The log window follows a running operation.** Evidence: `showLiveLog` ([details.go](../internal/gui/details.go)) reads the lines once.
Change: while the run goes on, the window adds new lines about once a second and stays at the end, as a terminal does. Once the user scrolls up, it stays where they read, until they scroll to the end again. The filter keeps working; when the run ends, the window shows the end and stops. The selection and Copy survive an update. With `log_level: info`, a large folder logs little for minutes: the window then shows how long the run has been going on, so that it doesn't look stuck.
Acceptance: a `gui/view` test for the lines that are added; by script, an open window gets the lines of the next folder.

**SF-17 (P3) Delete a backup on Restore backup.** Evidence: backups are deleted only by retention or in Explorer, where nothing says which full backup a differential needs.
To decide first (a section in SPEC-gui and core 9):
- **What is deleted.** A run, as it is selected, or one folder of it. A full backup takes every differential of its chain with it, also those of later runs: the window names them all, with dates and sizes.
- **The confirmation.** A window that names what is lost, and a field to type in what it asks for. The word must come from the backup, such as its chain ID, not be the same each time, or it becomes a habit. The button stays disabled until it matches; Enter doesn't press it.
- **The last backup.** The last complete backup of a folder needs a stronger sentence. When the newest backup goes, the next one takes its keys from an older one.
- **Safety.** The exclusive lock, as for a backup; not while one runs. Differentials first, the full backup last (SF-10). The log of the deletion stays. The recycle bin isn't offered: a network drive has none, and the files can be too large for it.
- It needs no password, and the window says so: whoever can write to the backup directory can delete the files anyway.
Acceptance: follows from the decisions; at least the chain rule, the lock and an interrupted deletion as tests, and an owner test on a network drive.
Decided by the owner, 2026-12-18: a run as it is selected; the chain ID is typed (the first line's, as a run of differentials of several folders has several); no stronger sentence for the last backup, to be looked at again after the owner tests. Built as core 9.1 and GUI BK-10.

**SF-18 (P3) Check on every return, without Refresh and Reload.** Evidence: since SF-14, a changed config.yaml is read without **Refresh** or **Reload**. Both are left for what changes elsewhere while RestoreSafe is open: a drive or NAS that comes back, backups deleted or copied in Explorer, a source folder renamed. The window notices these on a return only when the last check is older than 5 minutes (`recheckAfter`, [app.go](../internal/gui/app.go), OV-8). Agreed with the owner on 2026-12-13, for after 2.2.0.
Change: check the backups each time the window is activated and no operation runs. Remove **Refresh** on Create backup and Restore backup and **Reload** on Settings. **Check again** stays on the error heroes and on the YubiKey page: a drive can come back while the user looks at the window.
To look at first: a NAS that sleeps is woken by every return; how long a check takes there; whether a list that is rebuilt on every return keeps its selection and scroll position; how a locked or unreadable config.yaml is read again without Reload (Check again on its hero). Texts that name the buttons: "Check the drive, then click Refresh.".
Acceptance: SPEC-gui (OV-8, ST-1, ST-2, YK-2, 11.6, the figures), README with its screenshots, GUIDE-gui-test, and the scripts that click **Reload**; by script, a backup deleted while another window is active is gone from the list on return.
Looked at, 2026-12-19: the list is rebuilt only when the check changed it, so selection and scroll stay; a config.yaml whose reading failed is read again on every return, and its hero has **Check again**, as has the hero of an unreadable backup, whose text named Refresh; the scripts return with a posted `WM_ACTIVATEAPP` (`Return-To`), and `Check-Interactions.ps1` moves a set away and back (OV-8). **Owner:** the README screenshots (`README-Screenshots.ps1`, also for the new **Delete…**), the check on a return to the NAS, and a run of `Check-Interactions.ps1`.

**SF-19 (P2) Say how long a copied recovery code stays on the clipboard.** Evidence (owner, 2026-12-13): the code was gone when the owner wanted to paste it into the password manager. There is no time limit: it stays until the dialog closes, and **Continue** removes it ([dialogs.go](../internal/gui/dialogs.go), GUI 13.3). The note says so, but in the last line, in the same words before and after **Copy**. A code lost this way can't be shown again.
Change: after **Copy**, a line in the Information color next to the button says: "The code is on the clipboard until you click Continue. Paste it into your password manager first." Decided by the owner, 2026-12-13: only this line. No countdown, which would name a limit that doesn't exist, and no extra time after **Continue**, which would leave the code readable for other programs longer.
Acceptance: a `gui/view` test for the text; GUI figure 9.3 and 13.3 and checklist row CR-2. **Owner:** copy, read, paste, **Continue**.

**SF-21 (P3) A restore to a share that keeps no times or attributes.** Core 7.2. Evidence (found 2026-12-17, comparing the specs with the code as A.3 asks): `restoreFile` and `Finish` ([restore.go](../internal/format/archive/restore.go)) return the error of `setTimes` and `setAttributes`, so a destination that refuses them, such as some network shares, fails the restore; core 7.2 makes it a warning per file.
Change: a failure to set times or attributes is logged as a warning per file (with a count in the result), not a failed restore; the content is still checked.
Acceptance: a test with a faked failure of `setTimes`: the restore completes with a warning naming the file. **Owner:** a restore to the NAS.

**SF-20 (P2) Every dependency and tool up to date.** Evidence (`go list -m -u all`, 2026-12-13): `golang.org/x/vuln` (govulncheck) 1.10.0, 1.11.0 is out; `golang.org/x/tools` (deadcode) 0.53.0, 0.54.0 is out; with them `x/exp/typeparams` and `x/telemetry`. Current: Go 1.27.5, `yaml/v4`, `x/crypto`, `x/sys`, staticcheck, goversioninfo, and the major versions of the GitHub actions.
Change: `go get -u ./...`, `go get tool`, `go mod tidy` (GUIDE-development section 9), and fix what the new tools report. Once more right before the release, with the Go version and the GitHub actions, since more updates will be out by then.
Acceptance: `go list -m -u all` shows no update for a module in `go.mod`, or the plan says why one is left out; CI is green. A CHANGELOG entry only for what is built into `RestoreSafe.exe`.
Again 2026-12-20, before the release: Go 1.27.5 is still the newest; `go get -u ./...` changed nothing; `go get -u tool` raised two indirect dependencies of the tools, `x/exp/typeparams` and `x/telemetry` (`go get tool` alone leaves them, so the guide names `-u`). No module in `go.mod` has an update left; the GitHub actions are on their newest major versions (checkout 7, setup-go 7, upload-artifact 7); govulncheck finds nothing. Nothing built into the exe changed, so no CHANGELOG entry.

# Part B: Refactoring round after 2.2.0

| | |
|---|---|
| Status | Done 2026-12-19 |
| Follows | [SPEC-refactoring.md](SPEC-refactoring.md) |
| Baseline | `dev` at `87e83c8` (all SF items built; owner tests open) |
| Branch | `dev` |
| Scope | The code of SF-1 to SF-21, the files over 500 lines, and performance (SPEC-refactoring 5.3), which the two previous rounds didn't look at. Not touched: the backup format, the texts, the order of questions. |

Decided by the owner, 2026-12-19: the round runs **before** the open owner tests of Part A, which then test the features and the refactored code in one pass. Performance is looked at with one profile and the NAS; it changes code only where the profile points into RestoreSafe's own code.

## B.1 Purpose

Three rounds have paid down the broad debt: static analysis, dead code and vulnerability checks report nothing, and the layer rules are unchanged except for the new `deletion` package. This round is small: it reviews the 3,850 lines the features added, splits the files that grew past the limit, and measures where a backup and a restore spend their time.

## B.2 Baseline (measured 2026-12-19)

The first column is the result of the previous round. The second is `87e83c8`: the CI measures from run 50412026929, the rest locally. Throughput ran in `sandbox\bench` on the SSD (WD SN730, NVMe) and on `M:\RestoreSafe-test`, alternating with `v2.2.0` (a worktree at `c:\dev\RestoreSafe-v220`) and with nothing else running.

| Measure | After 2.1.0, result (2026-12-13) | This round, start (2026-12-19) | This round, result (2026-12-19) |
|---|---|---|---|
| Tracked files / Go lines | 440 / 57,768 | 457 / 61,229 (production 36,686); largest production files `gui/view/strings.go` 732 (texts only), `archive/build.go` 647, `gui/view/result.go` 597, `gui/view/createpage.go` 552, `backup/preflight.go` 533 | 466 / 61,607 (production 36,840); no production file over 500 lines except `strings.go` 732; next largest `manifest.go` 494, `health.go` 496 |
| Go toolchain, dependencies | go 1.27.5; `yaml/v4` 4.0.0, `x/crypto` 0.61.0, `x/sys` 0.51.0, all current | go 1.27.5; `yaml/v4` 4.0.0, `x/crypto` 0.62.0, `x/sys` 0.51.0, all current; of the tools' modules, `x/exp/typeparams` and `x/telemetry` have newer pseudo-versions (SF-20 updates them before the release) | unchanged; SF-20 updates the tools' modules before the release |
| Vet, gofmt, tidy, staticcheck, deadcode (both passes), govulncheck, markers | nothing reported | nothing reported | nothing reported |
| `go test ./...` | 736 tests (945 with subtests); slowest `container` 41 s, `backup` 33 s, `e2e` 28 s, `gui/view` 19 s | 800 tests (1,011 with subtests), 4 skipped; slowest locally `backup` 38 s, `container` 35 s, `e2e` 34 s, `gui/view` 22 s, `health` 20 s; in CI `backup` 36 s, `container` 20 s, the rest under 10 s | 805 tests (1,016 with subtests), 4 skipped; slowest locally `container` 37 s, `backup` 35 s, `health` 18 s, `restore` 15 s, `e2e` 14 s |
| Race, fuzzing | pass; 13 fuzz targets | pass; 13 fuzz targets | pass; 13 fuzz targets |
| CI | five jobs, 8 min 10 s, fuzzing the longest | five jobs, 7 min 53 s; fuzzing 7 min 49 s, test 2 min 6 s, static 1 min 54 s, race 1 min 50 s, gui 1 min 47 s | five jobs, 8 min 8 s (run 50530750848 on `f833ae1`); fuzzing 8 min 8 s, race 2 min 12 s, test 1 min 58 s, static 1 min 55 s, gui 1 min 30 s |
| Coverage, total | 59.9 %, every package at its floor | 60.4 %, every package at its floor | 60.5 %, every package at its floor; `backup` 88.1 → 88.9 (RF-153, RF-143), `archive` 87.6 → 87.7 |
| Throughput, SSD (backup / restore) | 300–341 / 175–185 MiB/s; `v2.1.0` on the same data 329–332 / 167–185 | 294–313 / 158–174 MiB/s; `v2.2.0` alternating 327 / 173 (median of 5 runs each). Two rounds before, while the new source was still being scanned, gave 136–242 / 79–148 for both builds and were discarded. Backup is about 7 % slower than `v2.2.0`, under the 10 % of SPEC-refactoring 5.3; SF-4 reads the times of each file once more after its copy | backup 347 / 320, restore 192.3 / 191.5 MiB/s; `87e83c8` alternating 343 / 333 and 185.6 / 185.7 (median of 5 runs each): backup unchanged, restore +3.4 % (RF-144) |
| Throughput, network share (backup / restore) | 29.6 / 55.9 MiB/s | dev 23.3 / 53.5 MiB/s in a first run; alternating right after, `v2.2.0` 29.3 / 55.4 and `dev` 30.3 / 55.6 (median of 3 runs each): the first run was the NAS, not the code | restore 61.3 / 61.6 MiB/s; `87e83c8` alternating 55.3 / 55.0 (median of 3 runs each): +11 % (RF-144); backup not measured again, RF-143 saves a walk of the local source, which the benchmark's NAS source doesn't show |

Coverage by package at the start (CI): cryptox 94.3, recovery 98.5, yubikey 61.0; config 95.1, logging 94.4, problem 100; manifest 92.7, naming 92.6, container 85.3, setwriter 85.2, catalog 94.1, archive 87.6; fsx 92.3; health 95.5, plan 94.0, restorepoint 91.5, unlock 91.6, job 91.7, backup 88.1, restore 94.2, interact 100, verify 97.2, keycheck 100, deletion 92.4 (new); gui/view 92.7, gui/flow 96.0, gui/widget 86.5, gui/win32 16.7, gui 4.8; tools/ci/check 98.4, tools/visualdiff/compare 89.7.

**Where the time goes** (CPU profile of the SSD benchmarks of `87e83c8`). Backup: 53 % in Windows file calls (reading the source, writing the parts), 20 % SHA-256 and 15 % AES-GCM, both on the processor's own instructions (SHA-NI, AES-NI), 6 % copying memory; nothing else above 2 %. Restore: 71 % in Windows file calls; of the 34 s in `extractFile`, 14.2 s go to writing, 8.5 s to creating the file, 5.6 s to setting its times and attributes (3.6 s of which open and close the file a second time, RF-144), 2.7 s to the check that its folder is not a junction, 2.7 s to closing it. The cryptography leaves nothing to gain; what RestoreSafe can change is the number of times it opens or walks a file.

## B.3 Constraints

The standing constraints of SPEC-refactoring section 2, and the one kept from the previous round: **fewer lines is not a goal of its own.** An item must not move logic from a well-tested package into one that is barely tested, loosen a layer rule, or replace plain types with options and flags.

## B.4 Structure (RF-133 to RF-137)

**RF-133 (P3) Split the files over 500 lines along their seams.** Evidence: five production files are over the limit of SPEC-refactoring 5.1, four of them larger than at 2.2.0 ([result.go](../internal/gui/view/result.go) 529 → 597, [build.go](../internal/format/archive/build.go) 616 → 647, [createpage.go](../internal/gui/view/createpage.go) 534 → 552, [workflow.go](../internal/workflow/backup/workflow.go) 506 → 513; [preflight.go](../internal/workflow/backup/preflight.go) 533). Each already has parts that use nothing of the rest of its file.
Change: moves only, no code changed:
- `gui/view/result.go`: the restore and deletion endings (`restoreFinished`, `baseDay`, `restoreKeptLines`, `deletionEnded`, `deletionStopped`, about 145 lines) to `resultrestore.go`.
- `archive/build.go`: the copy of one file (`writeFile`, `sourceReader`, `checkUnchangedWhileCopied`, `zeroReader`, about 150 lines) to `copyfile.go`, and the measuring (`MeasureSource`, `SourceMeasure`, `newestTime`, about 95 lines; RF-143 removes `SourceSize`) to `measure.go`.
- `gui/view/createpage.go`: the heroes (`heroOf` to `faultWords`, about 220 lines) to `createhero.go`.
- `backup/preflight.go`: the space estimate and part counts (`spaceEstimate` to `neededText`, about 220 lines) to `space.go`.
- `backup/workflow.go`: `verifyBackupAfterWrite` to `verifyafter.go`, if the file is still over 500 after RF-143.
Acceptance: no production file over 500 lines except `strings.go`; `git diff -M --stat` shows moves; `go run ./tools/ci fast` passes, coverage per package unchanged.
Done 2026-12-19 in five commits ("RF-133: …"), one per file: `result.go` 597 → 451 (`resultrestore.go` 109, and `resultdelete.go` 60 instead of one file for both, so that each name says what it holds); `build.go` 640 → 407 (`copyfile.go` 156, `measure.go` 96); `createpage.go` 552 → 313 (`createhero.go` 252, with `Hero` and `adjustment`, which Settings uses too); `preflight.go` 547 → 331 (`space.go` 227); `workflow.go` 528 → 477 (`verifyafter.go` 63; RF-143 had made it longer, not shorter). Each split was made with a tool that moves declarations with their comments and keeps only the imports a file uses, and checked with a comparison of the lines outside the import blocks before and after: the same lines. Coverage per package unchanged (`archive` 87.7, `gui/view` 92.7). Only `strings.go` is over 500 lines.

Looked at and not an item: functions over 80 lines (`operation.run` 121, `backupDirectory` 95, `report` 88, `finished` 85, `writeFile` 85, `Run` 84). Each is one sequence of steps read from top to bottom; splitting them would move lines without making a step easier to find or test. Package-level state: registries of the window, test hooks and DLL procedures, as in the previous rounds. Duplication: the deletion by hand (SF-17) already shares `job.DeleteParts` and the order of retention (`deletionOrder`); nothing is computed twice except the source size of RF-143.

## B.5 Dead and legacy code (RF-138 to RF-142)

No item. `deadcode` (both passes) and staticcheck report nothing; no text meant for people decides what the code does (the one match, `config.go` `lineMessage`, only rewords the messages of the YAML library); the 1.x wording left is the detection of 1.x backup files, which is on purpose.

## B.6 Performance (RF-143 to RF-147)

**RF-143 (P2) A backup walks each source a second time for its progress bar.** Evidence: the preflight measures every source with `archive.MeasureSource` ([preflight.go](../internal/workflow/backup/preflight.go) `measureSources`); then `backupDirectory` ([workflow.go:400](../internal/workflow/backup/workflow.go#L400)) walks it again with `archive.SourceSize`, only for the total of the progress bar, before `BuildTar` walks it a third time to back it up. Measured on the SSD: 0.7 s for 16,400 files (`C:\dev`), 0.5 s for 24,200 (`C:\Windows\System32`), about 45 µs a file, warm. A full backup hardly notices; a differential, which copies little, spends a good part of its time walking. On a cold cache or a slow drive each walk takes longer.
Change: `choosePlan` keeps the `sourceSizes` of its preflight, and `operation` takes the total of each folder from it; `SourceSize` is deleted. To check first: the plan can wait for the user for a long time, so files can grow before the run starts; the progress bar must not go past its end or go backwards when the bytes written exceed the total (look at `job.TrackProgress` and the GUI).
Acceptance: a `backup` test with a walk counter (a test hook in `archive.walk`): two walks per source and backup, not three; a test where the source grows between plan and run: the progress stays at or below 100 %; the SSD benchmark within its variance.
Done 2026-12-19 (commit "RF-143: …"): `choosePlan` returns the totals of its measurement, `operation.totals` holds them, and a source without one is measured when its backup starts (as when tests drive the operation directly); `archive.SourceSize` is gone. Instead of a hook in `archive.walk`, the backup measures through `measureSourceFn`, which `TestRunMeasuresEachSourceOnce` ([walks_test.go](../internal/workflow/backup/walks_test.go)) counts: one measurement per source and backup, and the progress carries its total; with the old code it counts 2. A source that grows between plan and run: the bar is capped at 100 % by `interact.Progress.Fraction`; the bytes can read "1.2 GB of 1.0 GB", as they could before when a file grew during its copy. The benchmark is measured with RF-144.

**RF-144 (P2) A restore opens each file a second time to set its times.** Evidence: `extractFile` ([restore.go:206](../internal/format/archive/restore.go#L206)) writes and closes the file, then `setTimes` ([winfile.go:97](../internal/format/archive/winfile.go#L97)) opens it again by path, sets the times and closes it: 3.6 s of the 34 s of `extractFile` in the profile (B.2), about 7 % of a restore of the benchmark's 2,000 small files. On a network share each open and close is a round trip to the server, so the share has more to gain than the SSD.
Change: once the content is written and its checksum matches, set the times with `SetFileTime` on the handle that wrote the file, then close it; the attributes stay as they are (after the close, by path). Folders keep the path-based `setTimes` in `Finish`. A failure stays a warning per file (SF-21).
Risk: a file server that sets the last-write time itself when the file is closed would overwrite the restored time. NTFS doesn't once the time was set on the handle (MS-FSA: the open then counts as one whose user set the time), but the NAS must be measured, not assumed (RF-118 of the previous round was rated on what the documentation said, and the measurement showed otherwise).
Measured 2026-12-19 on the NAS (`M:`, the Mac's `Data_SSD` share) and on the SSD, with a tool that writes a file, sets creation and last-write time either on its handle before the close or, as today, by path after it, and closes it: files of 0 bytes, 100 bytes, 96 KiB, 8 MiB and 64 MiB (the last in blocks of 1 MiB and of 4 KiB), read back at once, after 5 s, and from another process after 20 s, once the SMB client's cache had expired. Every case kept both times to the 100 ns, on the handle as by path: the risk doesn't apply to this NAS. The owner test stays, for the restore itself.
Acceptance: the restore tests that compare times pass unchanged; a test that the restored last-write time survives the close; the SSD restore benchmark alternating with the start of the round; **owner:** a restore to the NAS keeps the original times (together with the NAS test of SF-21). If the NAS overwrites the time, the item is dropped with that measurement.
Done 2026-12-19 (commit "RF-144: …"): `setHandleTimes` sets the times through the handle that wrote the file, after its checksum matched and before the close; folders keep `setTimes` by path in `Finish`; `timesWith` and `finishMetadata` keep the test hook of SF-21 and the warning per file in one place. New test `TestRestoreKeepsTheTimesOfALargeFile` (a file of more than five copy buffers and an empty one keep both times after the close). It can't tell times set before the writes from times set after them: NTFS keeps a time set on a handle against later writes through it too, so only the close matters. Measured alternating with `87e83c8` (median of 5 runs on the SSD, 3 on the NAS, together with RF-143): SSD backup 343 / 333 before, 347 / 320 after (variance); SSD restore 185.6 / 185.7 before, 192.3 / 191.5 after (+3.4 %); NAS restore 55.3 / 55.0 before, 61.3 / 61.6 after (+11 %).

Looked at and not an item: the junction check of the folder of each restored file (2.7 s, `checkNotReparsePoint`). Checking each folder only once would save it, but a folder swapped for a junction during the restore would then be missed (`TestRestoreRefusesFolderSwappedForJunction`): that protection is worth the time. The write path to a share: parts are written in blocks of 32 MiB and flushed once per part, so the share's speed is not limited by small writes. The cryptography: on the processor's own instructions (B.2).

## B.7 Security (RF-148 to RF-152)

No item. The new code keeps secrets in `[]byte` and zeroes them: the recovery code as shown (SF-3, `newSlot.shown`), the master key after a failed proof of the key set (SF-1). The deletion by hand takes the exclusive lock, as a backup does, and deletes only parts the inventory listed. The check on every return (SF-18) runs on a worker goroutine and is coalesced while one runs, so a sleeping NAS doesn't block the window. The rest of SPEC-refactoring 5.4 is unchanged since the previous round.

## B.8 Tests (RF-153 to RF-157)

**RF-153 (P2) Retention after a failed verification has no test of its own** (carried over). Evidence: `operation.run` skips retention when the verification after the backup fails ([workflow.go:268](../internal/workflow/backup/workflow.go#L268)); `TestVerifyBackupAfterWriteReportsCorruptPart` tests the verification alone, and no test runs a backup whose verification fails and looks at the old chains. A mistake there deletes good backups in favour of a damaged one.
Change: a test hook after the sets are written and before they are verified, which damages one part; a `backup` test with `retention_keep: 2` and three chains.
Acceptance: the test fails when the `verifyFailed` check is removed; the old chains are all there, the log says why, and the result counts the warning.
Done 2026-12-19 (commit "RF-153: …"): `testHookBeforeVerify` and `TestOperationRunKeepsOldChainsWhenTheVerificationFails` ([retention_verify_test.go](../internal/workflow/backup/retention_verify_test.go)), with a twin that passes the verification and sees the oldest chain go. Without the check, the test fails: the oldest chain is deleted and the log has no reason.

**RF-154 (P3) The fault-injection matrix doesn't know the new faults.** Evidence: [e2e/doc.go](../internal/e2e/doc.go) predates SF-4, SF-5, SF-17 and SF-21. Their tests exist: `archive.TestBuildTarRefusesAFileRewrittenWhileRead`, `restore.TestRestoreToFAT32RefusesALargeFileBeforeWriting`, `archive.TestRestoreGoesOnWhenTheDestinationRefusesTimes`, and for the deletion `deletion.TestRunStopsAtAPartThatCantBeDeleted`, `TestRunCancelsBetweenTwoSets`, `TestRunDeletesNothingWhenTheListChanged`.
Change: rows for a file rewritten in place, a FAT32 destination and a destination that refuses times; a column for the deletion by hand.
Acceptance: every row names a test or "–" for each of the four operations.
Done 2026-12-19 (commit "RF-154: …"): three rows (a file rewritten in place joins the row of files that change while read; FAT32; a destination that refuses times) and a row for a part that can't be deleted. The deletion got a table of its own instead of a fourth column, which would have made the lines twice as wide; it answers every row of the first table.

Looked at and not an item: the packages over 10 s are the same as in the previous round, for the same reasons (the million-entry memory test of core 5.3 in `container`; key derivations at the format's minimum of 64 MiB in `backup` and `e2e`). The format fixtures restore bit-exact. No "not built yet" mark is left in the specs.

## B.9 Tooling, build and documentation (RF-158 to RF-162)

No item. Line endings: `.gitattributes` covers every file type in the repository, and the working tree matches it. `config-SAMPLE.yaml` names every setting of `config.go`. The 42 spec sections that code comments cite all exist. The index in `docs/README.md` named this plan "nothing started"; corrected with this plan. The tool modules' updates are SF-20's.

## B.10 Found during the work

None yet. IDs from RF-163.

## B.11 Phases

| Phase | Items | When | Why then |
|---|---|---|---|
| 1. Safety net | RF-153, RF-154 | First | RF-153 pins the retention rule before RF-143 changes the code around it; RF-154 is a comment. |
| 2. Performance | RF-143, RF-144 | Then | Small diffs in the backup and restore paths, each measured before and after on the SSD, alternating. |
| 3. Moves | RF-133 | Last | Touches five files; after the other changes, so they don't conflict and RF-143 can shrink `workflow.go` first. |

Then the round is closed (SPEC-refactoring 8), and the owner tests of Part A run, with RF-144's NAS test among them.

## B.12 Open questions

1. **RF-144 depends on the NAS.** If the NAS sets the last-write time itself on close, the item is dropped. Should it be built before the measurement (and taken back if the NAS fails it), or measured first with a small tool on the NAS? Decided by the owner, 2026-12-19: measure first. Measured the same day: the NAS keeps the times (RF-144).

## B.13 Not part of this round

Decided by the owner 2026-12-19: these items are decided against for good, recorded with their reasons in [SPEC-refactoring.md](SPEC-refactoring.md) 5.8, so that later rounds don't review them again.

- Shorter long functions (B.4): no step becomes easier to find or test.
- One junction check per folder instead of per file during a restore (B.6): it gives up a protection.
- Faster cryptography: it runs on the processor's own instructions (B.2).
- `gui/view/strings.go` (732 lines): only texts, one place for all of them.
- What the previous round left out, for its reasons: the Restore backup window on the shared plan window, one registry for all window procedures, a common core of the three plan views, merging `gui/view` into `gui`, generated Win32 bindings.

## B.14 Done when

- RF-133, RF-143, RF-144, RF-153 and RF-154 are done, or dropped with a reason.
- The baseline (SPEC-refactoring 4) is measured again and recorded as the round's result; SSD restore is not slower than at the start of the round.
- SPEC-refactoring has what the round taught (section 8 step 3).

## B.15 Carried over

Nothing: every item is done, and nothing was deferred. The next round starts from its own review; the points looked at and left out are in B.4 to B.9 and B.13, so they needn't be found again.

## A.5 Owner tests (2026-12-19)

One pass over Part A and Part B, as decided, with the build of 2026-12-19 (f542c16). What the owner found was fixed the same evening, one commit each.

| Test | Result |
|---|---|
| SF-5, restore to exFAT and FAT32 | exFAT passed: the restore warns that exFAT keeps times to 10 ms and that NTFS keeps them exactly. FAT32 wasn't tested, as no stick was at hand; `restore.TestRestoreToFAT32RefusesALargeFileBeforeWriting` covers it. |
| SF-17, Delete… on the NAS | Passed. The window was hard to read: one sentence per folder, a table without structure. Fixed (commit "SF-17: the Delete window groups its sets by folder"): one sentence for all marked differentials, the folders as blocks with their name on a line of its own, heading and total semibold (GUI BK-10, figure 7.4). No stronger sentence for the last backup of a folder, decided by the owner afterwards: typing the whole chain ID is warning enough. |
| SF-18 | Done by Claude: `README-Screenshots.ps1` (five new screenshots, with Delete… and the new progress bar); `Smoke-BackupRestore.ps1` and `Check-Interactions.ps1` on a fresh setup on the SSD and with the backup directory on the NAS: all checks passed, the return check (OV-8) included. The old setup in `sandbox\gui-test` has the retired `yubikey_spare` and backups of October, so the start dialog of ST-10 and full backups stop the script there: not a fault of the build. |
| SF-19, Copy and Continue | Passed. |
| SF-21 and RF-144, restore to the NAS | Passed: the original times are kept. Explorer shows them to the second. |
| SF-16, the script check | Done by Claude: `Check-LiveLog.ps1` (new). It found what the owner saw: the window opened at the first line, because the log was scrolled to its end before the window had a size, and a window that isn't at the end doesn't follow. Fixed (commit "SF-16: the log window opens at the end of the log"); the check passes. |
| docs/GUIDE-gui-test.md, full pass | Passed. |
| Owner's wish: the progress bar | The bar repeated the Status column of the current folder. It now covers the whole step, all its folders (commit "The progress bar covers the whole step", GUI BR-1, BR-3): the workflows know the sizes before the step starts. |
| Owner's wish, 2026-12-21: the progress of a differential | It showed the size of all folders and counted unchanged files as read. It now counts the files it stores, against the plan's estimate (GUI BR-3). To see in the next differential: the total matches the About column of the Create backup window. |
| Owner's wish, 2026-12-21: the path in Folders to back up | The card showed only the folder names. It now shows the paths, shortened before the name when they are too long (GUI OV-3, BR-4). Owner test 2026-12-21 passed. |
| Release gate, 2026-12-21 | With the 2.3.0 build at 150 %: `Smoke-BackupRestore.ps1`, `Check-States.ps1` and `Check-Interactions.ps1` passed; new README screenshots. Not run at 100 %: the scaling is a setting of the owner's desktop. |

# Done when

- Every SF item is done, dropped with a reason, or moved to the next plan, and no "(not built yet: SF-n)" in the specs names an item that is done.
- The refactoring round is closed (SPEC-refactoring 8).
- The release is out. Then the next plan replaces this content.
