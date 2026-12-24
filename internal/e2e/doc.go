// Package e2e drives the interactive backup, verify, and restore workflows end
// to end with scripted answers.
//
// # Fault-injection matrix
//
// Each fault, and the test that covers it per operation. Tests without a
// package name are in this package. "–" means the fault cannot reach the
// operation.
//
//	Fault                               Backup                                         Restore                                       Verify
//	----------------------------------  ---------------------------------------------  --------------------------------------------  ----------------------------------------
//	Disk full during a part             setwriter.TestWriteFailingInASecondPart-       archive.TestRestoreStopsWhenTheDestination-   –
//	                                    RemovesAllParts (a write error after part 1;   IsFull (the write error ends the restore);
//	                                    a full disk fails the same writer)             any such error is marked INCOMPLETE, as in
//	                                                                                   TestDamagedSetIsRefused/bit in data
//	Part deleted                        plan.TestFoldersUseNewestCompleteFullAsBase    TestDamagedSetIsRefused/part deleted          TestDamagedSetIsRefused/part deleted
//	                                    (a broken set is never a base)
//	Part truncated                      as above                                       TestDamagedSetIsRefused/part truncated        TestDamagedSetIsRefused/part truncated
//	Bit flipped in the header           as above                                       TestDamagedSetIsRefused/bit in header         as restore
//	                                                                                   syntax, /bit in header value
//	Bit flipped in the data section     backup.TestVerifyBackupAfterWriteReports-      TestDamagedSetIsRefused/bit in data           as restore
//	                                    CorruptPart (verify after backup)
//	Bit flipped in the manifest         as above                                       TestDamagedSetIsRefused/bit in manifest       as restore
//	Bit flipped in the trailer          plan.TestFoldersUseNewestCompleteFullAsBase    TestDamagedSetIsRefused/bit in trailer        as restore
//	Base of a differential missing      health.TestBaseMissingNextBackupIsFull         restorepoint.TestRestorePoint-                verify.TestVerifyPlanDescribesThe-
//	                                                                                   RejectsWrongOrMissingBase,                    Verification,
//	                                                                                   job.TestSelectionPreflightAndRows             job.TestSelectionPreflightAndRows
//	Cancel at each phase                TestCancelAtEachPhase/backup/*,                TestCancelAtEachPhase/restore/*,              TestCancelAtEachPhase/verify/*,
//	                                    TestCancelledBackupKeepsCompletedSets          TestCancelledRestoreAndVerify                 TestCancelledRestoreAndVerify
//	Source file locked                  archive.TestBuildTarFailsOnLockedFileBy-       –                                             –
//	                                    Default, archive.TestBuildTarSkipsLocked-
//	                                    FileWhenConfigured,
//	                                    TestExcludeAndUnreadableFiles
//	Source file vanishing or changing   archive.TestBuildTarFileVanishesBeforeIt-      –                                             –
//	while it is read                    IsRead, archive.TestBuildTarFileShrinks-
//	                                    WhileRead, archive.TestBuildTarFileGrows-
//	                                    WhileRead, archive.TestBuildTarRefuses-
//	                                    AFileRewrittenWhileRead (same size)
//	Destination folder appearing        –                                              restore.TestRestoreEntryRefusesExisting-      –
//	between plan and start                                                             Destination
//	Destination folder swapped for a    –                                              archive.TestRestoreRefusesJunctionAs-         –
//	junction                                                                           Destination, archive.TestRestoreRefuses-
//	                                                                                   FolderSwappedForJunction
//	Destination on FAT32, a file of     –                                              restore.TestRestoreToFAT32RefusesALarge-      –
//	4 GiB or more                                                                      FileBeforeWriting
//	Destination refuses times or        –                                              archive.TestRestoreGoesOnWhenThe-             –
//	attributes                                                                         DestinationRefusesTimes
//	Source drive or share gone          archive.TestBuildTarStopsWhenTheSourceDrive-   –                                             –
//	                                    IsGone, TestDriveGoneDuringBackup/source
//	Drive with the backups gone         TestDriveGoneDuringBackup/backup directory,    TestDriveGoneDuringRestore/backup directory   as a part deleted
//	                                    backup.TestRetentionFailsWhenTheDriveIsGone
//	Destination drive gone              –                                              TestDriveGoneDuringRestore/destination        –
//	Crash while deleting                backup.TestRetentionFinishesAfterACrash        –                                             –
//	Part can't be deleted               backup.TestApplyRetentionPolicyDeletes-        –                                             –
//	                                    DifferentialsFirstAndStopsAChain (retention)
//
// A cancel during the cleanup is too late by design: retention deletes whole
// chains and is not stopped halfway, so the run completes
// (TestCancelAtEachPhase/backup/cleaning-up).
//
// # Deletion by hand
//
// The deletion of a backup on Restore backup (core spec 9.1) reads only the
// headers of the inventory, never the content, so of the faults above only
// those that change what the inventory lists or what can be deleted reach it.
// Its tests are in package deletion.
//
//	Fault                               Deletion
//	----------------------------------  ---------------------------------------------
//	Disk full during a part             –
//	Part deleted, part truncated, bit   TestRunDeletesAnIncompleteSet (a truncated
//	flipped in header or trailer        part; each of these makes the set incomplete
//	                                    in the inventory, and it is deleted alone)
//	Bit flipped in data or manifest     – (the content is not read)
//	Base of a differential missing      – (a differential is deleted alone;
//	                                    plan.Deletion doesn't look for its base)
//	Cancel at each phase                TestRunCancelsBetweenTwoSets
//	Source file locked, vanishing or    –
//	changing; destination faults
//	Part can't be deleted               TestRunStopsAtAPartThatCantBeDeleted, job.-
//	                                    TestDeletePartsSkipsGoneFilesAndLeavesASet-
//	                                    InUseWhole
//	Drive with the backups gone         TestRunFailsWhenTheDriveIsGone
//	Crash while deleting                TestDeletionGoesOnAfterACrash
//	Backup directory changed after      TestRunDeletesNothingWhenTheListChanged
//	the list was confirmed
//	Lock held by another run            TestRunWaitsForTheExclusiveLock
package e2e
