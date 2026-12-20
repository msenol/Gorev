package gorev

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/msenol/gorev/internal/i18n"
)

func TestNewIDEDetector(t *testing.T) {
	detector := NewIDEDetector()
	if detector == nil {
		t.Fatal("NewIDEDetector returned nil")
	}

	if detector.detectedIDEs == nil {
		t.Error("detectedIDEs map should be initialized")
	}
}

func TestIDETypes(t *testing.T) {
	testCases := []struct {
		ideType  IDEType
		expected string
	}{
		{IDETypeVSCode, "vscode"},
		{IDETypeCursor, "cursor"},
		{IDETypeWindsurf, "windsurf"},
	}

	for _, tc := range testCases {
		if string(tc.ideType) != tc.expected {
			t.Errorf("IDE type %v should equal %s, got %s", tc.ideType, tc.expected, string(tc.ideType))
		}
	}
}

func TestIDEInfo(t *testing.T) {
	ide := &IDEInfo{
		Type:           IDETypeVSCode,
		Name:           "Visual Studio Code",
		ExecutablePath: "/usr/bin/code",
		ConfigPath:     "/home/user/.config/Code",
		ExtensionsPath: "/home/user/.vscode/extensions",
		IsInstalled:    true,
	}

	if ide.Type != IDETypeVSCode {
		t.Error("IDE type mismatch")
	}

	if ide.Name != "Visual Studio Code" {
		t.Error("IDE name mismatch")
	}

	if !ide.IsInstalled {
		t.Error("IDE should be marked as installed")
	}
}

func TestFileExists(t *testing.T) {
	// Test with non-existent file
	if fileExists("/nonexistent/file/path") {
		t.Error("fileExists should return false for non-existent file")
	}

	// Test with empty path
	if fileExists("") {
		t.Error("fileExists should return false for empty path")
	}
}

func TestDirExists(t *testing.T) {
	// Test with non-existent directory
	if dirExists("/nonexistent/directory/path") {
		t.Error("dirExists should return false for non-existent directory")
	}

	// Test with empty path
	if dirExists("") {
		t.Error("dirExists should return false for empty path")
	}
}

func TestGetDetectedIDE(t *testing.T) {
	detector := NewIDEDetector()

	// Test with non-existent IDE
	ide, exists := detector.GetDetectedIDE(IDETypeVSCode)
	if exists {
		t.Error("GetDetectedIDE should return false for non-detected IDE")
	}
	if ide != nil {
		t.Error("IDE should be nil for non-detected IDE")
	}

	// Add a mock IDE
	mockIDE := &IDEInfo{
		Type:        IDETypeVSCode,
		Name:        "Mock VS Code",
		IsInstalled: true,
	}
	detector.detectedIDEs[IDETypeVSCode] = mockIDE

	// Test with existing IDE
	ide, exists = detector.GetDetectedIDE(IDETypeVSCode)
	if !exists {
		t.Error("GetDetectedIDE should return true for detected IDE")
	}
	if ide == nil {
		t.Fatal("IDE should not be nil for detected IDE")
	}
	if ide.Name != "Mock VS Code" {
		t.Error("IDE name mismatch")
	}
}

func TestGetAllDetectedIDEs(t *testing.T) {
	detector := NewIDEDetector()

	// Test with empty detector
	ides := detector.GetAllDetectedIDEs()
	if len(ides) != 0 {
		t.Error("GetAllDetectedIDEs should return empty map for new detector")
	}

	// Add mock IDEs
	detector.detectedIDEs[IDETypeVSCode] = &IDEInfo{Type: IDETypeVSCode, Name: "VS Code"}
	detector.detectedIDEs[IDETypeCursor] = &IDEInfo{Type: IDETypeCursor, Name: "Cursor"}

	ides = detector.GetAllDetectedIDEs()
	if len(ides) != 2 {
		t.Errorf("Expected 2 detected IDEs, got %d", len(ides))
	}

	if _, exists := ides[IDETypeVSCode]; !exists {
		t.Error("VS Code should be in detected IDEs")
	}

	if _, exists := ides[IDETypeCursor]; !exists {
		t.Error("Cursor should be in detected IDEs")
	}
}

// BenchmarkIDEDetection benchmarks the IDE detection process
func BenchmarkIDEDetection(b *testing.B) {
	for i := 0; i < b.N; i++ {
		detector := NewIDEDetector()
		// Detection fails when no supported IDE is installed (the usual case in
		// the test environment); the benchmark measures the detection attempt
		// itself, so its result is deliberately ignored.
		_, _ = detector.DetectAllIDEs(context.Background())
	}
}

// TestIDEDetectionError tests error handling in IDE detection
func TestIDEDetectionError(t *testing.T) {
	detector := NewIDEDetector()

	// Test detection with no IDEs installed (expected in test environment)
	detectedIDEs, err := detector.DetectAllIDEs(context.Background())

	// This should not error, just return empty results
	if err != nil {
		t.Errorf("DetectAllIDEs should not error in test environment: %v", err)
	}

	// In test environment, no IDEs will be detected
	if len(detectedIDEs) > 0 {
		t.Logf("Note: %d IDEs detected in test environment", len(detectedIDEs))
		// This is actually good - means the detection is working!
		for ideType, ide := range detectedIDEs {
			t.Logf("Detected: %s - %s at %s", ideType, ide.Name, ide.ExecutablePath)
		}
	}
}

// TestDetectIDEUnsupportedType tests error handling for unsupported IDE types
func TestDetectIDEUnsupportedType(t *testing.T) {
	detector := NewIDEDetector()

	// Test with invalid IDE type
	_, err := detector.detectIDE(context.Background(), "unsupported")
	if err == nil {
		t.Error("Expected error for unsupported IDE type")
	}
}

// TestGetDetectedIDECoverage improves coverage for GetDetectedIDE
func TestGetDetectedIDECoverage(t *testing.T) {
	detector := NewIDEDetector()

	// Test with empty detector
	ide, exists := detector.GetDetectedIDE(IDETypeVSCode)
	if exists {
		t.Error("GetDetectedIDE should return false for empty detector")
	}
	if ide != nil {
		t.Error("GetDetectedIDE should return nil for empty detector")
	}

	// Test with multiple IDE types
	for _, ideType := range []IDEType{IDETypeVSCode, IDETypeCursor, IDETypeWindsurf} {
		ide, exists = detector.GetDetectedIDE(ideType)
		if exists {
			t.Errorf("GetDetectedIDE should return false for %s in empty detector", ideType)
		}
		if ide != nil {
			t.Errorf("GetDetectedIDE should return nil for %s in empty detector", ideType)
		}
	}
}

// TestGetAllDetectedIDEsCoverage improves coverage for GetAllDetectedIDEs
func TestGetAllDetectedIDEsCoverage(t *testing.T) {
	detector := NewIDEDetector()

	// Test with empty detector (already covered in existing test)
	ides := detector.GetAllDetectedIDEs()
	if len(ides) != 0 {
		t.Error("GetAllDetectedIDEs should return empty map for new detector")
	}

	// Test with single IDE
	detector.detectedIDEs[IDETypeVSCode] = &IDEInfo{Type: IDETypeVSCode, Name: "VS Code"}
	ides = detector.GetAllDetectedIDEs()
	if len(ides) != 1 {
		t.Errorf("Expected 1 detected IDE, got %d", len(ides))
	}

	// Test that returned map is a copy (modifying it shouldn't affect detector)
	ides[IDETypeCursor] = &IDEInfo{Type: IDETypeCursor, Name: "Cursor"}
	if _, exists := detector.detectedIDEs[IDETypeCursor]; exists {
		t.Error("Modifying returned map should not affect detector")
	}
}

// detectorWithExtensions answers with a detector that found one VS Code whose
// extensions directory is a temporary one holding the given directories
func detectorWithExtensions(t *testing.T, directories ...string) *IDEDetector {
	t.Helper()

	extensions := t.TempDir()
	for _, name := range directories {
		require.NoError(t, os.Mkdir(filepath.Join(extensions, name), 0755))
	}

	detector := NewIDEDetector()
	detector.detectedIDEs[IDETypeVSCode] = &IDEInfo{
		Type:           IDETypeVSCode,
		Name:           "VS Code",
		IsInstalled:    true,
		ExtensionsPath: extensions,
	}
	return detector
}

// TestIsExtensionInstalled pins that an extension is found in the extensions
// directory of an IDE by its full ID, without regard to the case of the publisher,
// and that another extension whose name contains it does not count
func TestIsExtensionInstalled(t *testing.T) {
	tests := []struct {
		name        string
		directories []string
		extensionID string
		installed   bool
	}{
		{name: "installed", directories: []string{"mehmetsenol.gorev-vscode-1.2.3"}, extensionID: ExtensionID, installed: true},
		{name: "publisher in upper case", directories: []string{"MehmetSenol.gorev-vscode-1.2.3"}, extensionID: "MehmetSenol.gorev-vscode", installed: true},
		{name: "a helper whose name contains it", directories: []string{"someone.gorev-vscode-helper-1.0.0"}, extensionID: ExtensionID, installed: false},
		{name: "another publisher", directories: []string{"someone.gorev-vscode-1.0.0"}, extensionID: ExtensionID, installed: false},
		{name: "an ID without a dot", directories: []string{"gorev-vscode-1.0.0"}, extensionID: "gorev-vscode", installed: true},
		{name: "an ID without a dot names nothing", extensionID: "gorev-vscode", installed: false},
		{name: "nothing installed", extensionID: ExtensionID, installed: false},
		{name: "an empty ID", extensionID: "", installed: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			detector := detectorWithExtensions(t, tt.directories...)

			installed, err := detector.IsExtensionInstalled(context.Background(), IDETypeVSCode, tt.extensionID)

			require.NoError(t, err)
			assert.Equal(t, tt.installed, installed)
		})
	}

	t.Run("a file named like the extension does not count", func(t *testing.T) {
		detector := detectorWithExtensions(t)
		require.NoError(t, os.WriteFile(filepath.Join(detector.detectedIDEs[IDETypeVSCode].ExtensionsPath, ExtensionID+"-1.2.3"), []byte("not a package"), 0644))

		installed, err := detector.IsExtensionInstalled(context.Background(), IDETypeVSCode, ExtensionID)

		require.NoError(t, err)
		assert.False(t, installed)
	})
}

// TestGetExtensionVersion pins that the version of an installed extension is what
// follows its ID in the name of its directory, a pre-release suffix included
func TestGetExtensionVersion(t *testing.T) {
	tests := []struct {
		name      string
		directory string
		version   string
	}{
		{name: "a release", directory: "mehmetsenol.gorev-vscode-1.2.3", version: "1.2.3"},
		{name: "a pre-release", directory: "mehmetsenol.gorev-vscode-1.2.3-beta", version: "1.2.3-beta"},
		{name: "a platform", directory: "mehmetsenol.gorev-vscode-1.2.3-win32-x64", version: "1.2.3-win32-x64"},
		{name: "the publisher in upper case", directory: "MehmetSenol.gorev-vscode-2.0.0", version: "2.0.0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			detector := detectorWithExtensions(t, tt.directory)

			version, err := detector.GetExtensionVersion(context.Background(), IDETypeVSCode, ExtensionID)

			require.NoError(t, err)
			assert.Equal(t, tt.version, version)
		})
	}
}

// TestExtensionLookupErrors pins what the lookup of an extension reports: the
// language of the request, the missing extension, and the cause of a directory
// that cannot be read
func TestExtensionLookupErrors(t *testing.T) {
	require.NoError(t, i18n.Initialize())

	t.Run("the IDE was not detected", func(t *testing.T) {
		detector := NewIDEDetector()

		installed, err := detector.IsExtensionInstalled(i18n.WithLanguage(context.Background(), "tr"), IDETypeCursor, ExtensionID)

		require.Error(t, err)
		assert.Equal(t, "cursor algılanamadı", err.Error())
		assert.False(t, installed)

		_, err = detector.GetExtensionVersion(i18n.WithLanguage(context.Background(), "en"), IDETypeCursor, ExtensionID)
		require.EqualError(t, err, "cursor not detected")
	})

	t.Run("the IDE has no extensions directory", func(t *testing.T) {
		detector := NewIDEDetector()
		detector.detectedIDEs[IDETypeVSCode] = &IDEInfo{Type: IDETypeVSCode, Name: "VS Code", IsInstalled: true}

		_, err := detector.GetExtensionVersion(i18n.WithLanguage(context.Background(), "tr"), IDETypeVSCode, ExtensionID)

		require.EqualError(t, err, "VS Code için extension yolu bulunamadı")
	})

	t.Run("the extensions directory cannot be read", func(t *testing.T) {
		detector := detectorWithExtensions(t)
		require.NoError(t, os.RemoveAll(detector.detectedIDEs[IDETypeVSCode].ExtensionsPath))

		installed, err := detector.IsExtensionInstalled(i18n.WithLanguage(context.Background(), "en"), IDETypeVSCode, ExtensionID)

		require.Error(t, err)
		assert.True(t, errors.Is(err, fs.ErrNotExist), "the cause is wrapped: %v", err)
		assert.Contains(t, err.Error(), "Cannot read extensions directory")
		assert.False(t, installed)
	})

	t.Run("the extension is not installed", func(t *testing.T) {
		detector := detectorWithExtensions(t)

		_, err := detector.GetExtensionVersion(i18n.WithLanguage(context.Background(), "tr"), IDETypeVSCode, ExtensionID)

		require.EqualError(t, err, "mehmetsenol.gorev-vscode extension'ı VS Code'de kurulu değil")
	})
}

// TestFileExistsWithVariousInputs tests fileExists with different inputs
func TestFileExistsWithVariousInputs(t *testing.T) {
	// Test with directory path (should return false)
	tempDir := t.TempDir()
	if fileExists(tempDir) {
		t.Error("fileExists should return false for directory path")
	}

	// Test with non-existent file
	if fileExists(filepath.Join(tempDir, "nonexistent.txt")) {
		t.Error("fileExists should return false for non-existent file")
	}

	// Test with existing file
	testFile := filepath.Join(tempDir, "test.txt")
	err := os.WriteFile(testFile, []byte("test"), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}
	if !fileExists(testFile) {
		t.Error("fileExists should return true for existing file")
	}
}

// TestDirExistsWithVariousInputs tests dirExists with different inputs
func TestDirExistsWithVariousInputs(t *testing.T) {
	// Test with file path (should return false)
	tempDir := t.TempDir()
	testFile := filepath.Join(tempDir, "test.txt")
	require.NoError(t, os.WriteFile(testFile, []byte("test"), 0644))
	if dirExists(testFile) {
		t.Error("dirExists should return false for file path")
	}

	// Test with non-existent directory
	if dirExists(filepath.Join(tempDir, "nonexistent")) {
		t.Error("dirExists should return false for non-existent directory")
	}

	// Test with existing directory
	if !dirExists(tempDir) {
		t.Error("dirExists should return true for existing directory")
	}
}

// TestDetectAllIDEsThreadSafety tests thread safety of DetectAllIDEs
func TestDetectAllIDEsThreadSafety(t *testing.T) {
	detector := NewIDEDetector()

	// Call DetectAllIDEs concurrently
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			_, err := detector.DetectAllIDEs(context.Background())
			if err != nil {
				t.Logf("Concurrent detection error: %v", err)
			}
			done <- true
		}()
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}
}

// TestDetectAllIDEsReturnsCopy tests that DetectAllIDEs returns a copy of the map
func TestDetectAllIDEsReturnsCopy(t *testing.T) {
	detector := NewIDEDetector()

	// Get initial results
	ides1, err := detector.DetectAllIDEs(context.Background())
	if err != nil {
		t.Fatalf("DetectAllIDEs failed: %v", err)
	}

	// Get results again
	ides2, err := detector.DetectAllIDEs(context.Background())
	if err != nil {
		t.Fatalf("DetectAllIDEs failed: %v", err)
	}

	// Modifying the first map should not affect the second
	ides1["test"] = &IDEInfo{Type: "test", Name: "Test"}
	if _, exists := ides2["test"]; exists {
		t.Error("Modifying returned map should not affect detector")
	}
}
