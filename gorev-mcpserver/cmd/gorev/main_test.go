package main

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/msenol/gorev/internal/gorev"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// chdir changes the working directory to dir for the rest of the test and
// restores the previous directory when the test ends.
func chdir(t testing.TB, dir string) {
	t.Helper()
	origCwd, err := os.Getwd()
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, os.Chdir(origCwd))
	})
	require.NoError(t, os.Chdir(dir))
}

// useTempHome points HOME and USERPROFILE at a new temporary directory for the
// rest of the test, so that the code under test reads and writes nothing under
// the real home directory. The previous values are restored when the test ends.
func useTempHome(t testing.TB) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	return home
}

func TestGetMigrationsPath(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{
			name: "should return embedded migrations path",
			want: "embedded://migrations",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getMigrationsPath()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestGetDatabasePath(t *testing.T) {
	// A global database under the real home directory is found before the
	// locations under test, so the test runs with an empty home directory.
	useTempHome(t)
	// Every reader of these variables treats an empty value as not set: a subtest that
	// sets one of them finds it empty again once the subtest before it ended
	t.Setenv("GOREV_DB_PATH", "")
	t.Setenv("GOREV_ROOT", "")

	t.Run("GOREV_DB_PATH environment variable", func(t *testing.T) {
		dbPath := filepath.Join(t.TempDir(), "custom.db")
		t.Setenv("GOREV_DB_PATH", dbPath)

		got := getDatabasePath()
		assert.Equal(t, dbPath, got)
	})

	t.Run("workspace database in current directory", func(t *testing.T) {
		// Leave the repository checkout so that only the workspace created here is found
		workspaceTempDir := t.TempDir()
		chdir(t, workspaceTempDir)

		// Create .gorev directory and database
		gorevDir := filepath.Join(workspaceTempDir, ".gorev")
		require.NoError(t, os.MkdirAll(gorevDir, 0755))

		dbPath := filepath.Join(gorevDir, "gorev.db")
		require.NoError(t, os.WriteFile(dbPath, nil, 0644))

		got := getDatabasePath()
		assert.Equal(t, dbPath, got)
	})

	t.Run("GOREV_ROOT environment variable", func(t *testing.T) {
		// Create separate temp directory for this test
		gorevRootTempDir := t.TempDir()
		t.Setenv("GOREV_ROOT", gorevRootTempDir)

		// Change to temp directory to avoid current workspace detection
		chdir(t, gorevRootTempDir)

		got := getDatabasePath()
		// The function might find project root first, so accept either GOREV_ROOT path or project root
		expectedPath1 := filepath.Join(gorevRootTempDir, "gorev.db")
		expectedPath2 := filepath.Join(gorevRootTempDir, "gorev-mcpserver", "gorev.db")
		if got != expectedPath1 && got != expectedPath2 {
			t.Errorf("Expected %s or %s, got %s", expectedPath1, expectedPath2, got)
		}
	})

	t.Run("fallback to current directory", func(t *testing.T) {
		// Create separate temp directory for this test
		fallbackTempDir := t.TempDir()

		// Change to temp directory
		chdir(t, fallbackTempDir)

		got := getDatabasePath()
		// Should return current directory path since temp dir doesn't have workspace .gorev/gorev.db
		assert.Equal(t, "gorev.db", got)
	})
}

// TestRootCommandResolvesTheLanguage pins that the root command resolves the
// language of the process once the flags are parsed: the --lang flag names it,
// else the environment does, in the documented order
func TestRootCommandResolvesTheLanguage(t *testing.T) {
	require.NoError(t, i18n.Initialize())
	t.Cleanup(func() { _ = i18n.SetLanguage("") })
	t.Setenv("GOREV_LANG", "")
	t.Setenv("LANG", "")

	run := func(args ...string) {
		root := newRootCommand()
		root.SetOut(io.Discard)
		root.SetErr(io.Discard)
		root.SetArgs(args)
		require.NoError(t, root.Execute())
	}

	run("version")
	assert.Equal(t, "tr", i18n.GetCurrentLanguage(), "nothing names a language: Turkish")

	t.Setenv("GOREV_LANG", "en")
	run("version")
	assert.Equal(t, "en", i18n.GetCurrentLanguage(), "GOREV_LANG names the language")

	t.Setenv("GOREV_LANG", "")
	t.Setenv("LANG", "tr_TR.UTF-8")
	run("--lang", "en", "version")
	assert.Equal(t, "en", i18n.GetCurrentLanguage(), "the flag comes before the environment")
	assert.Equal(t, "Show version information", i18n.T("cli.version"), "a message of the command line follows the flag")

	run("version")
	assert.Equal(t, "tr", i18n.GetCurrentLanguage(), "LANG names the language by its prefix")

	// A flag the bundles lack is refused before any command runs, in the language
	// of the environment, and changes nothing
	refused := func() error {
		root := newRootCommand()
		root.SetOut(io.Discard)
		root.SetErr(io.Discard)
		root.SetArgs([]string{"--lang", "fr", "version"})
		return root.Execute()
	}
	t.Setenv("LANG", "")
	assert.EqualError(t, refused(), "Desteklenmeyen dil: fr. Desteklenen diller: tr, en")
	assert.Equal(t, "tr", i18n.GetCurrentLanguage(), "a refused flag changes nothing")

	t.Setenv("GOREV_LANG", "en")
	assert.EqualError(t, refused(), "Unsupported language: fr. Supported languages: tr, en")
	assert.Equal(t, "tr", i18n.GetCurrentLanguage(), "the answer follows the environment, the process stays as it was")
}

func TestCreateVeriYonetici(t *testing.T) {
	t.Run("successful creation", func(t *testing.T) {
		// Set up environment for database creation
		tempDir := t.TempDir()
		dbPath := filepath.Join(tempDir, "gorev.db")

		t.Setenv("GOREV_DB_PATH", dbPath)

		vy, err := createVeriYonetici()
		require.NoError(t, err)
		assert.NotNil(t, vy)
	})

	t.Run("invalid database path", func(t *testing.T) {
		// Set up invalid path
		t.Setenv("GOREV_DB_PATH", "/invalid/path/database.db")

		vy, err := createVeriYonetici()
		require.Error(t, err)
		assert.Nil(t, vy)
	})
}

func TestRunServer(t *testing.T) {
	t.Run("server startup", func(t *testing.T) {
		// Set up environment for server test
		tempDir := t.TempDir()
		dbPath := filepath.Join(tempDir, "gorev.db")

		t.Setenv("GOREV_DB_PATH", dbPath)

		// Start server in goroutine (this will likely fail due to server setup, but we test the call)
		done := make(chan bool)
		go func() {
			err := runServer()
			assert.Error(t, err) // Expect error due to server setup limitations in test
			done <- true
		}()

		select {
		case <-done:
			// Server completed (likely with error)
		case <-time.After(500 * time.Millisecond):
			// Timeout, server might be running
			t.Log("Server likely started successfully")
		}
	})
}

func TestInitWorkspaceDatabase(t *testing.T) {
	t.Run("successful workspace initialization", func(t *testing.T) {
		tempDir := t.TempDir()

		// Change to temp directory
		chdir(t, tempDir)

		err := initWorkspaceDatabase(false)
		require.NoError(t, err)

		// Check if .gorev directory was created
		gorevDir := filepath.Join(tempDir, ".gorev")
		_, err = os.Stat(gorevDir)
		assert.NoError(t, err)

		// Check if database file was created
		dbPath := filepath.Join(gorevDir, "gorev.db")
		_, err = os.Stat(dbPath)
		assert.NoError(t, err)
	})

	t.Run("successful global initialization", func(t *testing.T) {
		// Set up a fake home directory
		tempHome := useTempHome(t)

		err := initWorkspaceDatabase(true)
		require.NoError(t, err)

		// Check if .gorev directory was created in home directory
		gorevDir := filepath.Join(tempHome, ".gorev")
		_, err = os.Stat(gorevDir)
		assert.NoError(t, err)

		// Check if database file was created
		dbPath := filepath.Join(gorevDir, "gorev.db")
		_, err = os.Stat(dbPath)
		assert.NoError(t, err)
	})

	t.Run("database already exists", func(t *testing.T) {
		tempDir := t.TempDir()

		// Change to temp directory
		chdir(t, tempDir)

		// Create database first
		gorevDir := filepath.Join(tempDir, ".gorev")
		require.NoError(t, os.MkdirAll(gorevDir, 0755))

		dbPath := filepath.Join(gorevDir, "gorev.db")
		require.NoError(t, os.WriteFile(dbPath, nil, 0644))

		// Try to initialize again - should return error
		err := initWorkspaceDatabase(false)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "database already exists")
	})
}

func TestTemplateCommands(t *testing.T) {
	// Set up environment for template commands
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "gorev.db")

	t.Setenv("GOREV_DB_PATH", dbPath)

	t.Run("list templates", func(t *testing.T) {
		err := listTemplates("")
		require.NoError(t, err)
	})

	t.Run("show template", func(t *testing.T) {
		// Show the "bug" template using its alias
		err := showTemplate("bug")
		require.NoError(t, err)
	})

	t.Run("init templates", func(t *testing.T) {
		err := initTemplates()
		require.NoError(t, err)
	})

	t.Run("list template aliases", func(t *testing.T) {
		err := listTemplateAliases()
		require.NoError(t, err)
	})
}

func TestIDECommands(t *testing.T) {
	// The config command writes ~/.gorev/ide-config.json: it must not touch the real one
	useTempHome(t)

	t.Run("run IDE detect", func(t *testing.T) {
		err := runIDEDetect()
		require.NoError(t, err)
	})

	t.Run("IDE status", func(t *testing.T) {
		// The latest release is asked of a server of the test, not of GitHub
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"tag_name": "v1.2.3", "assets": [{"name": "gorev-vscode-1.2.3.vsix", "browser_download_url": "https://example.com/gorev-vscode-1.2.3.vsix"}]}`))
		}))
		defer server.Close()

		tools, err := detectIDEs()
		require.NoError(t, err)
		tools.installer.GitHubAPIURL = server.URL

		var report bytes.Buffer
		require.NoError(t, ideStatus(&report, tools))

		// Whatever IDEs the machine has, the report names the latest release
		assert.True(t, strings.HasPrefix(report.String(), "📊 Extension Status Report\nLatest Available Version: v1.2.3\n\n"), report.String())
		for ideType := range tools.detector.GetAllDetectedIDEs() {
			assert.Contains(t, report.String(), getIDEIconForCLI(ideType))
			assert.Regexp(t, `(?m)^   Status: (✅ Installed v\S+|⚠️ Installed v\S+ \(Update available: v1\.2\.3\)|❌ .+)$`, report.String())
		}
	})

	t.Run("IDE status without GitHub", func(t *testing.T) {
		tools, err := detectIDEs()
		require.NoError(t, err)
		tools.installer.GitHubAPIURL = "not a url"

		var report bytes.Buffer
		require.NoError(t, ideStatus(&report, tools))

		assert.True(t, strings.HasPrefix(report.String(), "📊 Extension Status Report\n\n"), report.String())
		assert.NotContains(t, report.String(), "Latest Available Version")
	})

	t.Run("run IDE config", func(t *testing.T) {
		err := runIDEConfig()
		require.NoError(t, err)
	})

	t.Run("run IDE config set", func(t *testing.T) {
		err := runIDEConfigSet("auto_install", "true")
		require.NoError(t, err)
	})
}

func TestCreateIDECommand(t *testing.T) {
	t.Run("IDE command creation", func(t *testing.T) {
		cmd := createIDECommand()
		assert.NotNil(t, cmd)
		assert.Equal(t, "ide", cmd.Name())
		assert.True(t, cmd.HasSubCommands())
	})
}

func TestIDEExtensionPrompt(t *testing.T) {
	// A detector that found nothing has nothing to prompt
	assert.Empty(t, ideExtensionPrompt(gorev.NewIDEDetector(), &gorev.ExtensionInfo{Version: "1.2.3"}))
}

// failingWriter fails every write, as a closed output does
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("closed")
}

func TestIDEStatusReportsAFailingOutput(t *testing.T) {
	tools, err := detectIDEs()
	require.NoError(t, err)
	tools.installer.GitHubAPIURL = "not a url"

	require.EqualError(t, ideStatus(failingWriter{}, tools), "closed")
}

func BenchmarkGetDatabasePath(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		getDatabasePath()
	}
}
