# RestoreSafe development build
# Compiles sandbox\RestoreSafe.exe for manual testing, with the same
# resources, flags and version as build-release.ps1 (both use
# build-common.ps1). It doesn't touch dist\: the release archive and its
# checksum are left as they are. Releases are built with build-release.ps1.
#
#   .\scripts\build-dev.ps1

. (Join-Path $PSScriptRoot 'build-common.ps1')

Push-Location (Split-Path -Parent $PSScriptRoot)
try {
    New-Resources
    $version = Get-BuildVersion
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
