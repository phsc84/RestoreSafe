# What build-common.ps1, build-dev.ps1 and build-release.ps1 need to know
# about RestoreSafe. Those three are the same in all three programs.

$AppName = 'RestoreSafe'
$ExeName = 'RestoreSafe.exe'
$ResourceDir = 'cmd\restoresafe'
$ZipFiles = @('config-SAMPLE.yaml') # beside the program and its licences

# -H=windowsgui: a window application; no console window opens.
function Invoke-AppBuild([string]$Version, [string]$Dir) {
    Invoke-GoBuild './cmd/restoresafe' "$Dir\$ExeName" "-H=windowsgui -X github.com/phsc84/restoresafe/internal/buildinfo.Version=$Version"
}

# RestoreSafe holds no third-party code beside its Go modules that needs a
# text of its own: THIRD_PARTY_LICENSES has it.
function Copy-AppLicenses([string]$Dir) { }
