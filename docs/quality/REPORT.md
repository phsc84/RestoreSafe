# restoresafe: quality report

Written by `go run ./tools/quality` from the files beside it; do not edit it. [SPEC-quality.md](../SPEC-quality.md) says what the measures and levels mean.

**Level 1 (Clean).** The goal is level 3. Measured 2026-12-24 at `f84f00b`.

## Conditions

| Level | Condition | Target | Now | State |
|---|---|---|---|---|
| 1 | Findings of gofmt | 0 | 0 | met |
| 1 | Findings of vet | 0 | 0 | met |
| 1 | Findings of staticcheck | 0 | 0 | met |
| 1 | Findings of govulncheck | 0 | 0 | met |
| 1 | Findings of deadcode | 0 | 0 | met |
| 1 | Findings of tests | 0 | 0 | met |
| 1 | Checks run before every merge | yes | CI (`static`, `test`) on every push, required for `main` | met |
| 2 | Functions with a complexity over 20 | 0 without a reason | 21, and 1 with a reason | **open** |
| 2 | Functions over 100 lines | 0 without a reason | 5, and 1 with a reason | **open** |
| 2 | Files over 500 lines | 0 without a reason | 0, and 1 with a reason | met |
| 2 | Test coverage of the program | 75 % | 63.4 % | **open** |
| 2 | Critical packages with 90 % coverage | all | 14 of 18 | **open** |
| 3 | Deliberate bugs that the tests of the critical packages notice | 80 % | not measured | **unknown** |
| 3 | Failures with a test, for each operation that changes files | all | 10 of 16 | **open** |
| 3 | Serious defects in the last full review | 0 | 4 (2026-12-22) | **open** |
| 4 | Full reviews in a row without a serious defect | 2 | 0 | **open** |
| 4 | Manual checklist passed | yes | no | **open** |
| 4 | Days of real use without a serious defect | 90 | not in use | **open** |

## Critical packages

Only a package's own tests count. A mutant is a deliberate bug.

| Package | Coverage | Mutants noticed | Tried |
|---|---|---|---|
| `internal/fsx` | 93.5 % | not measured |  |
| `internal/security/cryptox` | 94.3 % | not measured |  |
| `internal/security/recovery` | 98.5 % | not measured |  |
| `internal/security/password` | 100.0 % | not measured |  |
| `internal/format/archive` | 87.5 % | not measured |  |
| `internal/format/catalog` | 94.1 % | not measured |  |
| `internal/format/container` | 85.9 % | not measured |  |
| `internal/format/manifest` | 92.8 % | not measured |  |
| `internal/format/naming` | 92.6 % | not measured |  |
| `internal/format/setwriter` | 85.2 % | not measured |  |
| `internal/workflow/backup` | 89.6 % | not measured |  |
| `internal/workflow/deletion` | 92.4 % | not measured |  |
| `internal/workflow/job` | 92.5 % | not measured |  |
| `internal/workflow/plan` | 94.7 % | not measured |  |
| `internal/workflow/restore` | 94.4 % | not measured |  |
| `internal/workflow/restorepoint` | 91.5 % | not measured |  |
| `internal/workflow/unlock` | 91.5 % | not measured |  |
| `internal/workflow/verify` | 97.3 % | not measured |  |

## Above a size limit, without a reason

Measured: 232 files, 1689 functions.

| Where | Value |
|---|---|
| `internal/gui/app.go app.message` | 40 complexity |
| `internal/format/manifest/manifest.go validateEntry` | 39 complexity |
| `internal/gui/view/result.go finished` | 34 complexity |
| `internal/gui/view/restorepage.go groupsOf` | 33 complexity |
| `tools/ci/check/events.go ReadTest` | 29 complexity |
| `internal/gui/shell.go app.do` | 28 complexity |
| `internal/workflow/health/problems.go problems` | 28 complexity |
| `internal/gui/view/restore.go RestoreViewOf` | 25 complexity |
| `internal/gui/view/result.go ResultCardOf` | 25 complexity |
| `internal/testutil/scenario/scenario.go Build` | 25 complexity |
| `internal/workflow/plan/retention.go retentionCandidates` | 25 complexity |
| `internal/config/keys.go updated` | 24 complexity |
| `internal/gui/widget/panel.go Panel.message` | 24 complexity |
| `internal/workflow/plan/folders.go planFolder` | 23 complexity |
| `internal/gui/view/createhero.go problemHero` | 22 complexity |
| `internal/gui/view/run.go RunFolders` | 22 complexity |
| `internal/config/keys.go retiredLines` | 21 complexity |
| `internal/gui/restorepage_list.go restorePage.fillList` | 21 complexity |
| `internal/gui/view/run.go ProgressCardOf` | 21 complexity |
| `internal/workflow/backup/keys.go enrollKeySet` | 21 complexity |
| `tools/visualdiff/compare/textdiff.go UnifiedDiff` | 21 complexity |
| `internal/gui/app.go app.message` | 121 lines |
| `internal/testutil/scenario/scenario.go Build` | 115 lines |
| `internal/gui/view/settings.go SettingsOf` | 111 lines |
| `internal/format/setwriter/write.go Write` | 108 lines |
| `internal/gui/view/restorepage.go groupsOf` | 105 lines |

## Failure tests

| Operation | crash | disk full | drive missing | cancel |
|---|---|---|---|---|
| Create a backup | `internal/workflow/backup TestRemoveLeftoverTempPartsDeletesOnlyTempParts` | `internal/format/archive TestBuildTarStopsWhenTheOutputFails` | **open** | `internal/e2e TestCancelAtEachPhase` |
| Restore a backup | `internal/workflow/restore TestRunRefusesTheIncompleteFolderOfAnEarlierRestore` | `internal/format/archive TestRestoreStopsWhenTheDestinationIsFull` | **open** | `internal/e2e TestCancelAtEachPhase` |
| Delete backups | **open** | n/a: deleting writes nothing | **open** | `internal/workflow/deletion TestRunCancelsBetweenTwoSets` |
| Remove old backups (retention) | **open** | n/a: deleting writes nothing | **open** | `internal/e2e TestCancelAtEachPhase` |

## Full reviews

| Date | Review | Serious defects | Items |
|---|---|---|---|
| 2026-12-22 | Review after 2.3.0 (plan 2.4.0, part A) | 4 | SF-22, SF-23, SF-27, SF-29 |

## Mutants no test noticed

After each of these changes all tests of the package still passed. Some change nothing that matters; the others show what a test is missing.
