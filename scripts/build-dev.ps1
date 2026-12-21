# RestoreSafe development build
# Compiles sandbox\RestoreSafe.exe for manual testing, with the same
# resources and flags as build-release.ps1 (both use build-common.ps1).
# It doesn't touch dist\: the release archive and its checksum are left as
# they are. Releases are built with build-release.ps1.
#
# The version names the build: 2.2.0+dev.56.a87e1ef is commit a87e1ef, 56
# commits after the last release tag; ".modified" at the end means that the
# working tree had uncommitted or untracked files. -ReleaseVersion stamps
# the plain version instead, for the README screenshots.
#
#   .\scripts\build-dev.ps1 [-ReleaseVersion]

param([switch]$ReleaseVersion)

. (Join-Path $PSScriptRoot 'build-common.ps1')

# "+" and not "-": in semantic versioning 2.2.0-dev is older than 2.2.0.
function Get-DevVersion([string]$Version) {
    try {
        $described = git describe --tags --long --abbrev=7 --match 'v[0-9]*'
        Assert-Native 'git describe failed'
        if ($described -notmatch '-(\d+)-g([0-9a-f]+)$') { throw "unexpected git describe output: $described" }
        $dev = "$Version+dev.$($Matches[1]).$($Matches[2])"
        $status = git status --porcelain
        Assert-Native 'git status failed'
        if ($status) { $dev += '.modified' }
        return $dev
    } catch {
        Write-Step WARN "Could not read the commit from Git ($($_.Exception.Message)), using $Version+dev"
        return "$Version+dev"
    }
}

Push-Location (Split-Path -Parent $PSScriptRoot)
try {
    $version = Get-BuildVersion
    if (-not $ReleaseVersion) {
        $version = Get-DevVersion $version
        Write-Step BUILD "Development version: $version"
    }
    New-Resources $version
    New-Item -ItemType Directory -Force $SandboxDir | Out-Null
    Invoke-GoBuild $version "$SandboxDir\RestoreSafe.exe"

    Write-Host ''
    Write-Step OK "Successfully compiled: $(Join-Path (Get-Location) "$SandboxDir\RestoreSafe.exe")"
    Write-Host ''
} catch {
    Write-Step ERROR $_.Exception.Message
    exit 1
} finally {
    Pop-Location
}
