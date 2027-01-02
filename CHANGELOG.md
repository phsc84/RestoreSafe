# Changelog

All notable changes to this project are documented in this file.

This project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [2.5.0] - Unreleased

### Added
- The explanations in your `config.yaml` are now always those of the version you use: RestoreSafe updates them at start, without asking. Your settings, your own comments, and explanations you have changed stay as they are. A copy of the previous file is saved next to it; the Settings page names it.

### Changed
- **Update** in the window "config.yaml is out of date" now also writes the recommended `argon2` values when your file still has the weak ones from before 2.2 (`memory_mb: 512`); before, the window only named them, and only when something else was out of date. They count only for new keys. Values you have chosen yourself stay. If you chose the old ones on purpose, click **Keep my values**: RestoreSafe marks them with `# keep` in the file and doesn't ask again.
- `config-SAMPLE.yaml` now has `retention_keep: 0`, which keeps all backups, instead of 3. It is the value RestoreSafe has always used when the line is missing. Your `config.yaml` stays as it is. If you set up a new one, choose how many backups to keep: with 0, the backup disk fills up over time; 3 is recommended when space is limited.

## [2.4.1] - 2027-01-02

### Fixed
- During a backup, a restore or a verification, the title, the numbers of the progress, the line with the selected backup and the buttons disappeared for a moment now and then, which was seen as flicker. They no longer do.
- While you dragged the bar below the table in the windows **Create backup**, **Verify** and **Restore backup**, the texts and buttons followed the edge of the window one by one, which was seen as flicker. Now they move together.

### Dependencies
- `github.com/phsc84/safekit` 1.4.0 (was 1.2.0), which brings these fixes.

## [2.4.0] - 2027-01-01

### Security
- A backup that reuses your keys now makes sure that the keys it checked are the ones it goes on with. Since 2.3.0 it checks the backup they were read from, but it read that backup a second time to do so: a backup directory under someone else's control, such as a manipulated NAS, could show a changed header first and the real one for the check, and the changed recovery code was copied into every later backup. Your files were never readable this way.
- When the copied recovery code can't be taken off the clipboard, RestoreSafe now tells you and says what to do. Before, the code could stay there without a word when another program was using the clipboard at that moment. RestoreSafe also tries for a second before it gives up.

### Added
- **Edit config.yaml** opens the file in a window of RestoreSafe instead of another program. **Save** checks it first, names a mistake and marks its line, and what you save applies at once. The window has line numbers and colors, can search and undo, marks the lines you changed, and asks before it closes with unsaved changes.

### Changed
- **Delete…** on Restore backup now follows the folder filter, as **Restore…** and **Verify…** do: with one folder chosen, it deletes only that folder's backup, with the differentials that need it, and the other folders of the run stay. Before, it always deleted the whole run. With **All folders**, it still does.
- The question whether to update `config.yaml` now explains each setting that is no longer used or missing: what it means for you, its default and what it does. It also says when `argon2.memory_mb` still has the value recommended before 2.2. **Update** needs no second dialog any more: the Settings page names the copy of the previous file. **Edit** changes nothing and opens the file with the explanations beside it.
- The log window has a checkbox **Only warnings and errors** instead of two buttons.
- While a backup is verified, the Status column of Restore backup says which folders are already verified and which are still waiting; before, only the folder being read was marked.
- On the Create backup page, the sizes below the bar of the backup directory have a square in the color of their part of the bar, a small part stays visible, and there is no gap between the parts.
- When you create new keys, RestoreSafe refuses a password that is easy to guess: digits only (fewer than 20), few different characters, or mostly common words, names, years, repetitions and rows of keys, such as `Password2026!`. The dialog names safe choices: a password your password manager creates, or six random words. Your existing passwords keep working. A refused new password no longer ends the backup after three tries.
- The Create backup window counts the space each file needs beside its contents when it estimates the number of backup files, so a folder with very many small files is refused, or warned about, before the backup starts. It no longer counts files that `exclude` leaves out, and it reads each folder only once, which shortens the wait on large folders and network drives.
- The README recommends a second, offline copy of your backups, and an encrypted system drive.
- The ZIP has a new folder `licenses` with the licence of RestoreSafe and those of the code of others it contains. RestoreSafe doesn't need the folder to run.
- The icon of RestoreSafe is sharp in the title bar and in lists at a display scaling of 125% and 150%, too.
- **Delete…** on Restore backup also works for a backup that was cancelled or failed before a folder was backed up, and for one whose backups you deleted: it deletes the log, which is all that is left of it.

### Fixed
- Files of an older backup that you were moving or copying back into the backup directory could be deleted by the cleanup when a backup ran before all of them were there. After a move, that was the only copy. The cleanup no longer deletes an unfinished backup, and it leaves a backup alone that was put there while the backup was running. The Restore backup page names an unfinished backup; **Delete…** removes it when you don't need it.
- A socket file, which programs such as Docker, Git or an SSH agent leave behind, ended the backup of its folder, because Windows can't open it. So did the app aliases in `AppData\Local\Microsoft\WindowsApps`, such as `python.exe`, when you backed up your whole user folder. Sockets, pipes and devices hold no data: they are now left out with a warning. App aliases are left out like links.
- The Create backup window could show **0 B** for a differential although there was a new file: on some network drives, a copied file keeps all its old dates. Such files now count, and so do files that were renamed or moved. Only the size shown was wrong; the backup itself did contain them.
- After you had renamed or moved a folder, the progress bar of a differential stayed near its end for a long time, because the files in it are backed up again and it didn't expect them. It now counts them from the start.
- A power cut shortly after a restore could leave empty or incomplete files in a folder that the restore had reported as complete. The restore now writes everything to the drive before it gives the folder its final name. Restoring very many small files takes a little longer.
- A restore to a network drive could report files as complete that the server never got in full, when it ran out of space or the connection broke just after a file was closed. The restore now waits until the server has each file, and fails when it doesn't take one, also when the destination is a symbolic link to a network folder.
- A backup directory inside a folder to back up was not left out when one of the two was reached by another path, such as a junction or a mapped network drive, although the Create backup window said so. The backup then failed or held all older backups.
- A differential of a folder on a FAT or exFAT drive could miss that a file had grown while a program had it open, such as a log, and keep its older version without saying so.
- On such a drive, a change to a file that a program still had open went unnoticed too when the file kept its size: a differential kept the older version, and a file changed while it was copied could be backed up as a mixture of old and new content. RestoreSafe now reads files that are open for writing there, and checks that they stay the same while they are copied, also when a symbolic link leads to the drive.
- A file that a program wrote again in the moment after the full backup had read it kept the same date, because drives note times only roughly: to 2 seconds on FAT32, to 0.01 seconds on exFAT and NTFS. When its size stayed the same too, every differential took it for unchanged. RestoreSafe now compares the content of files that were changed shortly before the full backup or during it.
- When Windows could not tell for a moment whether a program was writing to a file on a FAT or exFAT drive, a differential took the file for unchanged. RestoreSafe now reads it to be sure.
- When a folder to back up was itself a link, such as a junction, to a virtual drive whose paths Windows can't resolve, as some RAM disks and encrypted drives are, its backup was empty and still counted as successful. The folder is now backed up.
- When the drive or network share with a folder to back up went away during the backup, RestoreSafe took the files it could no longer find for deleted ones. The backup ended as successful without them, and the cleanup could then delete older backups that still had them. Such a backup now fails, and older backups stay.
- The status on the Create backup page stayed green when only some of your folders had a recent backup, for example because each backup failed at the same folder. It now turns amber and names the folder whose last backup is older than `reminder_days`.
- With backups on a FAT or exFAT drive, such as many USB drives, a power cut right after a backup could undo its last step while the cleanup of older backups had already happened. The new backup then counted as unfinished and was removed by the next one. RestoreSafe now makes sure that the new backup is on the drive under its final name before it deletes an older one.
- A file on a network share that comes and goes is now treated as one that can't be read, not as deleted, when Windows gives no clear answer.
- When the drive with the backups went away while old backups were deleted, by the cleanup or with **Delete…**, RestoreSafe reported them as deleted although they were still there. The deletion now fails and says so.
- After a clock that was some hours ahead was corrected, the cleanup could delete the full backup that the same run had just written, because older backups had a later date. The backup of the current run now always counts as the newest.
- When RestoreSafe ended in the middle of deleting a backup, for example in a power cut, what was left could stop every later cleanup until you deleted it by hand. Later cleanups now go on, and the Restore backup page names what is left, so that you can delete it. A backup that another program is using is now left whole instead of losing some of its files.
- A folder with a file named like a short name of Windows, such as `rechnu~1.pdf` beside `rechnung 2020.pdf`, could not be restored to a drive that gives files short names, as `C:` usually does: the restore stopped because the name was taken.
- A file with an impossible date, such as the year 1601, which some programs set by mistake, was restored with another one, such as 2185. It now gets the date it had, also from existing backups.
- Files with a path of more than 260 characters did not get back their attributes, such as hidden or read-only, when they were restored.
- The cleanup of old backups keeps the log of a differential that can't be read, and never takes an unfinished backup for an old one because it can't read when it was written.
- A file whose name holds half of a character, such as an emoji that a program cut in two, made the whole backup of its folder impossible to restore or verify. A backup now leaves such a file out with a warning, and backups that already hold one can be restored: the file gets a replacement character in its name.
- A full backup whose last file was missing for a while, for example while you copied it back, was deleted by the cleanup of old backups, and its differentials could never be restored again. It now stays.
- Two folders to back up whose names differ only in case, such as `C:\Data` and `D:\data`, could not both be backed up: the second failed each time and asked you to delete the file of the first. Both now get a name with their path, as folders with equal names do; the next backup of each is a full backup.
- Where Windows tells folder names apart by case, as Linux programs can set it, a folder was left out when it had the same path as the backup directory but for case. It is now backed up.
- A whole drive, such as `D:\`, or a whole network share as a folder to back up failed only after you had entered your password, with an unclear message. So did a folder whose name is too long for the names of the backup files. The Create backup page and the health check now say at once that it can't be used and what to do instead.
- A file named only with a special space, such as a no-break space, made the backup of its folder fail with an internal error.
- On a drive or server that has no file locks, RestoreSafe said that a backup was running and refused to restore. A restore now goes on with a warning; a backup says what is wrong.
- The restore of a differential was refused for lack of space when the differential and its full backup together were larger than the free space, although the files to restore would have fitted. RestoreSafe now warns, and compares the size of the files once your keys are unlocked, before it writes anything.
- Two files in one folder whose names differ only in case, as WSL allows, or that Windows tells apart although they have the same lower case (`İ` and `i`), made the backup of the folder fail at its end with an internal error. The second is now left out with a warning.
- Two folders that differ only in case and lie in a folder with case-sensitive names, as WSL can create them, counted as the same folder, so the second was never backed up. Both are now.
- A virus scanner that held a finished backup file for a moment ended the backup, and the next one deleted what was written. RestoreSafe now tries again for up to 30 seconds.
- A folder with very many small files could need more than 999 backup files although the plan expected fewer; the backup was reported as finished but could not be restored. A backup that passes the limit now stops and asks for a larger `split_size_mb`.
- Without `verify_after_backup`, a new backup is now opened once after it was written. If that fails, the run ends with a warning and deletes no old backups.
- A file last changed on 1970-01-01 at 00:00 UTC, as some archives set it, keeps that time when it is restored; before, it got the time of the restore.
- **Verify…** said that every file matched, without a warning, when the backup holds some files only in an older version because they could not be read when it was made. It now warns and the log names them, as a restore does; it also names files whose names Windows does not allow.
- **Show log** below the progress bar flickered on Restore backup while a verification or restore ran, and was not at the right edge.
- On Restore backup, a click on the line with the date of a backup did not always select the backup. It now does, whether its folders are shown or collapsed.
- The window of a log or of details went on scrolling after the mouse wheel had stopped. It now stops with the wheel.
- When the full backup that a differential needed turned out to be damaged, RestoreSafe made a new full backup instead, as it should, but the cleanup still counted the damaged one as a backup to keep. With `retention_keep: 2`, it then deleted the older, good one. The cleanup now reads the file list of each full backup it counts, leaves out a damaged one and keeps an older one instead. The Restore backup page shows the damaged backup as **Damaged**.
- After a verification had found a full backup damaged, the next backup was still a differential of it. It ended as successful, but it couldn't be restored completely either. RestoreSafe now makes a new full backup then, and the cleanup doesn't count the damaged one as a backup to keep, so an older, good one stays. Damage that a restore comes across counts in the same way.
- With `verify_after_backup: true`, Restore backup called a differential **Verified** although its full backup had never been verified, for example because you turned the setting on later, or had been found damaged. Right after a backup, only the differential's own data is read. It now counts as verified only when its full backup is too; **Verify…** reads both.
- When a verification stopped because the network drive went away or another program had a file open, RestoreSafe called the backup damaged. It now says that the verification failed, and the backup keeps its status.
- When a backup had been verified while the clock of the PC was ahead, or in another time zone, damage that a later verification found could be taken for the older result. Restore backup then went on to call the backup verified, and the next backup was a differential of it. The result found last now always counts.
- When you deleted a damaged differential and then the log it left, RestoreSafe also forgot that its full backup was the damaged one, and the next backup was a differential of it again. It now keeps that result.
- A restore that failed because the drive couldn't read a backup file, for example at a bad sector, didn't count as a sign of damage, and the next backup was a differential of that backup. It now counts like a wrong checksum. The same holds for content that decrypts well but doesn't have the right form.
- When another program has a log in the backup directory locked, a backup now warns that it can't know whether that log names a damaged backup, and deletes no old backups.
- Deleting the log of a run is refused while that log names a backup as damaged whose files aren't complete at the moment. Before, this was forgotten, and the next backup could be a differential of it.
- When two folders to back up had the same name and the drive of one wasn't connected, the pages showed the other one as if it had never been backed up, because it lost its longer backup name. It now keeps it.
- A page that is longer than the window flickered while you scrolled it. It no longer does.
- The window flickered when you dragged the bar below a table, and before the result of a backup, restore or verification appeared. It no longer does.
- After you had dragged the bar in the Create backup window, the text below the table could stay cut off.

### Dependencies
- `github.com/phsc84/safekit` 1.2.0 (new): the controls of the window, which were part of RestoreSafe before, are now in a module of their own by the same author, shared with two other programs. They look and work as before.

## [2.3.0] - 2026-12-21

### Security
- Before a backup reuses your keys, it checks them against the backup they were read from, with the keys it has just unlocked, and stops before it writes anything if that backup's header was changed. Before, someone who could write to the backup directory, without knowing your password, could damage the recovery code in the newest backup, and every later backup copied it: you would have learned of it only when you needed the code. The check needs no further password, YubiKey touch or time. If a backup stops this way, remove the backup it names or choose **New keys + full backup**.
- New keys check the recovery code from the text you are shown, read as you would type it in, instead of from the code in memory. A fault between the two would otherwise show only when you need the code; now the backup stops before it writes anything and asks you to throw that code away.

### Added
- **Delete…** on Restore backup deletes a backup run, or an unfinished backup on its own. The Delete window lists everything that goes, grouped by folder: every folder of the run, also those the folder filter hides, and with a full backup every differential that needs it, also those of later backups. You confirm by typing the chain ID it names, and the Delete button turns blue once it matches; no password is needed, and the files don't go to the recycle bin. The deletion takes the lock of a backup, deletes the differentials before their full backup, and stops cleanly on an error or a cancel, so what is left can always be restored. The run's log stays and says what was deleted. Before, backups could be deleted only by the cleanup after a backup or in Explorer, where nothing says which full backup a differential needs.

### Changed
- RestoreSafe checks your backups each time you return to its window from another program, not only after five minutes, so a drive you connected again or backups you deleted or copied in Explorer show at once. **Refresh** on Create backup and Restore backup and **Reload** on Settings are gone: a changed `config.yaml` was already read on a return, and now one that couldn't be read is read again too. Where something can change while the window stays in front, the message offers **Check again**: an unreadable backup, a `config.yaml` that can't be loaded, the backup directory that can't be reached, and the YubiKey page. A backup directory on a NAS that sleeps is woken by each return.
- A backup dated more than a day in the future, written while the clock of a PC was wrong, is no longer taken as the newest: new backups don't take their keys from it or build differentials on it, and the cleanup of old backups keeps it and doesn't count it among the newest. Before, such a backup ranked first until its date came, and the cleanup could delete good backups because of it. Create backup and Restore backup name it with its date and ask you to check the clock of the PC that made it.
- After **Copy**, the recovery code dialog says that the code stays on the clipboard only until you click **Continue**, and asks you to paste it into your password manager first. Before, only the last line of the note said so, in the same words before and after the click, and a code lost this way can't be shown again.
- A file that a program rewrites while it is backed up, without changing its size, is now treated like a file that can't be read (`on_unreadable_file`): the backup stops, or with `skip` lists it and goes on. Before, it was backed up as a mixture of old and new content whose checksum matched. RestoreSafe compares the file's size, last-write time and change time before and after the copy. **Note:** log files and databases that a program writes while the backup runs are now reported where they were backed up silently before; close that program, or back them up with `skip`.
- A differential also compares a file's creation time and its attributes (read-only, hidden, system) with the full backup. On NTFS the change time already covered them; on FAT and exFAT drives, which have none, a file that only became hidden or read-only kept its old attributes in the differential. The first differential after the update can store some files again although their content is the same.
- A restore or verification of a differential checks first that its full backup holds every file it takes from there, and stops before it creates a folder if one is missing or different. Before, such a damaged pair failed only after the whole full backup had been read and its files written.
- Restore backup checks the file system of the destination. On a FAT32 drive, which can't store a file of 4 GiB or more, the restore now stops before it writes anything and names the file; before, it failed in the middle. A FAT32 or exFAT drive also gets a warning that it keeps the times of the restored files only to 2 seconds (10 milliseconds on exFAT).
- Folders that overlap are named. A folder to back up that lies inside the backup directory is refused, as its backup would hold the backups; before, it was accepted. The Create backup window says when the backup directory inside a folder is left out, and when a folder lies inside another one and is backed up twice. Paths are compared as Windows resolves them, so a folder listed twice through a junction is backed up once.
- When the YubiKey doesn't unlock your keys a second time in a row, the question adds that each wrong PIN counts and that after 8 the YubiKey locks its PIN, which only a reset undoes, and that makes the keys unusable.
- When you create keys, a line under the password fields says when your password has a character that not every keyboard has, such as an accented letter, and asks you to make sure you can type it on the PC you'll restore on. The password is accepted as it is.
- **Show log** follows a backup, restore or verification while it runs: it opens at the end of the log, about once a second adds the new lines and stays at the end, unless you scrolled up to read, and its title says how long the run has been going on. Before, it showed the lines that were there when it opened.
- **Folders to back up** on Create backup shows the path of each folder instead of its name only, before and while a backup runs, so you see which drive and location it is on. A path that is too long is shortened before the folder's name (`M:\My super lon…\backup folder`); the tooltip has it in full.
- The progress bar of a backup, restore or verification covers the whole step, all its folders, and the bytes under it count all of them; the Status column still shows each folder's percentage. Before, the bar repeated the Status column of the current folder.
- The progress of a differential backup shows what it stores: the bar, the bytes and the speed count only new and changed files, against the estimate of the plan ("300 MB of about 1.2 GB"), and until the first one is found the card says "Checking for changes…". Before, they counted all files of the folders, also those that were only compared with the full backup, so the total was far too large and the speed too high.
- A backup reads the folder lists of each source folder once less: the progress bar takes its total from the measurement that the plan made. A differential, which copies little, mostly walks the folders, so it starts copying sooner; for a folder of 100,000 files on an SSD, the walk takes about 4 seconds.
- A restore sets the times of each file before it closes it, instead of opening it a second time for them. Restores to a NAS are about 11 % faster, to a local SSD about 3 %; the more small files, the more it saves.

### Fixed
- A differential that replaced one you deleted by hand, and got its number, no longer shows "Verified" on Restore backup without having been verified. The logs now name each backup by its nonce too, and a result counts only for the backup it is about; logs of earlier versions are read as before.
- The cleanup of old backups deletes an old chain from its newest differential down to its full backup, also when a clock that was set back dated a differential before its full backup. Before, it could delete the full backup first, and a cleanup that was interrupted then left differentials that can't be restored. Unfinished differentials of that chain are deleted with it, before its full backup.
- A restore to a network share that doesn't take the times or attributes of files no longer fails. The files are restored and checked as before; the result names the folders whose files keep the time of the restore instead, and the log names the files. Before, the first such file stopped the restore.

### Dependencies
- `golang.org/x/crypto` 0.62.0 (was 0.61.0).

## [2.2.0] - 2026-12-13

### Security
- New keys make guessing your password much more expensive: each guess now needs 4 GB of memory instead of 512 MB, with 2 passes instead of 3 (`argon2` in `config.yaml`). Unlocking takes 5 to 7 seconds on an ordinary PC, creating new keys up to half a minute, and both need a PC with 8 GB of memory or more. Your current keys stay as they are and all older backups still open; Create backup tells you when your keys are weaker than new ones would be, and **New keys + full backup…** creates stronger ones. Most `config.yaml` files still hold the old values (`time: 3`, `memory_mb: 512`, `threads: 4`), because they were in `config-SAMPLE.yaml`: RestoreSafe warns about them until you raise `memory_mb` to 4096, or remove the `argon2` block and let RestoreSafe add it with the new values at its next start. Backups with the new default keys can also be restored with RestoreSafe 2.0 and 2.1.
- Before it unlocks or creates keys, RestoreSafe checks that the PC has the memory for it, and asks you to close other programs if not, instead of ending without a word.
- A restore or verification also checks that each file in the backup data starts where the backup's encrypted file list places it, and that nothing but padding follows the end of the data. Backups written by RestoreSafe always pass; the check makes a backup changed by someone who has its keys fail instead of restoring files from the wrong place.

### Changed
- A file or folder whose name Windows can't create, such as `CON` or `aux`, a name ending with a dot or a space, or one with `|`, `?` or `*`, is no longer backed up: a restore would have stripped the dot, opened a device instead of the file, or failed. Like a link, it is named in the log and counted in Create backup and on the result card, which asks you to rename it; it doesn't stop the backup or the cleanup of old backups.
- A restore of an older backup that holds such a name restores everything else and says which files or folders it couldn't create; their content in the backup is still checked. Before, the restore could stop there or restore the file under another name.
- A restore writes each folder into `<name> (incomplete)` and gives it its own name only once every file has matched its checksum. A restore that fails or is cancelled leaves `<name> (incomplete)`, and a file whose content didn't match is deleted, so a folder under its own name is always a complete copy; before, a broken restore kept the final name and could hold a file with wrong content. Restore backup refuses a destination that still holds such a folder from an earlier attempt and names it. If another program blocks the rename for 30 seconds, the restore is reported as complete with a warning that says which folder to rename.
- A `config.yaml` with more than one document (a second `---`) is rejected; before, everything after it was ignored without a word. Messages about an invalid `config.yaml` are worded differently, and the advice on backslashes in paths now also shows for paths such as `"D:\Docs"`.
- The title bar has the color of the sidebar.
- "Never reset your YubiKey" on Create backup is shown as information, no longer as a warning: there is nothing to fix.
- Messages are easier to read, in the window and in the log: an error names the folder or file once, as Windows writes the path, and says in plain words what happened and what to do, for example "Docs wasn't backed up: the folder D:\Docs doesn't exist any more. If you moved or renamed it, change source_directories in config.yaml". Before, such a message repeated the path up to three times, named functions of Windows and chained "failed" several times. The log adds the number of the Windows error. Scripts that search the logs for the old wording need a change.
- The `argon2` settings are no longer capped or refused at start. `memory_mb` can be up to 32768 and `time` can be 1; a value that new keys shouldn't have is used with a warning, and one that isn't possible stops only a backup that creates new keys, never a restore. If your file says more than 4096 for `memory_mb`, which earlier versions lowered to 4096, it now takes effect with the next new keys. Backups whose keys use more than 4096 or one pass need this version or later to restore.
- A changed `config.yaml` is used without **Reload** or **Refresh**: RestoreSafe reads it again when you return to its window and before a backup, restore or verification. Before, **Back up now…** planned with the settings read last, so a backup could go to the previous backup directory or miss a folder you had just added. When you save a change while the Create backup window is open, the window updates its plan. While the file has an error, no backup starts, and Create backup shows the error.
- While the Create backup window is open, the main window behind it stands still. Before, its progress bar moved as if the backup had already started.
- When your keys have other `argon2` settings than `config.yaml`, the Create backup window says that the keys keep their own, and **Show details** lists those. Before, it listed the settings of the file, which count only for new keys.

### Dependencies
- YAML: `go.yaml.in/yaml/v4` 4.0.0 instead of `go.yaml.in/yaml/v3` 3.0.6, which gets no more bug fixes.

### Fixed
- A type badge (FULL, DIFF 1) keeps its colored background on a selected row, in Create backup, Restore backup and the Restore backup window. Before, a selected row showed it as plain text at the left of its cell, and kept doing so after the window lost the focus and the row its highlight.
- **Show log** works while a backup, restore or verification runs. Until the run ends, its lines are in a file in the TEMP folder, and the log window looked only in the backup directory: during a backup it said the log couldn't be opened, during a restore or verification it showed the earlier runs without this one. An error about a file that can't be opened names its path once.
- When a differential's full backup can no longer be used once the backup reaches its folder (for example because its files were deleted after the plan was shown), the folder's row on Create backup now shows FULL, the type that is written, as the log already said, instead of the plan's DIFF.
- Resizing the window no longer leaves the YubiKey item at the bottom of the sidebar drawn twice or cut off; the other drawn parts of the window (progress bar, splitter grip, icons) are redrawn whole too.
- In the Restore backup window, resting the mouse on a checked folder shows the full path it is restored to, or of the folder that already exists there. Before, no tooltip appeared. The Folder column, dragged wider or narrower, now keeps its width while you change the folders or the destination, as in the other tables.
- The columns of the tables on Create backup and Settings no longer jump left and right while you resize the window across the height at which the page starts to scroll. The content of every page keeps its width; the scroll bar appears in the margin at the right, which is a little wider now.
- When the files of a backup couldn't be written, for example because the backup drive was full, the error could say that a source file couldn't be written to the backup ("backup aborted") instead of the cause.
- **Back up now…** stays on Create backup when there is only a warning. With `retention_keep: 1`, or when the backup directory ran out of space, **Edit config** or **Show backups** stood in its place, and no backup could be started until the warning was gone.
- Text and data passed to Windows controls could in rare cases be read from memory that was already freed or moved.
- A password or recovery code that contains an incomplete character, which pasting can produce, is no longer changed silently: such a character made two different passwords the same, or turned into a replacement character. The dialog now asks to type it in again, without counting an attempt. Passwords without such a character are read exactly as before.

## [2.1.3] - 2026-12-09

### Security
- Built with Go 1.27.5, which fixes security issues in `encoding/json` (used by RestoreSafe) and other packages of the standard library.

### Dependencies
- Go 1.27.5 (was 1.27.4).
- `golang.org/x/crypto` 0.61.0 (was 0.59.0).
- `golang.org/x/sys` 0.51.0 (was 0.50.0).

## [2.1.2] - 2026-12-04

### Changed
- The README and the Create backup window, when it creates new keys, say that the logs next to your backups are not encrypted and which names they reveal: your source folders and every file or link that wasn't backed up.
- `retention_keep` keeps at least 2 chains (0 still keeps all). Old chains are deleted right after a new backup; if the backup disk or NAS loses power at that moment, the new backup can be damaged, and with 1 chain no backup would be left. A `retention_keep: 1` is used as 2: Create backup and the Retention card on Settings show a warning until `config.yaml` says 2 or more.

### Removed
- The keyboard shortcuts `Ctrl+1` to `Ctrl+4`, `Ctrl+B` and `F5`. The pages are in the sidebar, **Back up now…** and **Refresh** are on the page; access keys, `Tab`, `Enter` and `Esc` work as before.

### Fixed
- On Restore backup, the line below the list names a backup set of an older day without the time of its run, as it already did for today and yesterday: "Documents, differential 3 of Sun 27 Sep".
- A backup directory on a network drive (for example a NAS) that is still locked by a PC that was switched off or crashed during a run no longer makes the next backup, restore or verification fail with "Another RestoreSafe window is backing up, restoring or verifying". RestoreSafe says that the lock was probably left after a lost connection and tries again every 5 seconds for up to 5 minutes, since the NAS releases such a lock within a few minutes; **Cancel** stops waiting. A backup that runs on another PC is named, with the time it started.
- A source folder that is a junction or symbolic link (for example a Documents folder redirected to another drive) is backed up again. Until now, its backup was empty and reported as successful.
- Links inside a source folder (junctions, symbolic links, mount points), which RestoreSafe never follows, are no longer left out without a word: the log names each, and the result card counts them per folder. The Create backup window says how many a folder has, and how many of its cloud files (OneDrive, iCloud) are only online and are downloaded for the backup.
- The recovery code is handled as carefully as a password: a code typed to unlock is read and cleared like a password, also when you cancel, and a code you copied when it was created is taken off the clipboard when you continue, unless you copied something else since. The dialog says so.
- When the log of a backup, restore or verification can't be saved in the backup directory, the result card now says so and names the copy in the TEMP folder, which **Show log** opens. Before, this was reported nowhere, and the copy in TEMP was the only one. A log that can't be created, or that misses lines, is reported the same way.

### Dependencies
- Go 1.27.4 (was 1.27.2).
- `golang.org/x/crypto` 0.59.0 (was 0.58.0), `golang.org/x/sys` 0.50.0 (was 0.49.0), `go.yaml.in/yaml/v3` 3.0.6 (was 3.0.5).

## [2.1.1] - 2026-10-19

### Fixed
- The log of a backup, restore or verification is written again to a backup directory on some network shares (for example a NAS). Since 2.1.0, the log there stayed empty, and its lines were left in a file in the TEMP folder.

## [2.1.0] - 2026-10-18

### Added
- **YubiKey page**, at the bottom of the sidebar while your configuration or your backups use a YubiKey (`Ctrl+4`): whether Windows and the connected YubiKey are ready (FIDO2, firmware), **Test YubiKey…** to check that it opens your backups, help with the PIN, a reset and FIDO2 (it starts Yubico Authenticator, or opens its download page), and technical details to copy into a bug report. It updates when a YubiKey is plugged in or pulled out.
- With a YubiKey, the Keys card on Create backup says how the first backup sets it up, and warns never to reset it.
- When your YubiKey doesn't unlock your keys at the start of a backup, for example because it was reset, the backup no longer just fails: **Try again**, or **Create new keys + full backup**, which shows the plan with new keys to start. The dialog says whether your older backups still open with your recovery code.
- The sidebar shows the item under the mouse.

### Changed
- A backup doesn't start while more than one YubiKey is connected: new keys would register the one you touch, and nothing would say which. Restore and verify work as before.
- With a YubiKey (`authentication_mode` 2 or 3), new keys always come with a recovery code, whatever `recovery_code` says, so a lost or broken YubiKey doesn't lose your backups.
- A setting RestoreSafe no longer uses no longer stops the start: it is ignored. At start, a dialog names such settings and the ones missing from `config.yaml`, and **Update config.yaml** removes the old ones and adds the missing ones with their defaults (a copy of the previous file is kept). **Not now** asks again at the next start. This replaces **Add to config.yaml** on the Settings page.
- A new recovery code stays on screen until you tick **I have stored my recovery code**: only then is **Continue** (formerly **I have stored it**) enabled, so a habitual click on the blue button doesn't lose the code.
- The windows that show the plan of a backup and of a restore are titled **Create backup** and **Restore backup**, like the pages they open from.
- A failed backup, restore or verification, and a backup set that fails its check after the backup, are logged as **ERROR** lines with the reason. They used to be warnings, and the reason of a failed run was missing from the log. **Warnings and errors** in the log window shows them.

### Removed
- The spare YubiKey and its setting `yubikey_spare`: a key set has one YubiKey, and the recovery code is the fallback. RestoreSafe offers to remove `yubikey_spare` from `config.yaml`. Backups whose keys have a spare YubiKey can no longer be opened.
- The developer tool `yubidiag`: the YubiKey page replaces it.

### Fixed
- Scrolling a page slowly no longer leaves controls painted over each other.
- A restore and a verification of the same backup, run at the same time in two windows, no longer lose lines of each other's log.
- A folder deleted while a backup runs no longer stops the backup or shows as a file that could not be read; like a deleted file, it is simply not in the backup.

### Dependencies
- `golang.org/x/crypto` 0.58.0 (was 0.57.0), `golang.org/x/sys` 0.49.0 (was 0.48.0).

## [2.0.0] - 2026-10-10

**Breaking change:** RestoreSafe 2.0 uses a new backup format. It cannot restore backups created by 1.x, and 1.x cannot restore 2.0 backups. Keep RestoreSafe 1.0.2 to restore your 1.x backups; 2.0 never modifies or deletes them. Start from the new `config-SAMPLE.yaml`. See "Updating from RestoreSafe 1.x to 2.0" in the README.

**Breaking change:** a 1.x `config.yaml` doesn't load if it contains `io_diagnostics`: the setting is gone, and RestoreSafe 2.0 refuses settings it doesn't know. Remove the line; `log_level: "debug"` now includes the I/O diagnostics.

### Added
- Windows application instead of the console menu. **Create backup** shows whether your folders are protected, **Restore backup** lists every backup run with its log, **Settings** shows the configuration and reloads it. Every backup, restore and verification shows its plan first, then its progress (with Cancel) and the result per folder. Works with the keyboard, screen readers, display scaling and high contrast.
- Differential backups, chosen automatically per folder and shown before the backup starts; **Full backup instead** forces a full backup. Settings in the new `differential` section.
- Restore and verify check every file against its SHA-256 checksum, from an encrypted manifest in every backup. Verify used to check only the archive structure.
- Restore of creation and modification times and of the read-only, hidden and system attributes.
- Spare YubiKey (`yubikey_spare`) and recovery code (`recovery_code`). **New keys + full backup…** changes the password or replaces a lost YubiKey; older backups keep opening with the old credentials.
- New settings: `exclude`, `on_unreadable_file`, `reminder_days`, `password_min_length`.
- The startup check reports incomplete backups, differentials whose full backup is missing, leftovers of interrupted backups, and 1.x backups.

### Changed
- The console menu is gone. `-config=<absolute path>` still selects another configuration.
- New file names: `[Directory]_ID_DATE_FULL-001.enc` and `[Directory]_ID_DATE_DIFFnnn-001.enc`; a full backup and its differentials share the ID. No more `.challenge` files.
- `retention_keep` counts backup chains (a full backup with its differentials); a chain is always deleted as a whole.
- A backup asks for the password once and needs one YubiKey touch.
- An interrupted backup never looks like a valid one.
- Two RestoreSafe windows with the same backup directory no longer get in each other's way.
- A restore refuses a destination that is a junction or symbolic link.
- Restoring to a network share is more than twice as fast.

### Removed
- The `io_diagnostics` setting: `log_level: "debug"` includes the I/O diagnostics of a backup.
- Local staging in the temp directory: it was slower in every measured case, and the temp directory no longer needs space for a copy of the backup.

### Dependencies
- Go 1.27.2 (was 1.26.7).
- `golang.org/x/crypto` 0.57.0 (was 0.55.0), `golang.org/x/sys` 0.48.0 (was 0.47.0).
- YAML: the maintained `go.yaml.in/yaml/v3` 3.0.5 instead of the archived `gopkg.in/yaml.v3`.
- `golang.org/x/term` is no longer used.

## [1.0.2] - 2026-08-22

### Changed
- Simplified Windows file and product version metadata by removing the unused build component from `versioninfo.json`.
- Update Go to 1.26.7

## [1.0.1] - 2026-07-10

### Changed
- Improved duplicate source directory backup names to read as `SourceDirectory__from__Drive_Parent`, with the drive letter first and single underscores between path segments.
- Update Go to 1.26.5

### Fixed
- Print backup staging cleanup before the success message, leaving the log file path as the final line.

## [1.0.0] - 2026-06-06

### Added
- Initial clean-reset release of RestoreSafe for Windows 64-bit.
- Interactive backup, restore, and verify workflows driven from the main menu.
- Encrypted backups for one or more configured source directories, written as deterministic split `.enc` part files.
- Restore workflow for selected backup sets, with safeguards for restore target paths and archive extraction.
- Verify workflow that checks backup completeness, decryptability, and TAR archive readability without restoring files.
- AES-256-GCM encryption with authenticated chunk ordering and end-of-stream validation.
- Argon2id key derivation with configurable and bounded time, memory, and thread parameters stored in each encrypted file header.
- Authentication modes for password-only, password + YubiKey, and YubiKey-only operation.
- YubiKey authentication using FIDO2 hmac-secret via the Windows WebAuthn API, with per-backup challenge files.
- Startup health checks for configuration, source and backup directories, temp storage, YubiKey readiness, and existing backup structure.
- Backup preflight checks for source size, target space, local staging needs, and maximum supported part count.
- Local staging for backup and restore when it helps avoid same-drive or same-share read/write contention.
- Optional post-backup verification via `verify_after_backup: true`.
- Retention cleanup via `retention_keep`, with transparent logging of removed backup parts, challenge files, and orphaned logs.
- Per-run log files that record the RestoreSafe version needed to identify the creating build.
- Deterministic backup naming with date, backup ID, part number, and alias disambiguation for duplicate source directory names.
- Configurable split size, log level, authentication mode, Argon2id parameters, retention count, and custom config path via `-config`.

### Security
- Encrypts file contents and archive metadata, including file and directory names.
- Authenticates encrypted stream chunk order and final-chunk markers to detect truncated or reordered encrypted data.
- Validates encrypted headers and Argon2id parameters before key derivation.
- Uses FIDO2 credentials and salts stored in `.challenge` files without storing passwords, FIDO2 PINs, or secret keys.
- Clears password buffers on password prompt return paths.
- Rejects unsafe restore paths and skips symlinks and other non-regular archive entries during restore.
