package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/msenol/gorev/internal/i18n"
	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// useTempHome points HOME and USERPROFILE at a new temporary directory for the
// rest of the test, so that the code under test reads and writes nothing under
// the real home directory. The previous values are restored when the test ends.
func TestGetDatabasePath(t *testing.T) {
	// A global database under the real home directory is found before the
	// locations under test, so the test runs with an empty home directory.
	testinghelpers.UseTempHome(t)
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

	// The --db-path flag of serve and daemon: it names the database ahead of
	// the environment, in the local mode too, where only the centralized
	// configuration read it and the flag was silently ignored
	t.Run("the database --db-path names", func(t *testing.T) {
		named := filepath.Join(t.TempDir(), "named.db")
		t.Setenv("GOREV_DB_PATH", filepath.Join(t.TempDir(), "other.db"))
		applyDBPathFlag(named)

		assert.Equal(t, named, getDatabasePath(), "a database is made where the flag says")
		assert.Equal(t, "", findDatabasePath(), "a reader finds none where the flag says and there is none yet")

		require.NoError(t, os.WriteFile(named, nil, 0644))
		assert.Equal(t, named, findDatabasePath())
	})

	t.Run("workspace database in current directory", func(t *testing.T) {
		// Leave the repository checkout so that only the workspace created here is found
		workspaceTempDir := t.TempDir()
		testinghelpers.Chdir(t, workspaceTempDir)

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
		testinghelpers.Chdir(t, gorevRootTempDir)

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
		testinghelpers.Chdir(t, fallbackTempDir)

		got := getDatabasePath()
		// Should return current directory path since temp dir doesn't have workspace .gorev/gorev.db
		assert.Equal(t, "gorev.db", got)
	})

	// A binary built from the tree, run inside it, makes its database at the
	// project root — found by the go.mod which declares the module, not by a
	// directory of its sources
	t.Run("the project root is found by its go.mod", func(t *testing.T) {
		rootTempDir := t.TempDir()
		require.NoError(t, os.WriteFile(
			filepath.Join(rootTempDir, "go.mod"),
			[]byte("module github.com/msenol/gorev\n\ngo 1.23\n"), 0644))
		testinghelpers.Chdir(t, rootTempDir)

		assert.Equal(t, filepath.Join(rootTempDir, "gorev.db"), getDatabasePath())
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
	t.Run("opens a new database", func(t *testing.T) {
		dbPath := filepath.Join(t.TempDir(), "gorev.db")

		vy, err := openVeriYonetici(dbPath)
		require.NoError(t, err)
		assert.NotNil(t, vy)
		t.Cleanup(func() { _ = vy.Kapat() })
	})

	t.Run("invalid database path", func(t *testing.T) {
		vy, err := openVeriYonetici("/invalid/path/database.db")
		require.Error(t, err)
		assert.Nil(t, vy)
	})
}

func TestCreateVeriYonetici(t *testing.T) {
	require.NoError(t, i18n.Initialize())
	t.Cleanup(func() { _ = i18n.SetLanguage("") })

	// Set up environment for database creation
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "gorev.db")

	t.Setenv("GOREV_DB_PATH", dbPath)

	vy, err := createVeriYonetici()
	require.NoError(t, err)
	assert.NotNil(t, vy)
	t.Cleanup(func() { _ = vy.Kapat() })

	// A database that cannot be opened is named by the data layer, in the language
	// of the process: the commands that read the database add nothing to it
	t.Setenv("GOREV_DB_PATH", "/invalid/path/database.db")
	for _, lang := range []string{"en", "tr"} {
		require.NoError(t, i18n.SetLanguage(lang))
		_, err := createVeriYonetici()
		require.Error(t, err)
		assert.True(t, strings.HasPrefix(err.Error(),
			i18n.T("error.dbConfigureFailed", map[string]interface{}{"Error": ""})), err.Error())
	}
}

// TestRunServer starts the server as `gorev serve` does, on a port of its own so
// that the daemon of the machine is left alone, and in debug mode, which does not
// ask GitHub about the IDEs of the machine; the test waits until the server answers
func TestRunServer(t *testing.T) {
	port := testinghelpers.FreePort(t)
	previousPort, previousDebug := apiPortFlag, debugFlag
	apiPortFlag, debugFlag = port, true
	t.Cleanup(func() { apiPortFlag, debugFlag = previousPort, previousDebug })
	t.Setenv("GOREV_DB_PATH", filepath.Join(t.TempDir(), "gorev.db"))

	// The server runs until a signal ends it: it stays up for the rest of the test binary
	go func() { _ = runServer() }()

	health := "http://localhost:" + port + "/api/health"
	require.Eventually(t, func() bool {
		resp, err := http.Get(health)
		if err != nil {
			return false
		}
		_ = resp.Body.Close()
		return resp.StatusCode == http.StatusOK
	}, 30*time.Second, 100*time.Millisecond, "the server answers on its port")
}

func TestInitWorkspaceDatabase(t *testing.T) {
	require.NoError(t, i18n.Initialize())
	// Every reader of the environment variable treats an empty value as not set
	t.Setenv("GOREV_DB_PATH", "")

	for _, lang := range []string{"en", "tr"} {
		t.Run(lang, func(t *testing.T) {
			require.NoError(t, i18n.SetLanguage(lang))
			t.Cleanup(func() { _ = i18n.SetLanguage("") })

			t.Run("successful workspace initialization", func(t *testing.T) {
				tempDir := t.TempDir()

				// Change to temp directory
				testinghelpers.Chdir(t, tempDir)

				printed := captureStdout(t, func() {
					require.NoError(t, initWorkspaceDatabase(false))
				})

				// Check if .gorev directory was created
				gorevDir := filepath.Join(tempDir, ".gorev")
				_, err := os.Stat(gorevDir)
				assert.NoError(t, err)

				// Check if database file was created
				dbPath := filepath.Join(gorevDir, "gorev.db")
				_, err = os.Stat(dbPath)
				assert.NoError(t, err)

				// The path of the database is reported
				assert.Equal(t, i18n.T("cli.dbInitialized", map[string]interface{}{"Path": dbPath})+"\n", printed)
			})

			t.Run("successful global initialization", func(t *testing.T) {
				// Set up a fake home directory
				tempHome := testinghelpers.UseTempHome(t)

				captureStdout(t, func() { require.NoError(t, initWorkspaceDatabase(true)) })

				// Check if .gorev directory was created in home directory
				gorevDir := filepath.Join(tempHome, ".gorev")
				_, err := os.Stat(gorevDir)
				assert.NoError(t, err)

				// Check if database file was created
				dbPath := filepath.Join(gorevDir, "gorev.db")
				_, err = os.Stat(dbPath)
				assert.NoError(t, err)
			})

			t.Run("database already exists", func(t *testing.T) {
				tempDir := t.TempDir()

				// Change to temp directory
				testinghelpers.Chdir(t, tempDir)

				// Create database first
				gorevDir := filepath.Join(tempDir, ".gorev")
				require.NoError(t, os.MkdirAll(gorevDir, 0755))

				dbPath := filepath.Join(gorevDir, "gorev.db")
				require.NoError(t, os.WriteFile(dbPath, nil, 0644))

				// The path that exists is named
				assert.EqualError(t, initWorkspaceDatabase(false),
					i18n.T("error.databaseAlreadyExists", map[string]interface{}{"Path": dbPath}))
			})

			t.Run("directory cannot be created", func(t *testing.T) {
				// The database is asked for under a file: no directory can be made there
				file := filepath.Join(t.TempDir(), "file")
				require.NoError(t, os.WriteFile(file, nil, 0644))
				t.Setenv("GOREV_DB_PATH", filepath.Join(file, "gorev.db"))

				err := initWorkspaceDatabase(false)
				require.Error(t, err)
				assert.True(t, errors.Is(err, syscall.ENOTDIR), "the cause stays reachable: %v", err)
				assert.True(t, strings.HasPrefix(err.Error(),
					i18n.T("error.failedToCreateDirectory", map[string]interface{}{"Path": file})+":"), err.Error())
			})

			t.Run("database cannot be opened", func(t *testing.T) {
				// A directory nobody writes to keeps the database from being made in it
				locked := filepath.Join(t.TempDir(), "locked")
				require.NoError(t, os.Mkdir(locked, 0555))
				t.Setenv("GOREV_DB_PATH", filepath.Join(locked, "gorev.db"))

				err := initWorkspaceDatabase(false)
				require.Error(t, err)
				assert.True(t, strings.HasPrefix(err.Error(), i18n.T("error.dbInitFailed")+":"), err.Error())
			})

			t.Run("no home directory", func(t *testing.T) {
				testinghelpers.UseTempHome(t)
				t.Setenv("HOME", "")
				t.Setenv("USERPROFILE", "")

				err := initWorkspaceDatabase(true)
				require.Error(t, err)
				assert.True(t, strings.HasPrefix(err.Error(), i18n.T("error.userHomeDirFailed")+":"), err.Error())
			})
		})
	}
}

// TestWriteError pins that a failed command is reported with its message in the
// language of the process
func TestWriteError(t *testing.T) {
	require.NoError(t, i18n.Initialize())
	t.Cleanup(func() { _ = i18n.SetLanguage("") })

	var out bytes.Buffer
	require.NoError(t, i18n.SetLanguage("tr"))
	require.NoError(t, writeError(&out, errors.New("boom")))
	require.NoError(t, i18n.SetLanguage("en"))
	require.NoError(t, writeError(&out, errors.New("boom")))
	assert.Equal(t, "Hata: boom\nError: boom\n", out.String())

	// A closed output is reported
	require.EqualError(t, writeError(failingWriter{}, errors.New("boom")), "closed")
}

// TestCommandHelpsFollowTheLanguage pins that the help of a command shows its
// description, its examples and the descriptions of its flags in the language the
// process resolved, and that each of these texts is the one of the bundles
func TestCommandHelpsFollowTheLanguage(t *testing.T) {
	require.NoError(t, i18n.Initialize())
	t.Cleanup(func() { _ = i18n.SetLanguage("") })
	t.Setenv("LANG", "")

	commands := []struct {
		args  []string    // the command, whose help is shown
		short string      // the key of its description in the list of its parent
		texts []string    // the keys of the description and the examples the help shows
		flags [][2]string // a flag of the command and the key of its description
	}{
		{
			args:  []string{"serve"},
			short: "cli.serve",
			texts: []string{"cli.serveLongDescription", "cli.serveExamples"},
			flags: [][2]string{{"api-port", "flags.apiPort"}, {"no-api", "flags.noApi"}, {"mode", "flags.serverMode"},
				{"db-path", "flags.dbPath"}, {"debug", "cli.debug"}},
		},
		{
			args:  []string{"init"},
			short: "cli.init",
			texts: []string{"cli.initLongDescription", "cli.initExamples"},
			flags: [][2]string{{"global", "flags.global"}},
		},
		{
			args:  []string{"mcp"},
			short: "cli.mcpTest",
			texts: []string{"cli.mcpDescription"},
			flags: [][2]string{{"debug", "cli.debug"}},
		},
		{args: []string{"mcp", "list"}, short: "cli.list", flags: [][2]string{{"debug", "cli.debug"}}},
		{
			args:  []string{"mcp", "call"},
			short: "cli.call",
			flags: [][2]string{{"json", "flags.jsonOutput"}, {"debug", "cli.debug"}},
		},
		{
			args:  []string{"mcp", "list-tasks"},
			short: "cli.listTasks",
			flags: [][2]string{{"all-projects", "flags.allProjects"}, {"status", "flags.statusFilter"}, {"limit", "flags.maxTasks"},
				{"offset", "flags.offset"}, {"debug", "cli.debug"}},
		},
		{
			args:  []string{"mcp", "create-task"},
			short: "cli.createTask",
			texts: []string{"cli.createTaskLong"},
			flags: [][2]string{{"template", "flags.templateIdOrAlias"}, {"title", "flags.title"},
				{"description", "flags.taskDescription"}, {"priority", "flags.priority"}, {"value", "flags.fieldValue"}},
		},
		{args: []string{"mcp", "task-detail"}, short: "cli.showTask", flags: [][2]string{{"debug", "cli.debug"}}},
		{args: []string{"mcp", "projects"}, short: "cli.listProjects", flags: [][2]string{{"debug", "cli.debug"}}},
		{
			args:  []string{"daemon"},
			short: "cli.daemon",
			texts: []string{"cli.daemonLongDescription", "cli.daemonExamples"},
			flags: [][2]string{{"port", "flags.daemonPort"}, {"detach", "flags.detach"}, {"mode", "flags.serverMode"}, {"db-path", "flags.dbPath"}},
		},
		{args: []string{"daemon-stop"}, short: "cli.daemonStop", texts: []string{"cli.daemonStopLong"}},
		{args: []string{"daemon-status"}, short: "cli.daemonStatus", texts: []string{"cli.daemonStatusLong"}},
		{
			args:  []string{"mcp-proxy"},
			short: "cli.mcpProxy",
			texts: []string{"cli.mcpProxyLong", "cli.mcpProxyExamples"},
			flags: [][2]string{{"debug", "flags.debugLogging"}},
		},
		{
			args:  []string{"seed-test-data"},
			short: "cli.seedTestData",
			texts: []string{"cli.seedTestDataLong", "cli.seedTestDataExamples"},
			flags: [][2]string{{"lang", "flags.seedLanguage"}, {"minimal", "flags.seedMinimal"}, {"force", "flags.seedForce"}},
		},
	}

	for _, lang := range []string{"en", "tr"} {
		t.Run(lang, func(t *testing.T) {
			t.Setenv("GOREV_LANG", lang)

			for _, command := range commands {
				t.Run(strings.Join(command.args, " "), func(t *testing.T) {
					var help bytes.Buffer
					root := newRootCommand()
					root.SetOut(&help)
					root.SetErr(&help)
					root.SetArgs(append(slices.Clone(command.args), "--help"))
					require.NoError(t, root.Execute())
					assert.Equal(t, lang, i18n.GetCurrentLanguage())

					for _, key := range command.texts {
						assert.Contains(t, help.String(), i18n.T(key), key)
					}
					cmd, _, err := root.Find(command.args)
					require.NoError(t, err)
					assert.Equal(t, i18n.T(command.short), cmd.Short)
					// The language of the process is a flag of every command, unless the
					// command has a flag of that name of its own, as the seed has
					flags := slices.Clone(command.flags)
					if slices.IndexFunc(flags, func(flag [2]string) bool { return flag[0] == "lang" }) < 0 {
						flags = append(flags, [2]string{"lang", "flags.language"})
					}
					for _, flag := range flags {
						defined := cmd.Flags().Lookup(flag[0])
						require.NotNil(t, defined, flag[0])
						assert.Equal(t, i18n.T(flag[1]), defined.Usage, flag[0])
					}
				})
			}
		})
	}
}

func TestTemplateCommands(t *testing.T) {
	// Set up environment for template commands
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "gorev.db")

	t.Setenv("GOREV_DB_PATH", dbPath)
	require.NoError(t, i18n.Initialize())
	t.Cleanup(func() { _ = i18n.SetLanguage("") })

	t.Run("list templates", func(t *testing.T) {
		captureStdout(t, func() {
			require.NoError(t, listTemplates(""))
		})
	})

	t.Run("show template", func(t *testing.T) {
		// Show the "bug" template using its alias
		captureStdout(t, func() {
			require.NoError(t, showTemplate("bug"))
		})
	})

	t.Run("show a template that is not there", func(t *testing.T) {
		for _, lang := range []string{"en", "tr"} {
			require.NoError(t, i18n.SetLanguage(lang))
			err := showTemplate("no-such-template")
			require.Error(t, err)
			assert.True(t, strings.HasPrefix(err.Error(), i18n.T("error.templateFetchFailed")+":"), err.Error())
		}
	})

	t.Run("init templates", func(t *testing.T) {
		captureStdout(t, func() {
			require.NoError(t, initTemplates())
		})
	})

	t.Run("list template aliases", func(t *testing.T) {
		captureStdout(t, func() {
			require.NoError(t, listTemplateAliases())
		})
	})
}

// TestIDECommands writes what the IDE commands of the command line answer, against
// the IDEs of this machine and a server that stands in for GitHub, in both languages
func TestIDECommands(t *testing.T) {
	// The config commands write ~/.gorev/ide-config.json: they must not touch the real one
	testinghelpers.UseTempHome(t)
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

			t.Run("cleanup", func(t *testing.T) {
				// The installer downloads under the temporary directory of the process
				t.Setenv("TMPDIR", t.TempDir())
				tools, err := detectIDEs()
				require.NoError(t, err)

				// Nothing downloaded, nothing said
				var out bytes.Buffer
				require.NoError(t, tools.cleanup(&out))
				assert.Empty(t, out.String())

				// A directory nobody writes to keeps its file from being removed
				downloads := filepath.Join(os.TempDir(), "gorev-extensions")
				locked := filepath.Join(downloads, "locked")
				require.NoError(t, os.MkdirAll(locked, 0755))
				require.NoError(t, os.WriteFile(filepath.Join(locked, "file"), nil, 0644))
				require.NoError(t, os.Chmod(locked, 0555))
				t.Cleanup(func() { _ = os.Chmod(locked, 0755) })

				require.Error(t, tools.cleanup(&out))
				assert.True(t, strings.HasPrefix(out.String(), i18n.T("error.ide.cleanupFailed")+": "), out.String())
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

// TestIDEExtensionPrompt pins the prompt of the server about the extension: the
// IDEs without it, those whose extension is not of the latest version, and the
// command to run for each, in both languages
func TestIDEExtensionPrompt(t *testing.T) {
	require.NoError(t, i18n.Initialize())
	t.Cleanup(func() { _ = i18n.SetLanguage("") })

	// A detector that found nothing has nothing to prompt
	assert.Empty(t, ideExtensionPrompt(gorev.NewIDEDetector(), &gorev.ExtensionInfo{Version: "1.2.3"}))

	tools, err := detectIDEs()
	require.NoError(t, err)
	detected := tools.detector.GetAllDetectedIDEs()
	if len(detected) == 0 {
		return
	}

	// A version no IDE has: every detected IDE is listed, either without the
	// extension or with one that is not of this version
	var missing, outdated []string
	for ideType, ide := range detected {
		line := "   " + getIDEIconForCLI(ideType) + " " + ide.Name + "\n"
		if _, err := tools.detector.GetExtensionVersion(context.Background(), ideType, gorev.ExtensionID); err != nil {
			missing = append(missing, line)
		} else {
			outdated = append(outdated, line)
		}
	}

	for _, lang := range []string{"en", "tr"} {
		t.Run(lang, func(t *testing.T) {
			require.NoError(t, i18n.SetLanguage(lang))

			var want []string
			if len(missing) > 0 {
				want = append(want, "\n"+i18n.T("cli.ideMissingExtension", map[string]interface{}{"Count": len(missing)})+"\n")
				want = append(want, missing...)
				want = append(want, "\n"+i18n.T("cli.ideInstallHint")+"\n\n")
			}
			if len(outdated) > 0 {
				want = append(want, "\n"+i18n.T("cli.ideOutdatedExtension", map[string]interface{}{"Count": len(outdated)})+"\n")
				want = append(want, outdated...)
				want = append(want, "\n"+i18n.T("cli.ideUpdateHint")+"\n\n")
			}

			prompt := ideExtensionPrompt(tools.detector, &gorev.ExtensionInfo{Version: "0.0.0-test"})
			assert.Equal(t, strings.Join(want, ""), prompt)
		})
	}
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

// TestThePortFlagsFollowTheEnvironment pins that --api-port of serve and --port of
// daemon take GOREV_API_PORT as their default. Both started the server on 5082
// whatever the variable said, although the guide of the Web UI sets it
func TestThePortFlagsFollowTheEnvironment(t *testing.T) {
	// portFlags gives the defaults of the two port flags of a fresh command line
	portFlags := func() (serve, daemon string) {
		for _, cmd := range newRootCommand().Commands() {
			switch cmd.Name() {
			case "serve":
				serve = cmd.PersistentFlags().Lookup("api-port").DefValue
			case "daemon":
				daemon = cmd.Flags().Lookup("port").DefValue
			}
		}
		return serve, daemon
	}

	t.Run("the variable names the port", func(t *testing.T) {
		t.Setenv("GOREV_API_PORT", "8099")
		serve, daemon := portFlags()
		assert.Equal(t, "8099", serve)
		assert.Equal(t, "8099", daemon)
	})

	// Built last, so that the variable of the flag holds the default again
	serve, daemon := portFlags()
	assert.Equal(t, constants.DefaultAPIPort, serve)
	assert.Equal(t, constants.DefaultAPIPort, daemon)
}
