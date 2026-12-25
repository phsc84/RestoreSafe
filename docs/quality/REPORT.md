# restoresafe: quality report

Written by `go tool quality` from the files beside it; do not edit it. [SPEC-quality.md](../SPEC-quality.md) says what the measures and levels mean.

**Level 3 (Proven).** The goal is level 3. Measured 2026-12-25 at `843d235`.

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
| 2 | Functions with a complexity over 20 | 0 without a reason | 0, and 1 with a reason | met |
| 2 | Functions over 100 lines | 0 without a reason | 0, and 1 with a reason | met |
| 2 | Files over 500 lines | 0 without a reason | 0, and 1 with a reason | met |
| 2 | Test coverage of the program | 75 % | 87.3 % | met |
| 2 | Critical packages with 90 % coverage | all | 18 of 18 | met |
| 3 | Deliberate bugs that the tests of the critical packages notice | 80 % | 82.7 % | met |
| 3 | Failures with a test, for each operation that changes files | all | 20 of 20 | met |
| 3 | Serious defects in the last full review | 0 | 0 (2026-12-25) | met |
| 4 | Full reviews in a row without a serious defect | 2 | 1 | **open** |
| 4 | Manual checklist passed | yes | no | **open** |
| 4 | Days of real use without a serious defect | 90 | 76 | **open** |

## Critical packages

Only a package's own tests count. A mutant is a deliberate bug.

| Package | Coverage | Mutants noticed | Tried |
|---|---|---|---|
| `internal/fsx` | 94.9 % | 81 % | 150 of 206 |
| `internal/security/cryptox` | 94.3 % | 90 % | 107 of 107 |
| `internal/security/recovery` | 98.5 % | 88 % | 57 of 57 |
| `internal/security/password` | 100.0 % | 100 % | 81 of 81 |
| `internal/format/archive` | 93.6 % | 83 % | 150 of 561 |
| `internal/format/catalog` | 94.1 % | 78 % | 105 of 105 |
| `internal/format/container` | 96.3 % | 85 % | 150 of 361 |
| `internal/format/manifest` | 93.1 % | 87 % | 150 of 210 |
| `internal/format/naming` | 92.6 % | 82 % | 34 of 34 |
| `internal/format/setwriter` | 95.7 % | 85 % | 61 of 61 |
| `internal/workflow/backup` | 96.6 % | 81 % | 150 of 476 |
| `internal/workflow/deletion` | 92.4 % | 75 % | 36 of 36 |
| `internal/workflow/job` | 92.3 % | 80 % | 150 of 178 |
| `internal/workflow/plan` | 95.6 % | 82 % | 150 of 233 |
| `internal/workflow/restore` | 96.0 % | 79 % | 140 of 140 |
| `internal/workflow/restorepoint` | 91.5 % | 78 % | 76 of 76 |
| `internal/workflow/unlock` | 91.5 % | 71 % | 95 of 95 |
| `internal/workflow/verify` | 98.7 % | 82 % | 39 of 39 |

## Above a size limit, without a reason

Measured: 189 files, 1392 functions.

None.

## Failure tests

| Operation | crash | disk full | drive missing | cancel |
|---|---|---|---|---|
| Create a backup | `internal/workflow/backup TestRemoveLeftoverTempPartsDeletesOnlyTempParts` | `internal/format/archive TestBuildTarStopsWhenTheOutputFails` | `internal/format/archive TestBuildTarStopsWhenTheSourceDriveIsGone` | `internal/e2e TestCancelAtEachPhase` |
| Restore a backup | `internal/workflow/restore TestRunRefusesTheIncompleteFolderOfAnEarlierRestore` | `internal/format/archive TestRestoreStopsWhenTheDestinationIsFull` | `internal/e2e TestDriveGoneDuringRestore` | `internal/e2e TestCancelAtEachPhase` |
| Delete backups | `internal/workflow/deletion TestDeletionGoesOnAfterACrash` | n/a: deleting writes nothing | `internal/workflow/deletion TestRunFailsWhenTheDriveIsGone` | `internal/workflow/deletion TestRunCancelsBetweenTwoSets` |
| Remove old backups (retention) | `internal/workflow/backup TestRetentionFinishesAfterACrash` | n/a: deleting writes nothing | `internal/workflow/backup TestRetentionFailsWhenTheDriveIsGone` | `internal/e2e TestCancelAtEachPhase` |
| Save config.yaml | `internal/config TestSaveTextSurvivesACrash` | `internal/config TestSaveTextOnAFullDisk` | `internal/config TestSaveTextWhenTheDriveIsGone` | n/a: one small file, written in a moment |

## Full reviews

| Date | Review | Serious defects | Items |
|---|---|---|---|
| 2026-12-22 | Review after 2.3.0 (plan 2.4.0, part A) | 4 | SF-22, SF-23, SF-27, SF-29 |
| 2026-12-24 | Full review of the critical packages (RF-205) | 2 | SF-35, SF-36 |
| 2026-12-24 | Second full review of the critical packages (RF-206) | 2 | SF-40, SF-42 |
| 2026-12-24 | Third full review of the critical packages (RF-207) | 2 | SF-43, SF-45 |
| 2026-12-24 | Fourth full review of the critical packages (RF-208) | 3 | SF-49, SF-50, SF-51 |
| 2026-12-24 | Fifth full review of the critical packages (RF-209) | 2 | SF-53, SF-55 |
| 2026-12-24 | Sixth full review of the critical packages (RF-210) | 1 | SF-58 |
| 2026-12-24 | Seventh full review of the critical packages (RF-211) | 2 | SF-62, SF-63 |
| 2026-12-25 | Eighth full review of the critical packages (RF-212) | 0 |  |

## Mutants no test noticed

After each of these changes all tests of the package still passed. Some change nothing that matters; the others show what a test is missing.

<details><summary>internal/format/archive: 25</summary>

- `build.go:194 tarBuilder.visit: return nil for the error skipDirOrNil(d)`
- `build.go:205 tarBuilder.visit: return nil for the error skipDirOrNil(d)`
- `build.go:230 tarBuilder.visit: return nil for the error skipDirOrNil(d) (no test gets there)`
- `build.go:279 tarBuilder.deleted: return nil for the error err`
- `build.go:332 tarBuilder.unstatable: without b.mb.Add(manifest.Entry{Path: rel, Type: manifest.TypeSkipped, Reas...`
- `build.go:439 fromBase: without e.Origin = manifest.OriginFull`
- `build.go:442 fromBase: without e.Void = void`
- `copyfile.go:145 tarBuilder.checkCopied: return nil for the error ctxErr (no test gets there)`
- `copyfile.go:163 checkUnchangedWhileCopied: return nil for the error err (no test gets there)`
- `copyfile.go:169 checkUnchangedWhileCopied: fi.Size() != size || after.ModTime != before.ModTime || after.Chang... with &&`
- `copyfile.go:84 tarBuilder.writeFile: return nil for the error problem.Errorf("%s can't be written to the backup: %w.", problem.Pa...`
- `copyfile.go:94 tarBuilder.writeFile: not (src.err != nil)`
- `decide.go:62 DecideFromBase: err != nil || action == ActionSkip with &&`
- `measure.go:71 MeasureSource: err != nil || kind == kindDir with &&`
- `measure.go:79 MeasureSource: without m.OnlineBytes += info.Size() (no test gets there)`
- `measure.go:83 MeasureSource: newestTime(info) >= sinceNano with >`
- `restore.go:117 Restorer.CreateDirectories: return nil for the error err (no test gets there)`
- `restore.go:247 Restorer.extractFile: return nil for the error err (no test gets there)`
- `restore.go:253 Restorer.extractFile: return nil for the error err (no test gets there)`
- `restore.go:283 Restorer.extractFile: without err = problem.Errorf("%s can't be written: %w.", problem.Path(p), c... (no test gets there)`
- `restore.go:291 Restorer.extractFile: return nil for the error problem.Errorf("%w. The incomplete file can't be deleted either: %w... (no test gets there)`
- `restore.go:362 Restorer.Finish: strings.Count(dirs[i].Path, "/") > strings.Count(dirs[j].Path, "/") with >=`
- `restore.go:83 Restorer.targetPath: return nil for the error problem.Errorf("The backup holds a path that leads out of the resto... (no test gets there)`
- `walk.go:176 walk: err == filepath.SkipDir || err == filepath.SkipAll with &&`
- `winfile.go:149 setHandleTimes: return nil for the error problem.Errorf("The times of %s can't be set: %w.", problem.Path(pa... (no test gets there)`

</details>

<details><summary>internal/format/catalog: 23</summary>

- `inventory.go:102 OpenSet: return nil for the error err (no test gets there)`
- `inventory.go:139 inspectParts: without info.Trailer = set.Trailer`
- `inventory.go:148 Inventory: return nil for the error err (no test gets there)`
- `inventory.go:161 sortNewestFirst: not (!ti.Equal(tj))`
- `inventory.go:164 sortNewestFirst: not (infos[i].Entry.Date != infos[j].Entry.Date)`
- `inventory.go:165 sortNewestFirst: infos[i].Entry.Date > infos[j].Entry.Date with >=`
- `inventory.go:165 sortNewestFirst: not (infos[i].Entry.Date > infos[j].Entry.Date)`
- `inventory.go:167 sortNewestFirst: infos[i].Entry.String() < infos[j].Entry.String() with <= (no test gets there)`
- `inventory.go:167 sortNewestFirst: not (infos[i].Entry.String() < infos[j].Entry.String()) (no test gets there)`
- `inventory.go:228 checkContinuity: return nil for the error problem.New("The files of the backup are missing.").WithRemedy("Put... (no test gets there)`
- `inventory.go:263 missingPartsErr: not (len(parts) == 1)`
- `inventory.go:264 missingPartsErr: without remedy = "Put the missing .enc file back, or create a new backup."`
- `inventory.go:324 checkNameMatchesHeader: h.DirectoryName != entry.DirectoryName || h.ChainID != string(entry... with &&`
- `inventory.go:324 checkNameMatchesHeader: h.DirectoryName != entry.DirectoryName || h.ChainID != string(entry... with &&`
- `inventory.go:342 ListTempParts: return nil for the error err (no test gets there)`
- `inventory.go:360 ListLegacyFiles: return nil for the error err (no test gets there)`
- `inventory.go:53 listParts: parts[i].seq < parts[j].seq with <=`
- `inventory.go:53 listParts: without sort.Slice(parts, func(i, j int) bool { return parts[i].seq < parts...`
- `inventory.go:75 SetInfo.Complete: s.Err == nil && s.Header != nil with ||`
- `selection.go:39 BackupRunSummaries: without sort.Slice(run.Entries, func(i, j int) bool { return run.Entries[i]...`
- `selection.go:40 BackupRunSummaries: run.Entries[i].DirectoryName < run.Entries[j].DirectoryName with <=`
- `selection.go:48 BackupRunSummaries: not (string(runs[i].RunID) > string(runs[j].RunID)) (no test gets there)`
- `selection.go:48 BackupRunSummaries: string(runs[i].RunID) > string(runs[j].RunID) with >= (no test gets there)`

</details>

<details><summary>internal/format/container: 22</summary>

- `header.go:115 Header.Validate: h.DiffNumber > 999 with >=`
- `header.go:164 Header.Encode: len(body) > maxHeaderJSON with >=`
- `header.go:165 Header.Encode: return nil for the error problem.Errorf("Internal error: the backup's header is too large (%... (no test gets there)`
- `header.go:170 Header.Encode: without buf[7] = 0`
- `header.go:201 ReadHeader: length > maxHeaderJSON with >=`
- `keyset.go:154 KeySet.WeakMemory: m < weakest with <=`
- `keyset.go:203 slotAAD: without aad = append(aad, keySetID...)`
- `keyset.go:302 SectionKeys.Zero: without cryptox.ZeroBytes(k.Manifest)`
- `parts.go:58 partsReader.ReadAt: return nil for the error problem.Errorf("The backup file %s can't be read: %w.", problem.Pat... (no test gets there)`
- `parts.go:69 partsReader.file: not (r.open != nil)`
- `parts.go:74 partsReader.file: without r.open = nil`
- `set.go:103 encryptManifest: without pr.CloseWithError(errManifestStopped)`
- `set.go:104 encryptManifest: err != nil && !errors.Is(err, errManifestStopped) with ||`
- `set.go:104 encryptManifest: not (err != nil)`
- `set.go:107 encryptManifest: return nil for the error encErr`
- `set.go:202 Set.ReadManifest: without pr.CloseWithError(errManifestStopped)`
- `set.go:237 firstChunkOnly.Write: return nil for the error errManifestStopped`
- `split.go:144 Writer.closeCurrent: not (s.syncOnClose)`
- `split.go:75 Writer.Write: n > remaining with >=`
- `split.go:90 Writer.Write: return nil for the error err (no test gets there)`
- `trailer.go:59 DecodeTrailer: return nil for the error incompleteErr("its end is damaged (reserved field)") (no test gets there)`
- `trailer.go:77 Trailer.check: t.ManifestLength < minSectionLen with <=`

</details>

<details><summary>internal/format/manifest: 19</summary>

- `manifest.go:185 Builder.Encode: return nil for the error err (no test gets there)`
- `manifest.go:231 Decode: lineNo-- for lineNo++`
- `manifest.go:244 Decode: return nil for the error manifestErr("invalid footer line: %v", err) (no test gets there)`
- `manifest.go:277 decodeStrict: return nil for the error fmt.Errorf("trailing data") (no test gets there)`
- `manifest.go:305 Manifest.Validate: return nil for the error manifestErr("invalid differential number %d", h.DiffNumber) (no test gets there)`
- `manifest.go:324 Manifest.Validate: not (other == e.Path)`
- `manifest.go:353 validateEntry: e.Size != 0 || e.Hash != "" || e.Origin != "" || e.Offset != nil with &&`
- `manifest.go:353 validateEntry: e.Size != 0 || e.Hash != "" || e.Origin != "" || e.Offset != nil ||... with &&`
- `manifest.go:383 validateFile: return nil for the error manifestErr("file %q has a skip reason", e.Path) (no test gets there)`
- `manifest.go:416 validateOrigin: e.Offset == nil || e.Void || e.Stale with &&`
- `manifest.go:429 isValidHash: not (i < len(h))`
- `manifest.go:431 isValidHash: c < '0' || c > '9' with &&`
- `manifest.go:431 isValidHash: c < 'a' || c > 'f' with &&`
- `manifest.go:431 isValidHash: c > '9' with >=`
- `manifest.go:431 isValidHash: c > 'f' with >=`
- `manifest.go:431 isValidHash: not (c < '0')`
- `manifest.go:431 isValidHash: not (c > '9')`
- `path.go:46 CheckWindowsName: return nil for the error fmt.Errorf("%q is a name Windows reserves", p) (no test gets there)`
- `path.go:62 isDeviceName: !ok || port != "" with &&`

</details>

<details><summary>internal/format/naming: 6</summary>

- `naming.go:153 parsePartFileName: seq < 1 with <=`
- `naming.go:159 parsePartFileName: diff < 1 with <=`
- `naming.go:186 LegacyLogFileName: not (m == nil) (no test gets there)`
- `naming.go:226 ValidateBackupEntryName: name == "." || name == ".." with &&`
- `naming.go:238 ValidateBackupEntryName: i >= 0 with >`
- `naming.go:57 NewBackupID: return nil for the error problem.Errorf("Internal error: no random backup ID: %w.", err) (no test gets there)`

</details>

<details><summary>internal/format/setwriter: 9</summary>

- `write.go:125 Write: without tarErr = <-tarErrCh`
- `write.go:128 Write: return nil for the error tarErr (no test gets there)`
- `write.go:134 Write: without tarErr = <-tarErrCh`
- `write.go:141 Write: errors.Is(tarErr, errWriteStopped) && writeErr != nil with ||`
- `write.go:149 Write: without removeAll(tempParts) (no test gets there)`
- `write.go:150 Write: return nil for the error fmt.Errorf("Internal error: wrote %d part(s), trailer expects %d.",... (no test gets there)`
- `write.go:176 newHeader: p.Entry.DiffNumber < 1 || p.Base.Header.ChainID != string(p.Entry.C... with &&`
- `write.go:184 newHeader: return nil for the error err (no test gets there)`
- `write.go:199 newPartWriter: without sw.SetSyncOnClose(p.SyncParts)`

</details>

<details><summary>internal/fsx: 29</summary>

- `append.go:44 AppendFile: without windows.UnlockFileEx(h, 0, 1, 0, ol)`
- `append.go:47 AppendFile: without err = cerr`
- `append.go:49 AppendFile: return nil for the error err`
- `counting.go:32 CountingReader.Read: n > 0 && c.Total != nil with ||`
- `counting.go:35 CountingReader.Read: return nil for the error err`
- `counting.go:46 CountingWriter.Write: return nil for the error err`
- `disk.go:22 QueryDiskSpace: return nil for the error problem.Errorf("The free space of %s can't be read: %w.", problem.P... (no test gets there)`
- `file_system.go:25 ValidateSourceDirectory: return nil for the error problem.New("The folder can't be read: " + problem.Reason(err) + ".... (no test gets there)`
- `finalpath.go:48 ResolvePath: err != nil || int(n) >= len(buf) with &&`
- `finalpath.go:48 ResolvePath: int(n) >= len(buf) with >`
- `flush.go:111 flushWhenFree: without time.Sleep(wait)`
- `flush.go:31 NewFlusher: without dir = FinalPath(dir)`
- `flush.go:41 newFlusher: name == "NTFS" || name == "ReFS" with &&`
- `flush.go:46 Flusher.File: not (fl.together)`
- `flush.go:74 Flusher.Finish: return nil for the error fail(err) (no test gets there)`
- `format.go:26 FormatBytesBinary: exp >= len(labels) with >`
- `lock.go:122 AcquireReadLock: not (err != nil)`
- `lock.go:176 readHolder: json.Unmarshal(line, &h) != nil || h.Computer == "" with &&`
- `lock.go:225 clockTime: y == now.Year() && m == now.Month() with ||`
- `lock.go:242 BackupLock.Release: without windows.UnlockFileEx(windows.Handle(l.file.Fd()), 0, 1, 0, new(wind...`
- `lock.go:244 BackupLock.Release: without l.file = nil`
- `memory.go:45 QueryMemory: return nil for the error err (no test gets there)`
- `memory.go:48 QueryMemory: not (r == 0)`
- `memory.go:49 QueryMemory: without installedKB = 0 (no test gets there)`
- `memory.go:71 ProbeCommit: without windows.VirtualFree(addr, 0, windows.MEM_RELEASE)`
- `path.go:26 NormalizePathKey: without cleaned = strings.ReplaceAll(cleaned, "/", '\')`
- `process.go:32 creationTime: return nil for the error err (no test gets there)`
- `process.go:84 otherRestoreSafeRunning: not (err == nil)`
- `rename.go:40 renameWhenFree: without time.Sleep(wait)`

</details>

<details><summary>internal/security/cryptox: 11</summary>

- `crypto.go:134 ValidateArgon2Params: time > MaxArgonTime with >=`
- `crypto.go:136 ValidateArgon2Params: memoryKB > MaxArgonMemoryKB with >=`
- `crypto.go:138 ValidateArgon2Params: threads > MaxArgonThreads with >=`
- `crypto.go:148 RandomBytes: return nil for the error problem.Errorf("Internal error: no random bytes: %w.", err) (no test gets there)`
- `crypto.go:212 DeriveSubkey: return nil for the error problem.Errorf("Internal error: no section key: %w.", err) (no test gets there)`
- `crypto.go:223 newGCM: return nil for the error problem.Errorf("Internal error: no AES cipher: %w.", err) (no test gets there)`
- `crypto.go:227 newGCM: return nil for the error problem.Errorf("Internal error: no GCM cipher: %w.", err) (no test gets there)`
- `crypto.go:293 DecryptStream: return nil for the error problem.Errorf("The backup data can't be read: %w.", err).WithRemed... (no test gets there)`
- `crypto.go:304 DecryptStream: return nil for the error problem.Errorf("The backup data can't be read: %w.", err).WithRemed... (no test gets there)`
- `crypto.go:321 DecryptStream: return nil for the error problem.Errorf("The backup data is damaged: a block has the invalid... (no test gets there)`
- `crypto.go:324 DecryptStream: len(plaintext) > 0 with >=`

</details>

<details><summary>internal/security/recovery: 7</summary>

- `recovery.go:103 Parse: r <= 'z' with <`
- `recovery.go:114 Parse: r >= utf8.RuneSelf with >`
- `recovery.go:118 Parse: len(all) < cap(all) with <=`
- `recovery.go:67 Generate: return nil for the error err (no test gets there)`
- `recovery.go:82 fromRandom: bits >= 5 with >`
- `recovery.go:82 fromRandom: len(data) < recoveryDataChars with <=`
- `recovery.go:97 Parse: without cryptox.ZeroBytes(all[:cap(all)])`

</details>

<details><summary>internal/workflow/backup: 29</summary>

- `choose.go:80 choosePlan: mode != planNewKeys && current.Existing != nil with ||`
- `choose.go:89 choosePlan: return nil for the error blockErr (no test gets there)`
- `keys.go:145 enrollKeySet: without cryptox.ZeroBytes(s.secret)`
- `keys.go:146 enrollKeySet: without cryptox.ZeroBytes(s.shown)`
- `keys.go:173 enrollKeySet: return nil for the error err (no test gets there)`
- `keys.go:286 registerYubiKey: without cryptox.ZeroBytes(combined)`
- `output.go:15 operation.logPartSummary: calls > 0 with >=`
- `preflight.go:271 proposal.plan: folder != nil && !src.Skip with ||`
- `preflight.go:41 proposal.report: without maxPartCount = max(maxPartCount, estimatePartCount(size.full, size....`
- `preflight.go:63 proposal.report: without reasonLabel = ""`
- `preflight.go:83 proposal.report: without settings = append(settings, interact.Field("Free space", fsx.Format...`
- `retention.go:130 retentionSummary: keepDifferentials > 0 with >=`
- `retention.go:148 deleteOrphanLogFiles: return nil for the error err (no test gets there)`
- `retention.go:154 deleteOrphanLogFiles: without active[string(info.Entry.ChainID)] = true`
- `retention.go:164 deleteOrphanLogFiles: not (errors.Is(err, os.ErrNotExist)) (no test gets there)`
- `retention.go:167 deleteOrphanLogFiles: return nil for the error err (no test gets there)`
- `retention.go:93 applyRetentionPolicy: without removed.Bytes += info.SizeBytes`
- `set.go:109 operation.backupDirectory: n > 0 with >=`
- `space.go:127 folderSize.toRead: not (isDiff)`
- `workflow.go:106 Run: return nil for the error err (no test gets there)`
- `workflow.go:128 newRunID: attempt < 100 with <=`
- `workflow.go:131 newRunID: return nil for the error err (no test gets there)`
- `workflow.go:220 operation.run: not (n == 1)`
- `workflow.go:275 operation.run: without step.set(index-1, stats.Read)`
- `workflow.go:280 operation.run: without setResult = logging.ResultWarnings`
- `workflow.go:302 operation.run: len(written) > 0 with >=`
- `workflow.go:337 operation.run: without result = logging.ResultWarnings`
- `workflow.go:59 Run: return nil for the error err (no test gets there)`
- `workflow.go:92 Run: without job.ReportPhase(u, interact.PhaseUnlocking)`

</details>

<details><summary>internal/workflow/deletion: 9</summary>

- `workflow.go:111 Run: not (job.CloseLog(u, log))`
- `workflow.go:112 Run: warnings-- for warnings++ (no test gets there)`
- `workflow.go:134 logFile: return nil for the error err (no test gets there)`
- `workflow.go:51 Run: return nil for the error err (no test gets there)`
- `workflow.go:63 Run: return nil for the error err (no test gets there)`
- `workflow.go:70 Run: warnings-- for warnings++ (no test gets there)`
- `workflow.go:81 Run: without total += s.SizeBytes`
- `workflow.go:85 Run: without done.Result = logging.ResultCancelled`
- `workflow.go:90 Run: without u.Progress(interact.Progress{Item: s.Entry.DirectoryName, Set: s.En...`

</details>

<details><summary>internal/workflow/job: 30</summary>

- `lock.go:46 Lock: err == nil || !errors.As(err, &busy) || !busy.Orphan() with &&`
- `lock.go:67 LockForReading: return nil for the error err`
- `parts.go:33 DeleteParts: return nil for the error err (no test gets there)`
- `preflight.go:26 ValidatePreflightItems: return nil for the error problem.New(one).WithRemedy(remedy) (no test gets there)`
- `progress.go:102 streamProgress.untilDone: not (stalledSince.IsZero()) (no test gets there)`
- `progress.go:103 streamProgress.untilDone: without stalledSince = time.Now() (no test gets there)`
- `progress.go:106 streamProgress.untilDone: !stallWarned && time.Since(stalledSince) >= stallWarnAfter with || (no test gets there)`
- `progress.go:106 streamProgress.untilDone: not (time.Since(stalledSince) >= stallWarnAfter) (no test gets there)`
- `progress.go:106 streamProgress.untilDone: time.Since(stalledSince) >= stallWarnAfter with > (no test gets there)`
- `progress.go:108 streamProgress.untilDone: without stallWarned = true (no test gets there)`
- `progress.go:140 TrackProgress: without report() (no test gets there)`
- `progress.go:197 stamped.Progress: all > 0 with >=`
- `progress.go:22 StartProgressTracking: without s.untilDone(progressDone)`
- `progress.go:56 streamProgress.logLine: calls > 0 with >=`
- `progress.go:91 streamProgress.untilDone: currentIn != lastIn || currentOut != lastOut || currentCalls != las... with && (no test gets there)`
- `progress.go:91 streamProgress.untilDone: not (currentCalls != lastCalls) (no test gets there)`
- `progress.go:91 streamProgress.untilDone: not (currentIn != lastIn) (no test gets there)`
- `progress.go:91 streamProgress.untilDone: not (currentOut != lastOut) (no test gets there)`
- `progress.go:92 streamProgress.untilDone: not (changed) (no test gets there)`
- `progress.go:93 streamProgress.untilDone: without s.logLine(false) (no test gets there)`
- `progress.go:94 streamProgress.untilDone: without lastIn = currentIn (no test gets there)`
- `progress.go:95 streamProgress.untilDone: without lastOut = currentOut (no test gets there)`
- `progress.go:96 streamProgress.untilDone: without lastCalls = currentCalls (no test gets there)`
- `progress.go:97 streamProgress.untilDone: without stalledSince = time.Time{} (no test gets there)`
- `restorepoints.go:161 OpenRestorePoint: without parts += len(baseSet.Paths)`
- `start.go:39 OpenSelection: return nil for the error err (no test gets there)`
- `start.go:43 OpenSelection: without lock.Release()`
- `start.go:59 OpenSelection: s.Warnings-- for s.Warnings++ (no test gets there)`
- `start.go:91 ConfirmAndUnlock: return nil for the error err (no test gets there)`
- `start.go:97 ConfirmAndUnlock: without ReportPhase(u, interact.PhaseUnlocking)`

</details>

<details><summary>internal/workflow/plan: 27</summary>

- `deletion.go:34 Deletion: without sets = sets[:0]`
- `folders.go:113 differentialsOf: info.Entry.DirectoryName != base.Entry.DirectoryName || info.Entry.... with &&`
- `folders.go:117 differentialsOf: newest == nil && info.Complete() with ||`
- `folders.go:29 Folder.Label: not (p.IsDiff()) (no test gets there)`
- `folders.go:42 Folders: src.Err != nil || src.Skip with &&`
- `retention.go:177 folderSets.ranked: not (ordered[i].id > ordered[j].id) (no test gets there)`
- `retention.go:187 retentionCandidates: len(kept) > retentionKeep with >=`
- `retention.go:187 retentionCandidates: retentionKeep > 0 with >=`
- `retention.go:208 retentionCandidates: !info.Entry.IsDiff() && ch != nil with ||`
- `retention.go:208 retentionCandidates: not (ch != nil)`
- `retention.go:212 retentionCandidates: without out = append(out, info)`
- `retention.go:243 surplusDifferentials: without sort.Slice(diffs, func(i, j int) bool { if diffs[i].Entry.DiffNumbe...`
- `retention.go:245 surplusDifferentials: diffs[i].Entry.DiffNumber > diffs[j].Entry.DiffNumber with >=`
- `retention.go:79 RetentionPreview: !ok || src.Skip with &&`
- `sources.go:129 noteOverlaps: s.Err != nil || s.Skip with &&`
- `sources.go:146 noteOverlaps: j == i || outer.Err != nil with &&`
- `sources.go:146 noteOverlaps: j == i || outer.Err != nil || outer.Skip with &&`
- `sources.go:146 noteOverlaps: j == i || outer.Err != nil || outer.Skip || s.normalizedPath == out... with &&`
- `sources.go:177 groupSourcesByBasename: source.Err != nil || source.Skip with &&`
- `sources.go:221 fillMissingBackupNames: not (sources[i].Err != nil)`
- `sources.go:224 fillMissingBackupNames: without nameByPath[sources[i].normalizedPath] = sources[i].BackupName`
- `sources.go:231 fillMissingBackupNames: not (sources[i].Skip)`
- `sources.go:249 sourceAliasFromFullPath: without withoutVolume = strings.TrimLeft(withoutVolume, "\\/")`
- `sources.go:279 sanitizeAliasPart: without b.Grow(len(trimmed))`
- `sources.go:283 sanitizeAliasPart: r <= '9' with <`
- `sources.go:283 sanitizeAliasPart: r <= 'Z' with <`
- `sources.go:283 sanitizeAliasPart: r >= '0' with >`

</details>

<details><summary>internal/workflow/restore: 29</summary>

- `plan.go:32 restorePlan: without sp.OutputCode = item.OutputDirCode`
- `plan.go:50 PlanDestination: return nil for the error err (no test gets there)`
- `preflight.go:121 restorePreflightReport: estimatedRestoreBytes > 0 with >=`
- `preflight.go:121 restorePreflightReport: not (estimatedRestoreBytes > 0)`
- `preflight.go:122 restorePreflightReport: without summary[0].Text = fsx.FormatBytesBinary(uint64(estimatedRestoreBytes))`
- `preflight.go:124 restorePreflightReport: not (free.Err != nil)`
- `preflight.go:125 restorePreflightReport: without summary = append(summary, interact.Field("Free space", problem.Form...`
- `preflight.go:127 restorePreflightReport: without summary = append(summary, interact.Field("Free space", fsx.FormatBy...`
- `preflight.go:129 restorePreflightReport: without summary = append(summary, interact.Field("Log level", strings.ToLow...`
- `preflight.go:136 displayRestoreOutputDir: not (err != nil)`
- `preflight.go:137 displayRestoreOutputDir: without absoluteOutputDir = filepath.Clean(outputDir) (no test gets there)`
- `preflight.go:239 destinationIssues: not (strings.EqualFold(fs, "FAT32"))`
- `preflight.go:240 destinationIssues: without rounding = "2 seconds"`
- `preflight.go:49 buildRestorePreflight: without item.OutputDirErr, item.OutputDirCode = nameErr, interact.CodeResto... (no test gets there)`
- `preflight.go:90 restorePreflightReport: without rows = append(rows, interact.Heading("Restore destination"))`
- `preflight.go:92 restorePreflightReport: without rows = append(rows, interact.Item(interact.StatusError, destDisplay))`
- `preflight.go:95 restorePreflightReport: without rows = append(rows, interact.Item(interact.StatusOK, destDisplay))`
- `run.go:101 operation.run: without job.LogStart(o.log, "Restore", o.selected)`
- `run.go:153 operation.restoreEntry: return nil for the error err (no test gets there)`
- `run.go:176 operation.restoreEntry: return nil for the error problem.Errorf("The folder %s can't be created: %w.", problem.Path(... (no test gets there)`
- `run.go:185 operation.restoreEntry: not (errors.Is(err, os.ErrExist))`
- `run.go:188 operation.restoreEntry: return nil for the error problem.Errorf("The folder %s can't be created: %w.", problem.Path(... (no test gets there)`
- `run.go:196 operation.restoreEntry: err == nil && o.fat32 with ||`
- `run.go:203 operation.restoreEntry: without stopReport()`
- `run.go:232 operation.restoreEntry: warnings > 0 with >=`
- `run.go:61 Run: without sel.AddLockIssue(&details)`
- `run.go:62 Run: without u.ShowRestorePlan(restorePlan(preflight, restorePath, free, keys, d...`
- `run.go:67 Run: return nil for the error err (no test gets there)`
- `run.go:77 Run: without op.fat32 = strings.EqualFold(destinationFileSystem(restorePath), "F...`

</details>

<details><summary>internal/workflow/restorepoint: 17</summary>

- `decrypt_pipeline.go:22 recordingWriter.Write: not (err != nil)`
- `decrypt_pipeline.go:23 recordingWriter.Write: without r.failed.Store(true)`
- `decrypt_pipeline.go:25 recordingWriter.Write: return nil for the error err`
- `decrypt_pipeline.go:38 reading.decrypt: not (rd.verifyOnly)`
- `decrypt_pipeline.go:39 reading.decrypt: without verb = "verified"`
- `decrypt_pipeline.go:61 reading.decrypt: consumeErr != nil && (decErr == nil || rw.failed.Load()) with ||`
- `restorepoint.go:102 read: return nil for the error err (no test gets there)`
- `restorepoint.go:107 read: without err = rd.decrypt(ctx, base, baseKeys, func(tarStream io.Reader) err...`
- `restorepoint.go:111 read: return nil for the error err (no test gets there)`
- `restorepoint.go:125 read: return nil for the error err (no test gets there)`
- `restorepoint.go:154 VerifyOwnData: return nil for the error err (no test gets there)`
- `restorepoint.go:162 VerifyOwnData: without r.ExpectOwnContentOnly()`
- `restorepoint.go:170 VerifyOwnData: return nil for the error err (no test gets there)`
- `restorepoint.go:64 read: return nil for the error err (no test gets there)`
- `restorepoint.go:78 read: return nil for the error err (no test gets there)`
- `restorepoint.go:84 read: return nil for the error problem.Errorf("The full backup of %s can't be used: %w.", base.Hea... (no test gets there)`
- `restorepoint.go:90 read: return nil for the error err (no test gets there)`

</details>

<details><summary>internal/workflow/unlock: 28</summary>

- `memory.go:49 Memory.Ensure: need+slowMargin > mem.Total with >=`
- `memory.go:53 Memory.Ensure: need+processMemory > mem.Commit with >=`
- `memory.go:55 Memory.Ensure: need > mem.Available with >=`
- `memory.go:63 Memory.Ensure: return nil for the error err (no test gets there)`
- `unlock.go:103 KeySet: not (yubiSecret != nil)`
- `unlock.go:104 KeySet: attempt < maxPasswordAttempts with <=`
- `unlock.go:104 KeySet: not (attempt < maxPasswordAttempts)`
- `unlock.go:109 KeySet: return nil for the error problem.New("Too many failed attempts to unlock the backup.") (no test gets there)`
- `unlock.go:134 unlockWithRecoveryCode: return nil for the error err (no test gets there)`
- `unlock.go:137 unlockWithRecoveryCode: without cryptox.ZeroBytes(input)`
- `unlock.go:139 unlockWithRecoveryCode: without code.Zero()`
- `unlock.go:144 unlockWithRecoveryCode: without code.Zero()`
- `unlock.go:146 unlockWithRecoveryCode: without cryptox.ZeroBytes(secret)`
- `unlock.go:151 unlockWithRecoveryCode: not (!errors.Is(unlockErr, cryptox.ErrWrongPassword)) (no test gets there)`
- `unlock.go:152 unlockWithRecoveryCode: return nil for the error unlockErr (no test gets there)`
- `unlock.go:154 unlockWithRecoveryCode: without err = fmt.Errorf("Wrong recovery code.") (no test gets there)`
- `unlock.go:157 unlockWithRecoveryCode: attempt < maxPasswordAttempts with <=`
- `unlock.go:157 unlockWithRecoveryCode: not (attempt < maxPasswordAttempts)`
- `unlock.go:161 unlockWithRecoveryCode: return nil for the error problem.New("Too many wrong recovery codes.") (no test gets there)`
- `unlock.go:180 MasterKeys.Zero: without cryptox.ZeroBytes(k)`
- `unlock.go:200 KeySets: without keys.Zero()`
- `unlock.go:44 KeySet: return nil for the error err (no test gets there)`
- `unlock.go:55 KeySet: return nil for the error problem.Errorf("The backup can't be unlocked the way its header say... (no test gets there)`
- `unlock.go:75 KeySet: return nil for the error err (no test gets there)`
- `unlock.go:85 KeySet: return nil for the error err (no test gets there)`
- `unlock.go:90 KeySet: without cryptox.ZeroBytes(password)`
- `unlock.go:93 KeySet: without cryptox.ZeroBytes(secret)`
- `unlock.go:95 KeySet: not (yubiSecret != nil)`

</details>

<details><summary>internal/workflow/verify: 7</summary>

- `workflow.go:114 verifyPreflightReport: totalBytes > 0 with >=`
- `workflow.go:170 operation.verifyEntry: without stopReport()`
- `workflow.go:48 Run: without sel.AddLockIssue(&details)`
- `workflow.go:49 Run: without u.ShowVerifyPlan(verifyPlan(preflight, keys, details))`
- `workflow.go:78 operation.run: without job.LogStart(o.log, "Verification", o.selected)`
- `workflow.go:89 operation.run: skipped > 0 with >=`
- `workflow.go:95 operation.run: warningCount-- for warningCount++ (no test gets there)`

</details>
