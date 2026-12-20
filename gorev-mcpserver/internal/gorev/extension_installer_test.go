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
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/msenol/gorev/internal/i18n"
)

// englishMessages loads the bundles and makes the process speak English, for the
// tests that read an English message
func englishMessages(t *testing.T) {
	t.Helper()

	require.NoError(t, i18n.Initialize())
	t.Setenv(i18n.LanguageEnv, "en")
}

func TestNewExtensionInstaller(t *testing.T) {
	detector := NewIDEDetector()
	installer := NewExtensionInstaller(detector)

	require.NotNil(t, installer)
	assert.Same(t, detector, installer.detector)
	assert.NotNil(t, installer.client)
	assert.Equal(t, filepath.Join(os.TempDir(), "gorev-extensions"), installer.downloadPath,
		"the packages are downloaded to a directory of their own")
	assert.Equal(t, "https://api.github.com", installer.GitHubAPIURL, "the releases are asked of GitHub")
}

func TestExtensionInstaller_LatestExtensionInfo(t *testing.T) {
	englishMessages(t)

	const downloadURL = "https://github.com/msenol/Gorev/releases/download/v1.2.3/gorev-vscode-1.2.3.vsix"
	release := func(assets ...map[string]interface{}) string {
		body, err := json.Marshal(map[string]interface{}{
			"tag_name": "v1.2.3",
			"name":     "Release v1.2.3",
			"assets":   assets,
		})
		require.NoError(t, err)
		return string(body)
	}
	vsixAsset := func(name string) map[string]interface{} {
		return map[string]interface{}{"name": name, "browser_download_url": downloadURL}
	}

	t.Run("a release with a VSIX asset", func(t *testing.T) {
		var gotPath, gotAccept, gotAgent string
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotPath, gotAccept, gotAgent = r.URL.Path, r.Header.Get("Accept"), r.Header.Get("User-Agent")
			_, _ = w.Write([]byte(release(
				map[string]interface{}{"name": "gorev-vscode-1.2.3.sha256", "browser_download_url": "https://example.com/sum"},
				vsixAsset("gorev-vscode-1.2.3.vsix"),
			)))
		}))
		defer server.Close()

		installer := NewExtensionInstaller(NewIDEDetector())
		installer.GitHubAPIURL = server.URL

		info, err := installer.LatestExtensionInfo(context.Background())

		require.NoError(t, err)
		assert.Equal(t, &ExtensionInfo{
			ID:          ExtensionID,
			Name:        ExtensionName,
			Version:     "1.2.3",
			Publisher:   ExtensionPublisher,
			DownloadURL: downloadURL,
		}, info)

		// The release of the repository is asked of the API the installer is given
		assert.Equal(t, "/repos/msenol/Gorev/releases/latest", gotPath)
		assert.Equal(t, "application/vnd.github.v3+json", gotAccept)
		assert.Equal(t, "Gorev-Extension-Installer/1.0", gotAgent)
	})

	t.Run("a release without a VSIX asset", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(release(map[string]interface{}{"name": "gorev-vscode-1.2.3.sha256"})))
		}))
		defer server.Close()

		installer := NewExtensionInstaller(NewIDEDetector())
		installer.GitHubAPIURL = server.URL

		info, err := installer.LatestExtensionInfo(i18n.WithLanguage(context.Background(), "tr"))

		require.EqualError(t, err, "release'de VSIX dosyası bulunamadı")
		assert.Nil(t, info)
	})

	t.Run("an asset name too short to hold a version", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(release(vsixAsset("gorev.vsix"))))
		}))
		defer server.Close()

		installer := NewExtensionInstaller(NewIDEDetector())
		installer.GitHubAPIURL = server.URL

		info, err := installer.LatestExtensionInfo(context.Background())

		require.EqualError(t, err, "invalid asset name format: gorev.vsix")
		assert.Nil(t, info)
	})

	t.Run("an answer that is not 200", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusForbidden)
		}))
		defer server.Close()

		installer := NewExtensionInstaller(NewIDEDetector())
		installer.GitHubAPIURL = server.URL

		info, err := installer.LatestExtensionInfo(context.Background())

		require.EqualError(t, err, "GitHub API request failed with HTTP status code: 403")
		assert.Nil(t, info)
	})

	t.Run("an answer that is not JSON", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("<html>Not found</html>"))
		}))
		defer server.Close()

		installer := NewExtensionInstaller(NewIDEDetector())
		installer.GitHubAPIURL = server.URL

		info, err := installer.LatestExtensionInfo(context.Background())

		var syntax *json.SyntaxError
		require.True(t, errors.As(err, &syntax), "the cause is the answer's: %v", err)
		assert.Nil(t, info)
	})

	t.Run("a cancelled context", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			<-r.Context().Done()
		}))
		defer server.Close()

		installer := NewExtensionInstaller(NewIDEDetector())
		installer.GitHubAPIURL = server.URL
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		info, err := installer.LatestExtensionInfo(ctx)

		require.ErrorIs(t, err, context.Canceled)
		assert.Nil(t, info)
	})
}

func TestExtensionInstaller_downloadVSIX(t *testing.T) {
	const content = "fake-vsix-content"
	checksum := sha256.Sum256([]byte(content))

	tests := []struct {
		name        string
		status      int
		body        string
		checksum    string
		slow        bool
		expectError bool
	}{
		{name: "Successful download", status: http.StatusOK, body: content},
		{name: "Successful download with a matching checksum", status: http.StatusOK, body: content, checksum: hex.EncodeToString(checksum[:])},
		{name: "Server returns 404", status: http.StatusNotFound, expectError: true},
		{name: "Server timeout", status: http.StatusOK, body: content, slow: true, expectError: true},
		{name: "Checksum does not match", status: http.StatusOK, body: content, checksum: strings.Repeat("0", 64), expectError: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tt.slow {
					time.Sleep(100 * time.Millisecond) // Simulate slow response
				}
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()

			installer := NewExtensionInstaller(NewIDEDetector())
			// A directory nothing else uses, which the download has to create
			installer.downloadPath = filepath.Join(t.TempDir(), "downloads")

			extensionInfo := &ExtensionInfo{
				ID:          "test.extension",
				Name:        "Test Extension",
				Version:     "1.0.0",
				DownloadURL: server.URL + "/test.vsix",
				Checksum:    tt.checksum,
			}

			timeout := 5 * time.Second
			if tt.slow {
				timeout = 50 * time.Millisecond // Should timeout with short context deadline
			}
			ctx, cancel := context.WithTimeout(context.Background(), timeout)
			defer cancel()

			filePath, err := installer.downloadVSIX(ctx, extensionInfo)

			// Whatever happened, the download directory holds the whole package, or it
			// is empty, or it was never created because there was nothing to write
			entries, readErr := os.ReadDir(installer.downloadPath)
			if tt.expectError {
				require.Error(t, err)
				if readErr == nil {
					assert.Empty(t, entries)
				} else {
					assert.True(t, os.IsNotExist(readErr), "reading the download directory: %v", readErr)
				}
				return
			}
			require.NoError(t, readErr)
			require.NoError(t, err)
			require.Len(t, entries, 1)
			assert.Equal(t, "test.extension-1.0.0.vsix", entries[0].Name())

			written, err := os.ReadFile(filePath)
			require.NoError(t, err)
			assert.Equal(t, tt.body, string(written))
		})
	}
}

func TestExtensionInstaller_verifyChecksum(t *testing.T) {
	// Create temporary test file
	tempFile, err := os.CreateTemp("", "test-checksum-*.txt")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer func() { _ = os.Remove(tempFile.Name()) }()

	testContent := "test content"
	_, _ = tempFile.WriteString(testContent)
	_ = tempFile.Close()

	// Calculate expected checksum (SHA256 of "test content")
	expectedChecksum := "6ae8a75555209fd6c44157c0aed8016e763ff435a19cf186f76863140143ff72"

	detector := NewIDEDetector()
	installer := NewExtensionInstaller(detector)

	testCases := []struct {
		name             string
		filePath         string
		expectedChecksum string
		expectMatch      bool
		expectError      bool
	}{
		{
			name:             "Valid checksum match",
			filePath:         tempFile.Name(),
			expectedChecksum: expectedChecksum,
			expectMatch:      true,
			expectError:      false,
		},
		{
			name:             "Invalid checksum",
			filePath:         tempFile.Name(),
			expectedChecksum: "invalid-checksum",
			expectMatch:      false,
			expectError:      false,
		},
		{
			name:             "Non-existent file",
			filePath:         "/nonexistent/file.txt",
			expectedChecksum: expectedChecksum,
			expectMatch:      false,
			expectError:      true,
		},
		{
			name:             "Empty checksum",
			filePath:         tempFile.Name(),
			expectedChecksum: "",
			expectMatch:      false, // Empty checksum will not match actual checksum
			expectError:      false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			match, err := installer.verifyChecksum(tc.filePath, tc.expectedChecksum)

			if tc.expectError && err == nil {
				t.Error("Expected error but got none")
			}

			if !tc.expectError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}

			if match != tc.expectMatch {
				t.Errorf("Expected match=%v, got match=%v", tc.expectMatch, match)
			}
		})
	}
}

// fakeIDE writes the command line of an IDE into the directory: a shell script that
// notes its arguments in the log file, prints a line on each of its outputs, waits
// before it ends when told to, and exits with the status given
func fakeIDE(t *testing.T, dir, log string, wait time.Duration, status int) string {
	t.Helper()

	script := fmt.Sprintf(`#!/bin/sh
printf '%%s\n' "$@" >> %q
echo "installing the extension"
echo "a warning from the IDE" >&2
`, log)
	if wait > 0 {
		script += fmt.Sprintf("sleep %d\n", int(wait.Seconds()))
	}
	script += fmt.Sprintf("exit %d\n", status)

	path := filepath.Join(dir, "code")
	require.NoError(t, os.MkdirAll(dir, 0755))
	require.NoError(t, os.WriteFile(path, []byte(script), 0755))
	return path
}

// fakeIDEFixture is an installer whose detector found one VS Code that runs the
// fake IDE, and what the tests look at: the log of the IDE, its extensions
// directory and the server of the package
type fakeIDEFixture struct {
	installer  *ExtensionInstaller
	log        string
	extensions string
	server     *httptest.Server
}

// newFakeIDEFixture answers with a fixture whose IDE waits before it ends and
// exits with the status
func newFakeIDEFixture(t *testing.T, wait time.Duration, status int) *fakeIDEFixture {
	t.Helper()

	dir := t.TempDir()
	log := filepath.Join(dir, "ide.log")
	extensions := t.TempDir()
	installer := installerWithIDE(t, &IDEInfo{
		Type:           IDETypeVSCode,
		Name:           "VS Code",
		IsInstalled:    true,
		ExecutablePath: fakeIDE(t, dir, log, wait, status),
		ExtensionsPath: extensions,
	})

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("fake-vsix-content"))
	}))
	t.Cleanup(server.Close)

	return &fakeIDEFixture{installer: installer, log: log, extensions: extensions, server: server}
}

// extensionInfo is the package the fixture installs
func (f *fakeIDEFixture) extensionInfo() *ExtensionInfo {
	return &ExtensionInfo{
		ID:          ExtensionID,
		Name:        ExtensionName,
		Version:     "1.2.3",
		DownloadURL: f.server.URL + "/" + ExtensionID + "-1.2.3.vsix",
	}
}

// downloadDirectoryIsEmpty says whether the downloads of the installer left nothing
func downloadDirectoryIsEmpty(t *testing.T, installer *ExtensionInstaller) bool {
	t.Helper()

	entries, err := os.ReadDir(installer.downloadPath)
	if os.IsNotExist(err) {
		return true
	}
	require.NoError(t, err)
	return len(entries) == 0
}

// installerWithOwnDirectory answers with an installer that downloads to a directory
// of its own
func installerWithOwnDirectory(t *testing.T) *ExtensionInstaller {
	t.Helper()

	installer := NewExtensionInstaller(NewIDEDetector())
	installer.downloadPath = filepath.Join(t.TempDir(), "downloads")
	return installer
}

// installerWithIDE answers with an installer that downloads to a directory of its
// own and whose detector found the IDE
func installerWithIDE(t *testing.T, ide *IDEInfo) *ExtensionInstaller {
	t.Helper()

	installer := installerWithOwnDirectory(t)
	installer.detector.detectedIDEs[ide.Type] = ide
	return installer
}

func TestExtensionInstaller_InstallExtension(t *testing.T) {
	englishMessages(t)

	t.Run("downloads the package and installs it with the IDE", func(t *testing.T) {
		f := newFakeIDEFixture(t, 0, 0)

		result, err := f.installer.InstallExtension(context.Background(), IDETypeVSCode, f.extensionInfo())

		require.NoError(t, err)
		assert.True(t, result.Success)
		assert.Equal(t, "1.2.3", result.Version)
		assert.Equal(t, "✓ Gorev VS Code Extension successfully installed to VS Code (v1.2.3)", result.Message)

		// The IDE was given the package to install, and nothing of the download is left
		noted, err := os.ReadFile(f.log)
		require.NoError(t, err)
		assert.Equal(t, "--install-extension\n"+filepath.Join(f.installer.downloadPath, ExtensionID+"-1.2.3.vsix")+"\n", string(noted))
		assert.True(t, downloadDirectoryIsEmpty(t, f.installer))
	})

	t.Run("the IDE has the version already", func(t *testing.T) {
		f := newFakeIDEFixture(t, 0, 0)
		require.NoError(t, os.Mkdir(filepath.Join(f.extensions, ExtensionID+"-1.2.3"), 0755))

		result, err := f.installer.InstallExtension(context.Background(), IDETypeVSCode, f.extensionInfo())

		require.NoError(t, err)
		assert.True(t, result.Success)
		assert.Equal(t, "1.2.3", result.Version)
		assert.Equal(t, "Gorev VS Code Extension already installed in VS Code (v1.2.3)", result.Message)

		// Neither the IDE was run nor anything downloaded
		assert.NoFileExists(t, f.log)
		assert.True(t, downloadDirectoryIsEmpty(t, f.installer))
	})

	t.Run("the IDE was not detected", func(t *testing.T) {
		f := newFakeIDEFixture(t, 0, 0)

		result, err := f.installer.InstallExtension(context.Background(), IDETypeCursor, f.extensionInfo())

		require.EqualError(t, err, "cursor not detected")
		assert.Equal(t, err.Error(), result.Message)
		assert.False(t, result.Success)
	})

	t.Run("an unsupported IDE type", func(t *testing.T) {
		const ideType = IDEType("other")
		f := newFakeIDEFixture(t, 0, 0)
		f.installer.detector.detectedIDEs[ideType] = &IDEInfo{Type: ideType, Name: "Other", IsInstalled: true, ExecutablePath: "/bin/true", ExtensionsPath: f.extensions}

		result, err := f.installer.InstallExtension(context.Background(), ideType, f.extensionInfo())

		require.EqualError(t, err, "Failed to install Gorev VS Code Extension to Other: Unsupported IDE type: other")
		assert.Equal(t, err.Error(), result.Message)
		assert.False(t, result.Success)
		assert.True(t, downloadDirectoryIsEmpty(t, f.installer), "the package was downloaded for nothing, and removed")
	})

	t.Run("an IDE without an executable", func(t *testing.T) {
		f := newFakeIDEFixture(t, 0, 0)
		f.installer.detector.detectedIDEs[IDETypeVSCode].ExecutablePath = ""

		result, err := f.installer.InstallExtension(context.Background(), IDETypeVSCode, f.extensionInfo())

		require.EqualError(t, err, "Failed to install Gorev VS Code Extension to VS Code: IDE executable not found")
		assert.Equal(t, err.Error(), result.Message)
		assert.False(t, result.Success)
		// The package was downloaded for nothing, and removed
		assert.True(t, downloadDirectoryIsEmpty(t, f.installer))
	})

	t.Run("a download that fails", func(t *testing.T) {
		f := newFakeIDEFixture(t, 0, 0)
		info := f.extensionInfo()
		info.DownloadURL = "not a url"

		result, err := f.installer.InstallExtension(context.Background(), IDETypeVSCode, info)

		require.ErrorContains(t, err, "Failed to download Gorev VS Code Extension: ")
		assert.Equal(t, err.Error(), result.Message)
		assert.NoFileExists(t, f.log, "the IDE was not run")
	})

	t.Run("no extension info", func(t *testing.T) {
		f := newFakeIDEFixture(t, 0, 0)

		result, err := f.installer.InstallExtension(context.Background(), IDETypeVSCode, nil)

		require.EqualError(t, err, "extension info cannot be nil")
		assert.Nil(t, result)
	})
}

// TestExtensionInstaller_InstallReportsWhatTheIDEPrinted pins that a failing IDE
// command ends up in the error, with its cause, and in the message of the result
func TestExtensionInstaller_InstallReportsWhatTheIDEPrinted(t *testing.T) {
	englishMessages(t)
	f := newFakeIDEFixture(t, 0, 1)

	result, err := f.installer.InstallExtension(context.Background(), IDETypeVSCode, f.extensionInfo())

	require.Error(t, err)
	var exit *exec.ExitError
	assert.True(t, errors.As(err, &exit), "the cause is wrapped: %v", err)
	// What the IDE printed is on one line, before the cause
	assert.EqualError(t, err, "Failed to install Gorev VS Code Extension to VS Code: installing the extension a warning from the IDE: exit status 1")
	assert.Equal(t, err.Error(), result.Message)
	assert.False(t, result.Success)
	assert.True(t, downloadDirectoryIsEmpty(t, f.installer), "the package was removed")
}

// TestExtensionInstaller_InstallEndsWithTheContext pins that a request that ends
// while the IDE is still running ends the IDE command, and the installation with it
func TestExtensionInstaller_InstallEndsWithTheContext(t *testing.T) {
	f := newFakeIDEFixture(t, 2*time.Second, 0)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		// The IDE noted its arguments: it is running, and the request ends
		deadline := time.Now().Add(10 * time.Second)
		for !fileExists(f.log) && time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
		}
		cancel()
	}()

	_, err := f.installer.InstallExtension(ctx, IDETypeVSCode, f.extensionInfo())
	<-ended

	require.ErrorIs(t, err, context.Canceled)
	assert.FileExists(t, f.log, "the IDE was running when the request ended")
	assert.True(t, downloadDirectoryIsEmpty(t, f.installer))
}

func TestExtensionInstaller_UninstallExtension(t *testing.T) {
	englishMessages(t)

	t.Run("uninstalls the extension with the IDE", func(t *testing.T) {
		f := newFakeIDEFixture(t, 0, 0)
		require.NoError(t, os.Mkdir(filepath.Join(f.extensions, ExtensionID+"-1.2.3"), 0755))

		result, err := f.installer.UninstallExtension(context.Background(), IDETypeVSCode, ExtensionID)

		require.NoError(t, err)
		assert.True(t, result.Success)
		assert.Equal(t, "✓ mehmetsenol.gorev-vscode successfully uninstalled from VS Code", result.Message)

		noted, err := os.ReadFile(f.log)
		require.NoError(t, err)
		assert.Equal(t, "--uninstall-extension\n"+ExtensionID+"\n", string(noted))
	})

	t.Run("the IDE does not have the extension", func(t *testing.T) {
		f := newFakeIDEFixture(t, 0, 0)

		result, err := f.installer.UninstallExtension(i18n.WithLanguage(context.Background(), "tr"), IDETypeVSCode, ExtensionID)

		require.EqualError(t, err, "mehmetsenol.gorev-vscode extension'ı VS Code'de kurulu değil")
		assert.Equal(t, err.Error(), result.Message)
		assert.False(t, result.Success)
		assert.NoFileExists(t, f.log, "the IDE was not run")
	})

	t.Run("the extensions directory of the IDE cannot be read", func(t *testing.T) {
		f := newFakeIDEFixture(t, 0, 0)
		require.NoError(t, os.RemoveAll(f.extensions))

		result, err := f.installer.UninstallExtension(context.Background(), IDETypeVSCode, ExtensionID)

		// The failure of the lookup is reported as what it is, not as a missing extension
		require.ErrorContains(t, err, "Cannot read extensions directory "+f.extensions)
		assert.Equal(t, err.Error(), result.Message)
		assert.False(t, result.Success)
		assert.NoFileExists(t, f.log, "the IDE was not run")
	})

	t.Run("the IDE has no extensions directory", func(t *testing.T) {
		f := newFakeIDEFixture(t, 0, 0)
		f.installer.detector.detectedIDEs[IDETypeVSCode].ExtensionsPath = ""

		result, err := f.installer.UninstallExtension(context.Background(), IDETypeVSCode, ExtensionID)

		require.EqualError(t, err, "Extensions path not found for VS Code")
		assert.Equal(t, err.Error(), result.Message)
	})

	t.Run("the IDE was not detected", func(t *testing.T) {
		f := newFakeIDEFixture(t, 0, 0)

		result, err := f.installer.UninstallExtension(context.Background(), IDETypeWindsurf, ExtensionID)

		require.EqualError(t, err, "windsurf not detected")
		assert.Equal(t, err.Error(), result.Message)
	})

	t.Run("an unsupported IDE type", func(t *testing.T) {
		const ideType = IDEType("other")
		f := newFakeIDEFixture(t, 0, 0)
		f.installer.detector.detectedIDEs[ideType] = &IDEInfo{Type: ideType, Name: "Other", IsInstalled: true, ExecutablePath: "/bin/true", ExtensionsPath: f.extensions}
		require.NoError(t, os.Mkdir(filepath.Join(f.extensions, ExtensionID+"-1.2.3"), 0755))

		result, err := f.installer.UninstallExtension(context.Background(), ideType, ExtensionID)

		require.EqualError(t, err, "Failed to uninstall mehmetsenol.gorev-vscode from Other: Unsupported IDE type: other")
		assert.Equal(t, err.Error(), result.Message)
	})

	t.Run("an IDE without an executable", func(t *testing.T) {
		f := newFakeIDEFixture(t, 0, 0)
		require.NoError(t, os.Mkdir(filepath.Join(f.extensions, ExtensionID+"-1.2.3"), 0755))
		f.installer.detector.detectedIDEs[IDETypeVSCode].ExecutablePath = ""

		result, err := f.installer.UninstallExtension(context.Background(), IDETypeVSCode, ExtensionID)

		require.EqualError(t, err, "Failed to uninstall mehmetsenol.gorev-vscode from VS Code: IDE executable not found")
		assert.Equal(t, err.Error(), result.Message)
	})
}

// TestExtensionInstaller_UninstallReportsWhatTheIDEPrinted pins that a failing IDE
// command ends up in the error, with its cause, and in the message of the result
func TestExtensionInstaller_UninstallReportsWhatTheIDEPrinted(t *testing.T) {
	englishMessages(t)
	f := newFakeIDEFixture(t, 0, 2)
	require.NoError(t, os.Mkdir(filepath.Join(f.extensions, ExtensionID+"-1.2.3"), 0755))

	result, err := f.installer.UninstallExtension(context.Background(), IDETypeVSCode, ExtensionID)

	require.Error(t, err)
	var exit *exec.ExitError
	assert.True(t, errors.As(err, &exit), "the cause is wrapped: %v", err)
	assert.EqualError(t, err, "Failed to uninstall mehmetsenol.gorev-vscode from VS Code: installing the extension a warning from the IDE: exit status 2")
	assert.Equal(t, err.Error(), result.Message)
	assert.False(t, result.Success)
}

// TestExtensionInstaller_UninstallEndsWithTheContext pins that a request that ends
// while the IDE is still running ends the IDE command, and the uninstallation with it
func TestExtensionInstaller_UninstallEndsWithTheContext(t *testing.T) {
	f := newFakeIDEFixture(t, 2*time.Second, 0)
	require.NoError(t, os.Mkdir(filepath.Join(f.extensions, ExtensionID+"-1.2.3"), 0755))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		deadline := time.Now().Add(10 * time.Second)
		for !fileExists(f.log) && time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
		}
		cancel()
	}()

	_, err := f.installer.UninstallExtension(ctx, IDETypeVSCode, ExtensionID)
	<-ended

	require.ErrorIs(t, err, context.Canceled)
	assert.FileExists(t, f.log, "the IDE was running when the request ended")
}

// TestExtensionInstaller_KeepsTheIDEOutputOffTheProcessStdout pins that what the
// IDE prints on its outputs never reaches the outputs of the process: serve speaks
// MCP over them
func TestExtensionInstaller_KeepsTheIDEOutputOffTheProcessStdout(t *testing.T) {
	englishMessages(t)

	reader, writer, err := os.Pipe()
	require.NoError(t, err)
	saved := os.Stdout
	os.Stdout = writer
	t.Cleanup(func() {
		os.Stdout = saved
		_ = reader.Close()
		_ = writer.Close()
	})

	// A successful and a failing run of the IDE
	f := newFakeIDEFixture(t, 0, 0)
	_, err = f.installer.InstallExtension(context.Background(), IDETypeVSCode, f.extensionInfo())
	require.NoError(t, err)
	failing := newFakeIDEFixture(t, 0, 1)
	_, err = failing.installer.InstallExtension(context.Background(), IDETypeVSCode, failing.extensionInfo())
	require.Error(t, err)

	require.NoError(t, writer.Close())
	printed, err := io.ReadAll(reader)
	require.NoError(t, err)
	assert.Empty(t, printed, "the output of the IDE reached the process stdout")
}

func TestExtensionInstaller_InstallToAllIDEs(t *testing.T) {
	englishMessages(t)
	dir := t.TempDir()
	extensions := t.TempDir()
	// Two IDEs: the one installs, the other fails and says why
	installer := installerWithIDE(t, &IDEInfo{
		Type:           IDETypeVSCode,
		Name:           "VS Code",
		IsInstalled:    true,
		ExecutablePath: fakeIDE(t, filepath.Join(dir, "vscode"), filepath.Join(dir, "vscode.log"), 0, 0),
		ExtensionsPath: extensions,
	})
	installer.detector.detectedIDEs[IDETypeCursor] = &IDEInfo{
		Type:           IDETypeCursor,
		Name:           "Cursor",
		IsInstalled:    true,
		ExecutablePath: fakeIDE(t, filepath.Join(dir, "cursor"), filepath.Join(dir, "cursor.log"), 0, 1),
		ExtensionsPath: extensions,
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("fake-vsix-content"))
	}))
	defer server.Close()

	t.Run("every IDE gets its result, the one that fails too", func(t *testing.T) {
		results, err := installer.InstallToAllIDEs(context.Background(), &ExtensionInfo{
			ID: ExtensionID, Name: ExtensionName, Version: "1.2.3", DownloadURL: server.URL + "/none.vsix",
		})

		require.NoError(t, err)
		require.Len(t, results, 2)
		byIDE := map[string]InstallResult{}
		for _, result := range results {
			byIDE[result.IDE] = result
		}
		assert.True(t, byIDE["vscode"].Success)
		assert.False(t, byIDE["cursor"].Success)
		assert.Equal(t, "Failed to install Gorev VS Code Extension to Cursor: installing the extension a warning from the IDE: exit status 1", byIDE["cursor"].Message)
	})

	t.Run("no IDE detected is an error", func(t *testing.T) {
		empty := NewExtensionInstaller(NewIDEDetector())

		results, err := empty.InstallToAllIDEs(i18n.WithLanguage(context.Background(), "tr"), &ExtensionInfo{ID: ExtensionID})

		require.EqualError(t, err, "Hiç IDE algılanamadı")
		assert.Nil(t, results)
	})
}

func TestExtensionInstaller_Cleanup(t *testing.T) {
	detector := NewIDEDetector()
	installer := NewExtensionInstaller(detector)
	// A directory nothing else uses: the download directory is shared by every installer
	installer.downloadPath = t.TempDir()

	// Create test file in download directory
	testFile := filepath.Join(installer.downloadPath, "test-file.txt")
	err := os.WriteFile(testFile, []byte("test"), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(testFile); os.IsNotExist(err) {
		t.Error("Test file should exist before cleanup")
	}

	// Run cleanup
	err = installer.Cleanup()
	if err != nil {
		t.Errorf("Cleanup should not return error: %v", err)
	}

	// Verify directory was cleaned up
	if _, err := os.Stat(installer.downloadPath); !os.IsNotExist(err) {
		t.Error("Download directory should be removed after cleanup")
	}
}

// Benchmark tests
func BenchmarkExtensionInstaller_verifyChecksum(b *testing.B) {
	// Create test file
	tempFile, err := os.CreateTemp("", "benchmark-checksum-*.txt")
	if err != nil {
		b.Fatalf("Failed to create temp file: %v", err)
	}
	defer func() { _ = os.Remove(tempFile.Name()) }()

	_, _ = tempFile.WriteString("test content")
	_ = tempFile.Close()

	detector := NewIDEDetector()
	installer := NewExtensionInstaller(detector)
	checksum := "6ae8a75555209fd6c44157c0aed8016e763ff435a19cf186f76863140143ff72"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = installer.verifyChecksum(tempFile.Name(), checksum)
	}
}

// Test helper functions
func TestExtensionInfo_Validation(t *testing.T) {
	testCases := []struct {
		name      string
		extension ExtensionInfo
		valid     bool
	}{
		{
			name: "Valid extension info",
			extension: ExtensionInfo{
				ID:          "test.extension",
				Name:        "Test Extension",
				Version:     "1.0.0",
				DownloadURL: "https://example.com/test.vsix",
			},
			valid: true,
		},
		{
			name: "Missing ID",
			extension: ExtensionInfo{
				Name:        "Test Extension",
				DownloadURL: "https://example.com/test.vsix",
			},
			valid: false,
		},
		{
			name: "Missing download URL",
			extension: ExtensionInfo{
				ID:   "test.extension",
				Name: "Test Extension",
			},
			valid: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			valid := tc.extension.ID != "" && tc.extension.DownloadURL != ""
			if valid != tc.valid {
				t.Errorf("Expected valid=%v, got valid=%v", tc.valid, valid)
			}
		})
	}
}

func TestInstallResult_String(t *testing.T) {
	result := InstallResult{
		Success:   true,
		Message:   "Installation successful",
		Extension: "test.extension",
		IDE:       "vscode",
		Version:   "1.0.0",
	}

	// Test that all fields are properly set
	if !result.Success {
		t.Error("Success should be true")
	}

	if result.Message == "" {
		t.Error("Message should not be empty")
	}

	if result.Extension == "" {
		t.Error("Extension should not be empty")
	}

	if result.IDE == "" {
		t.Error("IDE should not be empty")
	}
}

// Edge case tests
func TestExtensionInstaller_ContextCancellation(t *testing.T) {
	installer := installerWithOwnDirectory(t)

	// Create a context that's already cancelled
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	extensionInfo := &ExtensionInfo{
		ID:          "test.extension",
		DownloadURL: "https://example.com/test.vsix",
	}

	_, err := installer.downloadVSIX(ctx, extensionInfo)
	if err == nil {
		t.Error("Expected error due to cancelled context")
	}

	if !strings.Contains(err.Error(), "context") {
		t.Error("Error should mention context cancellation")
	}
}

func TestExtensionInstaller_LargeFileHandling(t *testing.T) {
	// Create a server that returns a large response
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Write 1MB of data
		data := make([]byte, 1024*1024)
		for i := range data {
			data[i] = byte(i % 256)
		}
		w.Header().Set("Content-Type", "application/zip")
		// The handler runs in its own goroutine, so it reports instead of FailNow
		if _, err := w.Write(data); err != nil {
			t.Errorf("Failed to write the large response: %v", err)
		}
	}))
	defer server.Close()

	installer := installerWithOwnDirectory(t)

	extensionInfo := &ExtensionInfo{
		ID:          "test.extension",
		DownloadURL: server.URL + "/large.vsix",
	}

	ctx := context.Background()
	filePath, err := installer.downloadVSIX(ctx, extensionInfo)

	if err != nil {
		t.Errorf("Should handle large file download: %v", err)
	}

	if filePath != "" {
		t.Cleanup(func() { assert.NoError(t, os.Remove(filePath)) })

		// Verify file size
		stat, err := os.Stat(filePath)
		if err != nil {
			t.Errorf("Downloaded file should exist: %v", err)
		}

		if stat.Size() != 1024*1024 {
			t.Errorf("Expected file size 1MB, got %d bytes", stat.Size())
		}
	}
}
