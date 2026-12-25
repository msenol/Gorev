# Tries install.ps1 the way the README tells a user to run it, in the shell which
# runs this script: "irm ... | iex". The binary it installs answers "version" with
# the latest release, and a failed install leaves the shell and the installed
# binary as they were.
#
# Usage: powershell -File scripts/test-install.ps1 -Latest vX.Y.Z [-InstallDir dir]
#
#        The shell is the one which runs this file: Windows PowerShell 5.1 as
#        "powershell", PowerShell 7 as "pwsh". The binary is installed in a scratch
#        directory, under RUNNER_TEMP or TEMP, unless InstallDir names one. The script
#        fails with an error which names what it found

param(
    [Parameter(Mandatory = $true)]
    [string]$Latest,
    [string]$InstallDir = $(if ($env:RUNNER_TEMP) {
        Join-Path $env:RUNNER_TEMP "gorev-install"
    } else {
        Join-Path $env:TEMP "gorev-install"
    })
)

$installScript = Join-Path (Split-Path $PSScriptRoot -Parent) "install.ps1"
$binary = Join-Path $InstallDir "gorev.exe"

# The text of the script, read the way irm gives it
function Read-InstallScript {
    Get-Content $installScript -Raw -Encoding UTF8
}

# The install takes the latest release: no VERSION is set
Remove-Item Env:VERSION -ErrorAction SilentlyContinue
$env:INSTALL_DIR = $InstallDir
Invoke-Expression (Read-InstallScript)

$shown = & $binary version | Select-Object -First 1
if ($shown -ne "Gorev $Latest") {
    throw "gorev.exe printed '$shown'; the latest release is $Latest"
}

# A VERSION which no release has fails the download. A shell starts with
# ErrorActionPreference Continue, so that is the baseline here
$ErrorActionPreference = "Continue"
$env:VERSION = "v0.0.0-no-release"
$failed = $false
try {
    Invoke-Expression (Read-InstallScript)
} catch {
    $failed = $true
}
if (!$failed) {
    throw "The install of v0.0.0-no-release did not fail"
}
$changed = @()
if ($ErrorActionPreference -ne "Continue" -or $REPO) {
    $changed += "its settings"
}
$shown = & $binary version 2>&1 | Select-Object -First 1
if ($shown -ne "Gorev $Latest") {
    $changed += "the installed binary, which answers '$shown'"
}
if ($changed) {
    throw "The failed install left the shell changed: $($changed -join ' and ')"
}

Write-Host "install.ps1 is fine in PowerShell $($PSVersionTable.PSVersion)"
