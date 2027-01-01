# Plan: 2.4.0

| | |
|---|---|
| Status | Parts A to E done (2026-12-22 to 2026-12-25), level 3 reached; owner tests passed 2026-12-27 (A.4), README screenshots retaken; part F done 2027-01-01, level 3 again; open: the release |
| Goal | Release 2.4.0, at level 3 of [SPEC-quality.md](SPEC-quality.md) |
| Part A | Fixes and gaps: what users will notice (SF items) |
| Part B | The refactoring round ([SPEC-refactoring.md](SPEC-refactoring.md)): what they won't (RF items, from RF-163) |
| Part C | A second refactoring round, on what the tools don't report (RF-184 to RF-198) |
| Part D | A third round, towards level 2 of [SPEC-quality.md](SPEC-quality.md) (RF-199 to RF-203) |
| Part E | A fourth round, towards level 3 (from RF-204) |
| Part F | Level 3 again, after the changes since 2026-12-25 (from RF-215) |
| Origin | Bug hunt and review of the encryption after 2.3.0, 2026-12-22 |
| Earlier plans | 2.3.0 (SF-1 to SF-21, RF-133 to RF-162): `git show v2.3.0:docs/PLAN-next-release.md`; before that `docs/PLAN-refactoring.md` at `v2.2.0`, `v2.1.0` and `v2.0.0` |

# Open

| ID | What | Who | State |
|---|---|---|---|
| RF-213 | The CI runner and the quality measurement come from the shared module [safekit](https://github.com/phsc84/safekit), so that one fix counts for RestoreSafe, TidySafe and DeskSafe (SPEC-ci section 1) | Developer | done 2026-12-25 |
| RF-214 | The window toolkit (`gui/win32`, `gui/widget`) comes from safekit too; then a complete measurement again, as level 3 holds only for the code it measured | Developer | done 2026-12-25: level 3 again |
| SF-65 | `config.yaml` can be edited in a window of RestoreSafe (GUI spec 10.3), with the editor of TidySafe, which safekit has for both now | Developer | done 2026-12-25 |
| SF-66 | The legend of the backup directory bar has a colored square for each segment (GUI spec OV-4): its entries looked as if they marked places on the bar | Developer | done 2026-12-25 |
| SF-67 | The editor of `config.yaml` has line numbers, colors and the place of Find ("2 of 5"), and the mouse wheel scrolls without delay (GUI spec ST-11, ST-16; safekit 0.4.0) | Developer | done 2026-12-25 |
| SF-68 | The editor of `config.yaml` shows unsaved changes and marks changed lines; **Save** keeps it open; **Close** asks whether to save; **Open in Editor** is gone: nothing needed it. **Find** highlights all places until it is cleared and has buttons; the message has a fixed room (GUI spec ST-11 to ST-16; safekit 0.5.0) | Developer | done 2026-12-26 |
| SF-69 | A list of the third-party code, `THIRD_PARTY_LICENSES`, and the licence texts in the ZIP, as in DeskSafe and TidySafe: the BSD, MIT and Apache licences ask for them (GUIDE-development section 3) | Developer | done 2026-12-26 |
| SF-70 | The bar of the backup directory has no gap between its segments: it looked like free space between backups and other data (GUI spec OV-4; safekit 0.5.1) | Developer | done 2026-12-26 |
| SF-71 | While a verification runs, the Status column says which folders are verified and which wait (GUI spec BK-8), and "Show log" on the progress card no longer flickers: each report placed the folder filter again, which painted what lies below it anew | Developer | done 2026-12-26 |
| SF-72 | The program icon also has the sizes 20, 24 and 64, so it is sharp at 125% and 150%, and is built from `assets/icon/` without a copy in `build/`, as in DeskSafe and TidySafe, whose new icons have the same style (GUIDE-development section 2) | Developer | done 2026-12-26 |
| SF-73 | RestoreSafe, TidySafe and DeskSafe are built the same way: the same scripts, the version in one place (`winres/winres.json`), and the Windows resources made by safekit 0.6.0 instead of `goversioninfo` (GUIDE-development sections 2 and 3) | Developer | done 2026-12-26 |
| SF-74 | The same dot folders in RestoreSafe, TidySafe and DeskSafe: `.github` with the same triggers, names of jobs and rulesets, `.vscode` and `.editorconfig`; the pre-push hook is gone (SPEC-ci section 5) | Developer | done 2026-12-26 |
| SF-75 | GUIDE-development holds only what is RestoreSafe's own: setup in short, icon, builds, manual tests, benchmarks. How to update Go and publish a release is in CONTRIBUTING section 7, once instead of twice | Developer | done 2026-12-26 |
| SF-76 | The same guides in RestoreSafe, TidySafe and DeskSafe: GUIDE-development, GUIDE-ci and GUIDE-test. The general part of GUIDE-ci is in safekit, once instead of three times | Developer | done 2026-12-26 |
| SF-77 | A click on the header of a run on Restore backup always selects the run (GUI spec BK-4): the list doesn't report such a click, and RestoreSafe relied on the keyboard focus, which doesn't always follow. The log and details windows scroll with the wheel and stop with it (BK-5; safekit 0.7.1) | Developer | done 2026-12-26 |
| SF-78 | The last differences between RestoreSafe, TidySafe and DeskSafe that had no reason: one tool for the licences (safekit since 0.7.0) instead of three copies, the same strict staticcheck, the same comments in `.gitignore` and `.gitattributes`; and a SECURITY.md, with private reports turned on at GitHub | Developer | done 2026-12-26 |
| SF-79 | The dialog after **Update config.yaml** explains each setting removed or added, names a recommended value that was raised, and has a button to edit the file (GUI spec ST-10) | Developer | done 2026-12-27 |
| SF-86 | **Delete…** follows the folder filter as Restore and Verify do: with one folder chosen, only its backup is deleted (GUI spec BK-10, core spec 9.1) | Developer | done 2026-12-27 |
| SF-87 | One dialog about an out-of-date `config.yaml` instead of two (replaces the one of SF-79): it explains each setting before the update; **Update**, **Edit** and **Not now**. The editor shows the same explanations beside the text (GUI spec ST-10, ST-17) | Developer | done 2026-12-27 |
| SF-88 | The log window has the checkbox **Only warnings and errors** instead of two buttons that looked like actions (GUI spec BK-5) | Developer | done 2026-12-27 |
| SF-89 | The question about an out-of-date `config.yaml` is a window of RestoreSafe with headings in bold and three large buttons that say what they do, instead of a Windows dialog, which can't format its text; the explanations beside the editor have the same headings (GUI spec ST-10, ST-17) | Developer | done 2026-12-27 |
| SF-90 | "Recommended value raised" has an icon of its own, an amber arrow in a ring: it needs a decision, unlike a missing setting (GUI spec ST-10) | Developer | done 2026-12-27 |
| SF-91 | The size of a differential in the plan also counts files of which only the change time is new. On some network drives a copy keeps the old creation time, and the plan showed "0 B" for it; the backup itself stored it (core spec 6.2) | Developer | done 2026-12-27 |
| SF-92 | The progress of a differential counts the files in folders that were moved or renamed since the full backup from the start; the plan can't know them before the keys are unlocked (GUI spec BR-3) | Developer | done 2026-12-27 |
| SF-93 | The plan and the log say that files are "backed up again" instead of "stored again" (owner, 2026-12-27) | Developer | done 2026-12-27 |
| SF-98 | High, data loss, rare: a cleanup deleted the files of an older backup that was being moved back into the backup directory, after a move the only copy (owner, 2026-12-29). Retention deletes no incomplete set by itself any more, and nothing of a chain that got files during the run; the health check names older incomplete sets (`INCOMPLETE_OLDER`; core spec 9, GUI spec 11.8). In return, what a crash leaves of a deletion (SF-37) is deleted by hand | Developer | done 2026-12-29 |
| SF-99 | Socket files, and the pipes and devices of WSL, are left out with a warning instead of ending the backup (owner, 2026-12-29); app aliases of Windows, which can't be opened either, are left out like links (core spec 6.4.1) | Developer | done 2026-12-29 |
| SF-100 | A click on the header "Unfinished backups of …" selects the first of them, or leaves the one selected (GUI spec BK-4; owner test of SF-98, 2026-12-30) | Developer | done 2026-12-30 |
| SF-101 | **Delete…** for a run without sets (cancelled, failed, or deleted by hand): it deletes the log, after a question without the chain ID, since no backup is lost (core spec 9.1, GUI spec BK-10; owner, 2026-12-30) | Developer | done 2026-12-30 |
| SF-102 | An unfinished backup has a header of its own ("Unfinished backup of Docs from 2026-12-30"), which shows the selection like that of a run; no row is ever highlighted. Replaces the grouping by day and SF-100's choice of the first row (GUI spec BK-4; owner, 2026-12-30) | Developer | done 2026-12-30 |
| SF-103 | safekit 1.0.0. When the copied recovery code can't be taken off the clipboard, a message says so and what to do (GUI spec 13.3); before, nobody learned of it | Developer | done 2026-12-30 |
| SF-104 | safekit 1.0.1: a page that scrolls no longer flickers. The other dependencies, the tools and the GitHub actions were up to date | Developer | done 2027-01-01 |
| SF-105 | Retention doesn't count a full backup that can't be read (A.2; core spec 6.1, 9). Found by RF-215 | Developer | done 2027-01-01 |
| SF-106 | A folder keeps its backup name while another one of the same name can't be reached (A.2). Found by RF-215 | Developer | done 2027-01-01 |
| SF-107 | After a verification found a backup damaged, the next one is a full backup, and retention doesn't count the damaged one (A.2; core spec 6.1, 8, 9, 10; GUI spec 11.4). Found by RF-216 | Developer | done 2027-01-01 |
| SF-108 to SF-110 | True results of verifications: a differential is verified only with its full backup, a set out of reach isn't damaged, and damaged blocks are always recorded (A.2; core spec 6, 8; GUI spec 11.4). Found by RF-217 | Developer | done 2027-01-01 |
| SF-111, SF-112 | The result of a verification found last counts, whatever the clock said before; SF-108 and SF-110 in the cases they missed (A.2; GUI spec 11.4). Found by RF-218 | Developer | done 2027-01-01 |
| SF-113 | Deleting a log keeps what it says of backups that are still there (A.2; core spec 9.1). Found by RF-219 | Developer | done 2027-01-01 |
| SF-114, SF-115 | Damage that the drive reports counts like a wrong checksum, and a log that can't be read leads to a warning and no cleanup (A.2; core spec 6.1, 8, 9). Found by RF-220 | Developer | done 2027-01-01 |
| SF-116, SF-117 | Content of the wrong form counts as damage, and what a log says of a damaged backup doesn't get lost (A.2; core spec 6.1, 8). Found by RF-221 | Developer | done 2027-01-01 |
| SF-118 | A backup file whose cloud program doesn't answer isn't called damaged (A.2; core spec 8). Found by RF-222 | Developer | done 2027-01-01 |
| SF-122 | The pages no longer flicker when the height of a table is dragged, or when the result of a backup, restore or verification appears or is closed; nothing below the bar stays cut off (GUI spec OV-9; safekit 1.2.0). Found by the owner | Developer | done 2027-01-01 |
| RF-223 | The GUI scripts leave the mouse where it is; only the comparison of two builds still parks it, since it compares pixels (SPEC-test 6) | Developer | done 2027-01-01 |
| A.4 | Owner tests over everything, once, after RF-214, SF-65 to SF-79 and SF-86 to SF-92 | Owner | done 2026-12-27 |
| — | Release 2.4.0, after it | Developer, with the owner's OK | open |

Planned for 2.5.0, after this release: SF-80 to SF-85 (`config.yaml`), SF-94 to SF-97 (a backup as a drive), SF-119 to SF-121 (the path of a folder) and RF-224 to RF-228 (window tests in Go), see [Next release: 2.5.0](#next-release-250).

Next free IDs: SF-123, RF-229.

# Part A: Fixes and gaps

## A.1 Rules

- None of the items changes the backup format; every backup of 2.x stays readable.
- Each item is a commit of its own with its tests. The CHANGELOG entries of SF-22 to SF-30 came together with SF-31.
- The living specs mark what isn't built with "(not built yet: SF-n)". The commit that finishes an item removes its marks.

## A.2 Items

| Item | Severity | What went wrong in 2.3.0 | Now | Status |
|---|---|---|---|---|
| SF-22 | High, security | The check of the key set read the backup again and proved that header, but the run went on with the key set read before the password was entered. A backup directory that answers the two reads differently got a changed recovery slot into every later backup. | The proven key set must equal the planned one (core 6.3). | Done |
| SF-23 | High, restore | A file name with half of a surrogate pair is stored as it is in the TAR, but JSON changes it in the manifest. Restore and verify stopped at that file. | A backup leaves the file out with a warning; older sets that hold one restore, that file under the replaced name (core 5.2). | Done |
| SF-24 | Medium | Two names in a folder that differ only in case (WSL), or share their lower case (`İ`/`i`), failed the backup after all data was written. | The second is left out with a warning (core 5.2). | Done |
| SF-25 | Medium | `C:\Data` and `D:\data` got backup names that Windows takes as the same file; the second failed in every run. | Both get the path alias, as equal names do. | Done |
| SF-26 | Medium | One sharing violation while the finished parts were renamed ended the backup; the next run deleted the parts still named `.tmp`. | The rename is tried again for 30 seconds and never replaces a file; parts are created exclusively (core 4.7). | Done |
| SF-27 | Medium, restore | Many tiny files can need more than 999 parts although the preflight expected fewer; the run reported success, but the set couldn't be read. | The write fails and removes the set (core 4.7). | Done |
| SF-28 | Medium | Without `verify_after_backup`, new sets weren't read back before retention (core 9, condition 2). | Each new set is opened once; a failure gives a warning and no cleanup. | Done |
| SF-29 | High, data loss | A full backup whose last part is missing for a while counted as an interrupted backup: retention deleted its other parts, and its differentials were lost. | It is kept while its chain has a complete differential (core 9). | Done |
| SF-30 | Low | A last-write time of exactly 1970-01-01 00:00 UTC was taken as "none". | It is restored. | Done |
| SF-31 | Docs | `cryptox` named old Argon2id defaults; core 10 said that the recovery code is off by default in every mode. | Corrected, with the changelog for SF-22 to SF-30. | Done |
| SF-32 | Security | Only the length of a new password was checked, so `aaaaaaaaaaaa` passed. | Passwords that are easy to guess are refused, and a new password can be tried again without a limit ([SPEC-password.md](SPEC-password.md)). | Done |
| SF-33 | Medium | The preflight added 5 % for overhead, far too little for many tiny files, so SF-27 stopped such a backup only late. Its check also counted excluded files, and walked every source a second time. | 2 KiB per file on top; it uses what was measured for the plan (core 4.7). | Done |
| SF-34 | Docs | Encryption can't keep someone from deleting backups or putting back an older state, and Windows can write keys to the page file or `hiberfil.sys`. | The README recommends a second, offline copy and an encrypted system drive. | Done |
| SF-35 | High, data loss | When the source drive or share went away during a backup, every file that couldn't be found counted as deleted meanwhile. The backup ended as successful without them, and retention could delete the older backups that had them. Found by RF-205. | The backup of the folder fails (core 6.5). | Done |
| SF-36 | High, wrong result | When the backup drive went away during a deletion, by hand or by retention, its parts counted as deleted already, and the run reported sets as deleted that are still there. Found by RF-205. | The deletion fails (core 9). | Done |
| SF-37 | Medium | A crash after the first part of a set was deleted left a set without a header. It counted as unreadable, so every later cleanup deleted nothing, with a warning, until the set was deleted by hand. A part in use left the set half deleted. Found by RF-204. | The last part goes first, after a check that all can be deleted (core 9). | Done |
| SF-38 | Low | The attributes of a restored file with a path over 260 characters couldn't be set (a warning for each). Found by RF-205. | They are set. | Done |
| SF-39 | Low | Retention deleted the log of a differential whose header can't be read, and took an incomplete set for old when the time of its parts couldn't be read. Found by RF-205. | Both are kept (core 9). | Done |
| SF-40 | High, wrong result | A restore gave its folder the final name, which stands for complete, while Windows still had content only in memory. A power cut then left files that were empty or full of zeros there, and nothing said so. Found by RF-206. | The files are flushed first (core 7.7). | Done |
| SF-41 | Low, not seen | A file on a share that comes and goes could count as deleted although Windows gave another reason. A folder with a reparse point of a kind that Windows doesn't disguise could be backed up empty when its tag couldn't be read for a moment. Found by RF-206. | Both count as unreadable (core 6.5). | Done |
| SF-42 | High, data loss, rare | After a clock that was up to a day ahead was corrected, older full backups were dated later than the new one. Retention, which went by the date alone, could delete the full backup that the same run had just written; only the log said so. Found by RF-206. | The chain of this run counts as the newest (core 9). | Done |
| SF-43 | High, wrong result, rare | On a network drive a restore didn't wait for the server. Windows may send the content of a file after the file was closed; when the server was full or gone by then, the restore still counted as complete. Found by RF-207. | Each file is flushed completely (core 7.7). | Done |
| SF-44 | Medium | The backup directory inside a source was left out only when both were reached by the same path, although the plan said that it is left out. With a junction or a mapped drive, the backup failed or held the older backups. Found by RF-207. | The final paths are compared (core 6.4.2). | Done |
| SF-45 | High, wrong result, rare | On FAT and exFAT, a differential could take a file for unchanged that had grown while a program had it open, because the listing of its folder has the old size until then. Found by RF-207. | The size is read from the file (core 6.8). | Done |
| SF-46 | Low | A file named only with a no-break space ended the backup of its folder with an internal error. Found by RF-207. | It is backed up. | Done |
| SF-47 | Low | On a drive or server without file locks, a restore was refused with "a backup is running". Found by RF-207. | It goes on with a warning, as on a read-only medium (core 14). | Done |
| SF-48 | Medium, restore | A differential was refused for lack of space when it and its full backup together didn't fit, although its files did. Found by RF-207. | The file list decides, before anything is written (core 7.2). | Done |
| SF-49 | High, wrong result, rare | On FAT and exFAT, a write through an open file changes no time until the program closes it. A differential took such a file for unchanged when its size stayed the same, and a mixture of old and new content copied meanwhile wasn't noticed. Found by RF-208. | There, a file open for writing counts as changed and is read twice (core 6.5, 6.8). | Done |
| SF-50 | High, wrong result, rare | A restore into a symbolic link on this PC that leads to a network folder counted as local, so SF-43 wasn't fixed there. Found by RF-208. | The final path decides (core 7.7). | Done |
| SF-51 | High, data loss, very rare | The finished parts got their final names, and nothing brought the names to the drive before retention deleted older backups. On FAT and exFAT, which have no journal, a power cut could leave the new set under its temporary names, which the next backup deletes, with the older ones gone. Found by RF-208 in the code, not seen. | The names are flushed first (core 4.7). | Done |
| SF-52 | Medium | The status on Create backup stayed green while a folder never got a new backup, because the reminder looked at the newest backup of all folders. The run that failed said so, and the red note and the dates stayed. Found by RF-208. | Each folder counts by itself (GUI 3.5). | Done |
| SF-53 | High, wrong result, rare | A file written again within the resolution of its times, right after the full backup had read it, kept its times: 2 seconds on FAT32, 10 milliseconds on exFAT, a tick of the clock on NTFS. With the same size, every differential took it for unchanged. Found by RF-209. | Files written shortly before or during the full backup are compared by content (core 6.5, 6.8). | Done |
| SF-54 | Medium, restore | A file named like a short name of Windows (`rechnu~1.pdf` beside `rechnung 2020.pdf`) stopped the whole restore on a drive with short names, as `C:` usually is. Found by RF-209. | Such names are created first in their folder (core 7.2.1). | Done |
| SF-55 | High, wrong result, very rare | For a source behind a symbolic link to a network folder, the file system of the local drive counted, so SF-45 and SF-49 were not fixed there. Found by RF-209. | The final path decides (core 6.8). | Done |
| SF-56 | Low | A whole drive or share as a folder to back up failed only after the password was entered. Found by RF-209. | The plan and the health check refuse it (core 6.4.2). | Done |
| SF-57 | Low, rare | Two folders that differ only in case, in a folder with case-sensitive names, counted as one, and the second was not backed up. The page called it a duplicate. Found by RF-209. | Windows is asked whether they are the same (core 6.4.2). | Done |
| SF-58 | High, wrong result, very rare | A source that is itself a link to a drive whose final paths Windows doesn't know, as some RAM disks and encrypted drives, was walked as a link, which is never followed: its backup was empty and counted as successful. Found by RF-210. | The root of the walk is followed; one that is no folder ends the backup (core 6.4.1). | Done |
| SF-59 | Low, very rare | Where names are case-sensitive, a folder with the same path as the backup directory but for case was left out of its source. Found by RF-210. | Windows is asked whether it is the backup directory (core 6.4.2). | Done |
| SF-60 | Low, rare | A source whose name is too long for the names of its backup files, or which Windows reserves, failed only after the password was entered. Found by RF-210. | The plan and the health check refuse it (core 6.4.2). | Done |
| SF-61 | Low, rare | A file dated before 1677 or after 2262 was restored with another date. Found by RF-210. | The restore finds the date in what the backup holds (core 7.6). | Done |
| SF-62 | High, wrong result, very rare | When Windows gave no answer for a moment, a file on a FAT or exFAT drive counted as not open for writing, and the drive as one with exact times: a differential could take a changed file for unchanged. Found by RF-211. | No answer counts as the unsafe one, and the file is read (core 6.8). | Done |
| SF-63 | High, backup can't be read, theoretical | Exclude patterns of more than 1 MB made a file list that no reader accepts; without `verify_after_backup`, nobody was told. Found by RF-211. | Such a backup ends with an error (core 5.2). | Done |
| SF-64 | Low | The verification of a differential that holds files only in an older version, because they couldn't be read, ended without a warning. The backup itself and the list on Restore backup had named them. Found by RF-212. | It warns and names them, as a restore does (core 8). | Done |
| SF-105 | High, data loss, rare | A planned differential whose full backup turned out damaged became a full backup, as it should, but retention still counted the damaged one as a chain to keep and deleted an older good one, which the plan hadn't listed. Found by RF-215. | Each full backup that counts as kept is read first; a damaged one doesn't count (core 9). | Done |
| SF-106 | Low | With two folders of the same name, one of them on a drive that isn't connected, the other lost the path in its backup name, so the pages showed it as never backed up. No backup could start meanwhile. Found by RF-215. | A folder that can't be backed up counts for the names, too. | Done |
| SF-107 | High, wrong result | After a verification had found a full backup damaged, the next backup was a differential of it: it ended as successful without a warning, but couldn't be restored completely. Retention counted the damaged chain as one to keep and would later have deleted an older good one. The page said "Create a new backup", which did just that. Found by RF-216. | A failed verification leads to a full backup, and its chain doesn't count (core 6.1, 9). A restore records the damage it finds, and a differential's verification names its full backup when that is the damaged one (core 8). | Done |
| SF-108 | High, wrong result | With `verify_after_backup: true`, Restore backup showed a differential as Verified although its full backup was never verified (the setting was turned on later) or was damaged: only the differential's own data is read after a backup. Found by RF-217. | A differential counts as verified only when the newest result of its full backup is good, and as damaged when that is damaged (GUI 11.4). | Done |
| SF-109 | Medium | A verification that stopped because the network drive was gone or a file was in use was recorded as failed: the pages called the backup damaged, and since SF-107 the next backup would have been a full one for it. Found by RF-217. | Such a result is marked as unreadable and says nothing about the set (core 8, GUI 11.4). | Done |
| SF-110 | Low | Damage in the form of a block, such as sectors full of zeros, failed a restore or backup, but wasn't recorded as damage of the set as other damage is. Found by RF-217. | The errors about the form of a block have a cause of their own, `cryptox.ErrMalformed`, which `job.RecordDamage` knows. | Done |
| SF-111 | High, wrong result | The newest result of a verification was found by the local time of its log line. A good result from a clock that was ahead, or from another time zone, hid the damage that a later verification found: the page said Verified, and the next backup was a differential of the damaged full backup. Found by RF-218. | A result has its time in UTC, and one later than those known of the set (GUI 11.4). | Done |
| SF-112 | Low | SF-108 took a verification by hand for one of the differential's own data when the log had no result of its backup, as after a crash: the page never said Verified. SF-110 missed a block whose length is damaged so that it ends after its section; the message was then only "EOF". Found by RF-218. | A verification that read both is marked as `whole`; the end of the data inside a block counts as damage and has words. | Done |
| SF-113 | High, wrong result | The verification of a differential that finds its full backup damaged writes that into the log of the differential's run. When the user deleted the differential and then its log, the result was gone, and the next backup was a differential of the damaged full backup again. Found by RF-219. | Before a log is deleted, its newest results about sets that are still there go into the logs of their own runs (core 9.1). | Done |
| SF-114 | High, wrong result | A restore or a backup that failed to read a backup because its drive reported an error, such as a bad sector, didn't record the damage, so the next backup was a differential of it (as SF-107). A verification took some of these errors, such as a checksum of ReFS that doesn't match, for a set out of reach (SF-109). Found by RF-220. | Every error of Windows from reading a part file counts as damage (`container.ErrDrive`), except those known to say nothing about the content (core 8). | Done |
| SF-115 | High, wrong result | A log that another program had locked was taken for one without results: the damage it named was unknown to the backup, which ended as successful as a differential of the damaged set. Found by RF-220. | The backup ends with a warning, and nothing is deleted (core 6.1, 9). | Done |
| SF-116 | High, wrong result | A restore that met content which decrypts well but doesn't have the form RestoreSafe writes, such as a wrong TAR header after a memory fault of the PC that made the backup, failed without recording the damage, so the next backup was a differential of it (as SF-107). Found by RF-221. | These errors of `archive` have the cause `cryptox.ErrMalformed` (core 8). | Done |
| SF-117 | High, wrong result | What a log says of a damaged backup could get lost: when the log was deleted by hand while that backup was incomplete, when the cleanup couldn't read the log, or when the directory couldn't be listed for a moment. The next backup could then be a differential of the damaged one. Found by RF-221. | Such a log stays, and a directory whose logs can't be listed ends the run (core 6.1). | Done |
| SF-118 | Low | When the program of a cloud folder didn't answer while a backup file was read, SF-114 took that for damage. Found by RF-222. | These errors of Windows count as out of reach, too. | Done |

## A.3 Behaviour to know

- **SF-23, SF-24:** the files left out count as names Windows can't restore, so the run ends with warnings, as for `name.` or `CON`. The preflight counts the names of SF-23, not those of SF-24.
- **SF-25:** affected folders change their backup name, so each gets a full backup next. Backups made under the old name stay, and retention no longer touches them.
- **SF-29:** such a full backup stays until it is complete again or its chain is deleted by hand. Since SF-98, this goes for every incomplete backup.
- **SF-32:** the Windows user name and the computer name count as common words, so the same password can be accepted on one PC and refused on another. This concerns new keys only.

## A.4 Owner tests

All passed, 2026-12-27.

Once, over everything, on Windows 11:

1. Restore and verify a 2.3.0 backup with the password, with the YubiKey and with the recovery code.
2. Back up `C:\Data` and `D:\data` together, twice.
3. Create a file with a broken name in PowerShell, then back up, restore, and read the warning: `[IO.File]::WriteAllText("$PWD\photo $([char]0xD83D).jpg", "x")`
4. Move the last part of a full backup that has a differential elsewhere, run a backup with `retention_keep: 3`, move the part back, restore the differential.
5. Back up to the NAS once.
6. A backup of a folder with very many small files on the NAS: the Create backup window opens sooner than with 2.3.0 (SF-33).
7. New keys: the new CR-2 row of [GUIDE-test.md](GUIDE-test.md) section 2 (passwords that are refused).

## A.5 Decisions

Decided by the owner, 2026-12-22:

| # | Question | Decision |
|---|---|---|
| O-1 | 2.3.1 or 2.4.0? | **2.4.0**, since SF-32 changes what users can do. |
| O-2 | Estimate 2 KiB per file for the part count? | **Yes** (SF-33). |
| O-3 | Recommend an encrypted system drive in the README? | **Yes** (SF-34). |
| O-4 | Snapshots on the NAS, or a second, offline copy? | **A second, offline copy** (SF-34). |

# Part B: Refactoring round after 2.3.0

| | |
|---|---|
| Status | Done 2026-12-22, except for the race detector, which runs in CI after the push |
| Follows | [SPEC-refactoring.md](SPEC-refactoring.md) |
| Baseline | `v2.3.0` for size and throughput; the checks ran on `db984ef` (SF-22 to SF-32 built) |
| Scope | The code of SF-22 to SF-33 and what it touches. The rest was reviewed on 2026-12-19 and has not changed since except for the last fixes of 2.3.0. Not touched: the backup format, the texts, the order of questions. |

## B.1 Purpose

The last round closed three days before. This one is small: it looks at what the 36 changed Go files of Part A left behind, and measures that they cost no speed.

## B.2 Baseline (measured 2026-12-22)

| Measure | After 2.2.0, result (2026-12-19) | This round, start | This round, result |
|---|---|---|---|
| Tracked files / Go lines | 466 / 61,607 (production 36,840) | 480 / 63,225 (production 37,506); over 500 lines: `gui/view/strings.go` 737 (texts only), `backup/workflow.go` 537, `manifest/manifest.go` 505 | 482 / 63,046 (production 37,441); over 500 lines only `strings.go` 737; next `health.go` 496 |
| Go toolchain, dependencies | go 1.27.5; `yaml/v4` 4.0.0, `x/crypto` 0.62.0, `x/sys` 0.51.0 | the same, all current; of the tools' modules, `x/exp/typeparams` had a newer version | all current (RF-183) |
| Static analysis, dead code, vulnerabilities, markers | nothing reported | nothing reported | nothing reported |
| Tests and coverage | pass, 60.5 % | pass; `fsx` was below its floor after SF-26 (90.2 % of 92 %) until its rename got a test there | pass, 61.2 %, every package at its floor |
| Race, fuzzing | pass; 13 fuzz targets | 14 fuzz targets pass (new: `FuzzCheck` of `security/password`); race not run, as this PC has no gcc | 14 fuzz targets pass; race open: CI runs it after the push |
| Throughput, SSD (backup / restore) | 347 / 192 MiB/s | `v2.3.0`, alternating with the result: best run 303.2 / 164.2 | best run 303.4 / 170.0 |
| Throughput, network share | restore 61.3 MiB/s | not measured | not measured: nothing in a file's path to the share changed |

**Throughput.** The machine was in use, and single runs of the same build varied by more than a factor of two (49 to 303 MiB/s), so only the best runs are compared; they are equal. In the quietest alternation the medians were 284 (new) and 301 MiB/s (`v2.3.0`), in others the new build was up to 9 % slower or much faster. No loss is proven, and none above the 10 % of SPEC-refactoring 5.3 shows; the release gate can repeat it on an idle machine.

## B.3 Constraints

The standing constraints of SPEC-refactoring section 2, and the one kept from the earlier rounds: **fewer lines is not a goal of its own.**

## B.4 Structure

**RF-163 (P3) One place paces the rename that waits.** Evidence: SF-26 put the retry into `fsx`, but 500 ms and 30 seconds stood in `setwriter` and in `restore`, there with a wrapper whose timing the tests swapped.
Change: `fsx.RenameWhenFree(from, to)` keeps the timing; its own test covers a held file and a folder that holds one.
Done in `2acc58f`.

**RF-164 (P3) One function reports what the walk leaves out.** Evidence: the count and the callback stood three times in `archive/build.go` after SF-24.
Change: `leaveOut` takes the words and the counter.
Done in `237abfb`.

**RF-165 (P3) `workflow.go` and `manifest.go` are back under 500 lines.** Evidence: 537 and 505 lines.
Change: moves only, checked as in SPEC-refactoring 5.1: writing one set is in `backup/set.go`, the rules for paths and names in `manifest/path.go`.
Done in `69d3963`.

## B.5 Dead and legacy code

**RF-168 (P3) No fallback for a source without a backup name.** Evidence: five places, each with its own copy of the rule for an empty `BackupName`. `plan.ResolveSources` always sets it, so only sources made by tests ever got there; neither `deadcode` nor staticcheck sees that.
Change: the fallbacks are gone, and the tests name their sources.
Done in `ffc16a4`.

## B.6 Performance

Looked at: how often a backup walks its sources. RF-143 had left one walk, by its test; the part count made a second one through `fsx.DirectorySizeBytes`, which that test doesn't see. SF-33 removed it together with the function. Names are now compared per folder during the walk (SF-24): no difference in the benchmark.

## B.7 Security

Looked at: the password check keeps the password in slices it clears, never in a string or a map key; refusals reach neither the log nor an error that is logged (tested); the names it reads from the environment only make it stricter. No item.

## B.8 Tests

Not an item of its own: two tests of the part limit wrote a file of 1 GB each. With SF-33 they need none, and `backup` alone runs in 17 to 20 s (35 s in the last round).

## B.9 Tooling, build and documentation

**RF-183 (P3) The tools' last outdated module.** `x/exp/typeparams`, needed by staticcheck. Done in `3af3aac`.

## B.10 Not part of this round

- What SPEC-refactoring 5.8 decided against; no reason to reopen any of it.
- Cancelling while a finished part waits for its name (SF-26) takes effect after at most 30 seconds, as at the end of a restore. It needs a held file and a cancel at that moment.

## B.11 Carried over

Nothing. The next round's IDs go on from RF-184.

# Part C: Second refactoring round before 2.4.0

| | |
|---|---|
| Status | Done 2026-12-24 |
| Follows | [SPEC-refactoring.md](SPEC-refactoring.md) |
| Baseline | `b85e67a`, the result of Part B |
| Scope | All production code. Not touched: the backup format, the texts, the order of questions, the log. |

## C.1 Purpose

`deadcode` and staticcheck have reported nothing for several rounds. This round looked for what they can't see: fields that are filled but never read, parameters that always get the same value, exported names nothing uses, and work done for a result nobody looks at. A small program on top of `go/packages` found the candidates (SPEC-refactoring 5.2 says how); each was checked by hand.

## C.2 Baseline (measured 2026-12-24)

| Measure | Part B, result (this round's start) | This round, result |
|---|---|---|
| Tracked files / Go lines | 482 / 63,046 (production 37,441); over 500 lines only `gui/view/strings.go` 737 | 483 / 62,418 (production 36,965); over 500 lines only `strings.go` 733; next `gui/app.go` 487 |
| Go toolchain, dependencies | go 1.27.5; all current | the same |
| Static analysis, dead code, vulnerabilities, markers | nothing reported | nothing reported |
| Tests and coverage | pass, 61.2 %, every package at its floor | pass, 61.0 % (covered code went, too), every package at its floor |
| Race, fuzzing | 14 fuzz targets pass; race runs in CI | 14 fuzz targets pass (`FuzzParseChallengeJSON` is now `FuzzChallengeData`); race passes in CI |
| Throughput, SSD (backup / restore) | alternating with the result: best median 328.2 / 191.9 MiB/s | best median 329.7 / 188.0 MiB/s |

**Throughput.** Three alternations with this round's start first gave a backup up to 10 % slower than the start; three more with the result first gave the same speed (322.9 and 323.0 MiB/s in the quietest). The order made the difference, not the code: alternate in both orders.

## C.3 Constraints

The standing constraints of SPEC-refactoring section 2, and **fewer lines is not a goal of its own.**

## C.4 Structure

**RF-184 (P3) One type counts written bytes.** Evidence: the same private `countingWriter` in `archive/build.go` and `container/set.go`, next to `fsx.CountingWriter`.
Change: both use the one in `fsx`.
Done in `f3aa7e0`.

**RF-185 (P3) One function resolves a path to its target.** Evidence: `resolveRoot` in `archive/walk.go` repeated `fsx.FinalPath`, with the handling of `\\?\UNC\`.
Change: `fsx.ResolvePath`, used by both.
Done in `cd8dcf9`.

**RF-186 (P3) A plan reads the free space once.** Evidence: the report, the check that blocks and the number in the window each asked Windows, three times per plan in `backup` and in `restore`, so one plan could show two values.
Change: `fsx.FreeSpace` is read once and passed on; the checks' tests no longer depend on the disk they run on.
Done in `d10bbfb`.

**RF-187 (P3) New keys that aren't used are zeroed in one place.** Evidence: `enrollKeySet` zeroed the master key on six error paths, one by one.
Change: one `defer`, called off when every slot has been proven.
Done in `34298d6`.

## C.5 Dead and legacy code

**RF-189 (P2) The health check finds only what is shown.** Evidence: it still built the whole report of the console version (rows that say OK, scopes, texts), of which the window reads only the problems.
Change: it returns warnings and errors, and whether one blocks a backup.
Done in `0db6916`.

**RF-190 (P2) No fields that nothing reads.** Evidence: about 25 fields of plans, questions, progress reports, list rows and the container's write result were filled in and never read; the SHA-256 of the manifest was computed on every write for one of them.
Change: removed, with the parameters that carried them. SPEC-gui no longer says that a status in a list has an icon: it never had one, its text says it.
Done in `33d0b88`.

**RF-191 (P3) No names that nothing uses.** Evidence: constants, methods and glyphs without a use, or used by tests alone. `deadcode` doesn't report constants, and takes every method of a type as used once a value of it is stored in an interface.
Change: removed; the tests read the fields.
Done in `be6c622`.

**RF-192 (P3) A backup doesn't measure a source a second time.** Evidence: `backupDirectory` measured a source without a size, but every run passes the sizes of its plan.
Change: removed; the total of a source that couldn't be measured is unknown, as the progress bar already allows.
Done in `986ab46`.

**RF-193 (P3) No parameters and branches with only one value.** Evidence: for example, the text for a wrong YubiKey behind a parameter that was always false, card headings with a link no card had, three fallbacks for an empty path alias.
Change: removed.
Done in `d427d54` and `7675172`.

**RF-194 (P2) The YubiKey challenge is data, not JSON text.** Evidence: registering a YubiKey encoded the challenge as JSON for its only caller, which parsed it at once; checking a header encoded it again to validate it.
Change: `ChallengeData.Validate`, with the same checks and texts; its fuzz target stays.
Done in `9d29f8c`.

## C.6 Tests

RF-189 found a health test that could never fail: it looked for a scope name the code doesn't use. The test now checks the problem itself, and SPEC-refactoring 5.5 names the pattern.

RF-194 removed covered code from `security/yubikey`, which put it below its floor in CI (59.9 % of 61 %), not on this PC. The device lookups that never ran in CI now have tests that use whatever devices the machine has (`anydevice_test.go`).

## C.7 Documentation

**RF-198 (P3) The checklist names what this round looked for.** SPEC-refactoring 5.2 and 5.5. Done with this part.

## C.8 Not part of this round

- What SPEC-refactoring 5.8 decided against; no reason to reopen any of it.
- Parameters with one value whose name explains the call (`renameWhenFree`, the window helpers), and the fields of Windows structures.

## C.9 Carried over

Nothing. RF-188 and RF-195 to RF-197 were not given out. The next round's IDs go on from RF-199.

# Part D: Third refactoring round before 2.4.0: level 2

| | |
|---|---|
| Status | Done 2026-12-24 |
| Follows | [SPEC-refactoring.md](SPEC-refactoring.md), with the measurement of [SPEC-quality.md](SPEC-quality.md) |
| Baseline | `cbfd72f` |
| Scope | What the first quality report shows as open for level 2. Not touched: the backup format, the texts, the order of questions, the log. |

## D.1 Purpose

The first measurement gave level 1. Level 2 asks that a person can understand each function, and that the tests reach the code. This round closes both, the critical packages first.

## D.2 Baseline (measured 2026-12-24)

| Measure | This round's start | Result |
|---|---|---|
| Functions with a complexity over 20, without a reason | 21 | 0 |
| Functions over 100 lines, without a reason | 5 | 0 |
| Test coverage of the program | 63.4 % (tests alone) | 86.4 % (tests, and the GUI scripts of CI) |
| Critical packages with 90 % coverage by their own tests | 14 of 18 | 18 of 18 |
| `format/container` / `setwriter` / `archive` / `workflow/backup` | 85.9 / 85.2 / 87.5 / 89.6 % | 96.3 / 95.5 / 93.8 / 96.6 % |
| Deliberate bugs the tests of the critical packages notice | 78.1 % (`setwriter` 51 %) | 83.7 % (`setwriter` 84 %) |
| Level | 1 | **2** |

## D.3 Constraints

The standing constraints of SPEC-refactoring section 2, and two for this measurement: no limit is raised and no exception is added to reach a level, and a function is split only where its parts have a name of their own.

## D.4 Structure

**RF-199 (P2) Long functions are split by what they do.** Evidence: the 23 functions the report named; the longest, the window's message loop `app.message`, had 121 lines and a complexity of 40.
Change: each part got the name of its job, for example the checks of a manifest entry by its type, a folder's plan by the question it answers, a hero by the kind of problem. `config/keys.go` and `gui/app.go` are two files each, by topic.
Done in `7045c5a` and `c9e4c08`. `Panel.message` in `gui/widget` was split, too; TidySafe and DeskSafe have copies of that package.

**RF-200 (P3) A new password is zeroed where it was read.** Evidence: found while splitting `enrollKeySet`: the password lived until the end of the enrollment, although each key slot holds its own copy.
Change: `newSlots` zeroes it when the slots are made.
Done in `7045c5a`.

## D.5 Tests

**RF-201 (P2) The packages that write backups have tests for their failures.** Evidence: coverage under 90 % in four critical packages, and in `setwriter` the tests noticed only 51 % of the deliberate bugs.
Change: tests for a source that can't be read, a full disk, a name that is taken, a stream that breaks off, a set that is gone, keys that can't be created, a cancelled cleanup, and a differential from its base to its counters. They found no defect in the program.
Done in `4443ece`.

**RF-202 (P2) The GUI scripts count for the coverage.** Evidence: `internal/gui` had 4.7 %, because the tests that drive the real window were not counted.
Change: CI builds the program for the smoke test with coverage and keeps the result as `gui-coverage`. For this the scripts close the window instead of ending the process; that also tests closing it.
Done in `dacaa3e`.

## D.6 Tooling and documentation

**RF-203 (P3) Higher coverage floors** for the four packages of RF-201 (SPEC-ci 6.2). SPEC-quality section 7 says how the window's coverage gets into the measurement. Done with this part.

## D.7 Not part of this round

The rest of level 3: failure tests for a missing drive and for a crash while backups are deleted, and a full review. The deliberate bugs (80 %) are met already.

## D.8 Carried over

Nothing. The next round's IDs go on from RF-204.

# Part E: Fourth refactoring round before 2.4.0: level 3

| | |
|---|---|
| Status | Done 2026-12-25: level 3 |
| Follows | [SPEC-refactoring.md](SPEC-refactoring.md), with the measurement of [SPEC-quality.md](SPEC-quality.md) |
| Baseline | `5989824` |
| Scope | What the quality report shows as open for level 3. Not touched: the backup format, the texts, the order of questions, the log. |

## E.1 Purpose

Level 3 asks for proof: a test for each failure that can hit an operation, and a full review that finds no serious defect.

## E.2 Baseline (measured 2026-12-24)

| Measure | This round's start | Result |
|---|---|---|
| Failures without a test | 6 | 0 |
| Deliberate bugs the tests of the critical packages notice | 83.7 % | 82.7 %, with a new choice of 150 for each package, after RF-212 |
| Serious defects in the last full review | 4 (2026-12-22, all fixed) | 2 (RF-205), then 2 (RF-206), 2 (RF-207), 3 (RF-208), 2 (RF-209), 1 (RF-210) and 2 (RF-211), all fixed; **0 (RF-212)** |
| Level | 2 | **3** |

## E.3 Constraints

The standing constraints of SPEC-refactoring section 2. A failure counts as tested only if the test makes it happen, and a review counts with what it found, also after the fix.

## E.4 Tests

**RF-204 (P2) Each failure has a test.** Done 2026-12-24; it found SF-37. The drive is a letter that the test maps to a folder and takes away again (`internal/testutil/drive`). Evidence: the report names six: a missing drive while a backup is created, restored, deleted and cleaned up, and a crash while backups are deleted and cleaned up.
Change: a test for each, against the real operation.
Acceptance: no open cell in the table "Failure tests" of the report.

## E.5 Review

**RF-205 (P1) Full review of the critical packages.** Done 2026-12-24: two serious defects (SF-35, SF-36) and three smaller ones (SF-37 to SF-39). Evidence: the last one (2026-12-22) found four serious defects.
Change: all 18 packages read with the checklist of SPEC-refactoring section 5; each finding becomes an item with a test that fails on the old code.
Acceptance: the review is entered in `quality/evidence.json` with its count.

**RF-206 (P1) Second full review.** Done 2026-12-24: two serious defects (SF-40, SF-42) and a smaller one (SF-41). Evidence: RF-205 found two serious defects, and level 3 asks for a review that finds none.
Change: all 18 packages read again after the fixes, with the drive that goes away, the crash and the misleading "doesn't exist" as questions to each file operation.
Acceptance: as RF-205.

**RF-207 (P1) Third full review.** Done 2026-12-24: two serious defects (SF-43, SF-45) and four smaller ones (SF-44, SF-46 to SF-48). It also measured a limit of comparing sizes and times, writes through a mapped view, which the README now names (core D6, 13.1). Evidence: RF-206 found two serious defects.
Change: all 18 packages read again. Questions this time: does the code keep each promise of core 4 to 9 and 14, sentence by sentence; and what do a power cut and a clock that is wrong do to each result that is reported as done?
Acceptance: as RF-205.

**RF-208 (P1) Fourth full review.** Done 2026-12-24: three serious defects (SF-49 to SF-51) and a smaller one (SF-52). What Windows does on each file system was measured on a CI runner with drives of NTFS, ReFS, exFAT and FAT32, local and as shares. Evidence: RF-207 found two serious defects.
Change: all 18 packages read again. Questions this time: which answer of Windows does the code take as given (a size, a time, a success, an error code), and what does that call promise on NTFS, exFAT, FAT32, and a network drive; and are the fixes of RF-204 to RF-207 right themselves?
Acceptance: as RF-205.

**RF-209 (P1) Fifth full review.** Done 2026-12-24: two serious defects (SF-53, SF-55) and three smaller ones (SF-54, SF-56, SF-57). The resolution of times and short names were measured on a CI runner, on NTFS, ReFS, exFAT and FAT32, local, as shares and behind a link. Evidence: RF-208 found three serious defects.
Change: all 18 packages read again. Questions this time: are the fixes of SF-49 to SF-52 right themselves, and complete at every place that does the same; and for each result the user sees as done or as fine, which state of the files, the drive or the clock would make it false?
Acceptance: as RF-205.

**RF-210 (P1) Sixth full review.** Done 2026-12-24: one serious defect (SF-58) and three smaller ones (SF-59 to SF-61). Drives mounted in a folder, with and without a letter, through junctions and `subst`, were measured on a CI runner: all are backed up. Evidence: RF-209 found two serious defects.
Change: all 18 packages read again. Questions this time: are the fixes of SF-53 to SF-57 right themselves; and what does the code assume about names, paths and links (length, case, short names, drives, two ways to one folder) that Windows does not promise?
Acceptance: as RF-205.

**RF-211 (P1) Seventh full review.** Done 2026-12-24: two serious defects (SF-62, SF-63), one of them theoretical. Every place that ignores an error or turns it into yes or no was listed and judged. Evidence: RF-210 found a serious defect.
Change: all 18 packages read again. Questions this time: are the fixes of SF-58 to SF-61 right themselves; and what does each function do when a call it makes fails, and does its caller learn of it?
Acceptance: as RF-205.

**RF-212 (P1) Eighth full review.** Done 2026-12-25: no serious defect, one small one (SF-64). Every check whose answer something later relies on, and every number, size and length that is written, was followed to where it is used. Evidence: RF-211 found two serious defects.
Change: all 18 packages read again. Questions this time: are the fixes of SF-62 and SF-63 right themselves; what can change between a check and what relies on it; and which number, size or length has no limit?
Acceptance: as RF-205.

# Part F: Level 3 again

| | |
|---|---|
| Status | Done 2027-01-01: level 3 again, measured at `2c1e993` ([REPORT.md](quality/REPORT.md)): mutants 84.3 %, coverage of the program 87.5 %, no serious defect in the last of eight full reviews (RF-215 to RF-222), which found nine before |
| Follows | [SPEC-quality.md](SPEC-quality.md) |
| Baseline | `e66a70e`, with the dependencies of SF-104 |
| Scope | Level 3 holds only for the code it was measured on (`843d235`). Since then SF-65 to SF-104 and safekit 1.0 came in, which changed 5 of the 18 critical packages. |

## F.1 Review

**RF-215 (P1) Ninth full review.** Done 2027-01-01: one serious defect (SF-105) and a smaller one (SF-106). Evidence: the code changed since RF-212.
Change: all 18 packages read again, and the changes of the window since then. Questions this time: what do others do at the same time (Explorer, another PC, a sync program, programs that move files in the source); what do earlier runs and states leave behind that a later one relies on; and are SF-86, SF-91, SF-92 and SF-98 to SF-103 right themselves?
Acceptance: as RF-205.

**RF-216 (P1) Tenth full review.** Done 2027-01-01: one serious defect (SF-107). Evidence: RF-215 found a serious defect.
Change: all 18 packages read again. Questions this time: are the fixes of SF-105 and SF-106 right themselves; and where does the program know or learn that something is wrong, and does every later step of the same run, and the next run, still act as if it were right?
Acceptance: as RF-205.

**RF-217 (P1) Eleventh full review.** Done 2027-01-01: one serious defect (SF-108), and SF-109 and SF-110. Evidence: RF-216 found a serious defect.
Change: all 18 packages read again. Questions this time: is the fix of SF-107 right itself, together with SF-105; and for each message that says something was done, kept, checked or deleted: is it true in every path that leads to it, and is each thing that isn't done said?
Acceptance: as RF-205.

**RF-218 (P1) Twelfth full review.** Done 2027-01-01: one serious defect (SF-111), and SF-112. Evidence: RF-217 found a serious defect.
Change: all 18 packages read again. Questions this time: are the fixes of SF-107 to SF-110 right themselves; and for each comparison, limit and order (dates, times, sizes, numbers, names, sorting): what happens at the limit itself, with equal values, and with a value from another clock, drive or version?
Acceptance: as RF-205.

**RF-219 (P1) Thirteenth full review.** Done 2027-01-01: one serious defect (SF-113). Evidence: RF-218 found a serious defect.
Change: all 18 packages read again. Questions this time: are the fixes of SF-107 to SF-112 right themselves, and do they fit together; and for everything the program writes and reads again later (sets, logs and their facts, the lock file, unfinished folders): what does each reader do when it is missing, cut off, from an older version, or written by a run that stopped halfway?
Acceptance: as RF-205.

**RF-220 (P1) Fourteenth full review.** Done 2027-01-01: two serious defects (SF-114, SF-115). Evidence: RF-219 found a serious defect.
Change: all 18 packages read again. Questions this time: are the fixes of SF-107 to SF-113 right themselves, and do they fit together; and for everything a user can do between two runs or while one runs (delete, move, rename, copy back or open files, change `config.yaml`, change the keys, restore into a folder in use): which decision of the next step is then wrong, and does the user learn of it?
Acceptance: as RF-205.

**RF-221 (P1) Fifteenth full review.** Done 2027-01-01: two serious defects (SF-116, SF-117). Evidence: RF-220 found serious defects.
Change: all 18 packages read again. Questions this time: are the fixes of SF-105 to SF-115 right themselves, and do they fit together; and for each error that the code drops, turns into another one, or only logs: what does the run report in the end, and is that still true?
Acceptance: as RF-205.

**RF-222 (P1) Sixteenth full review.** Done 2027-01-01: no serious defect, one small one (SF-118). It also found a limit, which the README now names: folders are known by their names, so two PCs that share a backup directory, or a folder replaced by another one of the same name, share one series and its cleanup. It isn't counted, as the plan lists what is removed before the user starts; whether RestoreSafe should tell them apart is for the owner to decide. While a log can't be read, the page shows no result from it; the backup then says so (SF-115). Evidence: RF-221 found serious defects.
Change: all 18 packages read again. Questions this time: are the fixes of SF-114 to SF-117 right themselves; and for each thing a run promises the user (its result, its plan, its warnings, the state of a backup on the page): which input, state of the drive or order of events makes the promise false?
Acceptance: as RF-205.

## F.2 Measurement

After the last review: a complete measurement with new deliberate bugs, as in SPEC-quality.

# Next release: 2.5.0

Not part of 2.4.0; the plan of 2.5.0 takes this over (SPEC-docs section 3). It has four parts, which don't depend on each other, except that RF-227 comes with SF-95.

## `config.yaml` updates itself

**Goal:** every `config.yaml` is up to date with the version that uses it, comments included, without the user doing anything and without RestoreSafe behaving differently.

**Decided by the owner, 2026-12-27:** RestoreSafe updates the file automatically. This replaces the part of GUI spec decisions 9 and 13 by which it writes the file only on request; both change with SF-81. Their reason was that a written default hides a better one of a later version; SF-83 answers it.

| ID | What | Acceptance |
|---|---|---|
| SF-80 | **Build the file from the template.** `config-SAMPLE.yaml`, embedded in the program, gives the comments and the order. Values come from the user's file, copied as they are written there; a missing setting gets the default of `config`, **never the sample's value**: the sample has `retention_keep: 3`, a missing line means 0 (keep all), and writing 3 would delete old backups. A comment that no released `config-SAMPLE.yaml` contained is the user's own and stays with its setting. So does a list entry the user commented out | Tests with the samples of 2.0.0 to 2.4.0, changed and unchanged, LF and CRLF: the same effective configuration before and after; no user comment lost; a second run changes nothing. A fuzz test of the same |
| SF-81 | **Update automatically,** at start and when a file is read again, if a setting is missing or retired, or a comment is one of an earlier sample. A file the user only rearranged is left alone. A copy is saved first, and the file is written only when the effective configuration stays the same (as `config.Update` does now). When the file can't be updated or written, RestoreSafe goes on with it as it is and says why. The question "Update config.yaml?" goes away | GUI spec ST-10, 11.6 and decisions 9 and 13 updated first; tests for a read-only file, a file in flow style, and a file changed by another program meanwhile |
| SF-82 | **Say what happened.** The window of SF-89 opens once after an automatic update, worded for what was done, with **Edit** and **OK**; the editor shows the explanations beside the text (ST-17) then too. When only comments changed there is no dialog, only a line on the Settings page | Tests of both cases |
| SF-83 | **Changed defaults.** A list of the former values of `config-SAMPLE.yaml` replaces the single case of `config.RaisedDefaults`: a file that still has a former value gets a notice, never a new value | A test fails when a value in the sample differs from the one of the last release and has no entry and no text |
| SF-84 | **Renamed settings.** A list of old name, new name and conversion, so that the value is carried over instead of dropped | Tested with an invented setting, as there is none yet |
| SF-85 | **A file with a mistake at start.** RestoreSafe shows the message and ends, so the editor can't be reached when it is needed most. The message gets **Edit config.yaml**, which opens the editor at the line; once the file loads, RestoreSafe starts | Tests with an unknown setting, broken YAML and an invalid value |

SF-80 comes first; SF-81 needs it and SF-83. SF-82, SF-84 and SF-85 are independent of each other.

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

# Done when

- Every SF item is done, dropped with a reason, or moved to the next plan, and no "(not built yet: SF-n)" in the specs names an item that is done.
- All refactoring rounds are closed (SPEC-refactoring 8).
- The owner tests of A.4 have passed.
- The release is out. Then the next plan replaces this content.
