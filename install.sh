#!/bin/bash
#
# Gorev Installation Script
# https://github.com/msenol/Gorev
#
# Downloads the binary of a release for this machine and installs it in
# INSTALL_DIR. The release is the latest one, or the one VERSION names (v0.18.1).
# The binary embeds the Web UI and the migrations, so it needs nothing else.
# Windows has install.ps1.

set -e

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Variables
REPO="msenol/Gorev"
INSTALL_DIR="${INSTALL_DIR:-/usr/local/bin}"

# Detect OS and Architecture
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
case "$OS" in
    linux|darwin) ;;
    *)
        echo -e "${RED}This script installs Gorev on Linux and macOS. On Windows, run install.ps1 in PowerShell${NC}"
        exit 1
        ;;
esac

# Map architecture names
ARCH=$(uname -m)
case $ARCH in
    x86_64|amd64)
        ARCH="amd64"
        ;;
    aarch64|arm64)
        ARCH="arm64"
        ;;
    *)
        echo -e "${RED}Unsupported architecture: $ARCH${NC}"
        exit 1
        ;;
esac

# The release: the one VERSION names, or the latest one
if [ -z "${VERSION:-}" ]; then
    VERSION=$(curl -fsSL -H "Accept: application/vnd.github+json" \
        "https://api.github.com/repos/${REPO}/releases/latest" 2>/dev/null |
        grep -m1 '"tag_name"' | sed 's/.*"tag_name": *"\([^"]*\)".*/\1/') || true
fi
if [ -z "${VERSION:-}" ]; then
    echo -e "${RED}The latest release of Gorev was not found. Name one, as VERSION=v0.18.1${NC}"
    exit 1
fi
VERSION="v${VERSION#v}"

# Set binary name
BINARY_NAME="gorev-${OS}-${ARCH}"

echo -e "${GREEN}Installing Gorev ${VERSION}...${NC}"
echo "OS: $OS"
echo "Architecture: $ARCH"
echo "Binary: $BINARY_NAME"
echo "Install directory: $INSTALL_DIR"

# Create temp directory
TEMP_DIR=$(mktemp -d)
trap 'rm -rf "$TEMP_DIR"' EXIT

# Download binary
DOWNLOAD_URL="https://github.com/${REPO}/releases/download/${VERSION}/${BINARY_NAME}"
echo -e "${YELLOW}Downloading from ${DOWNLOAD_URL}...${NC}"
curl -fL -o "$TEMP_DIR/gorev" "$DOWNLOAD_URL" || {
    echo -e "${RED}Failed to download gorev${NC}"
    exit 1
}
chmod +x "$TEMP_DIR/gorev"

# Verify the binary runs
echo -e "${YELLOW}Verifying binary...${NC}"
"$TEMP_DIR/gorev" version || {
    echo -e "${RED}Binary verification failed${NC}"
    exit 1
}

# Install binary. The installer of an older version left a gorev.bin next to a
# wrapper named gorev: neither is needed
echo -e "${YELLOW}Installing binary to ${INSTALL_DIR}...${NC}"
if [ -w "$INSTALL_DIR" ]; then
    cp "$TEMP_DIR/gorev" "$INSTALL_DIR/gorev"
    rm -f "$INSTALL_DIR/gorev.bin"
else
    sudo cp "$TEMP_DIR/gorev" "$INSTALL_DIR/gorev" || {
        echo -e "${RED}Failed to install gorev. Try with sudo or change INSTALL_DIR${NC}"
        exit 1
    }
    sudo rm -f "$INSTALL_DIR/gorev.bin"
fi

echo -e "${GREEN}✓ Gorev installed successfully!${NC}"
echo ""
echo "Installed: $INSTALL_DIR/gorev"
echo ""
echo "Run 'gorev version' to verify installation"
echo "Run 'gorev help' to see available commands"
echo ""
echo "To connect an assistant to Gorev, see:"
echo "https://github.com/${REPO}/blob/main/docs/guides/getting-started/installation.md"
