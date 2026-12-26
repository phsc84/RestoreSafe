# Shared steps of build-dev.ps1 and build-release.ps1, dot-sourced by both,
# so the two builds use the same resources and flags.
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

# $ProductVersion replaces the product version of $VersionInfo in the
# properties of the exe; without it, $VersionInfo applies unchanged.
function New-Resources([string]$ProductVersion) {
    Write-Step BUILD 'Generate resources (icon, manifest, version information)...'
    $options = @('-64', '-o', 'cmd/restoresafe/resource.syso')
    if ($ProductVersion) { $options += "-product-version=$ProductVersion" }
    go tool goversioninfo $options $VersionInfo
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

# The licence texts that go with the exe: GPL-3.0, the list of third-party
# code, and the texts of the Go modules as built.
function New-Licenses([string]$Dir) {
    Write-Step BUILD "Write the licence texts to $Dir..."
    New-Item -ItemType Directory -Force $Dir | Out-Null
    Copy-Item -Force LICENSE, THIRD_PARTY_LICENSES $Dir
    go run ./tools/licences "$Dir\Go-modules.txt"
    Assert-Native 'Writing the licence texts failed'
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
