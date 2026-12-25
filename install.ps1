# Gorev Windows Installation Script
# https://github.com/msenol/Gorev
#
# Downloads the binary of a release and installs it in INSTALL_DIR. The release
# is the latest one, or the one VERSION names (v0.18.1). The binary embeds the
# Web UI and the migrations, so it needs nothing else.
#
# The README runs the script as "irm ... | iex", in the shell of the user. So it
# runs in a scope of its own, and ends with an error, never with exit: the shell
# stays open, with its settings and its variables as they were

& {
    $ErrorActionPreference = "Stop"
    # Windows PowerShell draws a progress bar for every chunk of a download, which
    # makes a large one slow
    $ProgressPreference = "SilentlyContinue"

    # Variables
    $REPO = "msenol/Gorev"
    $INSTALL_DIR = if ($env:INSTALL_DIR) { $env:INSTALL_DIR } else { "$env:LOCALAPPDATA\Programs\gorev" }

    # The release: the one VERSION names, or the latest one
    $VERSION = $env:VERSION
    if (!$VERSION) {
        try {
            $VERSION = (Invoke-RestMethod -Uri "https://api.github.com/repos/$REPO/releases/latest").tag_name
        } catch {
            throw "The latest release of Gorev could not be read from GitHub. Name one, as `$env:VERSION=`"v0.18.1`": $_"
        }
    }
    $VERSION = "v" + $VERSION.TrimStart('v')

    Write-Host "Installing Gorev $VERSION..." -ForegroundColor Green
    Write-Host "Install directory: $INSTALL_DIR"

    # Create directory
    New-Item -ItemType Directory -Force -Path $INSTALL_DIR | Out-Null

    # Download binary. It lands in a file of its own, named after the process so that
    # two installs at once do not share it, and answers "version" before it replaces the
    # installed one: a failed install leaves that binary as it is and no part of the
    # download behind. Windows PowerShell ends a download which the server closed early
    # without an error: the answer to "version" is what tells
    $BINARY_URL = "https://github.com/$REPO/releases/download/$VERSION/gorev-windows-amd64.exe"
    $BINARY_PATH = "$INSTALL_DIR\gorev.exe"
    $DOWNLOAD_PATH = "$INSTALL_DIR\gorev.$PID.download.exe"

    Write-Host "Downloading binary..." -ForegroundColor Yellow
    try {
        try {
            Invoke-WebRequest -Uri $BINARY_URL -OutFile $DOWNLOAD_PATH -UseBasicParsing
        } catch {
            throw "Failed to download binary: $_"
        }
        $answer = & $DOWNLOAD_PATH version | Select-Object -First 1
        if ($answer -ne "Gorev $VERSION") {
            throw "The downloaded binary is not the release $VERSION`: it answered '$answer' to version"
        }
        Move-Item -Path $DOWNLOAD_PATH -Destination $BINARY_PATH -Force
    } finally {
        Remove-Item -Path $DOWNLOAD_PATH -Force -ErrorAction SilentlyContinue
    }

    # The installer of an older version left a wrapper and set GOREV_ROOT: the binary
    # needs neither
    Remove-Item -Path "$INSTALL_DIR\gorev.bat" -Force -ErrorAction SilentlyContinue
    [Environment]::SetEnvironmentVariable("GOREV_ROOT", $null, "User")

    # Add to PATH if not already there
    $PATH = [Environment]::GetEnvironmentVariable("PATH", "User")
    if ($PATH -notlike "*$INSTALL_DIR*") {
        Write-Host "Adding to PATH..." -ForegroundColor Yellow
        [Environment]::SetEnvironmentVariable("PATH", "$PATH;$INSTALL_DIR", "User")
        $env:PATH = "$env:PATH;$INSTALL_DIR"
    }

    Write-Host "`nGorev installed successfully!" -ForegroundColor Green
    Write-Host ""
    Write-Host "Installed: $BINARY_PATH"
    Write-Host ""
    Write-Host "Run 'gorev version' to verify installation"
    Write-Host "Run 'gorev help' to see available commands"
    Write-Host ""
    Write-Host "NOTE: You may need to restart your terminal for PATH changes to take effect."
}
