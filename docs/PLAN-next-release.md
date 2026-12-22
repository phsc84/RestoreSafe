# Plan: The release after 2.3.0

| | |
|---|---|
| Status | Part A built 2026-12-22 (SF-22 to SF-32); owner tests open (A.4) |
| Part A | Fixes and gaps: what users will notice (SF items) |
| Part B | The refactoring round ([SPEC-refactoring.md](SPEC-refactoring.md)): none planned yet |
| Origin | Bug hunt and review of the encryption after 2.3.0, 2026-12-22 |
| Earlier plans | 2.3.0 (SF-1 to SF-21, RF-133 to RF-162): `git show v2.3.0:docs/PLAN-next-release.md`; before that `docs/PLAN-refactoring.md` at `v2.2.0`, `v2.1.0` and `v2.0.0` |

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

## A.3 Behaviour to know

- **SF-23, SF-24:** the files left out count as names Windows can't restore, so the run ends with warnings, as for `name.` or `CON`. The preflight counts the names of SF-23, not those of SF-24.
- **SF-25:** affected folders change their backup name, so each gets a full backup next. Backups made under the old name stay, and retention no longer touches them.
- **SF-29:** such a full backup stays until it is complete again or its chain is deleted by hand. An incomplete full backup without complete differentials is still deleted.
- **SF-32:** the Windows user name and the computer name count as common words, so the same password can be accepted on one PC and refused on another. This concerns new keys only.

## A.4 Owner tests

Once, over everything, on Windows 11:

1. Restore and verify a 2.3.0 backup with the password, with the YubiKey and with the recovery code.
2. Back up `C:\Data` and `D:\data` together, twice.
3. Create a file with a broken name in PowerShell, then back up, restore, and read the warning: `[IO.File]::WriteAllText("$PWD\photo $([char]0xD83D).jpg", "x")`
4. Move the last part of a full backup that has a differential elsewhere, run a backup with `retention_keep: 3`, move the part back, restore the differential.
5. Back up to the NAS once.
6. New keys: the new CR-2 row of [GUIDE-gui-test.md](GUIDE-gui-test.md) section 2 (passwords that are refused).

## A.5 Open, for the owner to decide

| # | Topic | Proposal |
|---|---|---|
| O-1 | The version. The changelog has these items under 2.3.1, but SF-32 changes what users can do. | 2.4.0, if SF-32 ships with the fixes. |
| O-2 | Many tiny files: the preflight's part count stays too low, so SF-27 stops the backup late. | Estimate 2 KiB per file on top of its size. |
| O-3 | Keys and the Argon2id memory can reach the page file or `hiberfil.sys`. | Say in the README that the system drive should be encrypted (BitLocker). |
| O-4 | Whoever can write to the backup directory can delete backups or put back an older state. Encryption can't prevent it. | Recommend snapshots on the NAS or a second, offline copy. |
| O-5 | SPEC-password and `internal/security/password` are meant for MountSafe too. | Copy both there when its Create vault window gets the check, with the sentence SPEC-kdf 1 got. |

# Part B: Refactoring round

None planned yet; nothing was carried over from the last one. Its result (`git show v2.3.0:docs/PLAN-next-release.md`, B.2, last column) is the next round's first baseline. Item IDs go on from RF-163.

# Done when

- Every SF item is done, dropped with a reason, or moved to the next plan, and no "(not built yet: SF-n)" in the specs names an item that is done.
- The owner tests of A.4 have passed, and A.5 is decided.
- The release is out. Then the next plan replaces this content.
