# Plan: 2.4.0, the release after 2.3.0

| | |
|---|---|
| Status | Part A built (SF-22 to SF-34) and Part B done, both 2026-12-22; owner tests of both open (A.4) |
| Part A | Fixes and gaps: what users will notice (SF items) |
| Part B | The refactoring round ([SPEC-refactoring.md](SPEC-refactoring.md)): what they won't (RF items, from RF-163) |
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
| SF-33 | Medium | The preflight added 5 % for overhead, far too little for many tiny files, so SF-27 stopped such a backup only late. Its check also counted excluded files, and walked every source a second time. | 2 KiB per file on top; it uses what was measured for the plan (core 4.7). | Done |
| SF-34 | Docs | Encryption can't keep someone from deleting backups or putting back an older state, and Windows can write keys to the page file or `hiberfil.sys`. | The README recommends a second, offline copy and an encrypted system drive. | Done |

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
6. A backup of a folder with very many small files on the NAS: the Create backup window opens sooner than with 2.3.0 (SF-33).
7. New keys: the new CR-2 row of [GUIDE-gui-test.md](GUIDE-gui-test.md) section 2 (passwords that are refused).

## A.5 Decisions

Decided by the owner, 2026-12-22:

| # | Question | Decision |
|---|---|---|
| O-1 | 2.3.1 or 2.4.0? | **2.4.0**, since SF-32 changes what users can do. |
| O-2 | Estimate 2 KiB per file for the part count? | **Yes** (SF-33). |
| O-3 | Recommend an encrypted system drive in the README? | **Yes** (SF-34). |
| O-4 | Snapshots on the NAS, or a second, offline copy? | **A second, offline copy** (SF-34). |
| O-5 | The password check in MountSafe | Handled separately, not part of this plan. |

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

# Done when

- Every SF item is done, dropped with a reason, or moved to the next plan, and no "(not built yet: SF-n)" in the specs names an item that is done.
- The refactoring round is closed (SPEC-refactoring 8).
- The owner tests of A.4 have passed.
- The release is out. Then the next plan replaces this content.
