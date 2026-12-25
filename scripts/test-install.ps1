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
# changes nothing. Everything it left behind is named at once
function Assert-FailedInstall($text, $what) {
    $ErrorActionPreference = "Continue"
    $failed = $false
    try {
        Invoke-Expression $text
    } catch {
        $failed = $true
    }
    $found = @()
    if (!$failed) {
        $found += "did not fail"
    }
    if ($ErrorActionPreference -ne "Continue" -or $REPO) {
        $found += "left its settings or its variables in the shell"
    }
    $answer = & $script:binary version 2>&1 | Select-Object -First 1
    if ($answer -ne "Gorev $Latest") {
        $found += "changed the installed binary, which answers '$answer'"
    }
    if ($found) {
        throw "$what $($found -join ' and ')"
    }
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

# A download which ends in the middle of the file. A server of the test answers
# with a length its body does not reach, and the text of the script names it in
# place of GitHub. The job which listens writes a file once it listens
$probe = New-Object System.Net.Sockets.TcpListener([System.Net.IPAddress]::Loopback, 0)
$probe.Start()
$port = $probe.LocalEndpoint.Port
$probe.Stop()
$listens = Join-Path $InstallDir "the-server-listens"
Remove-Item $listens -ErrorAction SilentlyContinue
$server = Start-Job -ArgumentList $port, $listens -ScriptBlock {
    param($Port, $Listens)
    $listener = New-Object System.Net.Sockets.TcpListener([System.Net.IPAddress]::Loopback, $Port)
    $listener.Start()
    New-Item -ItemType File -Path $Listens -Force | Out-Null
    $client = $listener.AcceptTcpClient()
    $stream = $client.GetStream()
    $buffer = New-Object byte[] 4096
    $request = ""
    do {
        $read = $stream.Read($buffer, 0, $buffer.Length)
        $request += [System.Text.Encoding]::ASCII.GetString($buffer, 0, $read)
    } while ($read -gt 0 -and -not $request.EndsWith("`r`n`r`n"))
    $headers = [System.Text.Encoding]::ASCII.GetBytes("HTTP/1.1 200 OK`r`nContent-Length: 1048576`r`nConnection: close`r`n`r`n")
    $stream.Write($headers, 0, $headers.Length)
    $stream.Write($buffer, 0, 16)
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
        throw "The server of the partial download did not start"
    }
    $partial = (Read-InstallScript).Replace('https://github.com/$REPO/releases/download/', "http://127.0.0.1:$port/")
    if ($partial -eq (Read-InstallScript)) {
        throw "install.ps1 no longer names GitHub where the test replaces it"
    }
    Assert-FailedInstall $partial "A download which ends in the middle of the file"
} finally {
    Remove-Job -Job $server -Force -ErrorAction SilentlyContinue
}

Write-Host "install.ps1 is fine in PowerShell $($PSVersionTable.PSVersion)"
