# Check-Interactions.ps1 - walks the rows of docs/GUIDE-test.md that a
# script can cover beyond the smoke test, on the setup that
# Smoke-BackupRestore.ps1 leaves (its backups must exist):
#   BP-4  Full backup instead switches every folder to a full backup, Back to
#         plan switches back.
#   BP-6  Cancel in the plan writes nothing but the run's log.
#   CR-1  A wrong password shows "Wrong password. 2 attempts left." under the
#         field; the right one continues (through a verification).
#   ST-2  A return to the window after a valid change updates Settings; after
#         an invalid one, Settings shows the error and keeps the previous
#         values, and Create backup shows that config.yaml can't be loaded.
#         A change while the window stays in front: Back up now plans with
#         the changed file; Start in a plan that is older than the file plans
#         again; a file that doesn't load opens no plan.
#   ST-13 Edit config.yaml opens the file in the window: Save refuses a wrong
#         value, names it and writes nothing; a right one is saved and applies
#         at once, without a return, and the window stays open until Close.
#   OV-8  A backup moved away while the window is in the background is gone
#         from Restore backup on the return, and back on the next one.
# config.yaml is changed for ST-2 and ST-13 and put back as it was; the backup moved
# for OV-8 is put back too.
#
# .\Check-Interactions.ps1 -Exe ..\..\sandbox\RestoreSafe.exe -Config C:\...\smoke\config.yaml `
#     -Password "correct horse battery" [-ScreenshotDir C:\...\shots]
#
# Exit code 0 when every row passes.

param(
  [Parameter(Mandatory)][string]$Exe,
  [Parameter(Mandatory)][string]$Config,
  [Parameter(Mandatory)][string]$Password,
  [string]$ScreenshotDir = "",
  [switch]$ParkMouse  # for the comparison of two builds (Save-StableShot)
)
. "$PSScriptRoot\GuiDriver.ps1"

function Snap($hwnd, [string]$name) {
  if ($ScreenshotDir) {
    New-Item -ItemType Directory -Force $ScreenshotDir | Out-Null
    Save-StableShot $hwnd (Join-Path $ScreenshotDir "interactions-$name.png") -ParkMouse:$ParkMouse
  }
}

$failed = 0
# Check reports one check of a row and counts a failure.
function Check([string]$row, [bool]$ok, [string]$what) {
  "{0,-5} {1,-5} {2}" -f $(if ($ok) { "ok" } else { "FAIL" }), $row, $what
  if (-not $ok) { $script:failed++ }
}

# Get-PlanTypes returns the Type column of the Create backup window's table,
# e.g. "DIFF 2", one per folder. MSAA separates the columns with "; " here,
# with ", " on the CI runner's Windows; the type ends at either before the
# next "Header:".
function Get-PlanTypes($plan) {
  $list = [U]::Children($plan) | Where-Object { [U]::Class($_) -eq "SysListView32" } | Select-Object -First 1
  Get-ListRows $list | ForEach-Object { if ($_ -match 'Type: (.+?)(?=[;,] [A-Z][a-z]+: |$)') { $Matches[1] } else { "" } }
}

# Wait-Plan waits until the plan can be started with the Full button
# reading $button, and returns its types.
function Wait-Plan($plan, [string]$button) {
  Wait-Until { (Find-Control $plan PlanStart -Enabled) -and (Text-Of $plan PlanFull) -eq $button } 120 "plan with $button" | Out-Null
  @(Get-PlanTypes $plan)
}

# Backup-Files lists the backup directory's files, to see that nothing was
# written. Logs are left out: a cancelled run logs that it was cancelled.
function Backup-Files {
  $dir = (Select-String -Path $Config -Pattern '^backup_directory:\s*"(.+)"').Matches[0].Groups[1].Value
  (Get-ChildItem -Recurse -File $dir | Where-Object { $_.Extension -ne ".log" } | ForEach-Object { "$($_.FullName) $($_.Length)" }) -join "`n"
}

# Write-Config writes $text as config.yaml, with each top-level key of $set
# set to its value.
function Write-Config([string]$text, [hashtable]$set) {
  foreach ($k in $set.Keys) { $text = $text -replace "(?m)^$k\s*:.*$", "${k}: $($set[$k])" }
  [IO.File]::WriteAllText($Config, $text)
}

# Return-Until shows Settings and returns to the window (Return-To) until
# $done returns something (it returns that). A return while the window still
# reads the file or checks the backups is followed only by that reading, so
# after 5 s without a result the script returns again, up to three times.
function Return-Until($main, [scriptblock]$done, [string]$what) {
  Go-Page $main 2
  for ($try = 1; ; $try++) {
    Return-To $main
    try {
      return Wait-Until $done $(if ($try -lt 3) { 5 } else { 30 }) $what
    } catch {
      if ($try -ge 3) { throw }
    }
  }
}

# Return-Shows returns to the window and waits until Settings shows $label.
function Return-Shows($main, [string]$label) {
  Return-Until $main { (Labels $main) -like $label } "Settings showing $label" | Out-Null
}

# Hero returns the title of the hero on Create backup once its check is
# done.
function Hero($main) {
  Go-Page $main 0
  Wait-Until { $t = Text-Of $main HeroTitle; if ($t -and $t -notlike "Checking*") { $t } } 60 "the health check"
}

$original = [IO.File]::ReadAllText($Config)
$originalBytes = [IO.File]::ReadAllBytes($Config)
$p = Start-Process $Exe -ArgumentList "-config=`"$Config`"" -PassThru
try {
  $main = Wait-Until { Find-Window $p.Id "RestoreSafeMainWindow" } 20 "RestoreSafe window"
  Hero $main | Out-Null

  # BP-4: the plan of the smoke test's setup is a differential for every
  # folder.
  $before = Backup-Files
  Click-Control $main HeroPrimary 60
  $plan = Wait-Until { Find-Window $p.Id "RestoreSafePlan" } 20 "Create backup window"
  $types = Wait-Plan $plan "&Full backup instead"
  Check "BP-4" (($types | Where-Object { $_ -match '^DIFF \d+$' }).Count -eq $types.Count -and $types.Count -gt 0) "plan: $($types -join ', ')"
  Click-Control $plan PlanFull
  $types = Wait-Plan $plan "&Back to plan"
  Snap $plan "full-instead"
  Check "BP-4" (($types | Where-Object { $_ -eq "FULL" }).Count -eq $types.Count -and $types.Count -gt 0) "Full backup instead: $($types -join ', ')"
  Click-Control $plan PlanFull
  $types = Wait-Plan $plan "&Full backup instead"
  Check "BP-4" (($types | Where-Object { $_ -match '^DIFF \d+$' }).Count -eq $types.Count -and $types.Count -gt 0) "Back to plan: $($types -join ', ')"
  Click-Control $plan PlanCancel
  Wait-Until { -not (Find-Window $p.Id "RestoreSafePlan") } 20 "Create backup window closed" | Out-Null
  Start-Sleep -Seconds 1
  Check "BP-6" ((Backup-Files) -eq $before) "Cancel in the plan wrote nothing but its log"

  # CR-1: a verification of the newest run, unlocked at the second try.
  Go-Page $main 1
  $list = Wait-Until { Find-Control $main BackupsList } 10 "Backups list"
  Wait-Until { try { Select-ListItem $list 0 } catch {}; Find-Control $main BackupsVerify -Enabled } 20 "a backup selected" | Out-Null
  Click-Control $main BackupsVerify
  $ver = Wait-Until { Find-Window $p.Id "RestoreSafeVerify" } 10 "Verify window"
  Click-Control $ver VerifyStart 60
  $dlg = Wait-Until { Find-Window $p.Id "RestoreSafeInputDialog" } 60 "password dialog"
  Fill-Dialog $dlg @("not the password")
  $wrong = "Wrong password. 2 attempts left."
  $dlg = Wait-Until {
    [U]::TopLevel($p.Id) | Where-Object { [U]::Class($_) -eq "RestoreSafeInputDialog" -and (Labels $_) -contains $wrong } | Select-Object -First 1
  } 60 "the wrong-password message"
  Snap $dlg "wrong-password"
  Check "CR-1" $true "wrong password: '$wrong'"
  Fill-Dialog $dlg @($Password)
  Wait-Until { Find-Control $main RunDone -Enabled } 300 "verification result" | Out-Null
  $r = Text-Of $main RunTitle
  Check "CR-1" ($r -like "The backup of * can be restored*") "right password continues: $r"
  Click-Control $main RunDone

  # ST-2: a return after a valid change, then after an invalid one.
  Write-Config $original @{ split_size_mb = 2; retention_keep = 4 }
  Return-Shows $main "At 2.0 MB"
  # The cards are built one after the other: wait for the second one too.
  $labels = Wait-Until { $l = Labels $main; if ($l -contains "4 chains per folder") { , $l } } 10 "Settings showing 4 chains"
  Snap $main "reload-valid"
  Check "ST-2" ($labels -contains "4 chains per folder") "valid change: Settings shows split at 2.0 MB and 4 chains"
  $hero = Hero $main
  Check "ST-2" ($hero -ne "config.yaml can't be loaded") "valid change: Create backup: $hero"

  Write-Config $original @{ log_level = '"loud"' }
  $msg = Return-Until $main { Labels $main | Where-Object { $_ -like "Invalid 'log_level'*" } | Select-Object -First 1 } "the reading error on Settings"
  $labels = Labels $main
  Snap $main "reload-invalid"
  Check "ST-2" $true "invalid change: Settings shows '$msg'"
  Check "ST-2" (($labels -contains "At 2.0 MB") -and ($labels -contains "4 chains per folder")) "invalid change: Settings keeps split at 2.0 MB and 4 chains"
  $hero = Hero $main
  Check "ST-2" ($hero -eq "config.yaml can't be loaded") "invalid change: Create backup: $hero"

  [IO.File]::WriteAllBytes($Config, $originalBytes)
  Return-Shows $main "At 1.0 MB"
  $hero = Hero $main
  Check "ST-2" ($hero -ne "config.yaml can't be loaded") "file fixed: Create backup: $hero"

  # ST-2 without a return: the window stays active while the file changes,
  # so only Back up now can notice it. The plan's heading names the directory.
  $other = Join-Path (Split-Path $Config) "other-backup-directory"
  New-Item -ItemType Directory -Force $other | Out-Null
  Wait-Until { Find-Control $main HeroPrimary -Enabled } 60 "Back up now" | Out-Null
  Write-Config $original @{ backup_directory = '"' + $other.Replace('\', '/') + '"' }
  Click-Control $main HeroPrimary 60
  $plan = Wait-Until { Find-Window $p.Id "RestoreSafePlan" } 20 "Create backup window"
  $heading = Wait-Until { Labels $plan | Where-Object { $_ -like "Back up * to *" } | Select-Object -First 1 } 120 "the plan's heading"
  Snap $plan "changed-directory"
  Check "ST-2" ($heading -like "*other-backup-directory*") "changed without a return: $heading"

  # The file changes while the plan is open: Start must not back up with it.
  Wait-Until { Find-Control $plan PlanStart -Enabled } 120 "Start" | Out-Null
  [IO.File]::WriteAllBytes($Config, $originalBytes)
  Click-Control $plan PlanStart
  # The same window shows the new plan; a closed one would have no labels.
  $heading = Wait-Until { Labels $plan | Where-Object { $_ -like "Back up * to *" -and $_ -notlike "*other-backup-directory*" } | Select-Object -First 1 } 60 "the new plan in the same window"
  Wait-Until { Find-Control $plan PlanStart -Enabled } 120 "Start in the new plan" | Out-Null
  $written = @(Get-ChildItem -Recurse -Filter *.enc $other).Count
  Check "ST-2" ($heading -notlike "*other-backup-directory*" -and $written -eq 0) "changed while the plan is open, then Start: planned again in the same window: $heading"
  Click-Control $plan PlanCancel
  Wait-Until { -not (Find-Window $p.Id "RestoreSafePlan") } 20 "Create backup window closed" | Out-Null

  [IO.File]::WriteAllBytes($Config, $originalBytes)
  Return-Shows $main "At 1.0 MB"
  Hero $main | Out-Null
  Wait-Until { (Text-Of $main HeroPrimary) -like "*Back up now*" -and (Find-Control $main HeroPrimary -Enabled) } 60 "Back up now" | Out-Null
  Write-Config $original @{ log_level = '"loud"' }
  Click-Control $main HeroPrimary 60
  $hero = Wait-Until { $t = Text-Of $main HeroTitle; if ($t -eq "config.yaml can't be loaded") { $t } } 30 "the error on Create backup"
  Start-Sleep -Seconds 1
  Check "ST-2" (-not (Find-Window $p.Id "RestoreSafePlan")) "broken without a return: no plan, Create backup: $hero"
  [IO.File]::WriteAllBytes($Config, $originalBytes)

  # ST-13: the same change in the editor of the window.
  Return-Shows $main "At 1.0 MB"
  # The check after a reading makes the buttons of Settings anew: a click
  # posted to an old one is lost, so click again until the editor is open.
  $ed = Wait-Until {
    $b = Find-Control $main SettingsEdit -Enabled
    if ($b) { Click $b }
    Start-Sleep -Milliseconds 700
    Find-Window $p.Id "RestoreSafeConfigEditor"
  } 20 "the editor"
  $field = [U]::Children($ed) | Where-Object { [U]::Class($_) -eq "RICHEDIT50W" } | Select-Object -First 1
  Snap $ed "editor"
  $o = Test-Overlaps $ed "editor"
  Check "ST-13" ($field -and -not $o) "Edit config.yaml opens the editor $o"
  Set-Text $field ($original -replace '(?m)^log_level\s*:.*$', 'log_level: "loud"')
  Click-Control $ed EditorSave
  $msg = Wait-Until { Labels $ed | Where-Object { $_ -like "Invalid 'log_level'*" } | Select-Object -First 1 } 20 "the error in the editor"
  Snap $ed "editor-invalid"
  Check "ST-13" ([IO.File]::ReadAllText($Config) -eq $original) "wrong value: nothing saved, '$msg'"
  Set-Text $field ($original -replace '(?m)^split_size_mb\s*:.*$', 'split_size_mb: 2')
  Click-Control $ed EditorSave
  Wait-Until { (Labels $main) -contains "At 2.0 MB" } 30 "Settings showing the saved value" | Out-Null
  $open = Find-Window $p.Id "RestoreSafeConfigEditor"
  $saved = Wait-Until { Labels $ed | Where-Object { $_ -like "Saved.*" } | Select-Object -First 1 } 20 "the message Saved"
  Snap $ed "editor-saved"
  Check "ST-13" ($open -and [IO.File]::ReadAllText($Config) -match '(?m)^split_size_mb: 2\r?$') "right value: '$saved', the editor stays open, and Settings shows the value behind it"
  Click-Control $ed EditorClose
  Wait-Until { -not (Find-Window $p.Id "RestoreSafeConfigEditor") } 20 "the editor closed" | Out-Null
  Check "ST-14" $true "Close without unsaved changes asks nothing"
  [IO.File]::WriteAllBytes($Config, $originalBytes)

  # OV-8: the newest set is moved away, as if deleted in Explorer, while the
  # window is in the background: the return checks the backups again.
  Return-Shows $main "At 1.0 MB"
  Go-Page $main 1
  $list = Wait-Until { Find-Control $main BackupsList } 10 "Backups list"
  $rows = @(Wait-Until { $r = @(Get-ListRows $list); if ($r.Count) { , $r } } 60 "the backups")
  $dir = (Select-String -Path $Config -Pattern '^backup_directory:\s*"(.+)"').Matches[0].Groups[1].Value
  $newest = Get-ChildItem $dir -Filter "*.enc" | Sort-Object LastWriteTime | Select-Object -Last 1
  $set = $newest.Name -replace '-\d{3}\.enc$', ''
  $away = Join-Path (Split-Path $Config) "moved-away"
  New-Item -ItemType Directory -Force $away | Out-Null
  $parts = @(Get-ChildItem $dir -Filter "$set-*.enc")
  try {
    $parts | Move-Item -Destination $away
    Return-To $main
    $after = @(Wait-Until { $r = @(Get-ListRows $list); if ($r.Count -eq $rows.Count - 1) { , $r } } 60 "the list without $set")
    Check "OV-8" ($after.Count -eq $rows.Count - 1) "moved away while in the background: $set is gone on the return"
  } finally {
    Get-ChildItem $away -Filter "*.enc" | Move-Item -Destination $dir
    Remove-Item $away -Force
  }
  Return-To $main
  $back = @(Wait-Until { $r = @(Get-ListRows $list); if ($r.Count -eq $rows.Count) { , $r } } 60 "the list with $set")
  Check "OV-8" ($back.Count -eq $rows.Count) "put back: $set is listed again on the next return"
} catch {
  "FAIL  $_"
  $failed++
  # What the window showed when the check gave up: its windows, the labels
  # of the main window, and a screenshot.
  try {
    foreach ($h in [U]::TopLevel($p.Id)) { "      window $([U]::Class($h)) '$([U]::Text($h))'" }
    if ($main) {
      Labels $main | Select-Object -First 40 | ForEach-Object { "      label '$_'" }
      if ($ScreenshotDir) { Save-Shot $main (Join-Path $ScreenshotDir "interactions-failure.png") | Out-Null }
    }
  } catch { "      (no diagnostics: $_)" }
} finally {
  Close-App $p $main
  [IO.File]::WriteAllBytes($Config, $originalBytes)
}

if ($failed) { "$failed check(s) failed"; exit 1 }
"all checks ok"
exit 0
