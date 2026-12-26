# RestoreSafe – Development guide (Windows)

How to set up a machine for RestoreSafe, make its icon, build it, and test and measure it by hand. Branches, commits, pull requests and releases are in [CONTRIBUTING.md](CONTRIBUTING.md), the CI jobs in [GUIDE-ci.md](GUIDE-ci.md).

## 1. Set up a machine

You need Windows 10 or 11 (64-bit), [Go](https://go.dev/dl/) and [Git](https://git-scm.com/download/win), and for pull requests and releases the [GitHub CLI](https://cli.github.com/) (`gh`):

```powershell
winget install --id GoLang.Go -e
winget install --id Git.Git -e
winget install --id GitHub.cli -e
```

In a new terminal, get the source, check it and build it:

```powershell
git clone https://github.com/phsc84/RestoreSafe.git
cd RestoreSafe
git switch dev
go tool ci fast
.\scripts\build-dev.ps1
```

The developer tools are pinned in `go.mod`; there is nothing else to install. If Windows blocks the script, allow your own scripts once with `Set-ExecutionPolicy -Scope CurrentUser RemoteSigned`.

In Visual Studio Code, open the project folder and accept the extensions of `.vscode/extensions.json`. Its settings are in `.vscode/settings.json`, line ends and indentation in `.editorconfig`.

## 2. Create the icon with Greenfish Icon Editor Pro

Goal: create `assets\icon\RestoreSafe_light.ico`, the icon of the Windows executable (`icon` in `winres\winres.json`). The sources (SVG and PNG, dark and light variants) are in the same folder. DeskSafe and TidySafe have their icons in `assets\icon\` too, in the same style and sizes, and are made the same way.

1. Open Greenfish Icon Editor Pro.
2. Import the SVG source from `assets\icon\`.
3. Icon > Generate Windows icon from image.
4. Include these sizes; 20, 24 and 64 are for screens at 125%, 150% and 200%:
   - 16x16
   - 20x20
   - 24x24
   - 32x32
   - 48x48
   - 64x64
   - 256x256
5. Keep the default settings:
   - Pad with transparency to keep aspect ratio
   - Dither method: Floyd-Steinberg
6. Save as `assets\icon\RestoreSafe_light.ico`.

`build-release.ps1` and `build-dev.ps1` embed the icon, the application manifest and the version information. The tool `winres` of [safekit](https://github.com/phsc84/safekit) makes them from `winres\winres.json`; the manifest is the same in RestoreSafe, TidySafe and DeskSafe (`docs/SPEC-winres.md` there). It is pinned in `go.mod` like the other tools, so there is nothing to install.

The scripts `build-common.ps1`, `build-dev.ps1` and `build-release.ps1` are the same in all three programs; a change is made in all of them. What differs is in `build-app.ps1`.

## 3. Build

```powershell
cd C:\dev\RestoreSafe
.\scripts\build-release.ps1
```

`build-release.ps1` builds the released state, whatever branch you are on: it brings the local `main` up to date with `origin/main` (`git fetch origin main:main`), switches to `main`, builds, and switches back to the branch it started on, also when the build fails. It stops when the local `main` has commits that `origin/main` doesn't, from whichever branch it starts: the release is exactly what is on GitHub. It needs a clean working tree (commit or stash first), since `git switch` would carry changes to `main` and Go stamps them into the exe as `vcs.modified`. `git switch` removes the script from disk while it runs; PowerShell has read it whole before it starts, so that does no harm.

It writes `RestoreSafe-<version>.zip`, its checksum `SHA256SUMS.txt`, and a copy of `release-notes\<version>.md` as `RELEASE-NOTES-<version>.md` to `dist\`, and `RestoreSafe.exe` to `sandbox\`. The ZIP holds `RestoreSafe.exe`, `config-SAMPLE.yaml` and the folder `licenses`: `LICENSE`, `THIRD_PARTY_LICENSES`, and the licence texts of the Go modules as built (`go tool licences write`). A module or other third-party code that is added or dropped changes `THIRD_PARTY_LICENSES`; the job `static` compares the modules (`go tool licences check`). It fails when the release notes are missing, and when the tag `v<version>` already marks another commit (the version in `winres\winres.json` was not raised). After the build it prints the tag command for the built commit, or confirms that the tag already marks it. It changes no tracked file: it fails instead when `go.mod` or `go.sum` is not tidy (run `go mod tidy` and commit). Two builds of the same commit give the same `RestoreSafe.exe`. It deletes older `RestoreSafe-*.zip` and `RELEASE-NOTES-*.md` files in `dist\`, so keep release archives you want to keep elsewhere.

For manual testing between releases, build only the exe:

```powershell
.\scripts\build-dev.ps1
```

`build-dev.ps1` writes `RestoreSafe.exe` to `sandbox\` with the same resources and flags as `build-release.ps1`, and leaves `dist\` as it is, so the archive of the last release isn't replaced. It doesn't check `go.mod` and `go.sum`.

Its version names the build, for example `2.4.0+dev.20261226T1010Z.5c924b2`: the version in `winres\winres.json`, which is that of the last release until the next one raises it, the time of the commit in UTC, and the commit. When the working tree had uncommitted or untracked files, it ends in `.modified`, and the time is that of the build. The version is in the window title, the first line of a new log, the technical details of the YubiKey page, `app_version` in the header of a backup, and the product version in the properties of the exe.

`build-dev.ps1 -ReleaseVersion` stamps the plain version instead: use it for the README screenshots, which show the window title, and build again without it afterwards. The exe that `build-release.ps1` leaves in `sandbox\` is the release and has the plain version too.

A plain `go build` of `./cmd/restoresafe` needs `cmd\restoresafe\rsrc_windows_amd64.syso`, which only the two scripts generate (ignored by Git). Without it the exe has no manifest, and RestoreSafe shows an error instead of its window. `go build ./...` alone only checks that everything compiles; it writes no exe.

Before pushing, run the checks of CONTRIBUTING.md section 4 (what each one does, and how to fix a failure, is in [GUIDE-ci.md](GUIDE-ci.md)):

```powershell
go tool ci fast
```

`go test ./...`, which it runs, includes `internal/architecture`, which fails when a package imports one from a higher layer (order from bottom to top: `fsx`/`buildinfo`/`problem`, `security`, `config`/`logging`, `format`, `workflow`, `gui`, `cmd`). The project layout is described in the README (Development setup); the layer rules in the package documentation of `internal\architecture`, and how refactoring works in `docs\SPEC-refactoring.md`.

## 4. Manual testing

- `sandbox\` is the personal folder for manual tests (configurations, source and backup directories). It is ignored by Git.
- `scripts\gui-test\` contains the PowerShell UI automation used for the manual GUI checklist (`docs\GUIDE-test.md`); see its README.

### Throughput benchmarks

Two opt-in tests time backups and restores on a drive or network share: `TestThroughputBenchmarkBackup` (`internal\workflow\backup`) and `TestThroughputBenchmarkRestore` (`internal\workflow\restore`). `go test ./...` skips them unless `RESTORESAFE_BENCH_ROOT` is set.

```powershell
$env:RESTORESAFE_BENCH_ROOT = "M:\RestoreSafe-test"   # folder on the volume to test
$env:RESTORESAFE_BENCH_RUNS = "3"                     # timed runs, default 3
go test -p 1 -count=1 -v -timeout 60m -run TestThroughputBenchmark ./internal/workflow/backup ./internal/workflow/restore
Remove-Item Env:RESTORESAFE_BENCH_ROOT, Env:RESTORESAFE_BENCH_RUNS
```

- The source is `1-src-big` in the root: 4 files of 384 MB and 2000 files of 96 KB of random data (1.7 GB). The backup benchmark creates it if it is missing and keeps it for later runs; the restore benchmark needs it, so run the backup benchmark first.
- Each benchmark makes a warm-up run that is not counted, then the timed runs, and logs a `SUMMARY` line with the median time and MiB/s.
- `-p 1` runs the two packages one after the other; otherwise they run at the same time and slow each other down.
- They write `backup-N-*`, `restore-set-*` and `restore-N-*` folders in the root and delete them afterwards. The names are new on every run because on a network share a deleted folder can stay "pending deletion" while another program (Explorer, a virus scanner) still has it open; such a folder disappears once that program lets go.

### Go benchmarks

Small `testing.B` benchmarks cover the parts of the pipeline without a real drive: `EncryptStream` and `DecryptStream` (64 MiB), `BuildTar` (200 files, 25 MiB), manifest encode and decode (100,000 entries), and `Inventory` (500 sets). CI runs each once (`-benchtime 1x`) so that they keep working; the numbers mean something only when compared on one machine. Compare before and after a change with `benchstat`:

```powershell
go test -count=10 -run '^$' -bench . ./internal/security/cryptox ./internal/format/... > old.txt
# make the change, then the same command into new.txt
go run golang.org/x/perf/cmd/benchstat@latest old.txt new.txt
```

- Files that were just written are slow to open the first time, as the virus scanner checks them; `BuildTar` and `Inventory` show this. Run the benchmarks twice and compare the second runs.

### Fuzzing

Every parser of bytes that can come from a backup directory or a file has a fuzz target. What fuzzing does, how to run it locally, and what to do when a target fails is in [GUIDE-ci.md](GUIDE-ci.md) section 6.
