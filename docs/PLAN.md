# Plan: 2.5.0

| | |
|---|---|
| Status | Started 2027-01-01, after the release of 2.4.0; SF-80, SF-81, SF-83 and SF-125 done |
| Goal | Release 2.5.0, at level 3 of [SPEC-quality.md](SPEC-quality.md) |
| Earlier plans | 2.4.1 (SF-123 and SF-124, flicker during an operation and of the splitter in a dialog): no plan of its own. 2.4.0 (SF-22 to SF-118 and SF-122, RF-163 to RF-222): `git show v2.4.0:docs/PLAN.md`, whose head names the older ones |

# Open

The four parts don't depend on each other, except that RF-227 comes with SF-95. The order within a part is at its end.

| ID | What | Who | State |
|---|---|---|---|
| SF-80, SF-81, SF-83, SF-85, SF-125 | [`config.yaml`: comments update themselves](#configyaml-comments-update-themselves) | Developer | SF-85 open, the others done 2027-01-02 |
| — | MountSafe 1.0, before SF-94 | Developer, with the owner's OK | done 2027-01-01 |
| SF-94 to SF-97 | [Open a backup as a drive](#open-a-backup-as-a-drive) | Developer | open; the owner confirms the proposal first |
| SF-119 to SF-121 | [Folders are known by their path](#folders-are-known-by-their-path) | Developer | open |
| RF-224 to RF-228 | [Window tests in Go](#window-tests-in-go) | Developer | open |
| — | Owner tests over everything, once | Owner | open |
| — | Release 2.5.0, after them | Developer, with the owner's OK | open |

Next free IDs: SF-126, RF-229.

# Changes

## `config.yaml`: comments update themselves

**Goal:** the explanations in every `config.yaml` are those of the version that uses it, without the user doing anything. For settings and values, the window "config.yaml is out of date" goes on asking, with **Update**, **Edit** and **Not now** (GUI spec ST-10).

**Decided by the owner, 2027-01-02:** only comments are updated without asking, because they explain important things and are a lot to write by hand. Settings and values are still written only on request. `config-SAMPLE.yaml` holds the default values, so comments, new settings and new values are all copied from it; for that, `retention_keep` in it becomes 0. This replaces the decision of 2026-12-27 that the whole file updates itself, and changes the part of GUI spec decisions 9 and 13 by which RestoreSafe never writes the file on its own.

| ID | What | Acceptance |
|---|---|---|
| SF-80, done | **`config-SAMPLE.yaml` is the one source.** **Update** copies a missing setting from it, with comment and value; the second list of default values in `config` goes away. For that, the sample gets `retention_keep: 0` (keep all) instead of 3, which is what a missing line means already; its explanation says "Default: 0" and that old backups are then never deleted, and recommends 3 when space is limited. Files that have 3 keep it (SF-83). The released samples that differ from each other are kept in `internal/config/samples` (six so far, 1.0.0 to 2.4.0); the program gets them with SF-81, which like SF-83 compares with them | A test fails when a value in the sample differs from the default the program uses for a missing line, without an exception; README, core spec 12 and CHANGELOG name the new value for new configurations; **Update** keeps the effective configuration, as now, apart from the new values of SF-83; CONTRIBUTING section 7 adds the sample to the kept ones at a release, and `build-release.ps1` stops when that was forgotten |
| SF-81, done | **Update the comments,** at start and when a file is read again, before the window of ST-10. In the comment directly above a setting, an explanation that is word for word that of a released sample is replaced by the present one. Any other line is the user's own and stays, also an explanation the user has changed. First planned line by line; but then an older version would mix its text into that of a newer one when both use the same file. A setting without an explanation gets none: the user removed it. Nothing but these lines changes, and the file is written only when it then loads with the same settings and values. A copy is saved first, as with **Update**; the configuration file card on the Settings page says so and names it, and no window opens. It waits while an operation runs or the editor is open. A file that can't be written is used as it is; the card says why | GUI spec ST-1, ST-10, 11.6 and decisions 9 and 13 updated first; tests with every released sample that loads, unchanged, with other values and with comments of the user, LF and CRLF: the explanations of the present sample, no line of the user lost, and a second run changes nothing; tests with a read-only file, flow style, and a file changed by another program meanwhile; a fuzz test that only comments change |
| SF-83, done | **New values.** A value is out of date when the file still has the one of a released sample and the present sample has another. For each changed value the code says whether files with the former one get it: `argon2` yes, as the old one is too weak; `retention_keep` no, as 3 is still a good choice and the backup disk would fill up. This replaces the single case in `config.RaisedDefaults`. The window names a value that files get with the old and the new value, as now, and **Update** now writes the new one too. `argon2.time` gets its new value, 2 instead of 3, only together with `memory_mb`, so that no value chosen by the user gets weaker. First planned was to compare the `argon2` block only as a whole; but a file with `memory_mb: 512` and other passes would then have kept the weak memory without a word. A new value alone opens no window (changed by SF-125) | GUI spec ST-10 and 11.6 and KDF spec 5.1 updated first; tests with the `argon2` block of 2.0, with one changed value in it, with `retention_keep: 3`, which stays and is not named, and with a value no sample ever had, which stays; a test fails when a changed value has no entry, or one that files get has no text |
| SF-125, done | **A new value opens the window, too.** Decided by the owner, 2027-01-02: otherwise a file with every setting keeps a weak value without ever being asked. **Keep my values** writes the comment `# keep` behind the value, so that nobody is asked again; RestoreSafe stores nothing outside `config.yaml` | GUI spec ST-10, ST-17 and 11.6 updated first; tests that the mark keeps the value and the other comments, that nobody is asked again until it is deleted, and that the rest is updated |
| SF-85 | **A file with a mistake at start.** RestoreSafe shows the message and ends, so the editor can't be reached when it is needed most. The message gets **Edit config.yaml**, which opens the editor at the line; once the file loads, RestoreSafe starts | Tests with an unknown setting, broken YAML and an invalid value |

SF-81 and SF-83 need SF-80. SF-85 is independent.

**Dropped, 2027-01-02:** SF-82 (a window that says what an automatic update did), because the window that asks stays. SF-84 (a list of renamed settings), because no setting has been renamed; the first one that is brings its own conversion.

## Open a backup as a drive

**Goal:** a user opens a backup as a read-only drive in Windows Explorer and looks at or copies out single files, without restoring the backup. This covers what core spec 13.5 describes.

**Decided by the owner, 2026-12-29:** [MountSafe](https://github.com/phsc84/MountSafe), so far a program of its own, becomes part of RestoreSafe with 2.5.0. It isn't a 3.0: nothing becomes incompatible, and the backup format stays as it is. Without the driver WinFsp, RestoreSafe only explains that it is needed and where to get it. Until then RestoreSafe doesn't depend on MountSafe in any way. MountSafe 1.0 is released before, so that its code is tried in daily use; what that shows is fixed before SF-94.

**Proposed, to be confirmed when the work starts:** a button on Restore backup instead of a page of its own, because the backup is chosen there already; and a second process for the drive, so that a crash in the connection to the driver can't end a running backup.

| ID | What | Acceptance |
|---|---|---|
| SF-94 | **Take over the code of MountSafe:** reading single blocks, the view of a backup, opening it, and the connection to WinFsp, with their tests. They use RestoreSafe's own packages; MountSafe's copy of those isn't taken over. The code stays read-only | MountSafe's tests pass here, among them the comparison with a restore; a test shows that the code of the drive reaches nothing that writes; CI installs WinFsp in a pinned version; the new packages count as critical and reach level 3 |
| SF-95 | **"Open as drive…" on Restore backup,** beside Restore… and Verify…. It starts `RestoreSafe.exe` a second time, with a small window that unlocks the backup as a restore does, shows the progress, names the drive, and closes it. Folders can be left out. No password or key is handed from one process to the other. The drive stays when the main window is closed | Core spec 1.2 and 13.5 and GUI spec 7, "Not offered" and decision 6 updated first; tests that a backup, a restore and a verification run while a drive is open, and that ending the second process by force removes the drive and leaves a running backup alone |
| SF-96 | **WinFsp is missing or too old:** the button still works, but the window says what WinFsp is for and has a button for its download page, before a password is asked for. RestoreSafe installs and downloads nothing. It looks again when the user comes back. Nothing else in RestoreSafe needs WinFsp. About, README and the licences name it, as its licence asks | Tests without WinFsp, with one that is too old, and with one installed while the window is open; all other tests pass on a PC without WinFsp |
| SF-97 | **Say why a backup can't be deleted:** when cleanup or **Delete…** meets a backup that is open as a drive, the message says so and what to do, instead of a general error. The backup stays whole, and the next cleanup catches up | Tests of both, also with the drive opened on another PC, where RestoreSafe can only say that the files are in use |

SF-94 comes first, then SF-95 with SF-96; SF-97 is last. The owner tests get the ones of MountSafe: Explorer, Office, a large copy, the NAS and its loss, sleep, YubiKey.

## Folders are known by their path

**Goal:** the user always sees which folder a backup came from, and learns before a backup starts when its series holds the backups of another folder or PC.

**Decided by the owner, 2027-01-01:** RestoreSafe remembers the path, shows it and warns. For 2.4.0 the known limitation in the README is enough (RF-222). The backup format stays as it is: an unknown field in the header would keep older versions from opening the backup. RestoreSafe doesn't separate the series by itself, because a folder that was only moved should go on with its own. The `__from__` names stay, too: they tell any two paths apart by one rule. A more readable name that needs another rule in rare cases, such as a separator a folder name can contain, would confuse the users who meet it.

| ID | What | Acceptance |
|---|---|---|
| SF-119 | **Remember the path.** The `set` fact in the log also names the full path of the source folder and the computer. For a backup without them, the path comes from the line "Processing source directory" of its log, if there is one. Logs aren't authenticated, so both are only shown and compared: nothing is deleted or encrypted on their word. README, "What is not encrypted", names the computer | Core spec 10 (what the log reveals) and GUI spec 11.4 updated first; tests with logs of 2.0 to 2.4, without a log, and with one that can't be read; 2.4.0 reads a log with the new fields |
| SF-120 | **Show the path** on Restore backup, in the **Delete…** window and in the list of what the cleanup removes: the folder's name with the path its backup came from, shortened in the middle when it is too long, whole in the tooltip. A name with `__from__` is shown as its path, which can be read back from the name without a log. Without a known path, the backup name is shown as now. This also corrects the tooltip on Restore backup, which shows the path in `config.yaml` today, also for backups of another folder that had the same name | GUI spec BK-2, BK-10 and the rule on folder names updated first; tests with a replaced folder, `__from__` names with spaces and umlauts, a network path, and a long path at 100 % and 200 % scaling |
| SF-121 | **Warn when the folder or the PC is another one.** When the newest backup of a series came from another path or computer, the Create backup window says so before the start, names both, and says what it means: a moved folder goes on with its series; the backups of another folder replace the old ones over time, so give it another name or a backup directory of its own. The backup can start. An unknown path or computer gives no warning | GUI spec updated first; tests with a moved folder, a replaced one, two PCs taking turns, a path that differs only in case, and the same folder by another path (mapped drive and network path), which gives no warning when RestoreSafe can tell |

SF-119 comes first; SF-120 and SF-121 need it and are independent of each other.

# Refactoring

The round follows [SPEC-refactoring.md](SPEC-refactoring.md). Its baseline is the result of 2.4.0: level 3, coverage of the program 87.5 %, 84.3 % of the deliberate bugs noticed, no serious defect in the last full review ([REPORT.md](quality/REPORT.md)). Nothing was carried over.

## Window tests in Go

**Goal:** RestoreSafe, TidySafe and DeskSafe test their windows by one rule: Go tests for how a window behaves, and one short script for the built program. Go tests wait for the window itself instead of looking at it from outside until something changes, leave the mouse alone, and name the line that fails.

**Decided by the owner, 2027-01-01.** The scripts don't go away entirely: only they test the program as it is built, and the comparison of two builds (SPEC-test 6) has to run a released `RestoreSafe.exe`.

| ID | What | Acceptance |
|---|---|---|
| RF-224 | **A test setup for the whole window:** a Go test opens the main window on a test configuration, with its pages, windows and dialogs, clicks by messages and waits for a state, as `newTest` in DeskSafe and `newTestNative` in TidySafe do. So far the tests of `internal/gui` open single pages and dialogs. What all three programs need goes into `guitest` of safekit | One backup with its password dialog runs in such a test, also with the race detector and on the CI runner; the mouse stays where it is |
| RF-225 | **The conditions of `Check-States.ps1`** become Go tests, on the backup directories of `internal/testutil/scenario` | Every condition of the script has its test, which fails when the title or the action is another one |
| RF-226 | **The checks of `Check-Interactions.ps1`** become Go tests: BP-4, BP-6, CR-1, ST-2, ST-13, ST-14, OV-8 | Every check of the script has its test, which names the ID |
| RF-227 | **The window of SF-95 is tested the same way** from the start, with what `Smoke-Open.ps1` of MountSafe checks in its window: the wrong password, Cancel, leaving folders out. A short script opens a backup as a real drive, compares its files with a restore and tries to write | Every check of `Smoke-Open.ps1` that applies to the new window has its test or stays in the script |
| RF-228 | **What is left of the scripts:** CI runs only `Smoke-BackupRestore.ps1`. The comparison of two builds keeps its own walk through the windows and conditions, for the same shots as before. SPEC-test, SPEC-ci, SPEC-quality 7, GUIDE-ci and GUIDE-test say so | The coverage of the window, from the Go tests and the script together, isn't lower than before RF-224; the comparison reports no shot added or removed |

RF-224 comes first; RF-225 and RF-226 need it and are independent of each other. RF-227 comes with SF-95, RF-228 last. A check leaves CI only when its Go test is there and has been seen to fail on a deliberate bug.

**Evidence from the release of 2.4.0:** on the owner's PC, `Check-Interactions.ps1` failed now and then with 2.4.0 and with the build before its last change, each time at another check. It posts a click to a button that the window makes anew at that moment, or reads a page while it is rebuilt. A copy that clicks and reads again passed 14 times of 14. The editor that didn't open within 20 s, once with each build, didn't show again and isn't explained: RF-226 looks at it.

# Done when

- Every item is done, dropped with a reason, or moved to the next plan, and no "(not built yet: SF-n)" in the specs names an item that is done.
- The refactoring round is closed (SPEC-refactoring 8), and level 3 is measured at the code of the release.
- The owner tests have passed.
- The release is out. Then the next plan replaces this content.
