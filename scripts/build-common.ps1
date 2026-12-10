# Shared steps of build-dev.ps1 and build-release.ps1, dot-sourced by both,
# so the two builds use the same resources, flags and version.
# Compatible with Windows PowerShell 5.1 and PowerShell 7.

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

$VersionInfo = 'build\versioninfo.json'
$SandboxDir = 'sandbox'

function Write-Step([string]$Tag, [string]$Message) {
    Write-Host "[$Tag] $Message"
}

# $ErrorActionPreference doesn't cover native programs: check the exit code.
function Assert-Native([string]$Message) {
    if ($LASTEXITCODE -ne 0) { throw $Message }
}

function New-Resources {
    Write-Step BUILD 'Generate resources (icon, manifest, version information)...'
    go tool goversioninfo -64 -o cmd/restoresafe/resource.syso $VersionInfo
    Assert-Native 'goversioninfo failed'
}

function Get-BuildVersion {
    Write-Step BUILD "Extract version from $VersionInfo..."
    # Strict mode throws on a missing property: that is the fallback too.
    $version = $null
    try { $version = (Get-Content $VersionInfo -Raw | ConvertFrom-Json).StringFileInfo.ProductVersion } catch { }
    if (-not $version) {
        Write-Step WARN 'Could not extract version, using fallback'
        $version = 'dev'
    }
    Write-Step BUILD "Version: $version"
    return $version
}

# -H=windowsgui: a window application; no console window opens.
function Invoke-GoBuild([string]$Version, [string]$Output) {
    Write-Step BUILD 'Compile RestoreSafe.exe...'
    # The script runs in the caller's session: restore its environment after.
    $saved = @{}
    $goEnv = @{ GOOS = 'windows'; GOARCH = 'amd64'; CGO_ENABLED = '0' }
    foreach ($name in $goEnv.Keys) {
        $saved[$name] = [Environment]::GetEnvironmentVariable($name)
        [Environment]::SetEnvironmentVariable($name, $goEnv[$name])
    }
    try {
        $ldflags = "-s -w -H=windowsgui -X github.com/phsc84/restoresafe/internal/buildinfo.Version=$Version"
        go build -trimpath "-ldflags=$ldflags" -o $Output ./cmd/restoresafe
        Assert-Native 'Compilation failed'
    } finally {
        foreach ($name in $saved.Keys) { [Environment]::SetEnvironmentVariable($name, $saved[$name]) }
    }
}
