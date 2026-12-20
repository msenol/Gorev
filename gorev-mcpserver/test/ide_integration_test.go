package test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/msenol/gorev/internal/gorev"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// skipOutOfCI skips the tests that need the real machine: its IDEs and its home
// directory. CI has neither.
func skipOutOfCI(t *testing.T) {
	t.Helper()

	if os.Getenv("CI") == "true" || os.Getenv("GITHUB_ACTIONS") == "true" {
		t.Skip("Skipping IDE integration tests in CI environment")
	}
}

// TestIDEIntegration_CompleteFlow tests the complete IDE management workflow on the
// machine: what is detected, what the configuration in the home directory says,
// and what the installer answers through its public API
func TestIDEIntegration_CompleteFlow(t *testing.T) {
	skipOutOfCI(t)

	t.Run("IDE Detection Flow", func(t *testing.T) {
		detector := gorev.NewIDEDetector()
		require.NotNil(t, detector)

		detectedIDEs, err := detector.DetectAllIDEs(context.Background())
		require.NoError(t, err)

		// Each detected IDE is found again, with the same information
		for ideType, ide := range detectedIDEs {
			found, exists := detector.GetDetectedIDE(ideType)
			require.True(t, exists, "GetDetectedIDE should return true for detected IDE %s", ideType)
			require.NotNil(t, found)
			assert.Equal(t, ide, found)
			assert.True(t, ide.IsInstalled)
			assert.NotEmpty(t, ide.ExecutablePath, "a detected IDE has an executable")
			assert.Equal(t, ideType, ide.Type)
		}
		allIDEs := detector.GetAllDetectedIDEs()
		assert.Len(t, allIDEs, len(detectedIDEs))

		// An IDE that was not detected is not found
		_, exists := detector.GetDetectedIDE(gorev.IDEType("nope"))
		assert.False(t, exists)
	})

	t.Run("Configuration Management Flow", func(t *testing.T) {
		configManager := gorev.NewIDEConfigManager()
		require.NotNil(t, configManager)

		// Test default configuration
		assert.True(t, configManager.ShouldCheckForUpdates(), "First run should check for updates")

		// Test configuration setters
		originalAutoInstall := configManager.GetConfig().AutoInstall
		require.NoError(t, configManager.SetAutoInstall(true))
		assert.True(t, configManager.GetConfig().AutoInstall, "AutoInstall should be true after SetAutoInstall(true)")

		// Restore original setting
		require.NoError(t, configManager.SetAutoInstall(originalAutoInstall))

		// Test update check timing
		require.NoError(t, configManager.UpdateLastCheckTime())

		// After updating, should not need immediate check
		assert.False(t, configManager.ShouldCheckForUpdates(), "Should not need immediate update check after UpdateLastCheckTime")
	})

	t.Run("Extension Installer Flow", func(t *testing.T) {
		// The latest release is asked of a server of the test, not of GitHub
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"tag_name": "v1.2.3", "assets": [{"name": "gorev-vscode-1.2.3.vsix", "browser_download_url": "https://example.com/gorev-vscode-1.2.3.vsix"}]}`))
		}))
		defer server.Close()

		detector := gorev.NewIDEDetector()
		detectedIDEs, err := detector.DetectAllIDEs(context.Background())
		require.NoError(t, err)

		installer := gorev.NewExtensionInstaller(detector)
		require.NotNil(t, installer)
		installer.GitHubAPIURL = server.URL

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		extensionInfo, err := installer.LatestExtensionInfo(ctx)
		require.NoError(t, err)
		assert.Equal(t, gorev.ExtensionID, extensionInfo.ID)
		assert.Equal(t, "1.2.3", extensionInfo.Version)

		// Every detected IDE answers consistently about the extension: installed
		// means a version, not installed means no version
		for ideType := range detectedIDEs {
			installed, err := detector.IsExtensionInstalled(ctx, ideType, gorev.ExtensionID)
			require.NoError(t, err)

			version, err := detector.GetExtensionVersion(ctx, ideType, gorev.ExtensionID)
			if installed {
				require.NoError(t, err)
				assert.NotEmpty(t, version)
			} else {
				require.Error(t, err)
				assert.Empty(t, version)
			}
		}

		// An IDE that was not detected gets the result and the error that say so
		result, err := installer.InstallExtension(ctx, gorev.IDEType("nope"), extensionInfo)
		require.Error(t, err)
		require.NotNil(t, result)
		assert.False(t, result.Success)
		assert.Equal(t, err.Error(), result.Message)

		result, err = installer.UninstallExtension(ctx, gorev.IDEType("nope"), gorev.ExtensionID)
		require.Error(t, err)
		require.NotNil(t, result)
		assert.False(t, result.Success)

		results, err := installer.InstallToAllIDEs(ctx, extensionInfo)
		if len(detectedIDEs) == 0 {
			require.Error(t, err)
			assert.Nil(t, results)
		} else {
			require.NoError(t, err)
			assert.Len(t, results, len(detectedIDEs))
		}

		// What a download leaves behind, Cleanup removes with the directory
		require.NoError(t, installer.Cleanup())
		_, err = os.Stat(installer.GetDownloadPath())
		assert.True(t, os.IsNotExist(err))
	})
}

// TestIDEIntegration_ErrorHandling tests error scenarios in IDE management
func TestIDEIntegration_ErrorHandling(t *testing.T) {
	skipOutOfCI(t)

	t.Run("Network Errors", func(t *testing.T) {
		detector := gorev.NewIDEDetector()
		require.NotNil(t, detector)
		_, err := detector.DetectAllIDEs(context.Background())
		require.NoError(t, err)
		installer := gorev.NewExtensionInstaller(detector)

		// A URL that is no URL fails before anything is asked of the network
		extensionInfo := &gorev.ExtensionInfo{
			ID:          "test.extension",
			DownloadURL: "invalid-url-format",
		}

		result, err := installer.InstallExtension(context.Background(), gorev.IDETypeVSCode, extensionInfo)
		require.Error(t, err)
		require.NotNil(t, result)
		assert.False(t, result.Success, "Should not succeed with invalid URL")
		assert.Equal(t, err.Error(), result.Message)

		require.NoError(t, installer.Cleanup())
	})

	t.Run("Invalid Extension Data", func(t *testing.T) {
		detector := gorev.NewIDEDetector()
		_, err := detector.DetectAllIDEs(context.Background())
		require.NoError(t, err)
		installer := gorev.NewExtensionInstaller(detector)

		// No IDE to install into: nothing runs on the machine, whatever it has
		result, err := installer.InstallExtension(context.Background(), gorev.IDETypeVSCode, nil)
		require.Error(t, err)
		assert.Nil(t, result, "Nil extension info is refused before anything else")

		for _, extension := range []*gorev.ExtensionInfo{
			{DownloadURL: "https://example.com/test.vsix"},
			{ID: "test.extension"},
			{},
		} {
			result, err := installer.InstallExtension(context.Background(), gorev.IDEType("nope"), extension)

			require.Error(t, err)
			require.NotNil(t, result, "Should return result even with invalid data")
			assert.False(t, result.Success, "Should not succeed with invalid extension data")
		}
	})
}

// TestIDEIntegration_Performance tests performance aspects of IDE management
func TestIDEIntegration_Performance(t *testing.T) {
	skipOutOfCI(t)

	t.Run("Detection Performance", func(t *testing.T) {
		start := time.Now()

		detector := gorev.NewIDEDetector()
		detectedIDEs, err := detector.DetectAllIDEs(context.Background())
		require.NoError(t, err)

		elapsed := time.Since(start)
		t.Logf("Detected %d IDEs in %v", len(detectedIDEs), elapsed)

		assert.Less(t, elapsed, 5*time.Second, "IDE detection took too long")
	})

	t.Run("Config Management Performance", func(t *testing.T) {
		configManager := gorev.NewIDEConfigManager()

		start := time.Now()

		// Perform multiple config operations
		for i := 0; i < 10; i++ {
			require.NoError(t, configManager.SetAutoInstall(i%2 == 0))
			require.NoError(t, configManager.SetAutoUpdate(i%2 == 1))
			require.NoError(t, configManager.UpdateLastCheckTime())
		}

		elapsed := time.Since(start)
		t.Logf("10 config operations completed in %v", elapsed)

		assert.Less(t, elapsed, time.Second, "Config operations took too long")
	})

	t.Run("Concurrent Operations", func(t *testing.T) {
		detector := gorev.NewIDEDetector()

		// Test concurrent detection calls
		numGoroutines := 5
		results := make(chan int, numGoroutines)
		errors := make(chan error, numGoroutines)

		start := time.Now()
		for i := 0; i < numGoroutines; i++ {
			go func() {
				ides, err := detector.DetectAllIDEs(context.Background())
				if err != nil {
					errors <- err
					return
				}
				results <- len(ides)
			}()
		}

		// Collect results: they all agree on how many IDEs there are
		counts := make([]int, 0, numGoroutines)
		for i := 0; i < numGoroutines; i++ {
			select {
			case count := <-results:
				counts = append(counts, count)
			case err := <-errors:
				t.Errorf("Concurrent detection failed: %v", err)
			case <-time.After(10 * time.Second):
				t.Fatal("Concurrent detection timed out")
			}
		}
		t.Logf("Completed %d concurrent detections in %v", numGoroutines, time.Since(start))

		for _, count := range counts {
			assert.Equal(t, counts[0], count)
		}
	})
}

// Benchmark tests
func BenchmarkIDEDetection(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		detector := gorev.NewIDEDetector()
		if _, err := detector.DetectAllIDEs(context.Background()); err != nil {
			b.Fatalf("IDE detection failed: %v", err)
		}
	}
}

func BenchmarkConfigOperations(b *testing.B) {
	configManager := gorev.NewIDEConfigManager()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := configManager.SetAutoInstall(i%2 == 0); err != nil {
			b.Fatalf("SetAutoInstall failed: %v", err)
		}
		if err := configManager.UpdateLastCheckTime(); err != nil {
			b.Fatalf("UpdateLastCheckTime failed: %v", err)
		}
	}
}

// TestIDEInstallerPaths pins the download directory the installer shares
func TestIDEInstallerPaths(t *testing.T) {
	installer := gorev.NewExtensionInstaller(gorev.NewIDEDetector())

	// The directory of the downloads is created by the first download, not by the
	// installer, so that a failure to create it is reported where it happens
	downloadPath := installer.GetDownloadPath()
	require.Equal(t, filepath.Join(os.TempDir(), "gorev-extensions"), downloadPath)

	require.NoError(t, os.MkdirAll(downloadPath, 0755))
	testFile := filepath.Join(downloadPath, "test-cleanup.txt")
	require.NoError(t, os.WriteFile(testFile, []byte("test"), 0644))

	require.NoError(t, installer.Cleanup())

	_, err := os.Stat(downloadPath)
	assert.True(t, os.IsNotExist(err), "Download directory should be removed after cleanup")
}
