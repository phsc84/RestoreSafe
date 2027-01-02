# RestoreSafe

[![Latest Release](https://img.shields.io/github/v/release/phsc84/RestoreSafe)](https://github.com/phsc84/RestoreSafe/releases)
[![Platform](https://img.shields.io/badge/platform-Windows%2064--bit-blue)](https://github.com/phsc84/RestoreSafe/releases)
[![License: GPL v3](https://img.shields.io/badge/license-GPL%20v3-blue)](LICENSE)
[![Go 1.27+](https://img.shields.io/badge/Go-1.27%2B-00ADD8?logo=go)](https://go.dev/dl/)

RestoreSafe is a standalone Windows 64-bit tool that turns your directories into encrypted, tamper-evident backups you can store anywhere - on an external drive, a NAS, or in any cloud storage - without trusting that place. Nobody who gets hold of your backup files can read them, and nobody can change them without RestoreSafe noticing. Backups are locked with a password and optional YubiKey 2FA. RestoreSafe creates full and differential backups automatically, checks every restored file against its checksum, and needs nothing but `RestoreSafe.exe` to back up, verify, and restore.

## Table of Contents

- [More than a copy of your files](#more-than-a-copy-of-your-files)
- [Screenshots](#screenshots)
- [Features](#features)
- [Installation & Configuration](#installation--configuration)
- [Updating](#updating)
- [Usage](#usage)
- [Full and differential backups](#full-and-differential-backups)
- [How your backups are locked](#how-your-backups-are-locked)
- [Naming scheme of created files](#naming-scheme-of-created-files)
- [Known limitations](#known-limitations)
- [YubiKey setup](#yubikey-setup)
- [Development setup](#development-setup)
- [License](#license)

## More than a copy of your files

A plain copy of your files is only as safe as the place where it lies. RestoreSafe makes the backup itself safe, so the place no longer matters:

- **Stolen or leaked backups are useless.** File contents, file names, folders, sizes, and times are encrypted with AES-256-GCM. A thief, a cloud provider, or anyone with access to your cloud account sees encrypted `.enc` files and, next to them, the logs, which are not encrypted (see [What is not encrypted](#what-is-not-encrypted) for what the logs and the backups reveal). To open them, they need one of your unlock methods: your password, your YubiKey, or your recovery code.
- **Guessing your password is expensive.** Argon2id key derivation makes every password guess cost time and memory, and with a YubiKey a password alone is not enough.
- **Tampering is detected.** Every part of a backup is authenticated: the encrypted data, the locked boxes with the master key, the header, and the order and completeness of the data. Someone who modifies, swaps, reorders, or cuts off any part of a backup file - or a disk or upload error that does - cannot produce a backup that RestoreSafe accepts. Restore and verify stop and report the damage instead of giving you altered files.
- **Every file is checked.** Each backup contains an encrypted list of all its files with their SHA-256 checksums. Restore and verify check every file against it, so you know that what you get back is exactly what you backed up.
- **Restores can't be redirected.** A restore stops when its destination, or a folder in it, is a link to another place, so no other program can make RestoreSafe write your files somewhere else. Links inside a backup are never recreated.
- **Your backups stay yours.** RestoreSafe needs no account, no server, and no internet connection. It only reads your folders and writes `.enc` files; where you keep them is up to you.

What RestoreSafe cannot do is stop someone with access to your backup files from deleting them, or ransomware from encrypting them a second time. It detects that a backup was damaged, but it can't repair it. Keep at least one copy of your backups where such software can't reach it, best a second, offline copy: an external drive that you connect only to copy your backups to it and disconnect afterwards. Someone who can write to your backup directory could also put back an older state of it; the offline copy is safe from that too.

## Screenshots

The **Create backup** page answers "are my folders protected?": the status at the top, then the folders with their newest backup and the type of the next one, the backup directory, and the keys:

<img src="docs/images/create-backup.png" alt="Create backup page with the status, the folders, the backup directory, and the keys">

**Back up now…** first opens the **Create backup** window with the plan: full or differential per folder and why, the space, how you unlock, and what retention removes afterwards:

<img src="docs/images/create-backup-window.png" alt="Create backup window with differential backups and the start choices">

While it runs, the page shows the steps, the progress, and the speed; the Folders card follows each folder:

<img src="docs/images/create-backup-running.png" alt="Backup in progress on the Create backup page">

The **Restore backup** page lists every backup run with its folders, types, sizes, and status, and a link to each run's log; Restore and Verify act on the selected run:

<img src="docs/images/restore-backup.png" alt="Restore backup page with runs and backup sets">

**Restore…** opens the **Restore backup** window, which shows on one page what will happen, like the Create backup window: which folders, where to, whether they fit, and how you unlock them:

<img src="docs/images/restore-backup-window.png" alt="Restore backup window before the restore starts">

## Features

### Core
- Backs up one or more source directories into split, encrypted `.enc` archive files
- Full and differential backups: RestoreSafe decides automatically and shows the decision before the backup starts; a differential stores only files that are new or changed since the last full backup
- Restores or verifies any backup, full or differential, and checks every file against its SHA-256 checksum
- Restores file contents, directory structure, timestamps, and the read-only, hidden, and system attributes
- Retention policy: keeps the newest N backup chains (a full backup plus its differentials) and optionally only the newest differentials per chain
- Exclude patterns for files and directories you don't want to back up

### Security
- AES-256-GCM encryption of the file contents and of the names, sizes and times of the backed-up files (see [What is not encrypted](#what-is-not-encrypted))
- Tamper detection: the data, the key boxes, the header, and the order and completeness of every backup are authenticated; a modified backup is reported as damaged and never restored as if it were intact
- Argon2id key derivation with 4 GB of memory, so that every password guess is expensive, on special hardware too
- Password-only, password + YubiKey 2FA, or YubiKey-only authentication modes
- A recovery code (optional with a password, always created with a YubiKey), so losing your YubiKey or forgetting the password does not have to mean losing your backups
- A restore stops when its destination folder, or a folder in it, is a link to another place (a junction or symbolic link), so that no other program can redirect the restored files

### Reliability
- Every backup contains an encrypted manifest: the list of all files with their checksums; restore and verify check each file against it
- A backup appears under its final file names only when it is complete; an interrupted backup never looks like a valid backup
- Startup health check: validates directories, YubiKey, keys, and the structural integrity of existing backups at launch
- Two RestoreSafe windows with the same backup directory don't get in each other's way: a restore or verification does not start while a backup runs (whose cleanup could delete the files it reads), and a backup does not start while a restore or verification runs; restores and verifications may run at the same time. A backup directory where RestoreSafe can't create its lock file can't be backed up into; a restore from it shows a warning instead
- Streaming pipeline: low CPU/RAM footprint
- Optional post-backup verification (`verify_after_backup: true`): each new backup is re-read and checked right after it is written

### Usability
- Portable, standalone `.exe` - no runtime dependencies
- Windows application: a Create backup page that shows at a glance whether your folders are protected and what to do if not, a Create backup window with the plan before every backup, progress with speed, Cancel at any time, a Restore backup page with every run, its log, restore, verification and deletion, a Settings page that follows config.yaml, and a YubiKey page that checks and tests your YubiKey without any other tool
- Operable by keyboard (access keys, Enter, Esc) and readable by screen readers
- Custom config path via `-config` argument
- One password entry and at most one YubiKey touch per backup run
- Backup split size configurable; supports multiple source directories with automatic alias disambiguation
- Per-run log files; configurable log level

## Installation & Configuration

### Requirements

- Windows 64-bit
- 8 GB of memory or more: unlocking your backups uses 4 GB for a few seconds, which makes guessing your password expensive

### First time usage

1. [Download](https://github.com/phsc84/RestoreSafe/releases) the latest version of RestoreSafe and extract it to any directory on your computer.

   RestoreSafe is not signed with a paid code-signing certificate, so when you start it for the first time Windows may show "Windows protected your PC" (SmartScreen, "unknown publisher"). Click **More info**, then **Run anyway**. Windows asks only on the first start of a downloaded version.

   On Windows 11 with **Smart App Control** turned on, Windows may block RestoreSafe without offering **Run anyway**. Smart App Control allows only programs that are signed or known to Microsoft. To run RestoreSafe, turn it off in Windows Security → App & browser control → Smart App Control settings. On older Windows 11 versions it can only be turned on again by reinstalling Windows.

   Optional, for checking that the download is unchanged: download `SHA256SUMS.txt` of the same release into the same folder as the ZIP and run this in PowerShell there (it prints `True`):

   ```powershell
   (Get-FileHash .\RestoreSafe-2.4.1.zip).Hash -eq (Get-Content .\SHA256SUMS.txt).Split(' ')[0]
   ```
2. Rename `config-SAMPLE.yaml` to `config.yaml`.

   By default, RestoreSafe loads config.yaml from the same directory as the executable. When managing multiple backup configurations, it may be useful to load `config.yaml` from a separate directory. In that case create a shortcut to `RestoreSafe.exe` and add the configuration to its **Target** (always use an absolute path):

   ```text
   "C:\Tools\RestoreSafe\RestoreSafe.exe" -config="D:\Configs\home-backup.yaml"
   ```

   The Settings page shows which configuration is loaded. Its **Edit config.yaml** changes it; changes you save with another program apply when you return to the RestoreSafe window.
3. In `config.yaml` edit at least parameters `source_directories` and `backup_directory`.

   For any other parameters you may keep the default values or adjust them according to your needs. Every parameter is explained in `config-SAMPLE.yaml`.

   A parameter that is missing from `config.yaml` uses its default value, and a parameter that a newer version no longer has is ignored. At start, RestoreSafe lists such parameters and explains them. **Update** removes the old ones and writes the missing ones into the file with their default values and explanations. It also replaces the weak `argon2` values that `config-SAMPLE.yaml` recommended before 2.2 (a copy of the previous file is kept); **Keep my values** leaves those as they are and marks them with `# keep`, so that you aren't asked again; **Edit** opens the file with the explanations beside it. The explanations (comments) in the file that come from an earlier version are updated without asking, also with a copy of the previous file; your settings, your own comments and explanations you have changed stay as they are. A misspelled or unknown parameter is an error, so a typo can't silently fall back to a default.
4. Choose the authentication mode:

   | Setting | Password prompt | Second factor (2FA) | Description |
   |---|---|---|---|
   | `authentication_mode: 1` | Yes | None | Standard password-only backup |
   | `authentication_mode: 2` | Yes | YubiKey | Password + YubiKey |
   | `authentication_mode: 3` | No | YubiKey | Password-less, key-in-hand authentication |

   In `authentication_mode: 3` the YubiKey is the sole RestoreSafe authentication factor. Keep your YubiKey and FIDO2 PIN safe - anyone who can complete the YubiKey prompt can restore the backup.

   With a YubiKey, RestoreSafe always creates a recovery code, so a lost or broken YubiKey doesn't lose your backups; see [How your backups are locked](#how-your-backups-are-locked).

### Main configuration options

| Option | Default | Purpose |
|---|---|---|
| `retention_keep` | `0` | Number of backup chains kept per source directory: 0 keeps all, so the backup disk fills up over time; 3 is recommended when space is limited. Otherwise at least 2, so a backup disk or NAS that loses power right after a backup still holds the previous chain. A 1 is used as 2, with a warning to fix it |
| `differential.enabled` | `true` | Create differential backups when a usable full backup exists |
| `differential.full_backup_interval_days` | `30` | Create a new full backup when the last one is this many days old |
| `differential.max_size_percent` | `50` | Create a new full backup when the last differential reached this percentage of the full backup |
| `differential.retention_keep_differentials` | `0` | Differentials kept per chain (0 = keep all) |
| `exclude` | none | Files and directories to leave out (e.g. `*.tmp`, `node_modules`, `/Cache`) |
| `on_unreadable_file` | `fail` | `fail` aborts when a file cannot be read (e.g. locked); `skip` continues and lists the file as a warning |
| `recovery_code` | `false` | Create a recovery code when new keys are created (modes 2 and 3 always create one) |
| `password_min_length` | `12` | Minimum password length for new keys (at least 8) |
| `verify_after_backup` | `false` | Re-read and check each backup right after writing it |
| `reminder_days` | `7` | Remind on the Create backup page when the newest backup, or the newest one of a folder, is older than this many days (0 = no reminder) |

## Updating

[Download](https://github.com/phsc84/RestoreSafe/releases) the latest version of RestoreSafe.exe and replace the existing version on your computer. See [CHANGELOG.md](CHANGELOG.md) for a summary of changes between versions, and [release-notes](release-notes/) for what each release means for you, including what to know before updating.

If updating to a new major version (v1.x.x → v2.x.x), please also download `config-SAMPLE.yaml`, rename it to `config.yaml` and set the parameters according to your previous `config.yaml`.

This is not needed when updating to a new minor version (v1.0.x → v1.1.x) or a new bugfix version (v1.0.1 → v1.0.2): new parameters use their default values, and the Settings page offers to add them to your `config.yaml`.

### Updating from RestoreSafe 1.x to 2.0

RestoreSafe 2.0 uses a new backup format. **2.0 cannot restore backups created by 1.x**, and 1.x cannot restore 2.0 backups. Your first 2.0 backup starts fresh: it creates new keys and a full backup of every source directory.

- Keep a copy of RestoreSafe 1.0.2 as long as you keep 1.x backups; you need it to restore them.
- 2.0 never modifies or deletes 1.x backup files (`[Name]_DATE_ID-001.enc`, `.challenge`) or their log files, even in the same backup directory. The startup health check reports them as a reminder.
- Delete the 1.x backups yourself once your 2.0 backups are in place and verified.
- Start from the new `config-SAMPLE.yaml`. RestoreSafe 2.0 refuses settings it doesn't know: a 1.x `config.yaml` with `io_diagnostics` doesn't load until you remove that line (`log_level: "debug"` now includes the I/O diagnostics).

## Usage

Double-click RestoreSafe.exe. The window has three pages, chosen in the sidebar, and a fourth while you use a YubiKey:

- **Create backup** - whether your folders are protected, and **Back up now…**. The status at the top is green when every folder has a recent complete backup, amber for a warning (e.g. your last backup is older than `reminder_days`), and red for an error (e.g. the backup directory is not reachable); it names the problem and offers the action that fixes it. Below: your folders with the date of their newest backup and the type of the next one (and a note when the last backup failed or was cancelled); the backup directory and its free space; and your keys.
- **Restore backup** - every backup run with its backup sets and a **Show log** link, and **Restore…** and **Verify…** for the selected run. Clicking a run or any of its folders selects the run; to act on a single folder, choose it in the folder filter at the top.
- **Settings** - what `config.yaml` says, in words, and **Edit config.yaml** to change it: the editor checks what you write before it saves, and what you save applies at once.
- **YubiKey** - at the bottom of the sidebar, while your configuration or your backups use a YubiKey: whether Windows and your YubiKey are ready, **Test YubiKey…** to check that it opens your backups, help with the PIN, a reset and FIDO2, and technical details to copy into a bug report. It updates when you plug a YubiKey in or pull it out.

RestoreSafe checks your backups when it starts, after every operation, and each time you return to its window from another program, so a drive you connected or backups you deleted in Explorer show without a button; a changed `config.yaml` is read again then too. Where something can change while the window stays in front, such as a drive that is plugged in again, the message offers **Check again**.

### Create a backup
Click **Back up now…**. The Create backup window shows, for every folder, whether it gets a full or a differential backup and why, the space needed (for a differential an estimate of the files changed since the full backup), how you will unlock, and what retention removes afterwards (see [Screenshots](#screenshots)). Then choose:

- **Start** - back up as planned
- **Full backup instead** - full backups for every folder (offered when a differential is planned); **Back to plan** returns
- **New keys + full backup…** - create new keys and full backups (to change your password, replace a lost YubiKey, or get a new recovery code; see [How your backups are locked](#how-your-backups-are-locked))
- **Cancel**

Then enter your password and/or confirm the Windows Security prompt of your YubiKey. On your first backup, RestoreSafe creates your keys first (see [What you will see](#what-you-will-see)).

While the backup runs, the Create backup page shows the steps, the folder being backed up, the progress, and the speed; the taskbar button shows the progress too. **Cancel** asks, then stops: folders backed up so far are kept, the one being written is removed, and old backups are not cleaned up. Closing the window during a backup asks first and then does the same. The result stays on the page until you click **Done**.

### Restore a backup
On the Restore backup page, select a backup run and click **Restore…** (or double-click it). The Restore backup window shows that run's folders, all checked; when the folder filter shows one folder, only that folder is checked:

- **To** - where to (**Browse…**, or restore into the backup directory itself). RestoreSafe creates one folder per restored folder, named like the backed-up folder; these folders must not exist yet.
- The folders, with their type, size, and whether the new folder can be created. Whole folders are restored; to get a single file back, restore its folder to a new place and copy the file.
- **Space** and **Unlock** - whether it fits, and what you'll be asked for.

The window checks your choices while you make them. Nothing is written before you click **Start** and enter your password and/or confirm your YubiKey. Start closes the window; the progress and then the result appear at the top of the Restore backup page, as for a verification.

Every backup is a restore point. Restoring a differential needs the full backup of the same chain (same ID in the file name); RestoreSafe finds it automatically (**Show details** lists it). Files deleted before the differential was created are not restored. A folder is restored into `<name> (incomplete)` and gets its own name only once every file has matched its checksum. If a file does not match, the restore stops, deletes that file and leaves the folder as `<name> (incomplete)`, so a folder under its own name is always complete. Delete or rename such a folder before you restore it again.

### Verify a backup
On the Restore backup page, select a backup run and click **Verify…**; it verifies all folders of the run, or only the one the folder filter shows. The Verify window shows the folders, how much is read, and how you unlock them; click **Start**. RestoreSafe decrypts everything and checks every file against its checksum - without writing any files to disk. Verifying a differential checks the complete restore point, including the unchanged files in its full backup. The progress and then the result appear at the top of the page. The Status column shows which folders are verified, which one is being read and which still wait, and then the result ("Verified" or "Damaged") for each backup set. After a backup was found damaged, the next backup of that folder is a full one, and the damaged one doesn't count for `retention_keep`, so an older one is kept in its place.

### Delete a backup
The cleanup after each backup (`retention_keep`) is all most people need. To delete a backup yourself, select its run on the Restore backup page and click **Delete…**; an unfinished backup can be deleted on its own. The cleanup never deletes an unfinished backup by itself, as it may be one whose files you are moving back. The Delete window lists everything that goes: all folders of the run, or only the one the folder filter shows, and for a full backup every differential that needs it, also those of later runs. Type the chain ID it names and click **Delete**. No password is needed, and the files don't go to the recycle bin. The run's log stays, so a run keeps its **Show log** link even without backups until the next cleanup, or until you delete the run once more. A backup that was cancelled or failed without a result can be deleted the same way. This is safer than deleting files in Explorer, where nothing says which full backup a differential needs.

### Excluding files and unreadable files
Use `exclude` in `config.yaml` to leave out files and directories (case-insensitive):

| Pattern | Matches |
|---|---|
| `*.tmp` | Every file or directory named `*.tmp`, at any depth |
| `node_modules` | Every `node_modules` directory with everything inside |
| `/Cache` or `Projects/*/build` | A path from the source directory root (patterns containing `/`) |
| `logs/` | Directories named `logs` only (trailing `/`) |

A file that cannot be read (for example a mail archive locked by an open mail program) aborts the backup by default (`on_unreadable_file: fail`). With `on_unreadable_file: skip`, RestoreSafe backs up everything else, lists the file as a warning, and keeps your older backups of that directory until a backup without skipped files succeeds. In a differential, a changed file that cannot be read keeps its older version from the full backup. Files deleted while the backup runs are simply not included, and a file you move to another folder meanwhile can be missing until the next backup. A file that another program holds locked counts as unreadable also when RestoreSafe runs as administrator, so it is never copied while it may be changing.

## Full and differential backups

- A **full backup** contains every file of a source directory.
- A **differential backup** contains only the files that are new or changed since the last full backup, plus the complete list of all files. It needs its full backup to be restored - and only that one: every differential is independent of the other differentials.
- A **chain** is one full backup plus the differentials based on it. All files of a chain share the same ID in their names.

RestoreSafe creates a differential when all of these hold, otherwise a full backup:

- a complete full backup of the directory exists and uses your current keys;
- `differential.enabled` is `true`;
- the full backup is younger than `differential.full_backup_interval_days`;
- the last differential is smaller than `differential.max_size_percent` of the full backup (each differential contains all changes since the full backup, so differentials grow over time);
- the chain has fewer than 999 differentials.

A file counts as changed when its size, last modification time, or NTFS change time differs from the full backup. Unchanged files are not read at all, which makes differentials fast.

**Rule of thumb for your backup files: all files with the same ID belong together. A `DIFF` file is useless without the `FULL` files of the same ID.** Retention always deletes a chain as a whole, so it never removes a full backup that a kept differential needs.

## How your backups are locked

### In short

- Your backups are encrypted with a **master key** that RestoreSafe creates at random.
- The master key is stored inside every backup, but only in **locked boxes**. Each box opens with one of your unlock methods: your password, your YubiKey, or your recovery code.
- To restore, you only need to open **one** box. Any of your unlock methods works.

### The picture

```text
Every backup file contains:

  Box 1: master key, locked with your password + YubiKey
  Box 2: master key, locked with your recovery code   (always with a YubiKey)

Open any one box  ->  master key  ->  your files
```

The boxes are not secret. Someone who steals your backup files also has the boxes, but they still need one of your unlock methods to open one. Without it, the backup is useless to them.

### What is not encrypted

Everything inside a backup is encrypted: the contents of your files, their names, folders, sizes and times. A few things are readable without unlocking, because RestoreSafe needs them to list your backups before you enter a password:

- the name of the backed-up folder (for example `Documents`), the dates and the backup ID, which are in the file names too;
- the time the backup was made and the RestoreSafe version;
- the boxes: for each, its kind (password, YubiKey, recovery code), the salt and settings of its key derivation, and for a YubiKey the ID of its registered credential;
- the total size of the backup files, as for any file.

**The logs are not encrypted.** Each backup run writes a log next to its backups (`YYYY-MM-DD_RUNID.log`), which RestoreSafe reads to show what happened. It names:

- the paths of your source folders (for example `C:\Users\Anna\Documents`);
- every file or folder that couldn't be read and is missing from a backup, and every link that wasn't backed up, with its path inside the folder;
- with `log_level: "debug"`, more file paths.

So whoever can read your backup directory can read these names, though not the files themselves. Keep the backup directory where only you can read it (a NAS share of your own, a cloud folder you don't share). If a name must not be known, rename the file or leave it out of the backup with `exclude`.

**Your own PC.** While RestoreSafe works, your keys are in the memory of your PC, and Windows can write parts of that memory to the system drive: to the page file, or to `hiberfil.sys` when the PC hibernates. RestoreSafe clears keys and passwords as soon as it no longer needs them, but it can't clear what Windows has already written. Encrypt your system drive, for example with BitLocker, so that a stolen PC doesn't give them away. This also protects the original files on it.

### Your unlock methods

| `authentication_mode` | You unlock with | Recovery code |
|---|---|---|
| `1` | Password | Optional: `recovery_code: true` in `config.yaml` |
| `2` | Password + YubiKey | Always |
| `3` | YubiKey | Always |

With a YubiKey, RestoreSafe always creates a recovery code, whatever `recovery_code` says: without it, a lost or broken YubiKey would mean losing your backups.

### What you will see

**Your first backup (key setup).** RestoreSafe creates your keys:

1. You choose a password (at least `password_min_length` characters, 12 by default) and enter it twice. RestoreSafe refuses passwords that are easy to guess, such as common words with a year or a row of keys. Safe choices are a password your password manager creates, or six random words.
2. You register your YubiKey (two Windows Security prompts). If it has no PIN yet, Windows asks you to create one.
3. With a YubiKey or `recovery_code: true`: RestoreSafe shows your recovery code once. Click **Copy** to put it in your password manager, or write it down on paper. Windows keeps the copied code out of the clipboard history and the cloud clipboard. Paste it before you click **Continue**: Continue takes it off the clipboard, and the code is never shown again.
4. Then every source directory gets a full backup.

**Every backup after that.** Enter your password once and/or touch your YubiKey once. RestoreSafe reuses your keys automatically, for differential **and** new full backups.

**Restore and verify.** Enter your password and/or touch your YubiKey. If your keys have a recovery code, the unlock dialog offers **Use your recovery code instead**.

### When RestoreSafe creates new keys

New keys mean: a new master key, new boxes, and a new full backup of every source directory. This happens when:

- you run your first backup, or the backup directory contains no RestoreSafe 2.0 backup anymore (for example because you deleted all backups);
- you change `authentication_mode` in `config.yaml`, or `recovery_code` in password-only mode;
- you click **New keys + full backup…** in the Create backup window, to change your password, replace a lost YubiKey, or get a new recovery code.

The Create backup window always tells you in advance when new keys will be created and why; so does the Keys card on the Create backup page.

**Important:** new keys come with new unlock methods. Your old password, old YubiKey registrations, and old recovery code do **not** open backups made with the new keys. They still open your older backups, until retention deletes them.

### What to keep where

| Item | Keep it | Never |
|---|---|---|
| Password | In your head or a password manager | In a file next to your backups |
| YubiKey | With you | - |
| Recovery code | In a password manager, or on paper in a safe place | Next to your backups, or unencrypted on your computer |

The recovery code opens your backups **on its own**, even in password + YubiKey mode. Treat it like the key to a safe.

### What if ...

| Situation | What to do |
|---|---|
| I lost my YubiKey. | Restore with your recovery code. Then click **New keys + full backup** at your next backup to create new keys with a new YubiKey. |
| I forgot my password. | Restore with your recovery code; it works alone, no password or YubiKey needed. Then click **New keys + full backup** at your next backup to set a new password. Without a recovery code, the backups cannot be restored by anyone. |
| I want to change my password. | Click **New keys + full backup** at the next backup. Your older backups keep opening with the old password. |
| Someone stole my backup drive. | Without your unlock methods, they cannot read anything. If you think your password or recovery code was exposed too, click **New keys + full backup** at your next backup and delete the old backups once the new ones are in place. |
| I deleted all backups. | The next backup creates new keys, like the first time. |

## Naming scheme of created files

### Quick reference

| Name part | Meaning |
|---|---|
| DirectoryName | Name of the source directory |
| ID | Chain ID: the ID of the chain's full backup (6 characters, A-Z and 0-9) |
| YYYY-MM-DD | Date of this backup |
| FULL / DIFFnnn | Full backup, or differential number nnn of the chain |
| 001 / 002 / ... | File part number when the backup is split |

### Backup files

```text
[DirectoryName]_ID_YYYY-MM-DD_FULL-001.enc
[DirectoryName]_ID_YYYY-MM-DD_DIFFnnn-001.enc
```

Samples:

```text
[Documents]_ABC123_2026-09-01_FULL-001.enc       full backup, part 1
[Documents]_ABC123_2026-09-01_FULL-002.enc       full backup, part 2
[Documents]_ABC123_2026-09-12_DIFF001-001.enc    differential 1 of chain ABC123
[Documents]_ABC123_2026-09-26_DIFF002-001.enc    differential 2 of chain ABC123
[Documents]_DEF456_2026-10-01_FULL-001.enc       next chain
[Pictures]_DEF456_2026-10-01_FULL-001.enc
```

The ID comes before the date, so sorting by name (the Windows Explorer default) keeps all files of a chain together. Differential numbers are never reused, even after retention deleted older differentials.

While a backup is being written, its parts carry the extra extension `.tmp`. Leftovers of an interrupted backup are removed at the start of the next backup.

### Log files

`YYYY-MM-DD_ID.log` - one log file per backup run, named after the run's ID (for a full backup, this is its chain ID).

Sample:

```text
2026-10-01_DEF456.log
```

### Special cases

If several configured source directories have the same directory name (for example all end with `Documents`), RestoreSafe keeps the directory name and adds an extra alias derived from the remaining path and the drive letter. Only this added alias part is adjusted. The source directory name itself stays unchanged. The alias stays while one of these directories can't be reached, for example because its drive isn't connected.
In the added alias part, every character outside `a-zA-Z0-9` is encoded as UTF-8 hex bytes in the form `~XX~`:

Examples **without** special characters in that added alias part:

```text
C:\RootA\Documents → [Documents__from__C_RootA]_ABC123_2026-01-15_FULL-001.enc
D:\RootB\Documents → [Documents__from__D_RootB]_ABC123_2026-01-15_FULL-001.enc
```

Examples **with** special characters in that added alias part:

```text
C:\Root A\Documents → [Documents__from__C_Root~20~A]_ABC123_2026-01-15_FULL-001.enc
C:\Root-A\Documents → [Documents__from__C_Root~2D~A]_ABC123_2026-01-15_FULL-001.enc
C:\Root_A\Documents → [Documents__from__C_Root~5F~A]_ABC123_2026-01-15_FULL-001.enc
C:\Root.A\Documents → [Documents__from__C_Root~2E~A]_ABC123_2026-01-15_FULL-001.enc
C:\Root~A\Documents → [Documents__from__C_Root~7E~A]_ABC123_2026-01-15_FULL-001.enc
```

**Result:** Backup file names remain deterministic and distinct across special characters.

## Known limitations

Restore reproduces directory structure, file names, file contents, creation and modification times, and the read-only, hidden, and system attributes. The following is intentionally **not** preserved:

- **Symbolic links are dropped.** Symlinks (and other non-regular entries such as junctions, app aliases, sockets, devices, and named pipes) in the source are skipped and are not recreated on restore. This is a deliberate security choice: recreating symlinks during extraction is a common path-traversal attack vector, so RestoreSafe never writes them. Only directories and regular files are restored.
- **Names Windows can't create are not backed up.** A file or folder named exactly like a device (`CON`, `NUL`, `AUX`, `COM1`; `aux.c` is fine), ending with a dot or a space, or containing `< > " | ? *` or a control character is left out of the backup, named in the log and counted on the result card. Rename it to back it up.
- **Permissions are not carried over.** Original permission bits, ownership, and Windows ACLs are not restored; restored files get the default permissions of the destination.
- **Other metadata is not restored:** last-access times, alternate data streams, and EFS encryption or NTFS compression flags.
- **A few programs change files without a trace.** RestoreSafe finds changed files by their size and times, without reading them all. A program that changes a file only through memory mapping, as some databases do, leaves both as they were unless it sets the time itself: Windows doesn't. A differential then keeps the version of the full backup. If you back up the files of such a program, export its data into the folder, or choose **Full backup instead**, which reads every file.
- **A backup directory is for one PC, and a folder is known by its name.** RestoreSafe tells the folders in a backup directory apart by their names only. If two PCs that both back up a folder `Documents` share a backup directory, or you replace a source folder by another one of the same name, their backups form one series: the cleanup counts them together, so backups of one can make room for those of the other. The Create backup window lists what is removed before you start. Give each PC a backup directory of its own, and give a new folder another name.
- **Changed files are copied whole.** A differential stores every changed file completely, even if only a small part of it changed (e.g. a large mail archive or virtual disk).

If you require symlink or permission fidelity, capture that metadata with a separate tool before backing up.

## YubiKey setup

RestoreSafe uses the Windows WebAuthn API for YubiKey authentication. In plain English: Windows shows the security prompts, the YubiKey performs the protected operation, and RestoreSafe receives only the result needed to unlock your backups. RestoreSafe never sees your FIDO2 PIN, and the YubiKey does not give its private secret to Windows or RestoreSafe.

### Requirements

- A YubiKey 5 Series or Security Key Series key with firmware 5.2 or later (YubiKey 4 and YubiKey NEO don't work), with its FIDO2 function turned on
- A FIDO2 PIN on the YubiKey; Windows asks you to create one if it has none
- Windows 11 version 22H2 or later

Other FIDO2 security keys may support similar technology, but RestoreSafe currently detects and supports Yubico YubiKeys only. The YubiKey page shows whether yours qualifies.

### Before first use

1. Set `authentication_mode` in `config.yaml`:
   - `2` - password + YubiKey (2FA)
   - `3` - YubiKey-only (no password)
2. Your YubiKey needs a FIDO2 PIN, which authorizes the Windows Security prompts during backup, restore, and verify. A YubiKey without one gets it at the first backup: Windows asks you to create it. To change it later, use Windows Settings > Accounts > Sign-in options > Security key > Manage. No other software is needed.
3. Open the **YubiKey** page and click **Test YubiKey…**: it checks the PIN and that the YubiKey can protect your backups. Nothing stays on the YubiKey.

### What RestoreSafe stores

For your YubiKey, the header of every backup file contains:

- A credential ID, which tells the YubiKey which RestoreSafe credential to use.
- A random salt, which is safe helper data used to reproduce the same YubiKey response.

Neither is secret: they do not contain your password, your FIDO2 PIN, or a key. There are no separate `.challenge` files anymore; everything RestoreSafe needs is inside the `.enc` files.

### What happens behind the prompts

When new keys are created, RestoreSafe asks Windows to create a new YubiKey credential. Windows shows the prompt, you enter the FIDO2 PIN and touch the YubiKey, and the YubiKey creates the credential internally. RestoreSafe receives only the credential ID. RestoreSafe then asks Windows to use that credential with a random salt; the YubiKey calculates a 32-byte response, which RestoreSafe combines with your password (or uses alone in YubiKey-only mode) to lock your box of the master key.

The important part: the YubiKey secret stays inside the YubiKey. Windows is the messenger, not the owner of the secret.

### What to expect

- **Key setup (first backup, or new keys):** two Windows Security prompts - **Register security key** (enter PIN, touch) and **Use your security key** (enter PIN, touch).
- **Every other backup, restore, and verify:** one **Use your security key** prompt.
- **Only one YubiKey at a time for a backup:** with two connected, RestoreSafe doesn't start a backup, so it's always clear which YubiKey holds your keys.

If your YubiKey is lost or broken, restore with your recovery code, which RestoreSafe always creates with a YubiKey.

## Development setup

### Prerequisites

- [Go](https://go.dev/dl/) 1.27 or later
- Nothing else: the developer tools (`staticcheck`, `govulncheck`, `deadcode`) are pinned in `go.mod` and run with `go tool <name>`.

Branches, commits, pull requests, and the rules every change keeps are in [docs/CONTRIBUTING.md](docs/CONTRIBUTING.md); the CI jobs, and how to fix a failure, in [docs/GUIDE-ci.md](docs/GUIDE-ci.md); the setup of a development machine, the builds and the benchmarks in [docs/GUIDE-development.md](docs/GUIDE-development.md).

### Build

```powershell
.\scripts\build-release.ps1
```

This builds the released state: it updates the local `main` from `origin`, switches to it, and switches back to your branch afterwards (it needs a clean working tree). It compiles `RestoreSafe.exe` (a Windows application with the icon, manifest, and version information from `winres\`) and creates `RestoreSafe-<version>.zip`, its checksum `SHA256SUMS.txt`, and `RELEASE-NOTES-<version>.md` (from `release-notes\`) in `dist\`. The executable itself is in `sandbox\` for manual testing.

`build-dev.ps1` compiles only `sandbox\RestoreSafe.exe` from the branch you are on and leaves `dist\` as it is. Its version names the time and the commit, for example `2.4.0+dev.20261226T1010Z.5c924b2`, so you can tell it from a release.

### Project layout

| Folder | Content |
|---|---|
| `cmd/restoresafe` | Entry point of `RestoreSafe.exe` |
| `internal/gui` | The window application: `gui/flow` (operation lifecycle and questions), `gui/view` (what every page and dialog shows, as plain Go), and the pages and dialogs. The controls, the theme and the Windows API it uses are in [safekit](https://github.com/phsc84/safekit), shared with two other programs |
| `internal/workflow` | Backup, restore, verify, and the startup health check, plus what they share (unlocking, restore points); `workflow/interact` is the contract between the workflows and the GUI |
| `internal/format` | The backup format: TAR archive, container, manifest, set writer, inventory, and file names |
| `internal/security` | Encryption and key derivation (`cryptox`), recovery codes, YubiKey through Windows WebAuthn |
| `internal/config`, `logging`, `fsx`, `buildinfo` | Configuration, log files, file system helpers, version |
| `winres` | The version, and what Windows shows about the program; the icon is in `assets/icon` |
| `docs` | Specifications and the GUI test checklist |
| `tools` | Programs for development only |
| `scripts/gui-test` | PowerShell UI automation: smoke test, status conditions, access keys (see its README) |

Imports point downward only (`gui` → `workflow` → `format` → `security`, ...); `go test ./internal/architecture` checks this.

The design of the 2.0 backup format (container, manifest, keys, full and differential backups) is described in [docs/SPEC-core.md](docs/SPEC-core.md), the window application in [docs/SPEC-gui.md](docs/SPEC-gui.md). The manual GUI test checklist is [docs/GUIDE-test.md](docs/GUIDE-test.md).

### YubiKey tests with a real key

The WebAuthn calls can only be tested with a YubiKey and its Windows Security prompts, so CI never runs them. `internal/security/yubikey/hardware_test.go` holds manual tests behind the build tag `yubikeyhw`: what Windows lists for a connected YubiKey, a registration, an assertion as unlock makes it, and an assertion for a credential no YubiKey holds. Each prints the HRESULT and the WebAuthn trace:

```bat
go test -tags yubikeyhw -count=1 -v -run TestHWDiagnose ./internal/security/yubikey/
```

## License

RestoreSafe is licensed under the GNU General Public License v3.0; see [LICENSE](LICENSE). Third-party code and its licences are listed in [THIRD_PARTY_LICENSES](THIRD_PARTY_LICENSES); the ZIP of a release has the licence texts in its folder `licenses`.
