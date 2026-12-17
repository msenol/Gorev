package gorev

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/msenol/gorev/internal/i18n"
)

// IDEType represents the type of IDE
type IDEType string

const (
	IDETypeVSCode   IDEType = "vscode"
	IDETypeCursor   IDEType = "cursor"
	IDETypeWindsurf IDEType = "windsurf"
)

// IDEInfo holds information about a detected IDE
type IDEInfo struct {
	Type           IDEType `json:"type"`
	Name           string  `json:"name"`
	ExecutablePath string  `json:"executable_path"`
	ConfigPath     string  `json:"config_path"`
	ExtensionsPath string  `json:"extensions_path"`
	IsInstalled    bool    `json:"is_installed"`
}

// IDEDetector handles IDE detection and path discovery
type IDEDetector struct {
	mu           sync.RWMutex
	detectedIDEs map[IDEType]*IDEInfo
}

// NewIDEDetector creates a new IDE detector
func NewIDEDetector() *IDEDetector {
	return &IDEDetector{
		detectedIDEs: make(map[IDEType]*IDEInfo),
	}
}

// DetectAllIDEs detects all supported IDEs on the system
func (d *IDEDetector) DetectAllIDEs(ctx context.Context) (map[IDEType]*IDEInfo, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	// Clear previous detections
	d.detectedIDEs = make(map[IDEType]*IDEInfo)

	// Detect each IDE type
	ideTypes := []IDEType{IDETypeVSCode, IDETypeCursor, IDETypeWindsurf}

	for _, ideType := range ideTypes {
		ideInfo, err := d.detectIDE(ctx, ideType)
		if err == nil && ideInfo != nil {
			d.detectedIDEs[ideType] = ideInfo
		}
	}

	// Return a copy to avoid sharing the map reference
	result := make(map[IDEType]*IDEInfo)
	for k, v := range d.detectedIDEs {
		result[k] = v
	}

	return result, nil
}

// GetDetectedIDE returns information about a specific IDE if detected
func (d *IDEDetector) GetDetectedIDE(ideType IDEType) (*IDEInfo, bool) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	ide, exists := d.detectedIDEs[ideType]
	return ide, exists
}

// GetAllDetectedIDEs returns all detected IDEs
func (d *IDEDetector) GetAllDetectedIDEs() map[IDEType]*IDEInfo {
	d.mu.RLock()
	defer d.mu.RUnlock()

	// Return a copy to avoid sharing the map reference
	result := make(map[IDEType]*IDEInfo)
	for k, v := range d.detectedIDEs {
		result[k] = v
	}
	return result
}

// detectIDE detects a specific IDE type
func (d *IDEDetector) detectIDE(ctx context.Context, ideType IDEType) (*IDEInfo, error) {
	switch ideType {
	case IDETypeVSCode:
		return d.detectVSCode(ctx)
	case IDETypeCursor:
		return d.detectCursor(ctx)
	case IDETypeWindsurf:
		return d.detectWindsurf(ctx)
	default:
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.ide.unsupportedType", map[string]interface{}{"Type": string(ideType)}))
	}
}

// detectVSCode detects VS Code installation
func (d *IDEDetector) detectVSCode(ctx context.Context) (*IDEInfo, error) {
	ide := &IDEInfo{
		Type: IDETypeVSCode,
		Name: "Visual Studio Code",
	}

	// Platform-specific paths
	var executablePaths []string
	var configPaths []string
	var extensionsPaths []string

	switch runtime.GOOS {
	case "windows":
		executablePaths = []string{
			filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "Microsoft VS Code", "Code.exe"),
			filepath.Join(os.Getenv("PROGRAMFILES"), "Microsoft VS Code", "Code.exe"),
			filepath.Join(os.Getenv("PROGRAMFILES(X86)"), "Microsoft VS Code", "Code.exe"),
		}
		configPaths = []string{
			filepath.Join(os.Getenv("APPDATA"), "Code", "User"),
		}
		extensionsPaths = []string{
			filepath.Join(os.Getenv("USERPROFILE"), ".vscode", "extensions"),
		}
	case "darwin":
		executablePaths = []string{
			"/Applications/Visual Studio Code.app/Contents/Resources/app/bin/code",
			"/usr/local/bin/code",
		}
		configPaths = []string{
			filepath.Join(os.Getenv("HOME"), "Library", "Application Support", "Code", "User"),
		}
		extensionsPaths = []string{
			filepath.Join(os.Getenv("HOME"), ".vscode", "extensions"),
		}
	case "linux":
		executablePaths = []string{
			"/usr/bin/code",
			"/snap/code/current/usr/share/code/bin/code",
			filepath.Join(os.Getenv("HOME"), ".local", "share", "applications", "code"),
		}
		configPaths = []string{
			filepath.Join(os.Getenv("HOME"), ".config", "Code", "User"),
		}
		extensionsPaths = []string{
			filepath.Join(os.Getenv("HOME"), ".vscode", "extensions"),
		}
	}

	// Find executable
	for _, path := range executablePaths {
		if fileExists(path) {
			ide.ExecutablePath = path
			ide.IsInstalled = true
			break
		}
	}

	// Find config path
	for _, path := range configPaths {
		if dirExists(path) {
			ide.ConfigPath = path
			break
		}
	}

	// Find extensions path
	for _, path := range extensionsPaths {
		if dirExists(path) {
			ide.ExtensionsPath = path
			break
		}
	}

	if !ide.IsInstalled {
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.ide.notFound", map[string]interface{}{"IDE": "VS Code"}))
	}

	return ide, nil
}

// detectCursor detects Cursor IDE installation
func (d *IDEDetector) detectCursor(ctx context.Context) (*IDEInfo, error) {
	ide := &IDEInfo{
		Type: IDETypeCursor,
		Name: "Cursor",
	}

	// Platform-specific paths
	var executablePaths []string
	var configPaths []string
	var extensionsPaths []string

	switch runtime.GOOS {
	case "windows":
		executablePaths = []string{
			filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "cursor", "Cursor.exe"),
			filepath.Join(os.Getenv("APPDATA"), "Cursor", "Cursor.exe"),
		}
		configPaths = []string{
			filepath.Join(os.Getenv("APPDATA"), "Cursor", "User"),
		}
		extensionsPaths = []string{
			filepath.Join(os.Getenv("USERPROFILE"), ".cursor", "extensions"),
		}
	case "darwin":
		executablePaths = []string{
			"/Applications/Cursor.app/Contents/Resources/app/bin/cursor",
			"/usr/local/bin/cursor",
		}
		configPaths = []string{
			filepath.Join(os.Getenv("HOME"), "Library", "Application Support", "Cursor", "User"),
		}
		extensionsPaths = []string{
			filepath.Join(os.Getenv("HOME"), ".cursor", "extensions"),
		}
	case "linux":
		executablePaths = []string{
			"/usr/bin/cursor",
			filepath.Join(os.Getenv("HOME"), ".local", "bin", "cursor"),
			"/opt/cursor/cursor",
		}
		configPaths = []string{
			filepath.Join(os.Getenv("HOME"), ".config", "Cursor", "User"),
		}
		extensionsPaths = []string{
			filepath.Join(os.Getenv("HOME"), ".cursor", "extensions"),
		}
	}

	// Find executable
	for _, path := range executablePaths {
		if fileExists(path) {
			ide.ExecutablePath = path
			ide.IsInstalled = true
			break
		}
	}

	// Find config path
	for _, path := range configPaths {
		if dirExists(path) {
			ide.ConfigPath = path
			break
		}
	}

	// Find extensions path
	for _, path := range extensionsPaths {
		if dirExists(path) {
			ide.ExtensionsPath = path
			break
		}
	}

	if !ide.IsInstalled {
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.ide.notFound", map[string]interface{}{"IDE": "Cursor"}))
	}

	return ide, nil
}

// detectWindsurf detects Windsurf IDE installation
func (d *IDEDetector) detectWindsurf(ctx context.Context) (*IDEInfo, error) {
	ide := &IDEInfo{
		Type: IDETypeWindsurf,
		Name: "Windsurf",
	}

	// Platform-specific paths
	var executablePaths []string
	var configPaths []string
	var extensionsPaths []string

	switch runtime.GOOS {
	case "windows":
		executablePaths = []string{
			filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "Windsurf", "Windsurf.exe"),
			filepath.Join(os.Getenv("APPDATA"), "Windsurf", "Windsurf.exe"),
		}
		configPaths = []string{
			filepath.Join(os.Getenv("APPDATA"), "Windsurf", "User"),
		}
		extensionsPaths = []string{
			filepath.Join(os.Getenv("USERPROFILE"), ".windsurf", "extensions"),
		}
	case "darwin":
		executablePaths = []string{
			"/Applications/Windsurf.app/Contents/Resources/app/bin/windsurf",
			"/usr/local/bin/windsurf",
		}
		configPaths = []string{
			filepath.Join(os.Getenv("HOME"), "Library", "Application Support", "Windsurf", "User"),
		}
		extensionsPaths = []string{
			filepath.Join(os.Getenv("HOME"), ".windsurf", "extensions"),
		}
	case "linux":
		executablePaths = []string{
			"/usr/bin/windsurf",
			filepath.Join(os.Getenv("HOME"), ".local", "bin", "windsurf"),
			"/opt/windsurf/windsurf",
		}
		configPaths = []string{
			filepath.Join(os.Getenv("HOME"), ".config", "Windsurf", "User"),
		}
		extensionsPaths = []string{
			filepath.Join(os.Getenv("HOME"), ".windsurf", "extensions"),
		}
	}

	// Find executable
	for _, path := range executablePaths {
		if fileExists(path) {
			ide.ExecutablePath = path
			ide.IsInstalled = true
			break
		}
	}

	// Find config path
	for _, path := range configPaths {
		if dirExists(path) {
			ide.ConfigPath = path
			break
		}
	}

	// Find extensions path
	for _, path := range extensionsPaths {
		if dirExists(path) {
			ide.ExtensionsPath = path
			break
		}
	}

	if !ide.IsInstalled {
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.ide.notFound", map[string]interface{}{"IDE": "Windsurf"}))
	}

	return ide, nil
}

// fileExists checks if a file exists
func fileExists(path string) bool {
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return false
	}
	return !info.IsDir()
}

// dirExists checks if a directory exists
func dirExists(path string) bool {
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return false
	}
	return info.IsDir()
}

// installedExtension is an extension an IDE has, as its extensions directory names it
type installedExtension struct {
	directory string // the name of the directory: the ID, a dash and the version
	version   string // what follows the ID and its dash
}

// IsExtensionInstalled says whether the IDE has the extension. An ID that names no
// directory of the IDE is not installed; an IDE that was not detected, or whose
// extensions directory cannot be read, is an error.
func (d *IDEDetector) IsExtensionInstalled(ctx context.Context, ideType IDEType, extensionID string) (bool, error) {
	_, installed, err := d.extensionDirectory(ctx, ideType, extensionID)
	return installed != nil, err
}

// GetExtensionVersion answers with the version of the extension the IDE has, as the
// name of its directory says it. An IDE without the extension is an error.
func (d *IDEDetector) GetExtensionVersion(ctx context.Context, ideType IDEType, extensionID string) (string, error) {
	ide, installed, err := d.extensionDirectory(ctx, ideType, extensionID)
	if err != nil {
		return "", err
	}
	if installed == nil {
		return "", errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.ide.extensionNotInstalled", map[string]interface{}{
			"Extension": extensionID,
			"IDE":       ide.Name,
		}))
	}
	return installed.version, nil
}

// extensionDirectory finds the extension in the extensions directory of the IDE and
// answers with the IDE and with what it found, nothing when the IDE does not have
// the extension. An IDE keeps an extension in a directory named <id>-<version>, the
// publisher in lower case; the directory is found by the full ID, without regard to
// case, so that another extension whose name contains it does not count.
func (d *IDEDetector) extensionDirectory(ctx context.Context, ideType IDEType, extensionID string) (*IDEInfo, *installedExtension, error) {
	lang := i18n.FromContext(ctx)

	ide, exists := d.GetDetectedIDE(ideType)
	if !exists || !ide.IsInstalled {
		return nil, nil, errors.New(i18n.TWithLang(lang, "error.ide.notDetected", map[string]interface{}{"IDE": string(ideType)}))
	}

	if ide.ExtensionsPath == "" {
		return nil, nil, errors.New(i18n.TWithLang(lang, "error.ide.extensionsPathNotFound", map[string]interface{}{"IDE": ide.Name}))
	}

	entries, err := os.ReadDir(ide.ExtensionsPath)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", i18n.TWithLang(lang, "error.ide.cannotReadExtensions", map[string]interface{}{"Path": ide.ExtensionsPath}), err)
	}

	prefix := strings.ToLower(extensionID) + "-"
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() && strings.HasPrefix(strings.ToLower(name), prefix) {
			return ide, &installedExtension{directory: name, version: name[len(prefix):]}, nil
		}
	}

	return ide, nil, nil
}
