#!/bin/bash
# Write the release notes of a version to standard output: the ways to install the
# version, then its section of CHANGELOG.md. With --since, the notes hold the section of
# every version after the previous release too, in the order of the changelog: a version
# which was not published on its own is told with the version which ships it. The script
# fails when the changelog has no section for a version it is asked for, so that a
# workflow which publishes stops before it does.
#
# Usage: scripts/release-notes.sh [--since <version>] <version>
#        scripts/release-notes.sh --latest-version   the newest version of the changelog
#
#        --since <version>   the previous release. Its section is left out; the section
#                            of every version after it is written, under its own heading

set -euo pipefail

CHANGELOG="${CHANGELOG:-CHANGELOG.md}"
SINCE=""
LATEST=""

usage() {
    echo "usage: $0 [--since <version>] <version>" >&2
    exit 2
}

case "${1:-}" in
    --latest-version) LATEST=1 ;;
    --since)
        # The previous release and the version follow the option
        [ -n "${3:-}" ] || usage
        SINCE="${2#v}"
        set -- "$3"
        ;;
    -*) usage ;;
esac

VERSION="${1:-}"
VERSION="${VERSION#v}"
if [ -z "$LATEST" ] && [ -z "$VERSION" ]; then
    usage
fi

# The sections of the changelog. The heading of a section is "## [vX.Y.Z] - date" and the
# section ends at the next heading. With LATEST set, only the newest version is written,
# the way its heading writes it. With SINCE set, the sections of every version after that
# one are written too, each under its own heading, until the changelog reaches that version
# again. The blank lines around a section are left out
sections() {
    awk -v version="$VERSION" -v since="$SINCE" -v latest="$LATEST" -v changelog="$CHANGELOG" '
        { sub(/\r$/, "") }
        /^## \[/ {
            heading = $0
            sub(/^## \[/, "", heading)
            sub(/\].*/, "", heading)
            if (latest) {
                if (heading ~ /^v[0-9]+\.[0-9]+\.[0-9]+$/) { print heading; exit }
                next
            }
            sub(/^v/, "", heading)
            if (found && (since == "" || heading == since)) { met = 1; exit }
            if (!found && heading != version) next
            if (found) printf "\n## v%s\n\n", heading
            found = 1
            blanks = ""
            written = 0
            next
        }
        found && NF { print blanks $0; blanks = ""; written = 1 }
        found && !NF && written { blanks = blanks "\n" }
        END {
            if (!latest && found && since != "" && !met) {
                print changelog " has no section for " since ", the previous release" > "/dev/stderr"
                exit 1
            }
        }
    ' "$CHANGELOG"
}

if [ -n "$LATEST" ]; then
    VERSION=$(sections)
    if [ -z "$VERSION" ]; then
        echo "$CHANGELOG has no section of a version" >&2
        exit 1
    fi
    echo "$VERSION"
    exit 0
fi

NOTES=$(sections)

if [ -z "${NOTES//[[:space:]]/}" ]; then
    echo "$CHANGELOG has no section for $VERSION" >&2
    exit 1
fi

SPAN=""
if [ -n "$SINCE" ]; then
    SPAN="The notes tell every version after v$SINCE, the previous release, in the order of the changelog.

"
fi

cat <<EOF
## Installation

\`\`\`bash
npx @mehmetsenol/gorev-mcp-server@$VERSION
\`\`\`

The binaries of the version and \`checksums.txt\` are attached to this release.

${SPAN}## v$VERSION

$NOTES
EOF
