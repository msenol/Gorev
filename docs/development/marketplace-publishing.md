# VS Code Extension Marketplace Publishing Guide

This guide covers the process of publishing the Gorev VS Code extension to the Visual Studio Code Marketplace.

## Prerequisites

- Node.js and npm installed
- VS Code Extension CLI (`vsce`) installed: `npm install -g @vscode/vsce`
- A Microsoft account
- An Azure DevOps account

## 1. Create Publisher Account

### Step 1: Sign in to Azure DevOps

1. Go to https://dev.azure.com/
2. Sign in with your Microsoft account

### Step 2: Create Personal Access Token (PAT)

1. Navigate to User Settings → Personal Access Tokens
2. Click "New Token"
3. Configure the token:
   - Name: `vsce-publish`
   - Organization: All accessible organizations
   - Expiration: 90 days (or longer)
   - Scopes: Custom defined → "Marketplace" → Check "Manage"
4. Copy and securely save the token!

### Step 3: Create Publisher

1. Go to https://marketplace.visualstudio.com/manage
2. Click "Create Publisher"
3. Fill in details:
   - Publisher ID: `mehmetsenol` (or your chosen ID)
   - Display Name: Your name or organization
   - Description: Brief description of your work

## 2. Configure VSCE

```bash
# Login with your publisher ID
vsce login mehmetsenol
# Paste your PAT token when prompted
```

## 3. Prepare Extension for Publishing

### Check package.json

`gorev-vscode/package.json` is checked in; check that the required fields are present rather than rewriting the
manifest: the name, the publisher, the icon, the repository, the categories, the localized `displayName` and
`description` (`%displayName%` and `%description%`, filled from `package.nls.json` and `package.nls.tr.json`) and
the version of the release.

### Check `.vscodeignore`

`gorev-vscode/.vscodeignore` is checked in; keep it rather than replacing it with a short list. It excludes the
sources, the tests and the test workspace, the development and configuration files, the documentation and the
build artifacts, and trims `node_modules`.

### Ensure Icon Requirements

- Format: PNG (SVG not supported)
- Size: 128x128 or 256x256 pixels
- Location: As specified in package.json

## 4. Package and Test

```bash
cd gorev-vscode

# Package the extension
vsce package

# This creates a .vsix file
# Test it locally (the name of the file vsce package created):
code --install-extension gorev-vscode-<version>.vsix
```

## 5. Publish to Marketplace

In this repository the version is raised in every file that holds it before the release is tagged; see
[the developer guide](gelistirme.md) (Sürümü Taşıyan Dosyalar and Etiketten Önce) for the holders and the
steps. Do not use `vsce publish minor|patch` or `npm version` here: they change the extension package alone and
fail the repository's version checks. After the tag, publish the version already in `package.json` from
`gorev-vscode`:

```bash
# Publish the version already in package.json (vsce publish, no bump)
npm run publish
```

## 6. Post-Publishing

### Marketplace URL

Your extension will be available at:

```text
https://marketplace.visualstudio.com/items?itemName=mehmetsenol.gorev-vscode
```

### Installation

Users can install via:

```bash
# Command line
code --install-extension mehmetsenol.gorev-vscode

# Or from VS Code
# Extensions panel → Search "gorev" → Install
```

## 7. Updates and Maintenance

### Publishing Updates

The steps are those of [Publish to Marketplace](#5-publish-to-marketplace): raise the version in every file that
holds it before the release tag, then run `npm run publish` from `gorev-vscode` after the tag.

### Monitor Statistics

View download counts, ratings, and reviews at:
https://marketplace.visualstudio.com/manage/publishers/mehmetsenol

## Best Practices

1. **Version Management**
   - Follow semantic versioning (MAJOR.MINOR.PATCH)
   - Update CHANGELOG.md with each release
   - Tag releases in git

2. **Quality Checks**
   - Test extension thoroughly before publishing
   - Run linter and fix all issues
   - Ensure README is professional and complete
   - Include screenshots/GIFs in README

3. **Metadata**
   - Choose appropriate categories
   - Add relevant keywords for discoverability
   - Write clear, concise description
   - Keep display name short and memorable

## Troubleshooting

### "Personal Access Token verification failure"

- Ensure PAT has Marketplace > Manage scope
- Check PAT hasn't expired
- Try creating a new PAT

### "Missing publisher name"

- Add `"publisher": "your-id"` to package.json
- Ensure you're logged in: `vsce login your-id`

### "Icon not found"

- Check icon path in package.json
- Ensure icon is PNG format
- Verify icon file exists

## Checklist

Before publishing, ensure:

- [ ] Publisher account created
- [ ] PAT token obtained and saved
- [ ] package.json has all required fields
- [ ] Icon is PNG format (128x128 or 256x256)
- [ ] README is professional and complete
- [ ] `.vscodeignore` excludes unnecessary files
- [ ] Extension tested locally
- [ ] Version number updated
- [ ] CHANGELOG.md updated
- [ ] Git tag created for release

## Additional Resources

- [VS Code Publishing Extensions](https://code.visualstudio.com/api/working-with-extensions/publishing-extension)
- [Extension Manifest](https://code.visualstudio.com/api/references/extension-manifest)
- [VS Code Marketplace](https://marketplace.visualstudio.com/vscode)
