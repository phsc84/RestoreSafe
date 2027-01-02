# What build-common.ps1, build-dev.ps1 and build-release.ps1 need to know
# about RestoreSafe. Those three are the same in all three programs.

$AppName = 'RestoreSafe'
$ExeName = 'RestoreSafe.exe'
$ResourceDir = 'cmd\restoresafe'
$ZipFiles = @('config-SAMPLE.yaml') # beside the program and its licences

# Every config-SAMPLE.yaml that was released is kept, so that later versions
# know its values and comments: a release (a version without +dev) needs its own.
function Assert-SampleKept([string]$Version) {
    if ($Version -notmatch '^\d+\.\d+\.\d+$') { return }
    $hash = (Get-FileHash config-SAMPLE.yaml).Hash
    $kept = Get-ChildItem 'internal\config\samples\*.yaml' | Where-Object { (Get-FileHash $_.FullName).Hash -eq $hash }
    if (-not $kept) {
        throw "config-SAMPLE.yaml has changed: copy it to internal\config\samples\$Version.yaml first"
    }
}

# -H=windowsgui: a window application; no console window opens.
function Invoke-AppBuild([string]$Version, [string]$Dir) {
    Assert-SampleKept $Version
    Invoke-GoBuild './cmd/restoresafe' "$Dir\$ExeName" "-H=windowsgui -X github.com/phsc84/restoresafe/internal/buildinfo.Version=$Version"
}

# RestoreSafe holds no third-party code beside its Go modules that needs a
# text of its own: THIRD_PARTY_LICENSES has it.
function Copy-AppLicenses([string]$Dir) { }
