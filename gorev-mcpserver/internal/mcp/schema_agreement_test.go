package mcp

import (
	"context"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The schema of a tool is a promise to the assistant that calls it. These tests pin
// that the handlers keep it: a parameter the schema declares reaches the data layer
// under the value the schema offers, a value outside an enum is refused, and a name
// the schema declares is the one the handler reads.

// schemaEnvironment sets up a workspace with the default templates and an active
// project, and answers in English
func schemaEnvironment(t *testing.T) *TestEnvironment {
	t.Helper()

	return schemaEnvironmentInLanguage(t, "en")
}

// schemaEnvironmentInLanguage is schemaEnvironment with the language of the process:
// the templates and the answers are the ones of that language
func schemaEnvironmentInLanguage(t *testing.T, lang string) *TestEnvironment {
	t.Helper()

	t.Setenv(i18n.LanguageEnv, lang)
	env := SetupTestEnvironment(t)
	t.Cleanup(func() { _ = env.DataManager.Kapat() })

	require.NoError(t, env.Handlers.isYonetici.VeriYonetici().VarsayilanTemplateleriOlustur(context.Background()))
	project := answersText(t, env.Handlers.ProjeOlustur, map[string]interface{}{"name": "Schema tests", "definition": "The tools keep their schema"})
	answersText(t, env.Handlers.AktifProjeAyarla, map[string]interface{}{"project_id": extractProjectIDFromText(project)})
	return env
}

// answersText runs a handler and returns the text of its answer, which is not an error
func answersText(t *testing.T, handler func(map[string]interface{}) (*mcp.CallToolResult, error), params map[string]interface{}) string {
	t.Helper()

	result, err := handler(params)
	require.NoError(t, err)
	require.NotNil(t, result)
	text := getResultText(result)
	require.False(t, result.IsError, "the tool answered with an error: %s", text)
	return text
}

// answersError runs a handler that answers with an error and returns the text of it
func answersError(t *testing.T, handler func(map[string]interface{}) (*mcp.CallToolResult, error), params map[string]interface{}) string {
	t.Helper()

	result, err := handler(params)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.True(t, result.IsError, "the tool answered: %s", getResultText(result))
	return getResultText(result)
}

// featureTaskSpec is a task to create from the feature template
type featureTaskSpec struct {
	title    string
	priority string // empty for medium
	dueDate  string // YYYY-MM-DD, empty for none
}

// featureTask creates a task from the feature template in the active project and
// returns its ID. The template prefixes the title with a sparkle
func featureTask(t *testing.T, h *Handlers, spec featureTaskSpec) string {
	t.Helper()

	priority := spec.priority
	if priority == "" {
		priority = constants.PriorityMedium
	}
	values := map[string]interface{}{
		"title":       spec.title,
		"description": "A task of the schema tests",
		"purpose":     "to pin what the schema promises",
		"users":       "the assistant",
		"criteria":    "the handler reads what the schema declares",
		"priority":    priority,
	}
	if spec.dueDate != "" {
		values["due_date"] = spec.dueDate
	}
	created := answersText(t, h.TemplatedenGorevOlustur, map[string]interface{}{
		constants.ParamTemplateID: "feature",
		constants.ParamValues:     values,
	})
	id := extractTaskIDFromText(created)
	require.NotEmpty(t, id, created)
	return id
}

// sparkled gives the title of a task of the feature template
func sparkled(title string) string {
	return "✨ " + title
}

// inDays gives the date in so many days, as the due date of a task is written. The
// days are counted from today in UTC: a due date is the midnight of its day in UTC,
// and the task list and the suggestions count whole days from it
func inDays(days int) string {
	return time.Now().UTC().AddDate(0, 0, days).Format(constants.DateFormatISO)
}

// comesInOrder says whether the texts come in this order in the list
func comesInOrder(list string, texts ...string) bool {
	from := 0
	for _, text := range texts {
		next := strings.Index(list[from:], text)
		if next < 0 {
			return false
		}
		from += next + len(text)
	}
	return true
}

// parentTitle gives the title of the parent of the task, "" at the root
func parentTitle(t *testing.T, h *Handlers, task string) string {
	t.Helper()

	detail := answersText(t, h.GorevDetay, map[string]interface{}{"id": task})
	match := regexp.MustCompile(`\*\*Parent Task:\*\* (.+)`).FindStringSubmatch(detail)
	if match == nil {
		return ""
	}
	return match[1]
}

// TestGorevListeleReadsSortAndFilter pins that the sort order and the quick filter of
// the schema reach the query. The handler passed them on under the names of the data
// layer, which reads other ones, so neither had an effect
func TestGorevListeleReadsSortAndFilter(t *testing.T) {
	h := schemaEnvironment(t).Handlers

	const none, past, soon, later = "Without a due date", "Past its due date", "Due in three days", "Due in a month"
	featureTask(t, h, featureTaskSpec{title: none})
	featureTask(t, h, featureTaskSpec{title: past, dueDate: inDays(-3)})
	featureTask(t, h, featureTaskSpec{title: soon, dueDate: inDays(3)})
	featureTask(t, h, featureTaskSpec{title: later, dueDate: inDays(30)})

	listed := func(params map[string]interface{}) string { return answersText(t, h.GorevListele, params) }
	for _, title := range []string{none, past, soon, later} {
		require.Contains(t, listed(map[string]interface{}{}), title)
	}

	t.Run("the sort orders by due date", func(t *testing.T) {
		// A task without a due date comes before the others in ascending order
		ascending := listed(map[string]interface{}{"sort": "due_date_asc"})
		assert.True(t, comesInOrder(ascending, none, past, soon, later), ascending)
		descending := listed(map[string]interface{}{"sort": "due_date_desc"})
		assert.True(t, comesInOrder(descending, later, soon, past, none), descending)
	})

	t.Run("without a sort the newest comes first", func(t *testing.T) {
		// order_by is not a parameter of the schema and is not read
		created := listed(map[string]interface{}{"order_by": "due_date_asc"})
		assert.True(t, comesInOrder(created, later, none), created)
	})

	t.Run("the quick filters", func(t *testing.T) {
		urgent := listed(map[string]interface{}{"filter": "urgent"})
		assert.Contains(t, urgent, soon)
		for _, title := range []string{none, past, later} {
			assert.NotContains(t, urgent, title)
		}
		overdue := listed(map[string]interface{}{"filter": "overdue"})
		assert.Contains(t, overdue, past)
		for _, title := range []string{none, soon, later} {
			assert.NotContains(t, overdue, title)
		}
	})

	t.Run("a sort or a filter the schema does not offer is refused", func(t *testing.T) {
		assert.Equal(t, "invalid value for field 'sort': 'son_tarih_asc'. Valid values: due_date_asc, due_date_desc",
			answersError(t, h.GorevListele, map[string]interface{}{"sort": "son_tarih_asc"}))
		assert.Equal(t, "invalid value for field 'filter': 'acil'. Valid values: urgent, overdue",
			answersError(t, h.GorevListele, map[string]interface{}{"filter": "acil"}))
	})
}

// TestGorevListeleListsASubtaskAFilterKeepsUnderItsParent pins that a subtask which a
// filter keeps is listed under its parent, with the tasks between the two. The filters
// kept the tasks by their own status, due date and tag, and the answer was a tree of
// the tasks kept: a subtask due this week under a parent without a due date was not
// shown at all by the quick filter urgent, which answered "Tasks (0)"
func TestGorevListeleListsASubtaskAFilterKeepsUnderItsParent(t *testing.T) {
	h := schemaEnvironment(t).Handlers

	// A parent without a due date. Its subtask without one has a subtask due in two
	// days; a subtask is past its due date; one is tagged; one is in progress
	const parent, notes, changes, issues, tagged, started = "Release the version", "Write the release notes",
		"Ask for the changes", "Close the issues of the last release", "Tag the release", "Start the build"
	root := featureTask(t, h, featureTaskSpec{title: parent})
	subtask := func(title string, extra map[string]interface{}) string {
		params := map[string]interface{}{"action": "create_subtask", "parent_id": root, "title": title}
		for name, value := range extra {
			params[name] = value
		}
		created := answersText(t, h.GorevHierarchy, params)
		id := extractTaskIDFromText(created)
		require.NotEmpty(t, id, created)
		return id
	}
	notesID := subtask(notes, nil)
	answersText(t, h.GorevHierarchy, map[string]interface{}{
		"action": "create_subtask", "parent_id": notesID, "title": changes, "due_date": inDays(2),
	})
	subtask(issues, map[string]interface{}{"due_date": inDays(-1)})
	answersText(t, h.GorevBulk, map[string]interface{}{
		"operation": "tag", "ids": []interface{}{subtask(tagged, nil)}, "data": map[string]interface{}{"tags": []interface{}{"docs"}},
	})
	answersText(t, h.GorevGuncelle, map[string]interface{}{"id": subtask(started, nil), "status": constants.TaskStatusInProgress})

	everything := []string{parent, notes, changes, issues, tagged, started}
	for _, test := range []struct {
		name   string
		params map[string]interface{}
		kept   []string // the tasks the answer lists, in the order of the tree
	}{
		{"urgent", map[string]interface{}{"filter": "urgent"}, []string{parent, notes, changes}},
		{"overdue", map[string]interface{}{"filter": "overdue"}, []string{parent, issues}},
		{"a status", map[string]interface{}{"status": constants.TaskStatusInProgress}, []string{parent, started}},
		{"a tag", map[string]interface{}{"tag": "docs"}, []string{parent, tagged}},
	} {
		t.Run(test.name, func(t *testing.T) {
			listed := answersText(t, h.GorevListele, test.params)
			assert.True(t, comesInOrder(listed, test.kept...), "the tasks kept and the path to them:\n%s", listed)
			for _, title := range everything {
				if !slices.Contains(test.kept, title) {
					assert.NotContains(t, listed, title, "a task the filter does not keep")
				}
			}
		})
	}
}

// TestGorevListeleNamesTheLinksOfTheTasksItShowsForTheirSubtask pins that a task
// which the answer shows only as the parent of a subtask the filter keeps tells of
// its links as a task which is kept does: it waits for two tasks, one of them not
// completed. The parent came into the tree without what the kept tasks are read
// with, and the lines about the tasks it waits for were missing
func TestGorevListeleNamesTheLinksOfTheTasksItShowsForTheirSubtask(t *testing.T) {
	h := schemaEnvironment(t).Handlers
	parent := featureTask(t, h, featureTaskSpec{title: "Release the version"})

	// The parent waits for two tasks, one of them completed
	done := featureTask(t, h, featureTaskSpec{title: "Merge the changes"})
	for _, waited := range []string{done, featureTask(t, h, featureTaskSpec{title: "Close the issues"})} {
		answersText(t, h.GorevBagimlilikEkle, map[string]interface{}{"source_id": waited, "target_id": parent})
	}
	answersText(t, h.GorevGuncelle, map[string]interface{}{"id": done, "status": constants.TaskStatusCompleted})

	// The subtask is due in two days: the only task the quick filter keeps
	answersText(t, h.GorevHierarchy, map[string]interface{}{
		"action": "create_subtask", "parent_id": parent, "title": "Write the release notes", "due_date": inDays(2),
	})

	listed := answersText(t, h.GorevListele, map[string]interface{}{"filter": "urgent"})

	assert.Contains(t, listed, i18n.T("messages.dependentTaskCount", map[string]interface{}{"Count": 2}),
		"the parent is shown with the tasks it waits for:\n%s", listed)
	assert.Contains(t, listed, i18n.T("messages.incompleteDependencyCount", map[string]interface{}{"Count": 1}),
		"and with those of them which are not completed:\n%s", listed)
}

// TestGorevListeleListsCancelledTasks pins that the fourth status of the schema filters
// like the other three
func TestGorevListeleListsCancelledTasks(t *testing.T) {
	h := schemaEnvironment(t).Handlers
	featureTask(t, h, featureTaskSpec{title: "Still pending"})
	cancelled := featureTask(t, h, featureTaskSpec{title: "Cancelled"})
	answersText(t, h.GorevGuncelle, map[string]interface{}{"id": cancelled, "status": constants.TaskStatusCancelled})

	listed := answersText(t, h.GorevListele, map[string]interface{}{"status": constants.TaskStatusCancelled})
	assert.Contains(t, listed, "Cancelled")
	assert.NotContains(t, listed, "Still pending")
}

// TestGorevListeleRefusesAStatusOutsideTheEnum pins that a status the schema does not
// offer is refused, like a sort order or a quick filter. The handler passed it on, and
// the answer was an empty list, "No tasks found", as if the workspace had none
func TestGorevListeleRefusesAStatusOutsideTheEnum(t *testing.T) {
	h := schemaEnvironment(t).Handlers
	featureTask(t, h, featureTaskSpec{title: "Pending"})

	assert.Equal(t, "invalid value for field 'status': 'active'. Valid values: beklemede, devam_ediyor, tamamlandi, iptal",
		answersError(t, h.GorevListele, map[string]interface{}{"status": "active"}))
}

// TestGorevGuncelleRefusesAStatusThatIsGivenEmpty pins that a status the call gives
// empty is refused, named with the values of the schema as a value outside them is,
// and that nothing is written: the priority given with it stays as it was
func TestGorevGuncelleRefusesAStatusThatIsGivenEmpty(t *testing.T) {
	h := schemaEnvironment(t).Handlers
	id := featureTask(t, h, featureTaskSpec{title: "To update"})

	assert.Equal(t, "invalid value for field 'status': ''. Valid values: beklemede, devam_ediyor, tamamlandi, iptal",
		answersError(t, h.GorevGuncelle, map[string]interface{}{
			"id":       id,
			"status":   "",
			"priority": constants.PriorityHigh,
		}))

	detail := answersText(t, h.GorevDetay, map[string]interface{}{"id": id})
	assert.Contains(t, detail, "**Status:** beklemede")
	assert.Contains(t, detail, "**Priority:** orta")
}

// TestProjeGorevleriListsATaskOfAStatusTheServerDoesNotKnowLast pins that a task
// whose status is none of the four comes after the others, under a header of its own,
// and is listed once
func TestProjeGorevleriListsATaskOfAStatusTheServerDoesNotKnowLast(t *testing.T) {
	h := schemaEnvironment(t).Handlers
	projectID := extractProjectIDFromText(answersText(t, h.AktifProjeGoster, map[string]interface{}{}))
	featureTask(t, h, featureTaskSpec{title: "Still pending"})
	done := featureTask(t, h, featureTaskSpec{title: "Done"})
	answersText(t, h.GorevGuncelle, map[string]interface{}{"id": done, "status": constants.TaskStatusCompleted})
	archived := featureTask(t, h, featureTaskSpec{title: "Archived"})

	// A status the server does not know, written as a workspace can hold one
	db, err := h.isYonetici.VeriYonetici().GetDB()
	require.NoError(t, err)
	_, err = db.ExecContext(context.Background(), "UPDATE gorevler SET status = ? WHERE id = ?", "archived", archived)
	require.NoError(t, err)

	listed := answersText(t, h.ProjeGorevleri, map[string]interface{}{"project_id": projectID})
	assert.Contains(t, listed, "? archived\n")
	assert.Equal(t, 1, strings.Count(listed, "Archived"), listed)
	assert.Less(t, strings.Index(listed, "Still pending"), strings.Index(listed, "Done"))
	assert.Less(t, strings.Index(listed, "Done"), strings.Index(listed, "Archived"))
}

// TestGorevHierarchyChangeParentReadsParentID pins that change_parent moves the task
// under the parent the schema names. The handler read the new parent under another
// name, so a call that followed the schema moved the task to the root
func TestGorevHierarchyChangeParentReadsParentID(t *testing.T) {
	h := schemaEnvironment(t).Handlers
	parent := featureTask(t, h, featureTaskSpec{title: "Parent"})
	child := featureTask(t, h, featureTaskSpec{title: "Child"})
	other := featureTask(t, h, featureTaskSpec{title: "Other parent"})

	change := func(params map[string]interface{}) {
		params["action"] = "change_parent"
		answersText(t, h.GorevHierarchy, params)
	}

	t.Run("the parent the schema names", func(t *testing.T) {
		change(map[string]interface{}{"task_id": child, "parent_id": parent})
		assert.Equal(t, sparkled("Parent"), parentTitle(t, h, child))
	})

	t.Run("no parent moves the task to the root", func(t *testing.T) {
		change(map[string]interface{}{"task_id": child})
		assert.Empty(t, parentTitle(t, h, child))
		change(map[string]interface{}{"task_id": child, "parent_id": other})
		assert.Equal(t, sparkled("Other parent"), parentTitle(t, h, child))
		change(map[string]interface{}{"task_id": child, "parent_id": ""})
		assert.Empty(t, parentTitle(t, h, child))
	})

	t.Run("the names of the first handler stay as aliases", func(t *testing.T) {
		change(map[string]interface{}{"gorev_id": child, "new_parent_id": parent})
		assert.Equal(t, sparkled("Parent"), parentTitle(t, h, child))
		change(map[string]interface{}{"task_id": child, "new_parent_id": other})
		assert.Equal(t, sparkled("Other parent"), parentTitle(t, h, child))
		change(map[string]interface{}{"gorev_id": child, "parent_id": parent})
		assert.Equal(t, sparkled("Parent"), parentTitle(t, h, child))
	})

	t.Run("a task the call does not name is refused", func(t *testing.T) {
		assert.Equal(t, "task_id parameter is required", answersError(t, h.GorevHierarchy,
			map[string]interface{}{"action": "change_parent", "parent_id": parent}))
	})
}

// TestGorevHierarchyCreateSubtaskReadsItsFields pins that the fields the schema
// declares for create_subtask reach the subtask
func TestGorevHierarchyCreateSubtaskReadsItsFields(t *testing.T) {
	h := schemaEnvironment(t).Handlers
	parent := featureTask(t, h, featureTaskSpec{title: "Parent"})

	created := answersText(t, h.GorevHierarchy, map[string]interface{}{
		"action":      "create_subtask",
		"parent_id":   parent,
		"title":       "Subtask",
		"description": "Under its parent",
		"priority":    constants.PriorityHigh,
		"due_date":    "2030-01-02",
		"tags":        "backend, auth",
	})
	id := extractTaskIDFromText(created)
	require.NotEmpty(t, id, created)

	detail := answersText(t, h.GorevDetay, map[string]interface{}{"id": id})
	assert.Contains(t, detail, "**Priority:** yuksek")
	assert.Contains(t, detail, "**Due Date:** 2030-01-02")
	tags := regexp.MustCompile(`(?m)^- \*\*Tags:\*\* (.+)$`).FindStringSubmatch(detail)
	require.NotNil(t, tags, detail)
	assert.ElementsMatch(t, []string{"backend", "auth"}, strings.Split(tags[1], ", "))
}

// TestGorevHierarchyCreateSubtaskRefusesAPriorityOutsideTheEnum pins that create_subtask
// refuses a priority the schema does not offer, the way gorev_guncelle does, and creates
// nothing. The handler stored the priority it was given
func TestGorevHierarchyCreateSubtaskRefusesAPriorityOutsideTheEnum(t *testing.T) {
	h := schemaEnvironment(t).Handlers
	parent := featureTask(t, h, featureTaskSpec{title: "Parent"})

	assert.Equal(t, "invalid value for field 'priority': 'urgent'. Valid values: dusuk, orta, yuksek",
		answersError(t, h.GorevHierarchy, map[string]interface{}{
			"action": "create_subtask", "parent_id": parent, "title": "Subtask", "priority": "urgent",
		}))
	subtasks, err := h.isYonetici.AltGorevleriGetir(context.Background(), parent)
	require.NoError(t, err)
	assert.Empty(t, subtasks)

	created := answersText(t, h.GorevHierarchy, map[string]interface{}{
		"action": "create_subtask", "parent_id": parent, "title": "Subtask", "priority": constants.PriorityHigh,
	})
	assert.Contains(t, answersText(t, h.GorevDetay, map[string]interface{}{"id": extractTaskIDFromText(created)}),
		"**Priority:** yuksek")
}

// TestTemplatedenGorevOlusturGivesAnOptionalFieldItsDefault pins the rule the reference
// states about the fields of a template: a field that is not required takes its default
// when it is left out, and a required one is refused when it is left out even though
// it has a default, as priority has in every built-in template
func TestTemplatedenGorevOlusturGivesAnOptionalFieldItsDefault(t *testing.T) {
	h := schemaEnvironment(t).Handlers

	// The bug template gives its tags the default "bug"
	values := map[string]interface{}{
		"title":       "Login fails",
		"description": "The login button does nothing",
		"module":      "auth",
		"environment": "production",
		"steps":       "Open the login page and press the button",
		"expected":    "The home page",
		"actual":      "Nothing happens",
		"priority":    constants.PriorityHigh,
	}
	create := func(map[string]interface{}) (*mcp.CallToolResult, error) {
		return h.TemplatedenGorevOlustur(map[string]interface{}{
			constants.ParamTemplateID: "bug",
			constants.ParamValues:     values,
		})
	}

	created := answersText(t, create, nil)
	id := extractTaskIDFromText(created)
	require.NotEmpty(t, id, created)
	assert.Contains(t, answersText(t, h.GorevDetay, map[string]interface{}{"id": id}), "**Tags:** bug")

	delete(values, "priority")
	assert.Contains(t, answersError(t, create, nil), "priority")
}

// TestTemplatedenGorevOlusturLeavesNoPlaceholder pins that a task made from a
// built-in template with its required fields alone holds no placeholder: every built-in
// template names fields which are not required in its text, and they stayed in the task
// as {{attachments}} and the like
func TestTemplatedenGorevOlusturLeavesNoPlaceholder(t *testing.T) {
	h := schemaEnvironment(t).Handlers

	// The required fields of the bug template, and nothing more
	created := answersText(t, h.TemplatedenGorevOlustur, map[string]interface{}{
		constants.ParamTemplateID: "bug",
		constants.ParamValues: map[string]interface{}{
			"title":       "Login fails",
			"description": "The login button does nothing",
			"module":      "auth",
			"environment": "production",
			"steps":       "Open the login page and press the button",
			"expected":    "The home page",
			"actual":      "Nothing happens",
			"priority":    constants.PriorityMedium,
		},
	})
	id := extractTaskIDFromText(created)
	require.NotEmpty(t, id, created)

	detail := answersText(t, h.GorevDetay, map[string]interface{}{"id": id})
	assert.NotContains(t, detail, "{{", "the task holds no placeholder:\n%s", detail)
	assert.Contains(t, detail, "The login button does nothing", "the text of the template is there")
}

// TestGorevDuzenleRefusesAPriorityOutsideTheEnum pins that gorev_duzenle refuses a
// priority the schema does not offer, the way gorev_guncelle does, and changes nothing
func TestGorevDuzenleRefusesAPriorityOutsideTheEnum(t *testing.T) {
	h := schemaEnvironment(t).Handlers
	task := featureTask(t, h, featureTaskSpec{title: "To edit"})

	assert.Equal(t, "invalid value for field 'priority': 'urgent'. Valid values: dusuk, orta, yuksek",
		answersError(t, h.GorevDuzenle, map[string]interface{}{"id": task, "priority": "urgent"}))
	assert.Contains(t, answersText(t, h.GorevDetay, map[string]interface{}{"id": task}), "**Priority:** orta")

	answersText(t, h.GorevDuzenle, map[string]interface{}{"id": task, "priority": constants.PriorityHigh})
	assert.Contains(t, answersText(t, h.GorevDetay, map[string]interface{}{"id": task}), "**Priority:** yuksek")
}

// TestGorevDuzenleMovesTheTaskToTheProject pins that project_id, which the schema
// declares, moves the task
func TestGorevDuzenleMovesTheTaskToTheProject(t *testing.T) {
	h := schemaEnvironment(t).Handlers
	task := featureTask(t, h, featureTaskSpec{title: "To move"})
	other := answersText(t, h.ProjeOlustur, map[string]interface{}{"name": "Other project", "definition": "Where the task goes"})
	otherID := extractProjectIDFromText(other)
	require.NotEmpty(t, otherID, other)

	answersText(t, h.GorevDuzenle, map[string]interface{}{"id": task, "project_id": otherID})
	assert.Contains(t, answersText(t, h.GorevDetay, map[string]interface{}{"id": task}), "**Project:** Other project")
}

// advancedSearch runs the advanced mode of gorev_search and returns how many results
// it found, whether the fuzzy search ran, and the titles of the results it shows
func advancedSearch(t *testing.T, h *Handlers, params map[string]interface{}) (found int, fuzzyRan bool, titles []string) {
	t.Helper()

	answer := answersText(t, h.GorevSearch, params)
	count := regexp.MustCompile(`Found (\d+) results`).FindStringSubmatch(answer)
	require.NotNil(t, count, answer)
	found, err := strconv.Atoi(count[1])
	require.NoError(t, err)
	fuzzyRan = strings.Contains(answer, "Fuzzy search: true")
	for _, entry := range regexp.MustCompile(`(?m)^- (.+) \(Score: .+\)$`).FindAllStringSubmatch(answer, -1) {
		titles = append(titles, entry[1])
	}
	return found, fuzzyRan, titles
}

// TestGorevSearchAdvancedReadsItsOptions pins that the options the schema declares for
// the advanced mode reach the search: what it sorts by and in which direction, how
// many results it returns and when it matches fuzzily
func TestGorevSearchAdvancedReadsItsOptions(t *testing.T) {
	h := schemaEnvironment(t).Handlers
	featureTask(t, h, featureTaskSpec{title: "Login form", priority: constants.PriorityLow})
	featureTask(t, h, featureTaskSpec{title: "Login check", priority: constants.PriorityMedium})
	featureTask(t, h, featureTaskSpec{title: "Login page", priority: constants.PriorityHigh})

	search := func(params map[string]interface{}) (int, bool, []string) {
		params["mode"] = "advanced"
		return advancedSearch(t, h, params)
	}

	t.Run("sorted by priority", func(t *testing.T) {
		_, _, titles := search(map[string]interface{}{"query": "login", "sort_by": "priority", "sort_direction": "desc"})
		assert.Equal(t, []string{sparkled("Login page"), sparkled("Login check"), sparkled("Login form")}, titles)
		_, _, titles = search(map[string]interface{}{"query": "login", "sort_by": "priority", "sort_direction": "asc"})
		assert.Equal(t, []string{sparkled("Login form"), sparkled("Login check"), sparkled("Login page")}, titles)
	})

	t.Run("sorted by relevance, the task of high priority comes first", func(t *testing.T) {
		// The score of the full-text search lifts it
		_, _, titles := search(map[string]interface{}{"query": "login"})
		require.NotEmpty(t, titles)
		assert.Equal(t, sparkled("Login page"), titles[0])
	})

	t.Run("how many results", func(t *testing.T) {
		for _, limit := range []int{1, 2} {
			found, _, titles := search(map[string]interface{}{"query": "login", "max_results": float64(limit)})
			assert.Equal(t, limit, found)
			assert.Len(t, titles, limit)
		}
	})

	t.Run("the fuzzy search", func(t *testing.T) {
		// The full-text search finds nothing on a misspelled word; the fuzzy search
		// then matches the login tasks from a similarity of about 0.3 on
		found, fuzzyRan, _ := search(map[string]interface{}{"query": "logn"})
		assert.Zero(t, found, "the default threshold of 0.6 is above the similarity")
		assert.True(t, fuzzyRan, "the fuzzy search runs by default")

		_, fuzzyRan, _ = search(map[string]interface{}{"query": "logn", "use_fuzzy_search": false})
		assert.False(t, fuzzyRan)

		found, _, _ = search(map[string]interface{}{"query": "logn", "fuzzy_threshold": 0.1})
		assert.Equal(t, 3, found, "a threshold under the similarity matches every login task")
		found, _, _ = search(map[string]interface{}{"query": "logn", "fuzzy_threshold": 0.99})
		assert.Zero(t, found, "a threshold next to one matches nothing")
	})

	t.Run("a sort the schema does not offer is refused", func(t *testing.T) {
		assert.Equal(t, "invalid value for field 'sort_by': 'title'. Valid values: relevance, created, updated, due_date, priority",
			answersError(t, h.GorevSearch, map[string]interface{}{"mode": "advanced", "query": "login", "sort_by": "title"}))
		assert.Equal(t, "invalid value for field 'sort_direction': 'down'. Valid values: asc, desc",
			answersError(t, h.GorevSearch, map[string]interface{}{"mode": "advanced", "query": "login", "sort_direction": "down"}))
	})
}

// TestGorevSuggestionsReadsLimitAndTypes pins that limit and types, which the schema
// declares, narrow the suggestions
func TestGorevSuggestionsReadsLimitAndTypes(t *testing.T) {
	h := schemaEnvironment(t).Handlers
	// A task of high priority gives a next action, one due soon a deadline warning
	featureTask(t, h, featureTaskSpec{title: "Urgent one", priority: constants.PriorityHigh, dueDate: inDays(3)})
	featureTask(t, h, featureTaskSpec{title: "Urgent two", priority: constants.PriorityHigh, dueDate: inDays(3)})

	suggestions := func(params map[string]interface{}) (entries int, groups []string) {
		answer := answersText(t, h.GorevSuggestions, params)
		entries = len(regexp.MustCompile(`(?m)^### \d+\. `).FindAllString(answer, -1))
		for _, group := range regexp.MustCompile(`(?m)^## (.+)$`).FindAllStringSubmatch(answer, -1) {
			groups = append(groups, group[1])
		}
		return entries, groups
	}

	entries, _ := suggestions(map[string]interface{}{})
	require.Greater(t, entries, 1, "the tasks give several suggestions")

	limited, _ := suggestions(map[string]interface{}{"limit": float64(1)})
	assert.Equal(t, 1, limited)

	_, groups := suggestions(map[string]interface{}{"types": []interface{}{"deadline_risk"}})
	assert.Equal(t, []string{"⚠️ Deadline Warnings"}, groups)
	_, groups = suggestions(map[string]interface{}{"types": []interface{}{"next_action"}})
	assert.Equal(t, []string{"🚀 Next Actions"}, groups)
}

// TestSuggestedActionsNameTheParametersOfTheirTool pins that the action a suggestion
// tells the assistant to take calls its tool with the parameters of its schema: an
// action that names a parameter the tool does not take ends in a refusal
func TestSuggestedActionsNameTheParametersOfTheirTool(t *testing.T) {
	h := schemaEnvironment(t).Handlers
	// A task of high priority to start, one in progress to complete, and two bugs
	// which make the template of a bug a relevant one
	featureTask(t, h, featureTaskSpec{title: "Urgent login", priority: constants.PriorityHigh})
	progress := featureTask(t, h, featureTaskSpec{title: "Signup form"})
	answersText(t, h.GorevGuncelle, map[string]interface{}{"id": progress, "status": constants.TaskStatusInProgress})
	featureTask(t, h, featureTaskSpec{title: "Login bug"})
	featureTask(t, h, featureTaskSpec{title: "Signup bug"})
	// A task past its due date gives a warning with the task to look at
	featureTask(t, h, featureTaskSpec{title: "Report", dueDate: inDays(-1)})

	s := server.NewMCPServer("test", "1.0.0")
	NewToolRegistry(&Handlers{}).RegisterAllTools(s)
	registered := registeredTools(t, s)

	answer := answersText(t, h.GorevSuggestions, map[string]interface{}{"limit": float64(50)})
	actions := regexp.MustCompile("(?:gorev_guncelle|gorev_detay|template_listele)(?: [a-z_]+='[^']*')+").FindAllString(answer, -1)
	require.NotEmpty(t, actions)

	tools := map[string]bool{}
	for _, action := range actions {
		words := strings.Fields(action)
		tool, ok := registered[words[0]]
		require.True(t, ok, "the action %q names a tool the registry does not have", action)
		tools[words[0]] = true
		for _, word := range words[1:] {
			name, _, _ := strings.Cut(word, "=")
			_, declared := tool.InputSchema.Properties[name]
			assert.True(t, declared, "the action %q names %s, which the schema of %s does not declare", action, name, words[0])
		}
	}
	assert.Equal(t, []string{"gorev_detay", "gorev_guncelle", "template_listele"}, slices.Sorted(maps.Keys(tools)))
}

// TestTheSummaryOfTheSessionCountsWhatTheToolsDid checks that gorev_context with
// action=summary counts the tasks which the tools created, updated and completed. No
// tool recorded what it did, so the three counts stayed at zero
func TestTheSummaryOfTheSessionCountsWhatTheToolsDid(t *testing.T) {
	h := schemaEnvironment(t).Handlers

	first := featureTask(t, h, featureTaskSpec{title: "First"})
	second := featureTask(t, h, featureTaskSpec{title: "Second"})
	answersText(t, h.GorevDuzenle, map[string]interface{}{"id": first, "priority": constants.PriorityHigh})
	answersText(t, h.GorevGuncelle, map[string]interface{}{"id": first, "status": constants.TaskStatusCompleted})
	// A task moved under another one is updated too
	answersText(t, h.GorevHierarchy, map[string]interface{}{"action": "change_parent", "task_id": second, "parent_id": first})
	// A view of a task which moves nowhere counts in none of the three
	answersText(t, h.GorevDetay, map[string]interface{}{"id": first})

	summary := answersText(t, h.GorevContextSummary, map[string]interface{}{"action": "summary"})
	stats := bolumOf(summary, i18n.TWithLang("en", "messages.contextSessionStats", nil))
	assert.Contains(t, stats, "**Created:** 2")
	assert.Contains(t, stats, "**Updated:** 2")
	assert.Contains(t, stats, "**Completed:** 1")
}
