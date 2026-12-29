# Markdown Linting Guide

**Version:** v0.19.0 | **Last Updated:** December 26, 2026

This document describes the markdown linting setup for Gorev project documentation.

---

## Overview

Gorev uses [markdownlint-cli](https://github.com/igorshubovych/markdownlint-cli) to enforce consistent
markdown formatting across all documentation files. The root `package.json` carries `markdownlint-cli` (`^0.37.0`)
as a devDependency, and the CI workflow runs `npm run lint:md:check`.

**Configuration File:** `.markdownlint.json`
**Ignore File:** `.markdownlintignore`
**Linting Scripts:** `scripts/lint-docs.sh` and `scripts/validate-docs.sh`

---

## Installation

### Project Installation (Recommended)

```bash
npm ci
```

`npm ci` at the repository root installs the tools of the root `package.json`: `markdownlint-cli`, `cspell` and
`markdown-link-check`. `npm run lint:md:check` and `scripts/validate-docs.sh` use this local copy.

### Global Installation

`scripts/lint-docs.sh` looks for a `markdownlint` command on `PATH`, so install it globally when using that script:

```bash
npm install -g markdownlint-cli
```

### Local Usage (npx)

```bash
npx --no-install markdownlint '**/*.md' --config .markdownlint.json
```

---

## Usage

### Check All Documentation

```bash
npm run lint:md:check
```

`npm run lint:md:check` is what CI runs. It calls
`markdownlint '**/*.md' --ignore node_modules --ignore .git --config .markdownlint.json`. The wrapper scripts also
work:

```bash
./scripts/lint-docs.sh
./scripts/validate-docs.sh
```

### Auto-Fix Issues

```bash
npm run lint:md:fix
```

Or `./scripts/lint-docs.sh --fix` / `./scripts/validate-docs.sh --fix`.

---

## Configuration Rules

### Enabled Rules

`"default": true` enables every markdownlint rule; the file then configures these ones:

| Rule | Description | Setting |
|------|-------------|---------|
| MD001 | Heading levels increment by one | ✅ Enabled |
| MD003 | Heading style | ATX (`#` style) |
| MD004 | Unordered list style | Dash (`-`) |
| MD007 | List indentation | 2 spaces |
| MD009 | Trailing spaces | 0 or 2 (2 for a line break) |
| MD012 | Multiple blank lines | Max 2 consecutive |
| MD013 | Line length | 120 for prose, headings and code blocks; tables exempt |
| MD022 | Blank lines around headings | 1 line above/below |
| MD024 | Duplicate headings | Siblings only; different nesting allowed |
| MD025 | Single top-level heading | Front matter `title` not counted (`front_matter_title: ""`) |
| MD026 | Trailing punctuation in headings | `.,;:!?` |
| MD029 | Ordered list numbering | Ordered (`1`, `2`, `3`) |
| MD032 | Blank lines around lists | Required |
| MD033 | Inline HTML | Only the allowed elements listed below |
| MD040 | Code block language | Required |
| MD041 | First line top-level heading | Required |
| MD046 | Code block style | Fenced (```) |
| MD047 | File end newline | Required |
| MD048 | Code fence style | Backtick |
| MD049 | Emphasis style | Asterisk |
| MD050 | Strong emphasis style | Asterisk |

### Disabled Rules

| Rule | Reason |
|------|--------|
| MD034 | Bare URLs allowed (useful for references) |
| MD036 | Emphasis as heading allowed (stylistic choice) |
| MD051 | Link fragments not validated (too strict) |

### Allowed HTML Elements

The following HTML elements are permitted in markdown files:

- `<br>` - Line breaks
- `<details>`, `<summary>` - Collapsible sections
- `<sup>`, `<sub>` - Superscript/subscript
- `<div>` - Container elements
- `<img>`, `<a>` - Images and links (when markdown syntax insufficient)
- `<b>` - Bold text (when markdown insufficient)
- `<kbd>` - Keyboard shortcuts

---

## Common Issues and Fixes

### MD040: Missing Code Block Language

**Problem:**

````markdown
```
code here
```
````

**Fix:**

````markdown
```bash
code here
```
````

### MD013: Line Too Long

**Problem:** a prose line, heading or code block line longer than 120 characters. Table rows are skipped
(`"tables": false`). A line with no whitespace after the 120th character and a line whose only content is a link or
an image are skipped as well; link reference definitions are skipped too. For display, the long line is shown in a
table row (which MD013 does not check):

| A 137-character line |
| -------------------- |
| This is a very long line that exceeds 120 characters and should be broken into multiple lines for better readability and maintainability. |

**Fix:** wrap prose at natural sentence boundaries, 120 columns at most:

```markdown
This is a very long line that exceeds 120 characters and should be broken
into multiple lines for better readability and maintainability.
```

### MD022: Missing Blank Lines Around Headings

**Problem:**

```markdown
Some text here
## Heading
More text
```

**Fix:**

```markdown
Some text here

## Heading

More text
```

### MD047: Missing Final Newline

**Problem:**

```markdown
Last line without newline
```

**Fix:**

```markdown
Last line with newline

```

---

## CI/CD Integration

### GitHub Actions Workflow

`.github/workflows/docs-quality.yml` runs on pushes to `main` and `develop`, on every pull request and by
`workflow_dispatch`, with Node.js 22 (`NODE_VERSION: '22'`). Its jobs:

- **lint-markdown**: `npm ci`, then `npm run lint:md:check`
- **check-links**: `./scripts/check-links.sh`, which reads the links between the pages of the repository next to
  the page which holds each one and fails on a link which leads nowhere; then `npm run docs:links`
  (`markdown-link-check docs/**/*.md`, with `continue-on-error: true`), and external checks of `README.md` and
  `docs/README.md` with `npx markdown-link-check ... || true`
- **spell-check**: `npm run docs:spelling` (`cspell '**/*.md'` with `cspell.json`)
- **version-consistency**: `./scripts/validate-docs.sh --versions --verbose`, then
  `scripts/release-notes.sh --latest-version` and `scripts/release-notes.sh "$VERSION"` to check that the release
  notes of the newest version can be read from `CHANGELOG.md`
- **documentation-structure**: checks a list of required files, including `.markdownlint.json` and `cspell.json`
- **comprehensive-quality-check**: runs `./scripts/validate-docs.sh --verbose` (with `continue-on-error: true`) and
  uploads `quality-report.md` as an artifact

The lint job's main steps are:

```yaml
- name: Setup Node.js
  uses: actions/setup-node@v4
  with:
    node-version: '22'
    cache: 'npm'

- name: Install dependencies
  run: npm ci

- name: Run markdown linting
  run: npm run lint:md:check
```

### Pre-commit Hook Example

If you want a local hook, this example uses the root `npm` scripts:

```bash
#!/bin/bash
# .git/hooks/pre-commit

echo "Running markdown linter..."
npm run lint:md:check

if [ $? -ne 0 ]; then
    echo "Markdown linting failed. Run 'npm run lint:md:fix' to auto-fix."
    exit 1
fi
```

---

## Best Practices

### 1. Run Before Committing

Always lint your markdown changes before committing:

```bash
# Check for issues
npm run lint:md:check

# Auto-fix what can be fixed
npm run lint:md:fix

# Review remaining issues
git diff
```

### 2. Code Block Languages

Always specify language for code blocks:

````markdown
✅ Good:
```bash
npm install
```

❌ Bad:
```
npm install
```
````

### 3. Line Length for Code vs Prose

- **Prose text:** Break at natural sentence boundaries, 120 characters at most
- **Code blocks:** Same 120-character limit; split shell commands with `\`
- **Headings:** 120-character limit (`heading_line_length`)
- **URLs:** A line whose only content is a link or an image is skipped; a URL inside prose counts toward the limit
- **Link reference definitions:** Skipped (`[id]: url`)
- **Tables:** Line length disabled for tables (`"tables": false`)

### 4. Headings Structure

Maintain proper heading hierarchy:

```markdown
✅ Good:
# Title
## Section
### Subsection

❌ Bad:
# Title
### Subsection (skipped level 2)
```

---

## Script Details

### `scripts/lint-docs.sh`

**Features:**

- ✅ Colorized output (errors in red, success in green)
- ✅ Auto-fix mode with `--fix` flag
- ✅ Finds every `*.md` file except `node_modules/`, `.vscode-test/`, `build/`, `dist/` and `gorev-npm/`;
  `markdownlint-cli` applies `.markdownlintignore` (for example `docs/legacy/`)
- ✅ File count statistics
- ✅ Exit codes for CI/CD integration
- ✅ Helpful error messages with documentation links

`scripts/lint-docs.sh` needs `markdownlint` on `PATH` (it checks with `command -v markdownlint`) and passes
`--config .markdownlint.json`.

**Exit Codes:**

- `0` - All files compliant
- `1` - Linting errors found (`markdownlint-cli` exit code for findings)
- other non-zero - tool errors from `markdownlint-cli` (for example 2, 3 or 4)

### Root npm Scripts

The root `package.json` defines:

| Script | Command |
|--------|---------|
| `npm run lint:md` | `markdownlint '**/*.md' --ignore node_modules --ignore .git` |
| `npm run lint:md:check` | `markdownlint '**/*.md' --ignore node_modules --ignore .git --config .markdownlint.json` |
| `npm run lint:md:fix` | `markdownlint '**/*.md' --ignore node_modules --ignore .git --fix` |
| `npm run docs:validate` | `npm run lint:md:check` |
| `npm run docs:fix` | `npm run lint:md:fix` |
| `npm run docs:links` | `markdown-link-check docs/**/*.md` |
| `npm run docs:spelling` | `cspell '**/*.md' --exclude 'node_modules/**' --exclude '.git/**'` |
| `npm run quality:check` | `npm run lint:md:check && npm run docs:links` |
| `npm run quality:fix` | `npm run lint:md:fix` |

### `scripts/validate-docs.sh`

`scripts/validate-docs.sh` checks dependencies, required files, Markdown linting, version consistency, spelling and
links. The link check runs `scripts/check-links.sh` first, so that a link between the pages of the repository
which leads nowhere fails it; `markdown-link-check` then reads the links of `README.md` and of the pages two levels
under `docs/` with `.github/link-check-config.json`. It adds the root `node_modules/.bin` to `PATH` and accepts
`--fix`, `--verbose` and `--versions` (versions only). Version consistency compares the `VERSION` of
`gorev-mcpserver/Makefile`, the version of `gorev-npm/package.json`, the two versions in `server.json` and the
newest entry of `CHANGELOG.md` read by `scripts/release-notes.sh --latest-version`. The spelling check uses
`cspell.json` (language `en,tr-tr`).

---

## Troubleshooting

### markdownlint-cli not found

```bash
# Install the root dependencies (local tools)
npm ci

# Or install globally for scripts/lint-docs.sh
npm install -g markdownlint-cli

# Or use the local binary through npx
npx --no-install markdownlint '**/*.md' --config .markdownlint.json
```

### Too many errors

Start with auto-fix to resolve most issues:

```bash
npm run lint:md:fix
```

`./scripts/lint-docs.sh --fix` does the same when the global `markdownlint` is installed. Then review remaining
issues manually.

### Rule is too strict

Update `.markdownlint.json` to disable or configure the rule:

```json
{
  "MD013": false,  // Disable line length check
  "MD033": {       // Allow specific HTML elements
    "allowed_elements": ["div", "br"]
  }
}
```

Prefer `.markdownlintignore` for excluding whole files (for example `docs/legacy/`).

---

## Rule Documentation

Full rule reference: [markdownlint Rules](https://github.com/DavidAnson/markdownlint/blob/main/doc/Rules.md)

Quick lookup:

- `MD0XX` - Rule number
- Each rule has detailed explanation
- Examples of violations and fixes
- Configuration options

---

## See Also

- [Link Checker](../../scripts/check-links.sh) - Check internal links in Markdown files (external links are skipped)
- [CLAUDE.md](../../CLAUDE.md) - Project coding standards
- [Contributing Guide](../../CONTRIBUTING.md) - Contribution guidelines

---

**Last Updated:** December 26, 2026 | **Version:** v0.19.0
