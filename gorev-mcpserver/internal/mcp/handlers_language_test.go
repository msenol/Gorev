package mcp

import (
	"context"
	"strings"
	"testing"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/msenol/gorev/internal/i18n"
	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupLanguageHandlers creates handlers over a workspace database on disk which
// holds the default templates, the links of a task (see SeedLinksOfATask) and an
// active project, so that the tools have something to tell
func setupLanguageHandlers(t *testing.T) (*Handlers, testinghelpers.LinksOfATask) {
	t.Helper()

	require.NoError(t, i18n.Initialize())
	t.Cleanup(func() { _ = i18n.SetLanguage("") })

	vy, cleanup := testinghelpers.SetupTestDatabase(t, &testinghelpers.TestDatabaseConfig{
		UseTempFile:     true,
		MigrationsPath:  constants.TestMigrationsPathMCP,
		CreateTemplates: true,
	})
	t.Cleanup(cleanup)

	iy := gorev.YeniIsYonetici(vy)
	sekil := testinghelpers.SeedLinksOfATask(t, vy, iy)
	ctx := context.Background()
	project, err := iy.ProjeOlustur(ctx, "Language project", "The tools tell of this project")
	require.NoError(t, err)
	require.NoError(t, iy.AktifProjeAyarla(ctx, project.ID))

	handlers := YeniHandlers(iy)
	t.Cleanup(func() { require.NoError(t, handlers.Close()) })
	return handlers, sekil
}

// switchLanguageWhile changes the language of the process from one to the other
// without pause, and says on started when it is at it. A client of a daemon can
// change the language at run time, while a tool builds its answer. stop ends the
// changing and gives the hand back once it has ended: a round which was begun is
// finished first, and could else change the language under the next call
func switchLanguageWhile() (started <-chan struct{}, stop func()) {
	atIt, done, ended := make(chan struct{}), make(chan struct{}), make(chan struct{})
	go func() {
		defer close(ended)
		for round := 0; ; round++ {
			select {
			case <-done:
				return
			default:
			}
			_ = i18n.SetLanguage("en")
			_ = i18n.SetLanguage("tr")
			if round == 2 {
				close(atIt)
			}
		}
	}()
	return atIt, func() {
		close(done)
		<-ended
	}
}

// linesOf gives the lines of a text which hold something
func linesOf(text string) map[string]bool {
	lines := make(map[string]bool)
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) != "" {
			lines[line] = true
		}
	}
	return lines
}

// languagesIn counts the lines of an answer which are in English and in Turkish,
// by two answers the same call gave while the language of the process stood still.
// A line of neither, one which holds what changes between two calls, says nothing;
// so does a line of both, which is written the same in the two languages
func languagesIn(answer, english, turkish string) (inEnglish, inTurkish int) {
	inEnglishLines, inTurkishLines := linesOf(english), linesOf(turkish)
	for line := range linesOf(answer) {
		sameInBoth := inEnglishLines[line] && inTurkishLines[line]
		switch {
		case sameInBoth:
		case inEnglishLines[line]:
			inEnglish++
		case inTurkishLines[line]:
			inTurkish++
		}
	}
	return inEnglish, inTurkish
}

// TestAnAnswerIsBuiltInTheLanguageItTookWhenTheCallCame pins that a tool builds
// its whole answer in one language, although the language of the process changes
// meanwhile. Parts of an answer were read from the process at each message, so an
// answer could hold two languages
func TestAnAnswerIsBuiltInTheLanguageItTookWhenTheCallCame(t *testing.T) {
	handlers, sekil := setupLanguageHandlers(t)

	calls := []struct {
		name, tool string
		params     map[string]interface{}
	}{
		{"the list of the tasks", "gorev_listele", map[string]interface{}{"all_projects": true}},
		{"the detail of a task", "gorev_detay", map[string]interface{}{"id": sekil.Orta.ID}},
		{"a change of status of many tasks, told before it is made", "gorev_bulk", map[string]interface{}{
			"operation": "transition", "ids": []interface{}{sekil.Giden.ID},
			"data": map[string]interface{}{"status": "devam_ediyor", "dry_run": true},
		}},
		{"tags of many tasks", "gorev_bulk", map[string]interface{}{
			"operation": "tag", "ids": []interface{}{sekil.Giden.ID},
			"data": map[string]interface{}{"tags": []interface{}{"dil"}, "dry_run": true},
		}},
		{"the hierarchy of a task", "gorev_hierarchy", map[string]interface{}{"action": "show", "parent_id": sekil.Orta.ID}},
		{"the summary of the workspace", "ozet_goster", nil},
		{"the templates", "template_listele", nil},
		{"the suggestions", "gorev_suggestions", nil},
		{"the projects", "proje_listele", nil},
		{"a task from a template", "templateden_gorev_olustur", map[string]interface{}{
			"template_id": "bug",
			"values": map[string]interface{}{
				"title": "Dil görevi", "description": "İki dil", "module": "mcp", "environment": "production",
				"steps": "Bir araç çağır", "expected": "Tek dil", "actual": "İki dil",
				"priority": "orta", "tags": "dil",
			},
		}},
	}

	for _, call := range calls {
		t.Run(call.name, func(t *testing.T) {
			// What the call answers while the language of the process stands still
			require.NoError(t, i18n.SetLanguage("en"))
			english, err := handlers.CallTool(call.tool, call.params)
			require.NoError(t, err)
			require.False(t, english.IsError, "%s", TextOf(english))
			require.NoError(t, i18n.SetLanguage("tr"))
			turkish, err := handlers.CallTool(call.tool, call.params)
			require.NoError(t, err)
			require.False(t, turkish.IsError, "%s", TextOf(turkish))

			for round := 0; round < 5; round++ {
				started, stop := switchLanguageWhile()
				<-started
				answer, err := handlers.CallTool(call.tool, call.params)
				stop()
				require.NoError(t, err)
				require.False(t, answer.IsError, "%s", TextOf(answer))

				inEnglish, inTurkish := languagesIn(TextOf(answer), TextOf(english), TextOf(turkish))
				assert.False(t, inEnglish > 0 && inTurkish > 0,
					"the answer holds %d lines in English and %d in Turkish:\n%s", inEnglish, inTurkish, TextOf(answer))
				if round == 0 {
					assert.GreaterOrEqual(t, inEnglish+inTurkish, 2, "the answer says in which language it is:\n%s", TextOf(answer))
				}
			}
		})
	}
}
