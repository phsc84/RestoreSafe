# Plan: Work after 2.2.0: gaps between the specifications and the code, and new features

| | |
|---|---|
| Status | Proposed 2026-12-12. Not part of 2.2.0 (owner, 2026-12-12), except SF-14 and SF-15, done 2026-12-13 (owner, 2026-12-13) |
| Target | 2.3.0, unless the owner takes an item earlier |
| Origin | The specification review of 2026-10-24 changed [SPEC-core.md](SPEC-core.md) and [SPEC-gui.md](SPEC-gui.md) ahead of the code and left follow-ups ([PLAN-refactoring.md](PLAN-refactoring.md) section 5.1). These are the ones that never became an item, each checked against the code on 2026-12-12 |
| Not here | The key derivation ([SPEC-kdf.md](SPEC-kdf.md)), which is part of 2.2.0, and the GUI test automation, which has its own phases ([SPEC-gui-automation.md](SPEC-gui-automation.md)) |

## Rules

- None of the items changes the backup format; every backup of 2.x stays readable.
- Each item is a commit of its own with its tests and a CHANGELOG entry, since each changes what a user can meet.
- The living specs mark what isn't built with "(not built yet: SF-n)". The commit that finishes an item removes its marks.

## At a glance

| Item | P | What | Size | Status |
|---|---|---|---|---|
| SF-1 | P2 | A backup proves the key set before it reuses it | Small | Open |
| SF-2 | P2 | Backup sets dated in the future | Medium | Open |
| SF-3 | P2 | A recovery code is checked as it is displayed | Small | Open |
| SF-4 | P2 | A file that changes while it is copied | Small | Open |
| SF-5 | P2 | A restore checks the destination's file system | Medium | Open |
| SF-6 | P2 | A verification result belongs to one set, not to a name | Small | Open |
| SF-7 | P3 | Folders that overlap | Small | Open |
| SF-8 | P3 | Creation time and attributes count as a change | Small | Open |
| SF-9 | P3 | A differential restore checks its references first | Small | Open |
| SF-10 | P3 | Retention deletes a chain's full backup last, whatever the clock said | Small | Open |
| SF-11 | P3 | A warning about wrong PINs from the second refusal on | Small | Open |
| SF-12 | P3 | A hint for passwords that are hard to type elsewhere | Small | Open |
| SF-13 | P3 | A known-answer test for the recovery code | Small, test only | Open |
| SF-14 | P2 | A changed config.yaml is used without Refresh | Small | Done 2026-12-13, in 2.2.0 |
| SF-15 | P3 | The plan shows the key settings that apply | Small | Done 2026-12-13, in 2.2.0 |
| SF-16 | P3 | The log window follows a running operation | Small | Open |
| SF-17 | P3 | Delete a backup on Restore backup | Large | Open |
| SF-18 | P3 | Check on every return, without Refresh and Reload | Medium | Open |

SF-14 to SF-18 are wishes and findings of the owner from 2026-12-13, not gaps of the specs; they need their requirements in SPEC-gui first.

P2: a backup or restore can be worse than the user believes. P3: rare, or only a hint.

## Items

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

**SF-14 (P2) A changed config.yaml is used without Refresh.** Evidence: the file is read at start, by **Refresh** and by **Reload** ([reload.go](../internal/gui/reload.go)), not when a backup is planned. Tested 2026-12-13: `backup_directory` and `memory_mb` changed while RestoreSafe was open, then **Back up now…**: the plan names the old directory and the old value. A backup can so go to the wrong place, leave out a folder just added, or delete old backups by a `retention_keep` that was already raised; and a warning stays after the setting was corrected.
Change: when the window becomes active and the file has changed since it was read (time or size), read it again, as **Refresh** does. An operation starts only once a reload that is under way has finished, and checks for a change itself, so that the plan always follows the file. A file that doesn't load shows its error as after Reload and blocks the backup until it is fixed. A reload after **Done** is then not needed: the warning is gone before the backup.
Acceptance: a GUI script that changes `backup_directory` and clicks **Back up now…** without Refresh: the plan names the new one; a broken file: no plan, the error on Create backup.
Done 2026-12-13 as described (GUI spec ST-2, 11.6); **Restore…** and **Verify…** look at the file too, and the end of an operation does; a plan that is open when the file changes is made again in its window (owner test of 2026-12-13: it kept the old settings until Cancel). `Check-Interactions.ps1` covers the acceptance.

**SF-15 (P3) The plan shows the key settings that apply.** Evidence: a differential and a full backup that reuse the keys use the parameters stored in them; `argon2` in config.yaml counts only for new keys. So a backup with 512 in the file on top of keys with 4096 is as strong as before. But **Show details** lists the values of the file under "KDF (Argon2id)" even when the keys are reused ([preflight.go](../internal/workflow/backup/preflight.go)), which says the opposite.
Change: with reused keys, show their parameters and, when the file has others, a line of information: "These keys keep their 4 GB; the argon2 settings in config.yaml count only for new keys." Not a warning: nothing is wrong.
Acceptance: a `backup` test with keys and a file that differ, one with new keys.
Done 2026-12-13: in **Show details**, and as a note in the Create backup window (GUI spec BP-3).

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

**SF-18 (P3) Check on every return, without Refresh and Reload.** Evidence: since SF-14, a changed config.yaml is read without **Refresh** or **Reload**. Both are left for what changes elsewhere while RestoreSafe is open: a drive or NAS that comes back, backups deleted or copied in Explorer, a source folder renamed. The window notices these on a return only when the last check is older than 5 minutes (`recheckAfter`, [app.go](../internal/gui/app.go), OV-8). Agreed with the owner on 2026-12-13, for after 2.2.0.
Change: check the backups each time the window is activated and no operation runs. Remove **Refresh** on Create backup and Restore backup and **Reload** on Settings. **Check again** stays on the error heroes and on the YubiKey page: a drive can come back while the user looks at the window.
To look at first: a NAS that sleeps is woken by every return; how long a check takes there; whether a list that is rebuilt on every return keeps its selection and scroll position; how a locked or unreadable config.yaml is read again without Reload (Check again on its hero). Texts that name the buttons: "Check the drive, then click Refresh.".
Acceptance: SPEC-gui (OV-8, ST-1, ST-2, YK-2, 11.6, the figures), README with its screenshots, GUIDE-gui-test, and the scripts that click **Reload**; by script, a backup deleted while another window is active is gone from the list on return.

## Order

1. **SF-13**, then **SF-1** and **SF-3**: keys and recovery code, the same files.
2. **SF-2** and **SF-10**: how sets are ranked.
3. **SF-4** and **SF-8**: how a source is read.
4. **SF-5**, **SF-9**: restore.
5. **SF-6**, **SF-7**, **SF-11**, **SF-12**, **SF-16**: what the window says.
6. **SF-17**, after SF-10, with its section in the specs first.
7. **SF-18**, on its own: it changes three pages, the screenshots and the scripts.

## Before the work starts

Compare the living specs with the code once more, section by section. This plan covers the follow-ups the review wrote down; it doesn't prove that there are no others.

## Done when

Every item is done or dropped with a reason, no "(not built yet: SF-n)" is left in the specs, and the release that ships the last one is out. Then this plan is deleted (docs/README.md).
