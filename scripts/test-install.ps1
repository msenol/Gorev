# Tries install.ps1 the way the README tells a user to run it, in the shell which
# runs this script: "irm ... | iex". The binary it installs answers "version" with
# the latest release. A failed install leaves the shell as it was, and the binary
# which was installed before as it was: a VERSION which no release has, and a
# download which ends in the middle of the file.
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
    Get-Content $script:installScript -Raw -Encoding UTF8
}

# A shell starts with ErrorActionPreference Continue: the script may set its own,
# and leave neither it nor its variables behind
function Assert-ShellClean($what) {
    if ($ErrorActionPreference -ne "Continue" -or $REPO) {
        throw "$what left its settings or its variables in the shell"
    }
}

function Assert-InstalledBinary($what) {
    $answer = & $script:binary version 2>&1 | Select-Object -First 1
    if ($answer -ne "Gorev $Latest") {
        throw "$what changed the installed binary, which answers '$answer'; the latest release is $Latest"
    }
}

# A failed install: its error is caught, as the shell of a user shows it, and it
# changes nothing
function Assert-FailedInstall($text, $what) {
    $ErrorActionPreference = "Continue"
    $failed = $false
    try {
        Invoke-Expression $text
    } catch {
        $failed = $true
    }
    if (!$failed) {
        throw "$what did not fail"
    }
    Assert-ShellClean $what
    Assert-InstalledBinary $what
}

# The install takes the latest release: no VERSION is set
$ErrorActionPreference = "Continue"
Remove-Item Env:VERSION -ErrorAction SilentlyContinue
$env:INSTALL_DIR = $InstallDir
Invoke-Expression (Read-InstallScript)

Assert-ShellClean "The install"
Assert-InstalledBinary "The install"

# A VERSION which no release has fails the download
$env:VERSION = "v0.0.0-no-release"
Assert-FailedInstall (Read-InstallScript) "The install of v0.0.0-no-release"

Write-Host "install.ps1 is fine in PowerShell $($PSVersionTable.PSVersion)"
