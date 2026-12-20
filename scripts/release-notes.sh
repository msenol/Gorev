#!/bin/bash
# Write the release notes of a version to standard output: the ways to install the
# version, then its section of CHANGELOG.md. The script fails when the changelog has
# no section for the version, so that a workflow which publishes stops before it does.
#
# Usage: scripts/release-notes.sh v0.18.0       the notes of a version
#        scripts/release-notes.sh --latest-version   the newest version of the changelog

set -euo pipefail

VERSION="${1#v}"
CHANGELOG="${CHANGELOG:-CHANGELOG.md}"

# The newest version is the first heading of a version in the file
if [ "${1:-}" = "--latest-version" ]; then
    VERSION=$(awk '/^## \[v[0-9]+\.[0-9]+\.[0-9]+\]/ { sub(/^## \[/, ""); sub(/\].*/, ""); print; exit }' "$CHANGELOG" | tr -d '\r')
    if [ -z "$VERSION" ]; then
        echo "$CHANGELOG has no section of a version" >&2
        exit 1
    fi
    echo "$VERSION"
    exit 0
fi

if [ -z "$VERSION" ]; then
    echo "usage: $0 <version>" >&2
    exit 2
fi

# The heading of a section is "## [vX.Y.Z] - date"; the section ends at the next one
NOTES=$(awk -v version="$VERSION" '
    BEGIN { dots = version; gsub(/\./, "\\.", dots) }
    $0 ~ "^## \\[v?" dots "\\]" { found = 1; next }
    found && /^## \[/ { exit }
    found { print }
' "$CHANGELOG" | tr -d '\r')

if [ -z "${NOTES//[[:space:]]/}" ]; then
    echo "$CHANGELOG has no section for $VERSION" >&2
    exit 1
fi

cat <<EOF
## Installation

\`\`\`bash
npx @mehmetsenol/gorev-mcp-server@$VERSION
\`\`\`

The binaries of the version and \`checksums.txt\` are attached to this release.

$NOTES
EOF
