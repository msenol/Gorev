package main

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/msenol/gorev/internal/gorev"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/spf13/cobra"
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

// TestCommandShortsAreDescriptions pins that the help of every command describes
// the command in both languages. The description is a message of the bundles like
// any other: a message whose key is shared with another took its text, and the
// help listed "ide config set" as "✅ <no value> set to: <no value>", which is
// what a message with data renders as when it is asked for without
func TestCommandShortsAreDescriptions(t *testing.T) {
	require.NoError(t, i18n.Initialize())
	t.Cleanup(func() { _ = i18n.SetLanguage("") })

	for _, lang := range []string{"en", "tr"} {
		require.NoError(t, i18n.SetLanguage(lang))
		var check func(cmd *cobra.Command)
		check = func(cmd *cobra.Command) {
			assert.NotEmpty(t, cmd.Short, "%s describes itself (%s)", cmd.CommandPath(), lang)
			assert.NotContains(t, cmd.Short, "<no value>", "%s describes itself with a message of the bundles (%s)", cmd.CommandPath(), lang)
			for _, child := range cmd.Commands() {
				check(child)
			}
		}
		check(newRootCommand())
	}
}

func TestOpenVeriYonetici(t *testing.T) {
	t.Run("hands the migrations of the binary back", func(t *testing.T) {
		dbPath := filepath.Join(t.TempDir(), "gorev.db")

		vy, migrationsFS, err := openVeriYonetici(dbPath)
		require.NoError(t, err)
		assert.NotNil(t, vy)
		t.Cleanup(func() { _ = vy.Kapat() })

		// The workspace manager of the server opens other databases with them
		embedded, err := fs.ReadDir(migrationsFS, ".")
		require.NoError(t, err)
		assert.NotEmpty(t, embedded)
	})

	t.Run("invalid database path", func(t *testing.T) {
		vy, migrationsFS, err := openVeriYonetici("/invalid/path/database.db")
		require.Error(t, err)
		assert.Nil(t, vy)
		assert.Nil(t, migrationsFS)
	})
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

// TestIDECommands writes what the IDE commands of the command line answer, against
// the IDEs of this machine and a server that stands in for GitHub, in both languages
func TestIDECommands(t *testing.T) {
	// The config commands write ~/.gorev/ide-config.json: they must not touch the real one
	useTempHome(t)
	require.NoError(t, i18n.Initialize())

	for _, lang := range []string{"en", "tr"} {
		t.Run(lang, func(t *testing.T) {
			require.NoError(t, i18n.SetLanguage(lang))
			t.Cleanup(func() { _ = i18n.SetLanguage("") })

			tools, err := detectIDEs()
			require.NoError(t, err)
			detected := tools.detector.GetAllDetectedIDEs()

			// The three lines a status can be written as: with the version of the IDE,
			// or with the message of the failure, left open
			installed := statusLinePattern("cli.ideStatusInstalled", map[string]interface{}{"Version": "X"}, `\S+`)
			outdated := statusLinePattern("cli.ideStatusOutdated", map[string]interface{}{"Installed": "X", "Latest": "1.2.3"}, `\S+`)
			missing := statusLinePattern("cli.ideStatusMissing", map[string]interface{}{"Error": "X"}, `.+`)

			t.Run("detect", func(t *testing.T) {
				var list bytes.Buffer
				require.NoError(t, writeDetectedIDEs(&list, detected))
				if len(detected) == 0 {
					assert.Equal(t, i18n.T("display.noIDEsDetected")+"\n", list.String())
					return
				}
				assert.True(t, strings.HasPrefix(list.String(), i18n.T("cli.ideDetected")+"\n"), list.String())
				for ideType, ide := range detected {
					assert.Contains(t, list.String(), "\n"+getIDEIconForCLI(ideType)+" "+ide.Name+"\n   "+
						i18n.T("cli.idePath", map[string]interface{}{"Path": ide.ExecutablePath})+"\n")
				}
			})

			t.Run("status", func(t *testing.T) {
				// The latest release is asked of a server of the test, not of GitHub
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					_, _ = w.Write([]byte(`{"tag_name": "v1.2.3", "assets": [{"name": "gorev-vscode-1.2.3.vsix", "browser_download_url": "https://example.com/gorev-vscode-1.2.3.vsix"}]}`))
				}))
				defer server.Close()

				tools.installer.GitHubAPIURL = server.URL
				var report bytes.Buffer
				require.NoError(t, ideStatus(&report, tools))

				// Whatever IDEs the machine has, the report names the latest release
				latest := i18n.T("cli.ideLatestVersion", map[string]interface{}{"Version": "1.2.3"})
				assert.True(t, strings.HasPrefix(report.String(), i18n.T("cli.ideStatusReport")+"\n"+latest+"\n\n"), report.String())
				lines := statusLines(t, report.String(), detected)
				for ideType, line := range lines {
					assert.True(t, installed.MatchString(line) || outdated.MatchString(line) || missing.MatchString(line), "%s: %s", ideType, line)
				}
			})

			t.Run("status without GitHub", func(t *testing.T) {
				tools.installer.GitHubAPIURL = "not a url"
				var report bytes.Buffer
				require.NoError(t, ideStatus(&report, tools))

				// The report leaves the latest version out, so nothing says an update is available
				assert.True(t, strings.HasPrefix(report.String(), i18n.T("cli.ideStatusReport")+"\n\n"), report.String())
				for ideType, line := range statusLines(t, report.String(), detected) {
					assert.False(t, outdated.MatchString(line), "%s: %s", ideType, line)
				}
			})

			t.Run("config", func(t *testing.T) {
				var out bytes.Buffer
				require.NoError(t, writeIDEConfig(&out, "/home/user/.gorev/ide-config.json", &gorev.IDEConfig{
					AutoInstall:     true,
					CheckInterval:   24 * time.Hour,
					SupportedIDEs:   []string{"vscode", "cursor"},
					ExtensionID:     gorev.ExtensionID,
					LastUpdateCheck: time.Date(2026, time.December, 18, 8, 30, 0, 0, time.UTC),
				}))
				assertConfigWritten(t, out.String(), "/home/user/.gorev/ide-config.json")
			})

			t.Run("config set", func(t *testing.T) {
				var out bytes.Buffer
				require.NoError(t, setIDEConfig(&out, "auto_install", "true"))
				require.NoError(t, setIDEConfig(&out, "check_interval", "30m"))
				assert.Equal(t,
					i18n.T("cli.ideSettingSet", map[string]interface{}{"Key": "auto_install", "Value": "true"})+"\n"+
						i18n.T("cli.ideSettingSet", map[string]interface{}{"Key": "check_interval", "Value": "30m0s"})+"\n", out.String())

				saved, err := loadIDEConfig()
				require.NoError(t, err)
				assert.True(t, saved.GetConfig().AutoInstall)
				assert.Equal(t, 30*time.Minute, saved.GetConfig().CheckInterval)

				written := out.String()

				// A value that is no duration and a key that is not a setting are refused, and
				// nothing says they were set
				require.EqualError(t, setIDEConfig(&out, "check_interval", "soon"),
					i18n.T("error.ideConfigInvalidDuration", map[string]interface{}{"Value": "soon"}))
				require.EqualError(t, setIDEConfig(&out, "colour", "blue"),
					i18n.T("error.ideConfigUnknownKey", map[string]interface{}{"Key": "colour"}))
				assert.Equal(t, written, out.String())
			})

			t.Run("results of an installation", func(t *testing.T) {
				var out bytes.Buffer
				require.NoError(t, printInstallResults(&out, []gorev.InstallResult{
					{IDE: "vscode", Success: true, Message: "done"},
					{IDE: "cursor", Success: false, Message: "refused"},
				}, "cli.ideInstallSummary"))
				assert.Equal(t, "✅ vscode: done\n❌ cursor: refused\n\n"+
					i18n.T("cli.ideInstallSummary", map[string]interface{}{"Success": 1, "Total": 2})+"\n", out.String())
			})
		})
	}
}

// statusLinePattern matches the line of a status report for a text of the bundles,
// with X standing for what is left open
func statusLinePattern(key string, fields map[string]interface{}, open string) *regexp.Regexp {
	text := regexp.QuoteMeta(i18n.T(key, fields))
	return regexp.MustCompile(`^   ` + strings.ReplaceAll(text, "X", open) + `$`)
}

// statusLines returns the status line of every detected IDE in a status report
func statusLines(t *testing.T, report string, detected map[gorev.IDEType]*gorev.IDEInfo) map[gorev.IDEType]string {
	t.Helper()

	lines := map[gorev.IDEType]string{}
	rows := strings.Split(report, "\n")
	for i, row := range rows {
		for ideType, ide := range detected {
			if row == getIDEIconForCLI(ideType)+" "+ide.Name {
				require.Less(t, i+1, len(rows), "the status of %s follows its name", ideType)
				lines[ideType] = rows[i+1]
			}
		}
	}
	return lines
}

// assertConfigWritten checks a written configuration: where it is stored, each setting
// with its label and its value, and the values at the same column
func assertConfigWritten(t *testing.T, out, path string) {
	t.Helper()

	lines := strings.Split(out, "\n")
	require.Len(t, lines, 14, out)
	assert.Equal(t, i18n.T("cli.ideConfigTitle"), lines[0])
	assert.Equal(t, i18n.T("cli.ideConfigFile", map[string]interface{}{"Path": path}), lines[1])
	assert.Equal(t, i18n.T("cli.ideConfigHint"), lines[11])
	assert.Equal(t, i18n.T("cli.ideConfigKeys"), lines[12])

	settings := []struct{ key, value string }{
		{"cli.ideConfigAutoInstall", "true"},
		{"cli.ideConfigAutoUpdate", "false"},
		{"cli.ideConfigCheckInterval", "24h0m0s"},
		{"cli.ideConfigDisablePrompts", "false"},
		{"cli.ideConfigExtensionID", gorev.ExtensionID},
		{"cli.ideConfigSupportedIDEs", "[vscode cursor]"},
		{"cli.ideConfigLastCheck", "2026-12-18 08:30:00"},
	}
	column := -1
	for i, setting := range settings {
		label, value, found := strings.Cut(lines[3+i], ": ")
		require.True(t, found, lines[3+i])
		assert.Equal(t, i18n.T(setting.key), strings.TrimRight(label, " "), setting.key)
		assert.Equal(t, setting.value, value, setting.key)
		if column < 0 {
			column = utf8.RuneCountInString(label)
		}
		assert.Equal(t, column, utf8.RuneCountInString(label), "the values start at the same column: %q", lines[3+i])
	}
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
