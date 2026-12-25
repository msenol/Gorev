# Tries install.ps1 the way the README tells a user to run it, in the shell which
# runs this script: "irm ... | iex". The binary it installs answers "version" with
# the latest release. A failed install leaves the shell as it was and the install
# directory as it was: a VERSION which no release has, and a download which the
# server closes before its end.
#
# Usage: powershell -File scripts/test-install.ps1 -Latest vX.Y.Z [-InstallDir dir]
#
#        The shell is the one which runs this file: Windows PowerShell 5.1 as
#        "powershell", PowerShell 7 as "pwsh". The binary is installed in a scratch
#        directory, under RUNNER_TEMP or TEMP, unless InstallDir names one; the PATH
#        of the user and GOREV_ROOT are put back as they were. The script fails with
#        an error which names everything it found

param(
    [Parameter(Mandatory = $true)]
    [string]$Latest,
    [string]$InstallDir = $(Join-Path $(if ($env:RUNNER_TEMP) { $env:RUNNER_TEMP } else { $env:TEMP }) "gorev-install")
)

# A shell starts with ErrorActionPreference Continue
$ErrorActionPreference = "Continue"
$installScript = Join-Path (Split-Path $PSScriptRoot -Parent) "install.ps1"
$binary = Join-Path $InstallDir "gorev.exe"

# The text of the script, read the way irm gives it
function Read-InstallScript {
    Get-Content $installScript -Raw -Encoding UTF8
}

# Runs the text of install.ps1 in a scope of its own, as "irm ... | iex" runs it in
# the shell of a user. Answers the error of an install which failed, and the
# variables the script left in that scope: a setting it changed is one of them. The
# variables of the function are declared before their names are written down, so that
# they are not taken for ones the script left
function Invoke-Install($text) {
    $failure = $null
    $names = $null
    $names = @(Get-Variable -Scope 0 | ForEach-Object Name)
    try {
        Invoke-Expression $text | Out-Host
    } catch {
        $failure = $_
    }
    [pscustomobject]@{
        Failure = $failure
        # A catch block leaves $_, and its other name, in the scope it runs in
        Left = @(Get-Variable -Scope 0 |
            Where-Object { $_.Name -notin $names -and $_.Name -notin "_", "PSItem" } | ForEach-Object Name)
    }
}

# A script may leave neither a setting nor a variable in the shell which ran it
function Get-ShellProblems($install) {
    if ($install.Left) {
        "left in the shell: $($install.Left -join ', ')"
    }
}

# The install directory, file by file with the hash of each
function Get-InstalledFiles {
    Get-ChildItem $InstallDir -File | Sort-Object Name |
        ForEach-Object { "$($_.Name) $((Get-FileHash $_.FullName -Algorithm SHA256).Hash)" }
}

# A failed install: its error is caught, as the shell of a user shows it, and it
# changes nothing. $installedFiles is what the install directory held before
function Assert-FailedInstall($text, $what) {
    $install = Invoke-Install $text
    $problems = @()
    if (!$install.Failure) {
        $problems += "did not fail"
    }
    $problems += Get-ShellProblems $install
    $change = @(Compare-Object $installedFiles @(Get-InstalledFiles) | ForEach-Object {
        if ($_.SideIndicator -eq "=>") { "it now holds '$($_.InputObject)'" } else { "it no longer holds '$($_.InputObject)'" }
    })
    if ($change) {
        $problems += "changed the install directory: $($change -join ', ')"
    }
    if ($problems) {
        throw "$what $($problems -join ' and ')"
    }
}

# A download which the server closes before its end. A server of the test answers
# with a length its body does not reach, and the text of the script names it in
# place of GitHub. The job which listens writes the port it listens on once it does
function Assert-PartialDownloadIsNotInstalled {
    $listens = Join-Path (Split-Path $InstallDir -Parent) "gorev-install-server.port"
    Remove-Item $listens -ErrorAction SilentlyContinue
    $server = Start-Job -ArgumentList $listens -ScriptBlock {
        param($PortFile)
        $listener = New-Object System.Net.Sockets.TcpListener([System.Net.IPAddress]::Loopback, 0)
        $listener.Start()
        # The file appears under its name once it holds the port
        Set-Content -Path "$PortFile.writing" -Value $listener.LocalEndpoint.Port
        Move-Item -Path "$PortFile.writing" -Destination $PortFile
        $client = $listener.AcceptTcpClient()
        $stream = $client.GetStream()
        # The request ends with an empty line
        $reader = New-Object System.IO.StreamReader($stream)
        while ($reader.ReadLine()) { }
        $headers = [System.Text.Encoding]::ASCII.GetBytes("HTTP/1.1 200 OK`r`nContent-Length: 1048576`r`nConnection: close`r`n`r`n")
        $stream.Write($headers, 0, $headers.Length)
        $body = New-Object byte[] 16
        $stream.Write($body, 0, $body.Length)
        $stream.Close()
        $client.Close()
        $listener.Stop()
    }
    try {
        $deadline = (Get-Date).AddSeconds(30)
        while (!(Test-Path $listens) -and (Get-Date) -lt $deadline) {
            Start-Sleep -Milliseconds 100
        }
        if (!(Test-Path $listens)) {
            throw "The server of the test did not start"
        }
        $original = Read-InstallScript
        $partial = $original.Replace('https://github.com/$REPO/releases/download/', "http://127.0.0.1:$(Get-Content $listens)/")
        if ($partial -eq $original) {
            throw "install.ps1 no longer names GitHub where the test replaces it"
        }
        Assert-FailedInstall $partial "A download which the server closes before its end"
    } finally {
        Remove-Job -Job $server -Force -ErrorAction SilentlyContinue
        Remove-Item $listens, "$listens.writing" -ErrorAction SilentlyContinue
    }
}

# The test is tried on a script which leaves a setting and a variable behind: an
# install which leaves either is seen only while these are
$control = Invoke-Install '$ErrorActionPreference = "Stop"; $gorevControlLeftThis = 1'
if (@(Compare-Object @("ErrorActionPreference", "gorevControlLeftThis") $control.Left)) {
    throw "The test does not see what a script leaves in the shell: it saw '$($control.Left -join ', ')'"
}

# The install adds the install directory to the PATH of the user and clears GOREV_ROOT
# there: both are put back once the script ends, on a machine which is kept
$userPath = [Environment]::GetEnvironmentVariable("PATH", "User")
$gorevRoot = [Environment]::GetEnvironmentVariable("GOREV_ROOT", "User")
try {
    # The install takes the latest release: no VERSION is set
    Remove-Item Env:VERSION -ErrorAction SilentlyContinue
    $env:INSTALL_DIR = $InstallDir
    $install = Invoke-Install (Read-InstallScript)

    # The binary runs once, to be the latest release. What the directory holds from
    # here on is what a failed install has to leave
    $problems = @()
    if ($install.Failure) {
        $problems += "failed: $($install.Failure)"
    }
    $problems += Get-ShellProblems $install
    $answer = & $binary version | Select-Object -First 1
    if ($answer -ne "Gorev $Latest") {
        $problems += "installed a binary which answers '$answer' to version, where the latest release is $Latest"
    }
    if ($problems) {
        throw "The install $($problems -join ' and ')"
    }
    $installedFiles = @(Get-InstalledFiles)

    # A VERSION which no release has fails the download
    $env:VERSION = "v0.0.0-no-release"
    Assert-FailedInstall (Read-InstallScript) "The install of $env:VERSION"

    # A download of the latest release, which the server closes before its end
    Remove-Item Env:VERSION -ErrorAction SilentlyContinue
    Assert-PartialDownloadIsNotInstalled
} finally {
    [Environment]::SetEnvironmentVariable("PATH", $userPath, "User")
    [Environment]::SetEnvironmentVariable("GOREV_ROOT", $gorevRoot, "User")
}

Write-Host "install.ps1 is fine in PowerShell $($PSVersionTable.PSVersion)"
