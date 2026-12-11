# Smoke-BackupRestore.ps1 - backs up twice through the Create backup window (a full,
# then differentials), restores the folders of the newest run through the
# Restore backup window, verifies the newest run from the Restore backup page, and
# compares the restored folders with their sources (spec 16.4).
#
# Use a test configuration with authentication_mode 1 (password only); the
# script cannot answer YubiKey prompts. It answers new-key setup (password
# twice) and a recovery code (reads it from the dialog).
#
# .\Smoke-BackupRestore.ps1 -Exe ..\..\sandbox\RestoreSafe.exe -Config C:\...\config.yaml `
#     -Password "correct horse battery" -RestoreTo C:\...\restored [-ScreenshotDir C:\...\shots]
#
# Exit code 0 when every step succeeded and the restored files match.

param(
  [Parameter(Mandatory)][string]$Exe,
  [Parameter(Mandatory)][string]$Config,
  [Parameter(Mandatory)][string]$Password,
  [Parameter(Mandatory)][string]$RestoreTo,
  [string]$ScreenshotDir = "",
  # numbered: 01-overview.png, ... (the order of the steps); stable: the
  # step's name only, cropped to the visible frame, so that a step
  # inserted later doesn't rename every shot after it (SPEC-gui-automation
  # VC-5, VP-1).
  [ValidateSet("numbered", "stable")][string]$ShotNames = "numbered",
  [int]$Backups = 2
)
. "$PSScriptRoot\GuiDriver.ps1"

if (Test-Path $RestoreTo) { throw "RestoreTo must not exist yet: $RestoreTo" }
$shotNo = 0
function Snap($hwnd, [string]$name) {
  if ($ScreenshotDir) {
    New-Item -ItemType Directory -Force $ScreenshotDir | Out-Null
    $script:shotNo++
    if ($ShotNames -eq "stable") {
      Save-StableShot $hwnd (Join-Path $ScreenshotDir "$name.png")
    } else {
      Shot $hwnd (Join-Path $ScreenshotDir ("{0:D2}-{1}.png" -f $script:shotNo, $name))
    }
  }
}
# Result waits for the result card in $window and returns its title.
function Result($window) {
  Wait-Until { Find-Control $window RunDone -Enabled } 600 "result" | Out-Null
  Text-Of $window RunTitle
}

$failed = $false
$p = Start-Process $Exe -ArgumentList "-config=`"$Config`"" -PassThru
try {
  $main = Wait-Until { Find-Window $p.Id "RestoreSafeMainWindow" } 20 "RestoreSafe window"
  Wait-Until { (Text-Of $main HeroTitle) -and (Text-Of $main HeroTitle) -notlike "Checking*" } 60 "health check" | Out-Null
  Snap $main "overview"

  # Backups through the Create backup window.
  for ($i = 1; $i -le $Backups; $i++) {
    Click-Control $main HeroPrimary 60
    $plan = Wait-Until { Find-Window $p.Id "RestoreSafePlan" } 20 "Create backup window"
    Wait-Until { Find-Control $plan PlanStart -Enabled } 120 "backup plan" | Out-Null
    Snap $plan "plan-$i"
    Click-Control $plan PlanStart
    Answer-Credentials $p.Id $Password { Find-Control $main RunDone -Enabled }
    $r = Result $main; Snap $main "backup-$i"; "Backup $($i): $r"
    $o = Test-Overlaps $main "backup result"; if ($o) { $o; $failed = $true }
    if ($r -notlike "* backed up*") { $failed = $true }
    Click-Control $main RunDone
  }

  # Restore of the newest run's folders through the Restore backup window.
  Go-Page $main 1
  # The check after an operation rebuilds the list and can drop a selection
  # made just before it: select again until the action is enabled.
  $list = Wait-Until { Find-Control $main BackupsList } 10 "Backups list"
  Wait-Until { try { Select-ListItem $list 0 } catch {}; Find-Control $main BackupsRestore -Enabled } 20 "a backup selected" | Out-Null
  Snap $main "backups"
  Click-Control $main BackupsRestore
  $wiz = Wait-Until { Find-Window $p.Id "RestoreSafeRestore" } 10 "Restore backup window"
  $edit = Wait-Until { Find-Control $wiz RestoreDest } 10 "destination"
  Set-Text $edit $RestoreTo
  Wait-Until { Find-Control $wiz RestoreStart -Enabled } 20 "choices checked" | Out-Null
  Snap $wiz "restore"
  Click-Control $wiz RestoreStart
  Answer-Credentials $p.Id $Password { Find-Control $main RunDone -Enabled }
  $r = Result $main; Snap $main "restore-result"; "Restore:  $r"
  $o = Test-Overlaps $main "restore result"; if ($o) { $o; $failed = $true }
  if ($r -notlike "* restored*") { $failed = $true }
  Click-Control $main RunDone

  # Verification of the newest run.
  Go-Page $main 1
  $list = Wait-Until { Find-Control $main BackupsList } 10 "Backups list"
  Wait-Until { try { Select-ListItem $list 0 } catch {}; Find-Control $main BackupsVerify -Enabled } 20 "a backup selected" | Out-Null
  Click-Control $main BackupsVerify
  $ver = Wait-Until { Find-Window $p.Id "RestoreSafeVerify" } 10 "Verify window"
  Wait-Until { Find-Control $ver VerifyStart -Enabled } 60 "verification plan" | Out-Null
  Snap $ver "verify"
  $o = Test-Overlaps $ver "Verify window"; if ($o) { $o; $failed = $true }
  Click-Control $ver VerifyStart
  Answer-Credentials $p.Id $Password { Find-Control $main RunDone -Enabled }
  $r = Result $main; Snap $main "verify-result"; "Verify:   $r"
  $o = Test-Overlaps $main "verify result"; if ($o) { $o; $failed = $true }
  if ($r -notlike "The backup of * can be restored*") { $failed = $true }
  Click-Control $main RunDone
} catch {
  "FAILED: $_"
  $failed = $true
} finally {
  Stop-Process $p -Force -ErrorAction SilentlyContinue
}

# Compare the restored folder with its source.
$sources = Select-String -Path $Config -Pattern '^\s*-\s*"(.+)"\s*$' | Where-Object { $_.Line -notmatch '^\s*#' } |
  ForEach-Object { $_.Matches[0].Groups[1].Value }
$compared = 0
foreach ($src in $sources) {
  $name = Split-Path $src -Leaf
  $dst = Join-Path $RestoreTo $name
  if (-not (Test-Path $dst)) { continue }  # one folder is restored
  $compared++
  $srcFiles = Get-ChildItem -Recurse -File $src | ForEach-Object { $_.FullName.Substring($src.Length) }
  $diff = foreach ($rel in $srcFiles) {
    $b = Join-Path $dst $rel
    if (-not (Test-Path $b) -or (Get-FileHash (Join-Path $src $rel)).Hash -ne (Get-FileHash $b).Hash) { $rel }
  }
  if ($diff) { "Compare: $name differs: $($diff -join ', ')"; $failed = $true } else { "Compare: $name identical ($($srcFiles.Count) files)" }
}
if ($compared -eq 0) { "Compare: nothing was restored"; $failed = $true }

if ($failed) { exit 1 }
exit 0
