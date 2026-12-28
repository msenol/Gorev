package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/msenol/gorev/internal/i18n"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestAFailedCommandIsReportedOnce pins what the command line prints when a command
// fails. A command which ran is reported once, in the language of the process and
// without the usage; a command line which is not well formed is reported once by
// cobra, with its usage. Every error was printed twice, by cobra and by the
// process, and the usage followed the failure of a command which ran
func TestAFailedCommandIsReportedOnce(t *testing.T) {
	require.NoError(t, i18n.Initialize())
	t.Cleanup(func() { _ = i18n.SetLanguage("") })
	// The command line takes the language of the environment once its flags are parsed
	t.Setenv("GOREV_LANG", "en")

	for _, test := range []struct {
		name     string
		args     []string
		failure  string // what the failure says
		byCobra  bool   // cobra reports it, with the usage or the way to it
		withHint bool   // cobra names the way to the usage in place of the usage
	}{
		{
			name: "a command which ran and failed", args: []string{"mcp", "call", "ozet_goster", "status"},
			failure: i18n.T("error.argumentNotNameValue", map[string]interface{}{"Argument": "status"}),
		},
		{
			name: "a command which wants an argument", args: []string{"mcp", "call"},
			failure: "requires at least 1 arg(s)", byCobra: true,
		},
		{
			name: "a command which is not there", args: []string{"no-such-command"},
			failure: `unknown command "no-such-command" for "gorev"`, byCobra: true, withHint: true,
		},
		{
			name: "a flag with a value the bundles do not hold", args: []string{"--lang", "xx", "version"},
			failure: "Unsupported language: xx", byCobra: true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := newRootCommand()
			var cobraOut, cobraErr, report bytes.Buffer
			root.SetOut(&cobraOut)
			root.SetErr(&cobraErr)
			root.SetArgs(test.args)

			assert.Equal(t, 1, execute(root, &report))

			ofCobra := cobraOut.String() + cobraErr.String()
			printed := ofCobra + report.String()
			assert.Equal(t, 1, strings.Count(printed, test.failure), "the failure is printed once:\n%s", printed)
			if test.byCobra {
				assert.Empty(t, report.String(), "cobra reports a command line which is not well formed")
				assert.Contains(t, ofCobra, "Error: "+test.failure)
				if test.withHint {
					assert.Contains(t, ofCobra, "Run 'gorev --help' for usage.")
				} else {
					assert.Contains(t, ofCobra, "Usage:")
				}
				return
			}
			assert.Empty(t, ofCobra, "a command which ran leaves its report to the process")
			assert.Equal(t, "Error: "+test.failure+"\n", report.String())
			assert.NotContains(t, printed, "Usage:")
		})
	}
}

// TestAFailedCommandIsReportedInTheLanguageOfTheProcess pins that the report of a
// command which ran and failed follows the language of the process
func TestAFailedCommandIsReportedInTheLanguageOfTheProcess(t *testing.T) {
	require.NoError(t, i18n.Initialize())
	t.Cleanup(func() { _ = i18n.SetLanguage("") })

	for _, lang := range []string{"en", "tr"} {
		t.Run(lang, func(t *testing.T) {
			t.Setenv("GOREV_LANG", lang)

			root := newRootCommand()
			var ofCobra, report bytes.Buffer
			root.SetOut(&ofCobra)
			root.SetErr(&ofCobra)
			root.SetArgs([]string{"mcp", "call", "ozet_goster", "status"})

			assert.Equal(t, 1, execute(root, &report))
			assert.Empty(t, ofCobra.String())
			assert.Equal(t, i18n.T("cli.error", map[string]interface{}{
				"Error": i18n.T("error.argumentNotNameValue", map[string]interface{}{"Argument": "status"}),
			})+"\n", report.String())
		})
	}
}
