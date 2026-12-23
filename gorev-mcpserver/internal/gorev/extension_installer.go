package gorev

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/msenol/gorev/internal/atomicfile"
	"github.com/msenol/gorev/internal/i18n"
)

// githubAPI is the address of the API the latest release is asked of, and the
// installer names itself to the servers it talks to
const (
	githubAPI          = "https://api.github.com"
	installerUserAgent = "Gorev-Extension-Installer/1.0"
)

// ExtensionInfo holds information about an extension
type ExtensionInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Publisher   string `json:"publisher"`
	DownloadURL string `json:"download_url"`
	Checksum    string `json:"checksum,omitempty"`
}

// InstallResult represents the result of an extension installation
type InstallResult struct {
	Success   bool   `json:"success"`
	Message   string `json:"message"`
	Extension string `json:"extension"`
	IDE       string `json:"ide"`
	Version   string `json:"version,omitempty"`
}

// ExtensionInstaller handles extension installation and management
type ExtensionInstaller struct {
	detector     *IDEDetector
	downloadPath string
	client       *http.Client

	// GitHubAPIURL is the address of the GitHub API the latest release of the
	// extension is asked of; a test stands a server of its own in its place
	GitHubAPIURL string
}

// NewExtensionInstaller creates a new extension installer. The directory it
// downloads to is created with the first download, where a failure can be reported.
func NewExtensionInstaller(detector *IDEDetector) *ExtensionInstaller {
	return &ExtensionInstaller{
		detector:     detector,
		downloadPath: filepath.Join(os.TempDir(), "gorev-extensions"),
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		GitHubAPIURL: githubAPI,
	}
}

// InstallExtension installs the extension into the IDE. An IDE that has the version
// of the package already is left as it is.
func (ei *ExtensionInstaller) InstallExtension(ctx context.Context, ideType IDEType, extensionInfo *ExtensionInfo) (*InstallResult, error) {
	lang := i18n.FromContext(ctx)
	if extensionInfo == nil {
		return nil, errors.New(i18n.TWithLang(lang, "error.ide.extensionInfoNil"))
	}

	result := &InstallResult{
		Extension: extensionInfo.ID,
		IDE:       string(ideType),
	}

	ide, exists := ei.detector.GetDetectedIDE(ideType)
	if !exists {
		return failed(result, errors.New(i18n.TWithLang(lang, "error.ide.notDetected", map[string]interface{}{"IDE": string(ideType)})))
	}

	// The version the IDE has is read from its extensions directory. A directory
	// that cannot be read does not stop the installation: the IDE knows its own
	// extensions, and installs the package over whatever it has.
	_, installed, _ := ei.detector.extensionDirectory(ctx, ideType, extensionInfo.ID)
	if installed != nil && installed.version == extensionInfo.Version {
		result.Success = true
		result.Version = installed.version
		result.Message = i18n.TWithLang(lang, "success.ide.extensionAlreadyInstalled", map[string]interface{}{
			"Extension": extensionInfo.Name,
			"IDE":       ide.Name,
			"Version":   installed.version,
		})
		return result, nil
	}

	vsixPath, err := ei.downloadVSIX(ctx, extensionInfo)
	if err != nil {
		return failed(result, fmt.Errorf("%s: %w", i18n.TWithLang(lang, "error.ide.downloadFailed", map[string]interface{}{
			"Extension": extensionInfo.Name,
		}), err))
	}
	defer func() { _ = os.Remove(vsixPath) }()

	if err := runIDECommand(ctx, ide, "--install-extension", vsixPath); err != nil {
		return failed(result, fmt.Errorf("%s: %w", i18n.TWithLang(lang, "error.ide.installFailed", map[string]interface{}{
			"Extension": extensionInfo.Name,
			"IDE":       ide.Name,
		}), err))
	}

	result.Success = true
	result.Version = extensionInfo.Version
	result.Message = i18n.TWithLang(lang, "success.ide.extensionInstalled", map[string]interface{}{
		"Extension": extensionInfo.Name,
		"IDE":       ide.Name,
		"Version":   extensionInfo.Version,
	})

	return result, nil
}

// InstallToAllIDEs installs the extension into every detected IDE. One IDE that
// fails does not stop the others: every result is in the answer. No IDE detected is
// an error.
func (ei *ExtensionInstaller) InstallToAllIDEs(ctx context.Context, extensionInfo *ExtensionInfo) ([]InstallResult, error) {
	allIDEs := ei.detector.GetAllDetectedIDEs()
	if len(allIDEs) == 0 {
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.ide.noIDEsDetected"))
	}

	var results []InstallResult
	for ideType := range allIDEs {
		result, _ := ei.InstallExtension(ctx, ideType, extensionInfo)
		if result != nil {
			results = append(results, *result)
		}
	}

	return results, nil
}

// UninstallExtension removes the extension from the IDE
func (ei *ExtensionInstaller) UninstallExtension(ctx context.Context, ideType IDEType, extensionID string) (*InstallResult, error) {
	lang := i18n.FromContext(ctx)

	result := &InstallResult{
		Extension: extensionID,
		IDE:       string(ideType),
	}

	ide, exists := ei.detector.GetDetectedIDE(ideType)
	if !exists {
		return failed(result, errors.New(i18n.TWithLang(lang, "error.ide.notDetected", map[string]interface{}{"IDE": string(ideType)})))
	}

	// The version the IDE has says whether the extension is there. The error of the
	// lookup is reported as what it is: a missing extension, or an extensions
	// directory that cannot be read.
	if _, err := ei.detector.GetExtensionVersion(ctx, ideType, extensionID); err != nil {
		return failed(result, err)
	}

	if err := runIDECommand(ctx, ide, "--uninstall-extension", extensionID); err != nil {
		return failed(result, fmt.Errorf("%s: %w", i18n.TWithLang(lang, "error.ide.uninstallFailed", map[string]interface{}{
			"Extension": extensionID,
			"IDE":       ide.Name,
		}), err))
	}

	result.Success = true
	result.Message = i18n.TWithLang(lang, "success.ide.extensionUninstalled", map[string]interface{}{
		"Extension": extensionID,
		"IDE":       ide.Name,
	})

	return result, nil
}

// failed notes the error on the result and answers with both
func failed(result *InstallResult, err error) (*InstallResult, error) {
	result.Message = err.Error()
	return result, err
}

// downloadVSIX downloads the VSIX file for the extension
func (ei *ExtensionInstaller) downloadVSIX(ctx context.Context, extensionInfo *ExtensionInfo) (string, error) {
	// Create filename
	filename := fmt.Sprintf("%s-%s.vsix", extensionInfo.ID, extensionInfo.Version)
	filePath := filepath.Join(ei.downloadPath, filename)

	// Check if file already exists and is valid
	if fileExists(filePath) {
		if extensionInfo.Checksum != "" {
			valid, err := ei.verifyChecksum(filePath, extensionInfo.Checksum)
			if err == nil && valid {
				return filePath, nil
			}
		}
		// Remove invalid file
		_ = os.Remove(filePath)
	}

	// Create request with context
	req, err := http.NewRequestWithContext(ctx, "GET", extensionInfo.DownloadURL, nil)
	if err != nil {
		return "", err
	}

	// Set user agent
	req.Header.Set("User-Agent", installerUserAgent)

	// Download file
	resp, err := ei.client.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return "", errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.ide.downloadFailedStatus", map[string]interface{}{"Status": resp.StatusCode}))
	}

	// The package is downloaded to a staged file: nothing installs half of it under
	// its name, and one that fails its checksum never gets the name
	if err := os.MkdirAll(ei.downloadPath, 0755); err != nil {
		return "", err
	}
	staged, err := atomicfile.Stage(filePath)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(staged, resp.Body); err != nil {
		staged.Discard()
		return "", err
	}
	if err := staged.Finish(nil); err != nil {
		staged.Discard()
		return "", err
	}

	// Verify checksum if provided
	if extensionInfo.Checksum != "" {
		valid, err := ei.verifyChecksum(staged.Name(), extensionInfo.Checksum)
		if err != nil {
			staged.Discard()
			return "", err
		}
		if !valid {
			staged.Discard()
			return "", errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.ide.checksumFailed"))
		}
	}

	if err := staged.Commit(); err != nil {
		return "", err
	}

	return filePath, nil
}

// verifyChecksum verifies the SHA256 checksum of a file
func (ei *ExtensionInstaller) verifyChecksum(filePath, expectedChecksum string) (bool, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return false, err
	}
	defer func() { _ = file.Close() }()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return false, err
	}

	actualChecksum := hex.EncodeToString(hash.Sum(nil))
	return strings.EqualFold(actualChecksum, expectedChecksum), nil
}

// runIDECommand runs the command line of the IDE with the arguments. The context
// bounds the command: one that ends before the command does ends the command, and
// the error says that. What the IDE prints is captured and never reaches the outputs
// of this process; on a failure the error carries it on one line and wraps the
// cause, the bare cause when the IDE printed nothing.
func runIDECommand(ctx context.Context, ide *IDEInfo, args ...string) error {
	lang := i18n.FromContext(ctx)
	if ide.ExecutablePath == "" {
		return errors.New(i18n.TWithLang(lang, "error.ide.executableNotFound"))
	}

	switch ide.Type {
	case IDETypeVSCode, IDETypeCursor, IDETypeWindsurf:
	default:
		return errors.New(i18n.TWithLang(lang, "error.ide.unsupportedType", map[string]interface{}{"Type": ide.Type}))
	}

	output, err := exec.CommandContext(ctx, ide.ExecutablePath, args...).CombinedOutput()
	if err == nil {
		return nil
	}
	if ctx.Err() != nil {
		// The request ended the command: that is the cause, however the kill left the process
		err = ctx.Err()
	}
	if printed := strings.Join(strings.Fields(string(output)), " "); printed != "" {
		return fmt.Errorf("%s: %w", printed, err)
	}
	return err
}

// LatestExtensionInfo asks GitHub for the latest release of the extension and
// answers with its version and the package to download
func (ei *ExtensionInstaller) LatestExtensionInfo(ctx context.Context) (*ExtensionInfo, error) {
	lang := i18n.FromContext(ctx)
	url := ei.GitHubAPIURL + "/repos/" + ExtensionRepository + "/releases/latest"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/vnd.github.v3+json")
	req.Header.Set("User-Agent", installerUserAgent)

	resp, err := ei.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New(i18n.TWithLang(lang, "error.ide.githubApiFailed", map[string]interface{}{"Status": resp.StatusCode}))
	}

	var release struct {
		TagName string `json:"tag_name"`
		Assets  []struct {
			Name               string `json:"name"`
			BrowserDownloadURL string `json:"browser_download_url"`
		} `json:"assets"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return nil, err
	}

	for _, asset := range release.Assets {
		if !strings.HasSuffix(asset.Name, ".vsix") {
			continue
		}

		// The name of the package says what it is: gorev-vscode-x.y.z.vsix. One
		// too short to hold the name and the version is not the package.
		if len(strings.Split(strings.TrimSuffix(asset.Name, ".vsix"), "-")) < 3 {
			return nil, errors.New(i18n.TWithLang(lang, "error.ide.invalidAssetName", map[string]interface{}{"Name": asset.Name}))
		}

		return &ExtensionInfo{
			ID:          ExtensionID,
			Name:        ExtensionName,
			Version:     strings.TrimPrefix(release.TagName, "v"),
			Publisher:   ExtensionPublisher,
			DownloadURL: asset.BrowserDownloadURL,
		}, nil
	}

	return nil, errors.New(i18n.TWithLang(lang, "error.ide.noVsixAsset"))
}

// GetDownloadPath returns the download directory path
func (ei *ExtensionInstaller) GetDownloadPath() string {
	return ei.downloadPath
}

// Cleanup removes downloaded files
func (ei *ExtensionInstaller) Cleanup() error {
	return os.RemoveAll(ei.downloadPath)
}
