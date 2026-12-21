# Check-LiveLog.ps1 - checks that Show log follows a running backup (GUI
# spec BR-7, SF-16): the log window opens at the end of the log, gets the
# lines of the next folder while it stays open, and stays at the end.
#
# Use a password-only test configuration (authentication_mode 1) with at
# least two source folders, where the one before the last is large enough
# for the log to be opened while it is backed up (the README demo's
# Pictures, 1.4 GB, followed by Projects). The run writes a backup to the
# configured backup directory; use a test directory.
#
# .\Check-LiveLog.ps1 -Exe ..\..\sandbox\RestoreSafe.exe -Config C:\...\config.yaml `
#     -Password "correct horse battery"
#
# Exit code 0 when every check passes.

param(
  [Parameter(Mandatory)][string]$Exe,
  [Parameter(Mandatory)][string]$Config,
  [Parameter(Mandatory)][string]$Password
)
. "$PSScriptRoot\GuiDriver.ps1"
Add-Type @"
using System;
using System.Text;
using System.Runtime.InteropServices;
public static class LiveLog {
  [StructLayout(LayoutKind.Sequential)] public struct SCROLLINFO { public uint cbSize, fMask; public int nMin, nMax; public uint nPage; public int nPos, nTrackPos; }
  [DllImport("user32.dll")] static extern bool GetScrollInfo(IntPtr h, int bar, ref SCROLLINFO si);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] static extern IntPtr SendMessage(IntPtr h, uint m, IntPtr w, StringBuilder l);
  [DllImport("user32.dll")] static extern IntPtr SendMessage(IntPtr h, uint m, IntPtr w, IntPtr l);
  // AtEnd reports whether the vertical scroll bar shows the last line, or
  // whether there is nothing to scroll.
  public static bool AtEnd(IntPtr h) {
    var si = new SCROLLINFO(); si.cbSize = (uint)Marshal.SizeOf(si); si.fMask = 0x17; // SIF_ALL
    if (!GetScrollInfo(h, 1, ref si)) return true;
    return si.nPage == 0 || si.nPos + (int)si.nPage >= si.nMax;
  }
  // Text returns the whole text of a control in another process.
  public static string Text(IntPtr h) {
    int n = SendMessage(h, 0x000E, IntPtr.Zero, IntPtr.Zero).ToInt32(); // WM_GETTEXTLENGTH
    var s = new StringBuilder(n + 1); SendMessage(h, 0x000D, (IntPtr)(n + 1), s); return s.ToString();
  }
}
"@

function Setting([string]$pattern) {
  Select-String -Path $Config -Pattern $pattern | Where-Object { $_.Line -notmatch '^\s*#' } | ForEach-Object { $_.Matches[0].Groups[1].Value }
}
$sources = @(Setting '^\s*-\s*"(.+)"\s*$')
if ($sources.Count -lt 2) { throw "The configuration needs at least two source folders." }
$last = Split-Path -Leaf $sources[-1]

$failures = @()
function Check([bool]$ok, [string]$what) {
  if ($ok) { "  ok    $what" } else { "  FAIL  $what"; $script:failures += $what }
}

# Click-Link clicks a SysLink control, which takes no BM_CLICK: a mouse
# button down and up over its text.
function Click-Link($link) {
  $at = [IntPtr](5 -bor (5 -shl 16))
  [U]::PostMessage($link, 0x0201, [IntPtr]1, $at) | Out-Null
  [U]::PostMessage($link, 0x0202, [IntPtr]::Zero, $at) | Out-Null
}

$p = Start-Process $Exe -ArgumentList "-config=`"$Config`"" -PassThru
try {
  $main = Wait-Until { Find-Window $p.Id "RestoreSafeMainWindow" } 20 "RestoreSafe window"
  Wait-Until { (Text-Of $main HeroTitle) -and (Text-Of $main HeroTitle) -notlike "Checking*" } 60 "health check" | Out-Null
  Start-Sleep -Seconds 1

  Click-Control $main HeroPrimary 60
  $plan = Wait-Until { Find-Window $p.Id "RestoreSafePlan" } 20 "Create backup window"
  Click-Control $plan PlanStart 120
  # Open the log while the folder before the last is backed up.
  $before = Split-Path -Leaf $sources[-2]
  Answer-Credentials $p.Id $Password { (Labels $main) -match "^$([regex]::Escape($before)) · " } 300
  Start-Sleep -Seconds 2

  Click-Link (Wait-Until { Find-Control $main RunLog } 10 "Show log")
  $win = Wait-Until { Find-Window $p.Id "RestoreSafeDetails" } 10 "log window"
  $re = Wait-Until { [U]::Children($win) | Where-Object { [U]::Class($_) -like "RICHEDIT*" } | Select-Object -First 1 } 10 "log text"
  Start-Sleep -Milliseconds 500
  $first = [LiveLog]::Text($re)
  $title = [U]::Text($win)
  "Log window: $title"
  Check ([LiveLog]::AtEnd($re)) "the log window opens at the end of the log"
  Check ($first -notmatch "Processing source directory: .*[\\/]$([regex]::Escape($last))\b") "the log has no line of $last yet"

  $grown = $null
  try {
    $grown = Wait-Until { $t = [LiveLog]::Text($re); if ($t -match "Processing source directory: .*[\\/]$([regex]::Escape($last))\b") { $t } } 600 "the lines of $last"
  } catch {}
  Check ([bool]$grown) "the open window gets the lines of $last"
  Check ([LiveLog]::AtEnd($re)) "the window stays at the end"
  Check ([U]::Text($win) -ne $title) "the title counts the time of the run ($title, then $([U]::Text($win)))"

  [U]::PostMessage($win, 0x0010, [IntPtr]::Zero, [IntPtr]::Zero) | Out-Null  # WM_CLOSE
  Wait-Until { Find-Control $main RunDone -Enabled } 900 "result" | Out-Null
  "Result: " + (Text-Of $main RunTitle)
} finally {
  Stop-Process $p -Force -ErrorAction SilentlyContinue
}
if ($failures) { "FAILED: $($failures.Count) check(s)"; exit 1 }
"All checks passed."
exit 0
