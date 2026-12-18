# Plan: The release after 2.2.0

| | |
|---|---|
| Status | Prepared 2026-12-13, right after 2.2.0; Part A started 2026-12-17: open are the owner tests; Part B not started |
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
| SF-5 | P2 | A restore checks the destination's file system | Medium | Done; owner test open |
| SF-6 | P2 | A verification result belongs to one set, not to a name | Small | Done |
| SF-7 | P3 | Folders that overlap | Small | Done |
| SF-8 | P3 | Creation time and attributes count as a change | Small | Done |
| SF-9 | P3 | A differential restore checks its references first | Small | Done |
| SF-10 | P3 | Retention deletes a chain's full backup last, whatever the clock said | Small | Done |
| SF-11 | P3 | A warning about wrong PINs from the second refusal on | Small | Done |
| SF-12 | P3 | A hint for passwords that are hard to type elsewhere | Small | Done, without the character (GUI 13.1) |
| SF-13 | P3 | A known-answer test for the recovery code | Small, test only | Done |
| SF-16 | P3 | The log window follows a running operation | Small | Done; the script check of its acceptance is open |
| SF-17 | P3 | Delete a backup on Restore backup | Large | Done; owner test open (NAS) |
| SF-18 | P3 | Check on every return, without Refresh and Reload | Medium | Done; owner: screenshots, NAS, script run |
| SF-19 | P2 | Say how long a copied recovery code stays on the clipboard | Small | Done; owner test open |
| SF-20 | P2 | Every dependency and tool up to date | Small | Done 2026-12-17; again before the release |
| SF-21 | P3 | A restore to a share that keeps no times or attributes | Small | Done; owner test open |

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

# Part B: Refactoring round

The review has not started. It runs after the features, so it also covers their code, or before them where an item makes a feature easier.

## B.1 Baseline

The first column is the result of the previous round (CI run 49092383443 on `44c344e`, the rest measured locally). The second is filled in when the round starts (SPEC-refactoring 4).

| Measure | After 2.1.0, result (2026-12-13) | This round, start |
|---|---|---|
| Tracked files / Go lines | 440 / 57,768 | |
| Go toolchain, dependencies | go 1.27.5; `yaml/v4` 4.0.0, `x/crypto` 0.61.0, `x/sys` 0.51.0, all current | |
| Vet, gofmt, tidy, staticcheck, deadcode (both passes), govulncheck, markers | nothing reported | |
| `go test ./...` | 736 tests (945 with subtests); slowest `container` 41 s, `backup` 33 s, `e2e` 28 s, `gui/view` 19 s | |
| Race, fuzzing | pass; 13 fuzz targets | |
| CI | five jobs, 8 min 10 s, fuzzing the longest | |
| Coverage, total | 59.9 %, every package at its floor | |
| Throughput, SSD (backup / restore) | 300–341 / 175–185 MiB/s; `v2.1.0` on the same data 329–332 / 167–185 | |
| Throughput, network share (backup / restore) | 29.6 / 55.9 MiB/s | |

Coverage by package (CI): cryptox 94.3, recovery 98.5, yubikey 61.0; config 95.1, logging 95.3, problem 100; manifest 92.7, naming 92.6, container 85.3, setwriter 85.2, catalog 94.0, archive 86.8; fsx 92.8; health 95.6, plan 93.3, restorepoint 91.5, unlock 91.6, job 91.5, backup 88.6, restore 92.8, interact 100, verify 97.2, keycheck 100; gui/view 92.7, gui/flow 96.0, gui/widget 86.5, gui/win32 11.8, gui 5.0; tools/ci/check 98.4, tools/visualdiff/compare 89.7.

## B.2 Constraints

The standing constraints of SPEC-refactoring section 2, and one kept from the previous round: **fewer lines is not a goal of its own.** An item must not move logic from a well-tested package into one that is barely tested, loosen a layer rule, or replace plain types with options and flags. The estimates of saved lines were too high for almost every item of that round.

## B.3 Carried over

None of these is an item yet; the review decides.

- **SPEC-refactoring 5.3 Performance** wasn't looked at in the previous round. Nothing points to a problem. The development machine varies by a third from day to day, so compare only in alternating runs with `v2.2.0`.
- **Files over 500 lines:** `archive/build.go` 616 (the walk, `tarBuilder` and its methods, could go to a file of its own), `gui/view/createpage.go` 534, `backup/preflight.go` 533, `gui/view/result.go` 529, `backup/workflow.go` 506. `gui/view/strings.go` (690) holds only texts.
- **Retention after a failed verification has no test of its own:** it needs a set that is damaged between writing and verifying.

Considered in the previous round and left out, so they needn't be found again: the Restore backup window on the shared plan window, one registry for all window procedures, a common core of the three plan views, merging `gui/view` into `gui`, generated Win32 bindings (reasons: "Not part of this round" in its plan).

# Done when

- Every SF item is done, dropped with a reason, or moved to the next plan, and no "(not built yet: SF-n)" in the specs names an item that is done.
- The refactoring round is closed (SPEC-refactoring 8).
- The release is out. Then the next plan replaces this content.
