# gui-smoke.ps1 - runs the GUI smoke test, the interaction check and the
# state check of scripts\gui-test on a fresh setup in $Work: two source
# folders, a password-only configuration with a recovery code, and
# RestoreSafe.exe built from this checkout. Needs an interactive desktop (UI
# Automation).
#
# .\scripts\ci\gui-smoke.ps1 -Work C:\...\gui-smoke [-Binary C:\...\RestoreSafe.exe] [-ShotNames stable]
#
# The binary it builds counts the coverage of the window (internal\gui, cmd)
# and leaves it in $Work\gui.cover, for SPEC-quality section 7.
# -Binary runs a given binary instead of building one (the visual A/B job runs
# build A and B through the same scripts, SPEC-test 6);
# -ShotNames stable names the smoke test's shots by step and parks the mouse in
# the screen's corner before every shot. Otherwise the mouse stays where it is.
#
# Exit code 0 when all three pass; screenshots are in $Work\shots and
# $Work\states.
param(
  [Parameter(Mandatory)][string]$Work,
  [string]$Binary = "",
  [ValidateSet("numbered", "stable")][string]$ShotNames = "numbered"
)
$ErrorActionPreference = "Stop"
$repo = Resolve-Path (Join-Path $PSScriptRoot "..\..")

if (Test-Path $Work) { Remove-Item -Recurse -Force $Work }
New-Item -ItemType Directory -Force $Work | Out-Null
$exe = Join-Path $Work "RestoreSafe.exe"
if ($Binary) {
  Copy-Item $Binary $exe
} else {
  Push-Location $repo
  try {
    # The manifest in the resources selects Common Controls 6, which the
    # window needs; they are generated, as by build-dev.ps1.
    Remove-Item cmd\restoresafe\*.syso
    go tool winres make "-version=$(go tool winres version -release)" -o cmd/restoresafe/rsrc_windows_amd64.syso
    if ($LASTEXITCODE -ne 0) { throw "winres failed" }
    go build -trimpath -cover "-coverpkg=./internal/gui/...,./cmd/..." -ldflags="-H=windowsgui" -o $exe ./cmd/restoresafe
    if ($LASTEXITCODE -ne 0) { throw "go build failed" }
    $env:GOCOVERDIR = Join-Path $Work "cover"
    New-Item -ItemType Directory -Force $env:GOCOVERDIR | Out-Null
  } finally { Pop-Location }
}

$docs = Join-Path $Work "src\Docs"
$pics = Join-Path $Work "src\Pics"
New-Item -ItemType Directory -Force (Join-Path $docs "letters"), $pics, (Join-Path $Work "backups") | Out-Null
Set-Content -Encoding ascii (Join-Path $docs "notes.txt") "RestoreSafe GUI smoke test"
Set-Content -Encoding ascii (Join-Path $docs "letters\dear.txt") "Dear RestoreSafe"
[IO.File]::WriteAllBytes((Join-Path $pics "photo.bin"), [byte[]](1..255 * 400))

$w = $Work -replace '\\', '/'
$config = Join-Path $Work "config.yaml"
@"
source_directories:
  - "$w/src/Docs"
  - "$w/src/Pics"
backup_directory: "$w/backups"
split_size_mb: 1
retention_keep: 3
differential:
  enabled: true
  full_backup_interval_days: 30
  max_size_percent: 50
  retention_keep_differentials: 0
exclude: []
on_unreadable_file: "fail"
log_level: "info"
verify_after_backup: true
reminder_days: 7
authentication_mode: 1
recovery_code: true
password_min_length: 12
argon2:
  time: 2
  memory_mb: 64
  threads: 1
"@ | Set-Content -Encoding utf8 $config

# Diagnostics when the window doesn't show: the session, the process, its
# windows, and a screenshot of the whole desktop.
function Show-Diagnostics {
  . (Join-Path $gui "GuiDriver.ps1")
  Write-Host "Session $((Get-Process -Id $PID).SessionId), user interactive: $([Environment]::UserInteractive)"
  $p = Start-Process $exe -ArgumentList "-config=`"$config`"" -PassThru
  Start-Sleep -Seconds 15
  $p.Refresh()
  if ($p.HasExited) { Write-Host "RestoreSafe exited with code $($p.ExitCode)" }
  else {
    Write-Host "RestoreSafe runs; main window '$($p.MainWindowTitle)' $($p.MainWindowHandle)"
    foreach ($h in [U]::TopLevel($p.Id)) {
      Write-Host "  window class $([U]::Class($h)), text '$([U]::Text($h))'"
      foreach ($c in [U]::Children($h)) { if ([U]::Text($c)) { Write-Host "    $([U]::Text($c))" } }
    }
    Stop-Process -Id $p.Id -Force
  }
  Add-Type -AssemblyName System.Windows.Forms, System.Drawing
  $b = [System.Windows.Forms.Screen]::PrimaryScreen.Bounds
  Write-Host "Screen $($b.Width) x $($b.Height)"
  $bmp = New-Object System.Drawing.Bitmap $b.Width, $b.Height
  [System.Drawing.Graphics]::FromImage($bmp).CopyFromScreen($b.Location, [System.Drawing.Point]::Empty, $b.Size)
  New-Item -ItemType Directory -Force (Join-Path $Work "shots") | Out-Null
  $bmp.Save((Join-Path $Work "shots\desktop.png"), [System.Drawing.Imaging.ImageFormat]::Png)
}

$gui = Join-Path $repo "scripts\gui-test"
$park = $ShotNames -eq "stable"
& (Join-Path $gui "Smoke-BackupRestore.ps1") -Exe $exe -Config $config -Password "correct horse battery" `
  -RestoreTo (Join-Path $Work "restored") -ScreenshotDir (Join-Path $Work "shots") -ShotNames $ShotNames
if ($LASTEXITCODE -ne 0) {
  Write-Host "Smoke-BackupRestore failed"
  try { Show-Diagnostics } catch { Write-Host "Diagnostics failed: $_" }
  exit 1
}
& (Join-Path $gui "Check-Interactions.ps1") -Exe $exe -Config $config -Password "correct horse battery" `
  -ScreenshotDir (Join-Path $Work "shots") -ParkMouse:$park
if ($LASTEXITCODE -ne 0) { Write-Host "Check-Interactions failed"; exit 1 }
& (Join-Path $gui "Check-States.ps1") -Exe $exe -Config $config -Out (Join-Path $Work "states") -ParkMouse:$park
if ($LASTEXITCODE -ne 0) { Write-Host "Check-States failed"; exit 1 }
if (-not $Binary) {
  Push-Location $repo
  try {
    go tool covdata textfmt "-i=$env:GOCOVERDIR" "-o=$(Join-Path $Work 'gui.cover')"
    if ($LASTEXITCODE -ne 0) { Write-Host "The coverage can't be read"; exit 1 }
  } finally { Pop-Location }
}
exit 0
