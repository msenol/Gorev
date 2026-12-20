#!/bin/bash
# Build the binary of the server for one platform, with the version, the build time and
# the commit in it. The Web UI has to be built first: the binary embeds it.
#
# Usage: scripts/build-binary.sh <version> <goos> <goarch> <output>

set -euo pipefail

if [ "$#" -ne 4 ]; then
    echo "usage: $0 <version> <goos> <goarch> <output>" >&2
    exit 2
fi

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUTPUT="$4"
if [[ "$OUTPUT" != /* ]]; then
    OUTPUT="$ROOT/$OUTPUT"
fi

# The SQLite driver is pure Go, so no binary needs a C compiler
cd "$ROOT/gorev-mcpserver"
GOOS="$2" GOARCH="$3" CGO_ENABLED=0 go build \
    -ldflags "-s -w -X main.version=$1 -X main.buildTime=$(date -u +%Y-%m-%dT%H:%M:%SZ) -X main.gitCommit=${GITHUB_SHA:-$(git rev-parse HEAD)}" \
    -o "$OUTPUT" ./cmd/gorev
