# Contributing to RestoreSafe

How changes get from an idea into a release: branches, commits, pull requests, the checks CI runs, and the rules every change keeps. How to set up a machine and build is in [GUIDE-development.md](GUIDE-development.md); what CI checks and how to fix a failure in [GUIDE-ci.md](GUIDE-ci.md).

## 1. Branches

| Branch | Holds | Rules |
|---|---|---|
| `main` | The latest release (now 2.4.1) | Changes only at a release, through a pull request from `dev` (section 7). GitHub shows `main` by default. |
| `dev` | The work towards the next release: features, fixes, refactoring rounds | Changes arrive through pull requests only, merged once CI is green, so a release can be made from it at any time. |
| A branch per item, e.g. `rf-214-toolkit` | One item of the plan, or a small group of them | Created from `dev`, merged back with a pull request, then deleted (section 3). |
| A branch for larger work, e.g. `v3` or `feature-<name>` | A next major version or a feature that takes longer than one release | Created from `dev` only when needed; bring it up to date with `git merge dev` regularly, and merge it back into `dev` with a pull request when it is done. Then delete it. |

An urgent fix while `dev` holds work that is not ready for a release goes on a short branch from `main` (e.g. `fix-2.0.1`), into `main` with a pull request, and is released from there; then merge `main` into `dev`. Without unreleased work on `dev`, the fix simply goes through `dev`.

GitHub enforces this for `main` with the ruleset in [.github/rulesets/release-branch.json](../.github/rulesets/release-branch.json), for everyone including the owner:

- a direct push is rejected; changes arrive through a pull request only;
- a pull request can be merged only when all five CI jobs are green;
- the branch cannot be force-pushed or deleted;
- no approval is required (GitHub does not let anyone approve their own pull request).

The JSON file is the definition. To change a rule, edit the file, commit it, and run `powershell -ExecutionPolicy Bypass -File scripts\apply-rulesets.ps1` (Windows blocks scripts by default; the bypass applies to that run only), which replaces the ruleset on GitHub with the file's content (it needs `gh` logged in with admin rights). A change made in the GitHub settings instead is overwritten by the next run of the script. `dev` can't be deleted (`development-branch.json`), and nothing else is protected: that `dev` changes only through pull requests is a rule of this document, not one GitHub enforces.

RestoreSafe, TidySafe and DeskSafe work the same way: a branch and a pull request for each item or small group, merged with a merge commit once CI is green. Only the target differs: before version 1.0 there is no `dev`, and pull requests go into `main`. TidySafe and DeskSafe change to `dev` once both have reached 1.0. The dot folders `.github` and `.vscode` and the file `.editorconfig` are the same in all three except for what a program needs of its own; a change to a shared file is made in all of them.

To bring your local `main` up to date without leaving it, run `git fetch origin main:main` (it only moves `main` forward, so it cannot lose anything). `build-release.ps1` switches to `main` by itself to build exactly what is released, and back afterwards; don't stay on `main`: a commit made on `main` cannot be pushed.

A pull request lives on GitHub, not in Git: its commits are those of its branch. See them with `gh pr list --state all`, `gh pr view <number>`, and `gh pr checks <number>`.

## 2. Commits

- **One purpose per commit.** A commit that renames something does not also fix a bug. Small commits are easy to review, to find with `git log`, and to revert.
- **Every commit builds and passes the tests** (`go build ./...`, `go test ./...`). A series of commits may leave an improvement unfinished, never something broken.
- **The message says what and why.** The first line is a short summary in the imperative or as a statement ("Tests no longer swap os.Stdout"), at most about 72 characters. After a blank line, the body explains why the change was needed and anything a reviewer would not see in the diff. Cite plan items as "refactoring 2.0 RF-10" and spec sections as "core spec 6.1" or "GUI spec OV-8".
- **Replaced code goes in the same commit.** No commented-out code, no "old" copies, no compatibility shims inside the program.
- **Commits written with an AI assistant** end with its `Co-Authored-By:` line.

## 3. Pull requests

A pull request (PR) asks to merge one branch into another. GitHub shows its commits, the combined diff, and the result of CI for its newest commit. There are five kinds:

- an item of the plan, or a small group of them, into `dev`: the daily work;
- `dev` into `main`: a release (section 7);
- a branch for larger work into `dev`, when that work is done;
- an urgent fix into `main` (section 1);
- a dependency or GitHub action update from Dependabot into `dev` ([.github/dependabot.yml](../.github/dependabot.yml), weekly); merge it when CI is green, and it reaches `main` with the next release.

1. Create the branch from the newest `dev` (`git fetch`, `git switch -c <branch> origin/dev`) and push it: `git push -u origin <branch>`.
2. Open the PR, on GitHub or with `gh pr create --base <target>`. Open it as a **draft** (`--draft`) while the work goes on: CI runs on every push, but the PR cannot be merged by mistake.
3. The description says what the PR changes and, for plan work, which items it covers.
4. Mark it ready (`gh pr ready`) when the work is done and CI is green.
5. Merge it once every check is green, on GitHub with **Merge pull request** (or `gh pr merge --merge --delete-branch`; never delete `dev`). GitHub enforces the green checks for `main` only; for `dev`, look at them first (`gh pr checks <number>`). Only merge commits are allowed: squashing would fold the small commits of section 2 into one, and rebasing would rewrite them.

## 4. CI (GitHub Actions)

GitHub Actions runs five jobs on every push to a branch, once per commit; a pull request shows the result of its newest commit: `static` (format, vet, build, static analysis), `test` (tests and coverage), `race` (race detector), `fuzz` (fuzzing), and `gui` (GUI smoke test). A pull request into `main` can be merged only when all five are green.

Before pushing, run what CI runs, with the same runner (the tools are pinned in `go.mod`; nothing to install):

```powershell
go tool ci fast
```

`fast` is the `static` and `test` jobs; `all` adds `race` and `fuzz`. What each job checks is in [GUIDE-ci.md](GUIDE-ci.md); how to read a result and fix a failure, job by job, in the general guide it links to.

## 5. CHANGELOG.md

[CHANGELOG.md](../CHANGELOG.md) is written for users. A change they notice adds an entry under the unreleased version in the same commit: a new or changed feature, a changed text or behaviour, a fixed bug. Keep entries short and say what changes for the user; explanations and details go in the README. Internal changes (refactoring, tests, CI) get no entry.

A dependency of the program also gets an entry, under **Dependencies**: a new Go version, and a module added, updated, replaced or removed that is built into `RestoreSafe.exe`. For a tool that protects encrypted backups, technical users want to know which Go and crypto versions a release ships with. Tools that only build or check the code (the `tool` block of `go.mod`) get no entry.

At a release, the unreleased section gets its version number and date.

## 6. Rules of the code

- **Layers.** Imports point downward only: `cmd` → `gui` → `workflow` → `format` → `config`/`logging` → `security` → `fsx`/`buildinfo`. The full rules are in the package documentation of [internal/architecture](../internal/architecture/doc.go); its test fails on a violation and on a package that belongs to no layer. A new package is added to that test in the same commit.
- **Imports.** The module is `github.com/phsc84/restoresafe`. Import blocks group the standard library, the module's own packages, and other modules, as `go run golang.org/x/tools/cmd/goimports -local github.com/phsc84/restoresafe -w .` sorts them.
- **The backup format of 2.x is frozen.** Every backup written by 2.0.0 must restore with every later 2.x version.
- **Behaviour is preserved** unless a change says otherwise and adds a CHANGELOG entry: texts, the log file format, the order of questions.
- **No unattended operation.** RestoreSafe never schedules backups, runs in the background, or stores credentials.
- **Errors the user sees are `problem.Error`s**: what happened, and what the user does about it, e.g. `problem.Errorf("The backup directory %s can't be read: %w.", problem.Path(dir), err).WithRemedy("Check that its drive is connected.")`. Never write "Remedy:" into an error text: the GUI shows the remedy from its field, and logs get "<message> Remedy: <remedy>" from `Error()`. The texts are sentences for the user, so staticcheck's ST1005 is turned off in [staticcheck.conf](../staticcheck.conf).
- **Messages are readable** (errors, remedies, lines of the log), and the window and the log use the same words:
  - What happened, in words a user knows, as "X can't be …: cause." or "X wasn't …: cause.". Not "Failed to", "cannot", "could not", "successfully" or "please"; "manifest" is "file list", a "TAR entry" a file.
  - A path once, as Windows writes it: `problem.Path(p)` with `%s`, never `%q`. Names that a backup holds go through `problem.Path` too, which replaces control characters.
  - The cause is an operand of `problem.Errorf` (`%w`) or `problem.Format` (`%v`), never `err.Error()` or `fmt.Errorf`: they put the system's error into plain words (`systemWords` in [words.go](../internal/problem/words.go)), leave out the name of the Windows function, name the path if the message doesn't, and pass on the remedy of the cause. The log adds "(Windows error 32)".
  - A function that wraps an error adds a fact ("Docs wasn't backed up: …") or returns the error as it is.
  - `architecture.TestMessagesFollowTheRules` checks the words in the source, `testutil.CheckMessage` the message of an error in a test.
- **Pointers to Windows.** A Go pointer passed to Windows as `uintptr(unsafe.Pointer(p))` must be converted in the arguments of the call that reaches Windows: a `Proc.Call`, `syscall.SyscallN`, or a function of ours declared with `//go:uintptrescapes` (`win32.SendMessage`, `PostMessage`, the COM `call`). Only then does Go keep the object alive and in place until Windows has used it. A new wrapper that receives a pointer as `uintptr` gets the directive on the line before `func`; otherwise it takes `unsafe.Pointer` and converts inside its `Proc.Call`. A pointer stored in a struct as an integer is kept alive with `runtime.KeepAlive` after the call. `architecture.TestPointerArguments` fails on a call that breaks the first rule. `win32` is in [safekit](https://github.com/phsc84/safekit), shared with TidySafe and DeskSafe: a change there is a pull request and a new version of safekit, which all three programs then use.

The standing constraints of refactoring work are in [SPEC-refactoring.md](SPEC-refactoring.md) section 2; the specifications are listed in [README.md](README.md).

## 7. Releases

A release ships with every dependency up to date: the Go version, the modules, the tools in `go.mod`, and the GitHub actions. Look for updates (`go list -m -u all`) at the start of the work on a release and again right before it; one that is left out needs a reason in the plan. An update is a branch and a pull request like any other change:

```powershell
go mod edit -go=1.27.6    # the exact version; CI reads it from go.mod, there is no toolchain line
go get -u ./...           # the modules of the program
go get -u tool            # the tools in go.mod and what they use
go mod tidy
```

A new minor version of Go (1.27 to 1.28) also changes the README: the badge and "Development setup". The entries in CHANGELOG.md are in section 5.

The steps of a release, with version 2.1.0 as the example:

1. With a pull request into `dev`: give the unreleased section of CHANGELOG.md its version and date, set the version in `winres/winres.json`, write the release notes for users into `release-notes/<version>.md`. When `config-SAMPLE.yaml` changed since the last release, copy it to `internal/config/samples/<version>.yaml`, where every sample that was ever released is kept; `build-release.ps1` stops when it isn't there. The CHANGELOG section is the source of the release notes; their links into the repository point at the release's tag (`blob/v2.1.0/...`), so they keep showing what was released. Merge it once CI is green, and wait until CI on `dev` is green too (`gh run list --branch dev --limit 1`).
2. Merge `dev` into `main` with a pull request (`gh pr create --base main --head dev --title "Release 2.1.0"`); CI checks the release state once more before `main` changes.
3. On `dev`, with a clean working tree, run `build-release.ps1`: it updates the local `main` from `origin`, switches to it, builds, and switches back to `dev`. It writes `dist/RestoreSafe-<version>.zip`, `dist/SHA256SUMS.txt`, and `dist/RELEASE-NOTES-<version>.md`, and `sandbox/RestoreSafe.exe`. Always build in your working checkout, not in a separate clone, so `dist/` and `sandbox/` hold the release.
4. Tag that commit of `main` with an annotated tag; `build-release.ps1` prints the command (`git tag -a v2.1.0 main -m "Release version 2.1.0"`, `git push origin v2.1.0`).
5. Create the GitHub release as a **draft** with the release notes, the ZIP, and the checksum: `gh release create v2.1.0 --draft --title "RestoreSafe 2.1.0" --notes-file release-notes\2.1.0.md dist\RestoreSafe-2.1.0.zip dist\SHA256SUMS.txt`. Check the links in the draft. Download the ZIP and the checksum into an empty folder, check the ZIP with the README's command, start RestoreSafe (SmartScreen may ask once), and make one backup and one restore with a test configuration. Then publish: `gh release edit v2.1.0 --draft=false`.
6. Bring `dev` up to date with the merge (`git merge main`, `git push`): the only direct push to `dev`, as it brings nothing that a pull request didn't check.
7. With a pull request into `dev`, replace `docs/PLAN.md` with the plan of the next release (SPEC-docs section 3). It takes over the open items, and the result of the finished round as the new baseline (SPEC-refactoring section 8).
