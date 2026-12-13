# Plan: Refactoring round after 2.2.0

| | |
|---|---|
| Status | Prepared 2026-12-13, right after the release; the review has not started |
| Follows | [SPEC-refactoring.md](SPEC-refactoring.md) |
| Previous round | After 2.1.0 (RF-98 to RF-132), done 2026-12-13: `git show v2.2.0:docs/PLAN-refactoring.md`. Earlier rounds: the same file at `v2.1.0` and `v2.0.0` |

New items start at RF-133 (SPEC-refactoring 1). The work of [PLAN-spec-followups.md](PLAN-spec-followups.md) is separate: it changes what users see.

## 1. Baseline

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

## 2. Constraints

The standing constraints of SPEC-refactoring section 2, and one kept from the previous round: **fewer lines is not a goal of its own.** An item must not move logic from a well-tested package into one that is barely tested, loosen a layer rule, or replace plain types with options and flags. The estimates of saved lines were too high for almost every item of that round.

## 3. Carried over

None of these is an item yet; the review decides.

- **SPEC-refactoring 5.3 Performance** wasn't looked at in the previous round. Nothing points to a problem. The development machine varies by a third from day to day, so compare only in alternating runs with `v2.2.0`.
- **Files over 500 lines:** `archive/build.go` 616 (the walk, `tarBuilder` and its methods, could go to a file of its own), `gui/view/createpage.go` 534, `backup/preflight.go` 533, `gui/view/result.go` 529, `backup/workflow.go` 506. `gui/view/strings.go` (690) holds only texts.
- **Retention after a failed verification has no test of its own:** it needs a set that is damaged between writing and verifying.
- **Tool updates:** `golang.org/x/vuln` 1.11.0 and `golang.org/x/tools` 0.54.0.

Considered in the previous round and left out, so they needn't be found again: the Restore backup window on the shared plan window, one registry for all window procedures, a common core of the three plan views, merging `gui/view` into `gui`, generated Win32 bindings (reasons: "Not part of this round" in its plan).
