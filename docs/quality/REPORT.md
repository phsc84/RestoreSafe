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
| 3 | Deliberate bugs that the tests of the critical packages notice | 80 % | 72.5 %, 2 packages missing or out of date | **unknown** |
| 3 | Failures with a test, for each operation that changes files | all | 10 of 16 | **open** |
| 3 | Serious defects in the last full review | 0 | 4 (2026-12-22) | **open** |
| 4 | Full reviews in a row without a serious defect | 2 | 0 | **open** |
| 4 | Manual checklist passed | yes | no | **open** |
| 4 | Days of real use without a serious defect | 90 | not in use | **open** |

## Critical packages

Only a package's own tests count. A mutant is a deliberate bug.

| Package | Coverage | Mutants noticed | Tried |
|---|---|---|---|
| `internal/fsx` | 93.5 % | could not be measured: the tests fail without a mutant when several run at once: exit status 1: --- FAIL: TestRunningRestoreSafe (0.01s) / lock_test.go:253: no other process of this test binary runs exit status 1: --- FAIL: TestRunningRestoreSafe (0.01s) / lock_test.go:253: no other process of this test binary runs exit status 1: --- FAIL: TestRunningRestoreSafe (0.01s) / lock_test.go:253: no other process of this test binary runs exit status 1: --- FAIL: TestRunningRestoreSafe (0.01s) / lock_test.go:253: no other process of this test binary runs |  |
| `internal/security/cryptox` | 94.3 % | 87 % | 60 of 107 |
| `internal/security/recovery` | 98.5 % | 88 % | 57 of 57 |
| `internal/security/password` | 100.0 % | 100 % | 60 of 81 |
| `internal/format/archive` | 87.5 % | 83 % | 60 of 461 |
| `internal/format/catalog` | 94.1 % | 75 % | 60 of 105 |
| `internal/format/container` | 85.9 % | 70 % | 60 of 361 |
| `internal/format/manifest` | 92.8 % | 83 % | 60 of 209 |
| `internal/format/naming` | 92.6 % | 82 % | 34 of 34 |
| `internal/format/setwriter` | 85.2 % | 51 % | 55 of 55 |
| `internal/workflow/backup` | 89.6 % | 77 % | 60 of 469 |
| `internal/workflow/deletion` | 92.4 % | could not be measured: the tests fail without a mutant when several run at once: exit status 1: --- FAIL: TestRunWaitsForTheExclusiveLock (0.18s) / workflow_test.go:171: expected the deletion to wait for the lock until Cancel, got Another RestoreSafe window is backing up, restoring or verifying in C:\Users\RUNNER~1\AppData\Local\Temp\q4055293441\TestRunWaitsForTheExclusiveLock4293801639\001\target. Remedy: Wait until it has finished, then start the backup again., waits [] exit status 1: --- FAIL: TestRunWaitsForTheExclusiveLock (0.75s) / workflow_test.go:171: expected the deletion to wait for the lock until Cancel, got Another RestoreSafe window is backing up, restoring or verifying in C:\Users\RUNNER~1\AppData\Local\Temp\q128240789\TestRunWaitsForTheExclusiveLock2456144180\001\target. Remedy: Wait until it has finished, then start the backup again., waits [] exit status 1: --- FAIL: TestRunWaitsForTheExclusiveLock (0.58s) / workflow_test.go:171: expected the deletion to wait for the lock until Cancel, got Another RestoreSafe window is backing up, restoring or verifying in C:\Users\RUNNER~1\AppData\Local\Temp\q272793268\TestRunWaitsForTheExclusiveLock4220098214\001\target. Remedy: Wait until it has finished, then start the backup again., waits [] exit status 1: --- FAIL: TestRunWaitsForTheExclusiveLock (0.67s) / workflow_test.go:171: expected the deletion to wait for the lock until Cancel, got Another RestoreSafe window is backing up, restoring or verifying in C:\Users\RUNNER~1\AppData\Local\Temp\q1541044908\TestRunWaitsForTheExclusiveLock440750913\001\target. Remedy: Wait until it has finished, then start the backup again., waits [] |  |
| `internal/workflow/job` | 92.5 % | 72 % | 60 of 173 |
| `internal/workflow/plan` | 94.7 % | 80 % | 60 of 221 |
| `internal/workflow/restore` | 94.4 % | 73 % | 60 of 132 |
| `internal/workflow/restorepoint` | 91.5 % | 77 % | 60 of 76 |
| `internal/workflow/unlock` | 91.5 % | 72 % | 60 of 95 |
| `internal/workflow/verify` | 97.3 % | 72 % | 39 of 39 |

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

<details><summary>internal/format/archive: 10</summary>

- `build.go:285 tarBuilder.unstatable: without b.mb.Add(manifest.Entry{Path: rel, Type: manifest.TypeSkipped, Reas... (no test gets there)`
- `build.go:287 tarBuilder.unstatable: return nil for the error filepath.SkipDir (no test gets there)`
- `build.go:307 tarBuilder.addDir: return nil for the error filepath.SkipDir (no test gets there)`
- `measure.go:78 MeasureSource: m.Online-- for m.Online++ (no test gets there)`
- `restore.go:233 Restorer.extractFile: return nil for the error err (no test gets there)`
- `restore.go:271 Restorer.extractFile: return nil for the error problem.Errorf("%w. The incomplete file can't be deleted either: %w... (no test gets there)`
- `restore.go:348 Restorer.Finish: return nil for the error err (no test gets there)`
- `winfile.go:119 setHandleTimes: return nil for the error problem.Errorf("The times of %s can't be set: %w.", problem.Path(pa... (no test gets there)`
- `winfile.go:133 setAttributes: return nil for the error err (no test gets there)`
- `winfile.go:82 openForAttributes: return nil for the error err (no test gets there)`

</details>

<details><summary>internal/format/catalog: 15</summary>

- `inventory.go:117 openParts: without set.Close()`
- `inventory.go:139 inspectParts: without info.Trailer = set.Trailer`
- `inventory.go:148 Inventory: return nil for the error err (no test gets there)`
- `inventory.go:159 sortNewestFirst: without sort.SliceStable(infos, func(i, j int) bool { ti, tj := infos[i].Cr...`
- `inventory.go:164 sortNewestFirst: not (infos[i].Entry.Date != infos[j].Entry.Date)`
- `inventory.go:167 sortNewestFirst: not (infos[i].Entry.String() < infos[j].Entry.String()) (no test gets there)`
- `inventory.go:228 checkContinuity: return nil for the error problem.New("The files of the backup are missing.").WithRemedy("Put... (no test gets there)`
- `inventory.go:263 missingPartsErr: not (len(parts) == 1)`
- `inventory.go:264 missingPartsErr: without remedy = "Put the missing .enc file back, or create a new backup."`
- `inventory.go:324 checkNameMatchesHeader: h.DirectoryName != entry.DirectoryName || h.ChainID != string(entry... with &&`
- `inventory.go:360 ListLegacyFiles: return nil for the error err (no test gets there)`
- `inventory.go:75 SetInfo.Complete: s.Err == nil && s.Header != nil with ||`
- `selection.go:40 BackupRunSummaries: run.Entries[i].DirectoryName < run.Entries[j].DirectoryName with <=`
- `selection.go:48 BackupRunSummaries: not (string(runs[i].RunID) > string(runs[j].RunID)) (no test gets there)`
- `selection.go:48 BackupRunSummaries: string(runs[i].RunID) > string(runs[j].RunID) with >= (no test gets there)`

</details>

<details><summary>internal/format/container: 18</summary>

- `header.go:115 Header.Validate: h.DiffNumber > 999 with >=`
- `header.go:158 Header.Encode: return nil for the error problem.Errorf("Internal error: the new backup's header is invalid:... (no test gets there)`
- `header.go:165 Header.Encode: return nil for the error problem.Errorf("Internal error: the backup's header is too large (%... (no test gets there)`
- `header.go:170 Header.Encode: without buf[7] = 0`
- `header.go:206 ReadHeader: return nil for the error problem.Errorf("The header of the backup can't be read: %w.", err).... (no test gets there)`
- `header.go:90 NewHeader: return nil for the error err (no test gets there)`
- `keyset.go:112 KeySet.AddSlot: return nil for the error err (no test gets there)`
- `parts.go:69 partsReader.file: not (r.open != nil)`
- `parts.go:93 partsReader.Close: return nil for the error err`
- `set.go:105 encryptManifest: return nil for the error err (no test gets there)`
- `set.go:107 encryptManifest: return nil for the error encErr`
- `set.go:172 Set.Close: s == nil || s.parts == nil with &&`
- `set.go:202 Set.ReadManifest: without pr.CloseWithError(errManifestStopped)`
- `set.go:213 Set.ReadManifest: mh.SetType != h.SetType || mh.ChainID != h.ChainID || mh.DiffNumber... with &&`
- `set.go:53 Write: return nil for the error err (no test gets there)`
- `split.go:110 Writer.openNext: s.seq >= naming.MaxPartSequence with >`
- `split.go:146 Writer.closeCurrent: not (s.syncOnClose)`
- `split.go:56 Writer.SetSyncOnClose: without s.syncOnClose = enabled (no test gets there)`

</details>

<details><summary>internal/format/manifest: 10</summary>

- `manifest.go:136 NewBuilder: not (h.Exclude == nil)`
- `manifest.go:184 Builder.Encode: return nil for the error err (no test gets there)`
- `manifest.go:219 Decode: without sc.Buffer(make([]byte, 0, 64*1024), maxLineBytes)`
- `manifest.go:226 Decode: lineNo-- for lineNo++`
- `manifest.go:357 validateEntry: e.Size != 0 || e.Hash != "" with &&`
- `manifest.go:358 validateEntry: return nil for the error manifestErr("skipped file %q has content fields", e.Path) (no test gets there)`
- `manifest.go:368 validateEntry: return nil for the error manifestErr("file %q has a skip reason", e.Path) (no test gets there)`
- `manifest.go:411 isValidHash: c < '0' with <=`
- `manifest.go:411 isValidHash: c < 'a' || c > 'f' with &&`
- `manifest.go:411 isValidHash: c > '9' with >=`

</details>

<details><summary>internal/format/naming: 6</summary>

- `naming.go:153 parsePartFileName: seq < 1 with <=`
- `naming.go:159 parsePartFileName: diff < 1 with <=`
- `naming.go:186 LegacyLogFileName: not (m == nil) (no test gets there)`
- `naming.go:226 ValidateBackupEntryName: name == "." || name == ".." with &&`
- `naming.go:238 ValidateBackupEntryName: i >= 0 with >`
- `naming.go:57 NewBackupID: return nil for the error problem.Errorf("Internal error: no random backup ID: %w.", err) (no test gets there)`

</details>

<details><summary>internal/format/setwriter: 27</summary>

- `write.go:103 Write: return nil for the error err (no test gets there)`
- `write.go:106 Write: without h.DiffNumber = p.Entry.DiffNumber (no test gets there)`
- `write.go:107 Write: without h.BaseDate = p.Base.Header.Date (no test gets there)`
- `write.go:108 Write: without h.BaseManifestSHA256 = p.Base.ManifestSHA256 (no test gets there)`
- `write.go:114 Write: without sw.SetSyncOnClose(p.SyncParts)`
- `write.go:151 Write: not (p.Counters.In != nil)`
- `write.go:152 Write: without dataIn = &fsx.CountingReader{R: pr, Total: p.Counters.In} (no test gets there)`
- `write.go:155 Write: not (p.Counters.Out != nil)`
- `write.go:156 Write: without out = &fsx.CountingWriter{W: bw, Total: p.Counters.Out, Calls: p.Co... (no test gets there)`
- `write.go:162 Write: without tarErr = <-tarErrCh`
- `write.go:165 Write: return nil for the error tarErr (no test gets there)`
- `write.go:171 Write: without tarErr = <-tarErrCh`
- `write.go:178 Write: errors.Is(tarErr, errWriteStopped) && writeErr != nil with ||`
- `write.go:186 Write: without removeAll(tempParts) (no test gets there)`
- `write.go:187 Write: return nil for the error fmt.Errorf("Internal error: wrote %d part(s), trailer expects %d.",... (no test gets there)`
- `write.go:192 Write: return nil for the error err (no test gets there)`
- `write.go:205 FinalizeParts: return nil for the error problem.Errorf("Internal error: the part %s has no temporary name."... (no test gets there)`
- `write.go:211 FinalizeParts: return nil for the error problem.Errorf("The finished backup file can't get its name %s: %w.... (no test gets there)`
- `write.go:213 FinalizeParts: without final[i] = dst`
- `write.go:92 Write: without setType = manifest.SetTypeDiff`
- `write.go:93 Write: without baseManifest = p.Base.Manifest`
- `write.go:94 Write: not (p.Base.Header.ChainID != string(p.Entry.ChainID))`
- `write.go:94 Write: not (p.Base.Header.DirectoryName != p.Entry.DirectoryName) (no test gets there)`
- `write.go:94 Write: not (p.Entry.DiffNumber < 1)`
- `write.go:94 Write: p.Entry.DiffNumber < 1 with <=`
- `write.go:94 Write: p.Entry.DiffNumber < 1 || p.Base.Header.ChainID != string(p.Entry.C... with &&`
- `write.go:94 Write: p.Entry.DiffNumber < 1 || p.Base.Header.ChainID != string(p.Entry.C... with &&`

</details>

<details><summary>internal/security/cryptox: 8</summary>

- `crypto.go:136 ValidateArgon2Params: memoryKB > MaxArgonMemoryKB with >=`
- `crypto.go:138 ValidateArgon2Params: threads > MaxArgonThreads with >=`
- `crypto.go:148 RandomBytes: return nil for the error problem.Errorf("Internal error: no random bytes: %w.", err) (no test gets there)`
- `crypto.go:212 DeriveSubkey: return nil for the error problem.Errorf("Internal error: no section key: %w.", err) (no test gets there)`
- `crypto.go:223 newGCM: return nil for the error problem.Errorf("Internal error: no AES cipher: %w.", err) (no test gets there)`
- `crypto.go:227 newGCM: return nil for the error problem.Errorf("Internal error: no GCM cipher: %w.", err) (no test gets there)`
- `crypto.go:304 DecryptStream: return nil for the error problem.Errorf("The backup data can't be read: %w.", err).WithRemed... (no test gets there)`
- `crypto.go:321 DecryptStream: return nil for the error problem.Errorf("The backup data is damaged: a block has the invalid... (no test gets there)`

</details>

<details><summary>internal/security/recovery: 7</summary>

- `recovery.go:103 Parse: 'a' <= r with <`
- `recovery.go:114 Parse: r >= utf8.RuneSelf with >`
- `recovery.go:118 Parse: len(all) < cap(all) with <=`
- `recovery.go:67 Generate: return nil for the error err (no test gets there)`
- `recovery.go:82 fromRandom: bits >= 5 with >`
- `recovery.go:82 fromRandom: len(data) < recoveryDataChars with <=`
- `recovery.go:97 Parse: without cryptox.ZeroBytes(all[:cap(all)])`

</details>

<details><summary>internal/workflow/backup: 14</summary>

- `keys.go:148 enrollKeySet: without cryptox.ZeroBytes(s.shown)`
- `keys.go:178 enrollKeySet: without code.Zero()`
- `keys.go:217 enrollKeySet: without cryptox.ZeroBytes(check)`
- `keys.go:309 createRecoveryCode: return nil for the error err (no test gets there)`
- `keys.go:64 proveKeySet: return nil for the error problem.Errorf("The keys of the backup %s can't be checked: %w.", s... (no test gets there)`
- `preflight.go:80 proposal.report: not (p.free.Err != nil)`
- `preflight.go:96 proposal.report: n > 0 with >=`
- `retention.go:93 applyRetentionPolicy: without logDeleted(deletedLogs)`
- `set.go:28 loadBase: return nil for the error err (no test gets there)`
- `set.go:59 operation.backupDirectory: not (base != nil)`
- `set.go:82 operation.backupDirectory: not (stale) (no test gets there)`
- `space.go:89 validateBackupPartCount: parts > naming.MaxPartSequence with >=`
- `workflow.go:337 operation.run: without result = logging.ResultWarnings`
- `workflow.go:92 Run: without job.ReportPhase(u, interact.PhaseUnlocking)`

</details>

<details><summary>internal/workflow/job: 17</summary>

- `lock.go:46 Lock: err == nil || !errors.As(err, &busy) with &&`
- `preflight.go:26 ValidatePreflightItems: return nil for the error problem.New(one).WithRemedy(remedy) (no test gets there)`
- `progress.go:108 streamProgress.untilDone: without stallWarned = true (no test gets there)`
- `progress.go:197 stamped.Progress: all > 0 with >=`
- `progress.go:56 streamProgress.logLine: calls > 0 with >=`
- `progress.go:91 streamProgress.untilDone: currentIn != lastIn || currentOut != lastOut with && (no test gets there)`
- `progress.go:91 streamProgress.untilDone: currentIn != lastIn || currentOut != lastOut || currentCalls != las... with && (no test gets there)`
- `progress.go:91 streamProgress.untilDone: not (currentCalls != lastCalls) (no test gets there)`
- `progress.go:92 streamProgress.untilDone: not (changed) (no test gets there)`
- `progress.go:94 streamProgress.untilDone: without lastIn = currentIn (no test gets there)`
- `progress.go:95 streamProgress.untilDone: without lastOut = currentOut (no test gets there)`
- `progress.go:97 streamProgress.untilDone: without stalledSince = time.Time{} (no test gets there)`
- `progress.go:98 streamProgress.untilDone: without stallWarned = false (no test gets there)`
- `restorepoints.go:158 OpenRestorePoint: without set.Close()`
- `restorepoints.go:161 OpenRestorePoint: without parts += len(baseSet.Paths)`
- `restorepoints.go:167 OpenRestorePoint: without set.Close()`
- `start.go:59 OpenSelection: s.Warnings-- for s.Warnings++ (no test gets there)`

</details>

<details><summary>internal/workflow/plan: 12</summary>

- `folders.go:94 planFolder: info.Entry.DiffNumber > maxNumber with >=`
- `folders.go:97 planFolder: newestDiff == nil && info.Complete() with ||`
- `retention.go:156 retentionCandidates: not (ordered[i].id > ordered[j].id) (no test gets there)`
- `retention.go:162 retentionCandidates: retentionKeep > 0 with >=`
- `retention.go:230 newestPartModTime: not (err == nil) (no test gets there)`
- `sources.go:109 noteOverlaps: j == i || outer.Err != nil with &&`
- `sources.go:109 noteOverlaps: j == i || outer.Err != nil || outer.Skip || s.normalizedPath == out... with &&`
- `sources.go:140 groupSourcesByBasename: source.Err != nil || source.Skip with &&`
- `sources.go:184 fillMissingBackupNames: not (sources[i].Err != nil)`
- `sources.go:242 sanitizeAliasPart: without b.Grow(len(trimmed))`
- `sources.go:246 sanitizeAliasPart: r <= '9' with <`
- `sources.go:92 noteOverlaps: s.Err != nil || s.Skip with &&`

</details>

<details><summary>internal/workflow/restore: 16</summary>

- `preflight.go:114 restorePreflightReport: estimatedRestoreBytes > 0 with >=`
- `preflight.go:114 restorePreflightReport: not (estimatedRestoreBytes > 0)`
- `preflight.go:117 restorePreflightReport: not (free.Err != nil)`
- `preflight.go:118 restorePreflightReport: without summary = append(summary, interact.Field("Free space", problem.Form... (no test gets there)`
- `preflight.go:120 restorePreflightReport: without summary = append(summary, interact.Field("Free space", fsx.FormatBy...`
- `preflight.go:129 displayRestoreOutputDir: not (err != nil)`
- `preflight.go:130 displayRestoreOutputDir: without absoluteOutputDir = filepath.Clean(outputDir) (no test gets there)`
- `preflight.go:210 destinationIssues: without rounding = "2 seconds"`
- `preflight.go:48 buildRestorePreflight: without item.OutputDirErr, item.OutputDirCode = nameErr, interact.CodeResto... (no test gets there)`
- `preflight.go:94 restorePreflightReport: without rows = append(rows, interact.Item(interact.StatusOK, destDisplay))`
- `run.go:101 operation.run: without job.LogStart(o.log, "Restore", o.selected)`
- `run.go:153 operation.restoreEntry: return nil for the error err (no test gets there)`
- `run.go:176 operation.restoreEntry: return nil for the error problem.Errorf("The folder %s can't be created: %w.", problem.Path(... (no test gets there)`
- `run.go:185 operation.restoreEntry: not (errors.Is(err, os.ErrExist))`
- `run.go:203 operation.restoreEntry: without stopReport()`
- `run.go:67 Run: return nil for the error err (no test gets there)`

</details>

<details><summary>internal/workflow/restorepoint: 14</summary>

- `decrypt_pipeline.go:22 recordingWriter.Write: not (err != nil)`
- `decrypt_pipeline.go:23 recordingWriter.Write: without r.failed.Store(true)`
- `decrypt_pipeline.go:38 reading.decrypt: not (rd.verifyOnly)`
- `decrypt_pipeline.go:39 reading.decrypt: without verb = "verified"`
- `decrypt_pipeline.go:61 reading.decrypt: consumeErr != nil && (decErr == nil || rw.failed.Load()) with ||`
- `restorepoint.go:102 read: return nil for the error err (no test gets there)`
- `restorepoint.go:107 read: without err = rd.decrypt(ctx, base, baseKeys, func(tarStream io.Reader) err...`
- `restorepoint.go:125 read: return nil for the error err (no test gets there)`
- `restorepoint.go:154 VerifyOwnData: return nil for the error err (no test gets there)`
- `restorepoint.go:162 VerifyOwnData: without r.ExpectOwnContentOnly()`
- `restorepoint.go:64 read: return nil for the error err (no test gets there)`
- `restorepoint.go:78 read: return nil for the error err (no test gets there)`
- `restorepoint.go:84 read: return nil for the error problem.Errorf("The full backup of %s can't be used: %w.", base.Hea... (no test gets there)`
- `restorepoint.go:90 read: return nil for the error err (no test gets there)`

</details>

<details><summary>internal/workflow/unlock: 17</summary>

- `memory.go:53 Memory.Ensure: need+processMemory > mem.Commit with >=`
- `unlock.go:103 KeySet: not (yubiSecret != nil)`
- `unlock.go:104 KeySet: attempt < maxPasswordAttempts with <=`
- `unlock.go:104 KeySet: not (attempt < maxPasswordAttempts)`
- `unlock.go:109 KeySet: return nil for the error problem.New("Too many failed attempts to unlock the backup.") (no test gets there)`
- `unlock.go:134 unlockWithRecoveryCode: return nil for the error err (no test gets there)`
- `unlock.go:137 unlockWithRecoveryCode: without cryptox.ZeroBytes(input)`
- `unlock.go:139 unlockWithRecoveryCode: without code.Zero()`
- `unlock.go:144 unlockWithRecoveryCode: without code.Zero()`
- `unlock.go:146 unlockWithRecoveryCode: without cryptox.ZeroBytes(secret)`
- `unlock.go:154 unlockWithRecoveryCode: without err = fmt.Errorf("Wrong recovery code.") (no test gets there)`
- `unlock.go:157 unlockWithRecoveryCode: attempt < maxPasswordAttempts with <=`
- `unlock.go:157 unlockWithRecoveryCode: not (attempt < maxPasswordAttempts)`
- `unlock.go:44 KeySet: return nil for the error err (no test gets there)`
- `unlock.go:75 KeySet: return nil for the error err (no test gets there)`
- `unlock.go:93 KeySet: without cryptox.ZeroBytes(secret)`
- `unlock.go:95 KeySet: not (yubiSecret != nil)`

</details>

<details><summary>internal/workflow/verify: 11</summary>

- `workflow.go:114 verifyPreflightReport: totalBytes > 0 with >=`
- `workflow.go:146 operation.verifyAll: without skipped += missing`
- `workflow.go:168 operation.verifyEntry: without stopReport()`
- `workflow.go:48 Run: without sel.AddLockIssue(&details)`
- `workflow.go:49 Run: without u.ShowVerifyPlan(verifyPlan(preflight, keys, details))`
- `workflow.go:78 operation.run: without job.LogStart(o.log, "Verification", o.selected)`
- `workflow.go:89 operation.run: not (skipped > 0)`
- `workflow.go:89 operation.run: skipped > 0 with >=`
- `workflow.go:90 operation.run: warningCount-- for warningCount++ (no test gets there)`
- `workflow.go:94 operation.run: not (job.CloseLog(u, o.log))`
- `workflow.go:95 operation.run: warningCount-- for warningCount++ (no test gets there)`

</details>
