package gorev

import (
	"context"
	"encoding/json"
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTemplateOperationsSimple(t *testing.T) {
	// Initialize i18n for testing
	_ = i18n.Initialize()

	t.Run("Template Validation", func(t *testing.T) {
		veriYonetici := openFileVeriYonetici(t)

		// Create bug template for testing
		require.NoError(t, veriYonetici.VarsayilanTemplateleriOlustur(context.Background()))

		templates, err := veriYonetici.TemplateListele(context.Background(), "")
		require.NoError(t, err)
		require.Greater(t, len(templates), 0)

		// Use first template for validation test
		bugTemplate := templates[0]

		// Try to create task without required fields
		degerler := map[string]string{
			"baslik": "Test bug",
			// Missing other required fields
		}

		_, err = veriYonetici.TemplatedenGorevOlustur(context.Background(), bugTemplate.ID, degerler)
		require.Error(t, err)
		// Every required field which is missing is named
		var eksik *TemplateValuesError
		require.ErrorAs(t, err, &eksik)
		var zorunlu []string
		for _, alan := range bugTemplate.Fields {
			if alan.Required {
				zorunlu = append(zorunlu, alan.Name)
			}
		}
		assert.Equal(t, zorunlu, eksik.MissingFields)
	})

	t.Run("Non-existent Template", func(t *testing.T) {
		veriYonetici := openFileVeriYonetici(t)
		// Try to get non-existent template
		_, err := veriYonetici.TemplateGetir(context.Background(), "non-existent-id")
		assert.Error(t, err)
		// Check for i18n key (translation may not be loaded in test environment)
		errMsg := err.Error()
		if !strings.Contains(errMsg, "templateNotFoundId") && !strings.Contains(errMsg, "template bulunamadı") {
			t.Logf("Got template not found error: %s", errMsg)
		} else {
			t.Log("Template not found validation working correctly")
		}

		// Try to create task from non-existent template
		_, err = veriYonetici.TemplatedenGorevOlustur(context.Background(), "non-existent-id", map[string]string{})
		assert.Error(t, err)
	})

	t.Run("Basic Template Operations", func(t *testing.T) {
		veriYonetici := openFileVeriYonetici(t)

		// Create default templates
		require.NoError(t, veriYonetici.VarsayilanTemplateleriOlustur(context.Background()))

		// List templates
		templates, err := veriYonetici.TemplateListele(context.Background(), "")
		require.NoError(t, err)
		assert.Greater(t, len(templates), 0)

		// Test template creation works (basic test)
		t.Logf("Successfully created %d default templates", len(templates))
	})
}

// TestTemplateAliasVeDilIleGetir checks that a template is found by its alias in
// its language, also when it is not active, while TemplateAliasIleGetir keeps to
// the active templates of the language of the context
func TestTemplateAliasVeDilIleGetir(t *testing.T) {
	_ = i18n.Initialize()
	ctx := context.Background()
	vy := openFileVeriYonetici(t)

	active := &GorevTemplate{ID: "lookup-active", Name: "Aktif", Alias: "arama", LanguageCode: "tr", Active: true}
	inactive := &GorevTemplate{ID: "lookup-inactive", Name: "Pasif", Alias: "arama", LanguageCode: "en", Active: false}
	plain := &GorevTemplate{ID: "lookup-plain", Name: "Dilsiz", Alias: "dilsiz", Active: true}
	for _, template := range []*GorevTemplate{active, inactive, plain} {
		require.NoError(t, vy.TemplateOlustur(ctx, template))
	}

	// By the alias in its language, active or not; a template without a language is Turkish
	for _, template := range []*GorevTemplate{active, inactive, plain} {
		language := template.LanguageCode
		if template == plain {
			language = ""
		}
		found, err := vy.TemplateAliasVeDilIleGetir(ctx, template.Alias, language)
		require.NoError(t, err)
		require.Equal(t, template.ID, found.ID)
	}

	// Another language, or another alias, finds nothing
	_, err := vy.TemplateAliasVeDilIleGetir(ctx, "arama", "de")
	require.Error(t, err)
	_, err = vy.TemplateAliasVeDilIleGetir(ctx, "yok", "tr")
	require.Error(t, err)

	// The lookup of the tools lists only what is active in the language of the context
	found, err := vy.TemplateAliasIleGetir(i18n.WithLanguage(ctx, "tr"), "arama")
	require.NoError(t, err)
	require.Equal(t, active.ID, found.ID)
	_, err = vy.TemplateAliasIleGetir(i18n.WithLanguage(ctx, "en"), "arama")
	require.Error(t, err)
}

func TestTemplateWithoutFieldsHasAnEmptyList(t *testing.T) {
	_ = i18n.Initialize()
	ctx := context.Background()
	vy := openFileVeriYonetici(t)

	// A template that is created without fields and without sample values
	created := &GorevTemplate{ID: "no-fields", Name: "Alansiz", Alias: "alansiz", Active: true}
	require.NoError(t, vy.TemplateOlustur(ctx, created))

	// A row that an older version wrote: null in both columns
	_, err := vy.db.Exec(`INSERT INTO gorev_templateleri
		(id, name, definition, alias, default_title, description_template, fields, sample_values, category, active, language_code, base_template_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"null-fields", "Eski", "", "eski", "", "", "null", "null", "", 1, "tr", "null-fields")
	require.NoError(t, err)

	// Both are templates with no fields and no sample values, not with none defined
	for _, id := range []string{created.ID, "null-fields"} {
		found, err := vy.TemplateGetir(ctx, id)
		require.NoError(t, err)

		encoded, err := json.Marshal(found)
		require.NoError(t, err)
		var shape map[string]json.RawMessage
		require.NoError(t, json.Unmarshal(encoded, &shape))
		assert.JSONEq(t, "[]", string(shape["fields"]), "fields of %s", id)
		assert.JSONEq(t, "{}", string(shape["sample_values"]), "sample values of %s", id)
	}

	// A template stores the same: the columns of a template never hold null
	var fields, sampleValues string
	require.NoError(t, vy.db.QueryRow(`SELECT fields, sample_values FROM gorev_templateleri WHERE id = ?`, created.ID).Scan(&fields, &sampleValues))
	assert.Equal(t, "[]", fields)
	assert.Equal(t, "{}", sampleValues)
}

// TestTemplateValuesGoInPlaceOnce checks that a value which holds the placeholder of
// another field is written as it is, whatever order the fields come in: the values go
// in place of the placeholders in one pass
func TestTemplateValuesGoInPlaceOnce(t *testing.T) {
	_ = i18n.Initialize()
	ctx := context.Background()
	vy := openFileVeriYonetici(t)
	// A task from a template goes to the active project
	proje, err := vy.ProjeOlustur(ctx, "Templates", "")
	require.NoError(t, err)
	require.NoError(t, vy.AktifProjeAyarla(ctx, proje.ID))

	template := &GorevTemplate{
		ID:                  "two-fields",
		Name:                "Two fields",
		Alias:               "two-fields",
		Active:              true,
		DefaultTitle:        "{{title}}",
		DescriptionTemplate: "Title: {{title}}\nNotes: {{notes}}",
		Fields: []TemplateAlan{
			{Name: "title", Type: "text", Required: true},
			{Name: "notes", Type: "text", Required: true},
		},
	}
	require.NoError(t, vy.TemplateOlustur(ctx, template))

	// The order of a map changes from one pass to the next: fifty tasks give both
	// orders of the two fields
	for i := 0; i < 50; i++ {
		gorev, err := vy.TemplatedenGorevOlustur(ctx, template.ID, map[string]string{
			"title": "A title",
			"notes": "The title field is written {{title}} in the template",
		})
		require.NoError(t, err)
		assert.Equal(t, "A title", gorev.Title)
		assert.Equal(t, "Title: A title\nNotes: The title field is written {{title}} in the template", gorev.Description,
			"the values go in place once, pass %d", i)
	}
}

// TestAFieldLeftOutOfTheValuesLeavesNoPlaceholder checks that a task made from a
// template holds no placeholder: a field which is not required takes its default, and
// an empty value when it has none, so that the placeholder of a field the caller left
// out is not written into the title and the description. Every built-in template
// names such a field in its text. A placeholder which is not a field of the template
// is written as it is, and a tags field which is empty makes no tag
func TestAFieldLeftOutOfTheValuesLeavesNoPlaceholder(t *testing.T) {
	_ = i18n.Initialize()
	require.NoError(t, i18n.SetLanguage("en"))
	t.Cleanup(func() { _ = i18n.SetLanguage("") })

	ctx := context.Background()
	vy := openFileVeriYonetici(t)
	proje, err := vy.ProjeOlustur(ctx, "Templates", "")
	require.NoError(t, err)
	require.NoError(t, vy.AktifProjeAyarla(ctx, proje.ID))

	template := &GorevTemplate{
		ID:                  "left-out",
		Name:                "Left out",
		Alias:               "left-out",
		Active:              true,
		DefaultTitle:        "{{title}} [{{kind}}]",
		DescriptionTemplate: "{{title}}\nModule: {{module}}\nNot a field: {{project_id}}",
		Fields: []TemplateAlan{
			{Name: "title", Type: "text", Required: true},
			{Name: "kind", Type: "select", Default: "first", Options: []string{"first", "second"}},
			{Name: "module", Type: "text"},
			{Name: "due_date", Type: "date"},
			{Name: "tags", Type: "text"},
		},
	}
	require.NoError(t, vy.TemplateOlustur(ctx, template))

	// Every field which is not required is left out
	gorev, err := vy.TemplatedenGorevOlustur(ctx, template.ID, map[string]string{"title": "A bug"})
	require.NoError(t, err)
	assert.Equal(t, "A bug [first]", gorev.Title, "a field with a default takes it")
	assert.Equal(t, "A bug\nModule: \nNot a field: {{project_id}}", gorev.Description)
	assert.Nil(t, gorev.DueDate, "a date field left out gives no due date")
	assert.Empty(t, gorev.Tags, "a tags field left out makes no tag")

	// A field left out next to fields which are given
	gorev, err = vy.TemplatedenGorevOlustur(ctx, template.ID, map[string]string{
		"title": "Another", "kind": "second", "module": "auth", "due_date": "2026-12-31", "tags": "login, ,auth ,",
	})
	require.NoError(t, err)
	assert.Equal(t, "Another [second]", gorev.Title)
	assert.Equal(t, "Another\nModule: auth\nNot a field: {{project_id}}", gorev.Description)
	require.NotNil(t, gorev.DueDate)
	names := make([]string, 0, len(gorev.Tags))
	for _, etiket := range gorev.Tags {
		names = append(names, etiket.Name)
	}
	assert.ElementsMatch(t, []string{"login", "auth"}, names, "no tag with an empty name is made")
}

// TestTheFieldsOfATemplateKeepTheirRules checks that the rules of the fields of a
// template hold in the data layer, for a tool of the MCP server and for a route of the
// REST API alike: a required field is given and not blank, and the fields which are
// missing are reported together; a select field takes one of its options and a date field
// a date; a task takes one of the three priorities; and a field which is not required
// takes its default. A value which breaks a rule is the mistake of the caller: nothing is
// stored, and the values the caller gave are left as they are
func TestTheFieldsOfATemplateKeepTheirRules(t *testing.T) {
	_ = i18n.Initialize()
	require.NoError(t, i18n.SetLanguage("en"))
	t.Cleanup(func() { _ = i18n.SetLanguage("") })

	ctx := context.Background()
	vy := openFileVeriYonetici(t)
	proje, err := vy.ProjeOlustur(ctx, "Templates", "")
	require.NoError(t, err)
	require.NoError(t, vy.AktifProjeAyarla(ctx, proje.ID))

	template := &GorevTemplate{
		ID:                  "with-rules",
		Name:                "With rules",
		Alias:               "with-rules",
		Active:              true,
		DefaultTitle:        "{{title}} [{{kind}}]",
		DescriptionTemplate: "{{title}}: {{notes}}",
		Fields: []TemplateAlan{
			{Name: "title", Type: "text", Required: true},
			{Name: "notes", Type: "text", Required: true},
			{Name: "kind", Type: "select", Default: "first", Options: []string{"first", "second"}},
			{Name: "day", Type: "date"},
		},
	}
	require.NoError(t, vy.TemplateOlustur(ctx, template))

	// The answer to every field given as it should be
	tam := map[string]string{"title": "T", "notes": "N", "kind": "second", "due_date": "2026-12-31", "priority": "yuksek"}
	eksikler := func(alanlar ...string) *TemplateValuesError {
		return &TemplateValuesError{
			Message:       "required fields missing: " + strings.Join(alanlar, ", "),
			MissingFields: alanlar,
		}
	}
	// The message of a date in another form names the date and the form
	tarihHatasi := func(deger string) error {
		_, err := time.Parse(constants.DateFormatISO, deger)
		return invalidInput(ctx, "error.invalidDateFormat", map[string]interface{}{"Error": err})
	}
	tests := []struct {
		name     string
		degerler map[string]string
		wantErr  error
		// What the task takes when the values follow the rules
		wantTitle   string
		wantOncelik string
		wantTarih   string
	}{
		{
			name:        "every field is given",
			degerler:    tam,
			wantTitle:   "T [second]",
			wantOncelik: constants.PriorityHigh,
			wantTarih:   "2026-12-31",
		},
		{
			name:        "a field which is not required takes its default",
			degerler:    map[string]string{"title": "T", "notes": "N"},
			wantTitle:   "T [first]",
			wantOncelik: constants.PriorityMedium,
		},
		{
			name:    "no values at all",
			wantErr: eksikler("title", "notes"),
		},
		{
			name:     "a required field which is blank",
			degerler: map[string]string{"title": "  ", "notes": "N"},
			wantErr:  eksikler("title"),
		},
		{
			name:     "a select value outside the options of its field",
			degerler: map[string]string{"title": "T", "notes": "N", "kind": "third"},
			wantErr:  &TemplateValuesError{Message: "invalid value for field 'kind': 'third'. Valid values: first, second"},
		},
		{
			name:     "a date field in another form",
			degerler: map[string]string{"title": "T", "notes": "N", "day": "tomorrow"},
			wantErr:  tarihHatasi("tomorrow"),
		},
		{
			name:     "a due date in another form",
			degerler: map[string]string{"title": "T", "notes": "N", "due_date": "31.12.2026"},
			wantErr:  tarihHatasi("31.12.2026"),
		},
		{
			name:     "a priority no task can have",
			degerler: map[string]string{"title": "T", "notes": "N", "priority": "urgent"},
			wantErr: &TemplateValuesError{
				Message: i18n.TWithLang("en", "error.invalidPriority", map[string]interface{}{"Priority": "urgent", "ValidPriorities": "dusuk, orta, yuksek"}),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gorevler, err := vy.GorevleriGetir(ctx, "", "", "")
			require.NoError(t, err)
			before := len(gorevler)

			kopya := maps.Clone(tt.degerler)
			task, err := vy.TemplatedenGorevOlustur(ctx, "with-rules", tt.degerler)

			if tt.wantErr != nil {
				require.EqualError(t, err, tt.wantErr.Error())
				assert.True(t, IsInvalidInput(err), "the mistake is the caller's")
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.wantTitle, task.Title)
				assert.Equal(t, tt.wantOncelik, task.Priority)
				if tt.wantTarih == "" {
					assert.Nil(t, task.DueDate)
				} else {
					require.NotNil(t, task.DueDate)
					assert.Equal(t, tt.wantTarih, task.DueDate.Format(constants.DateFormatISO))
				}
			}

			// Only a task which follows the rules is stored
			gorevler, err = vy.GorevleriGetir(ctx, "", "", "")
			require.NoError(t, err)
			eklenen := 0
			if tt.wantErr == nil {
				eklenen = 1
			}
			assert.Len(t, gorevler, before+eklenen)

			// The values the caller gave are its own: the defaults go into a copy
			assert.Equal(t, kopya, tt.degerler)
		})
	}
}

// TestTheValuesNamedForTheTaskGiveTheTaskItsOwnFields pins the convention of the
// names: a value named priority, due_date, tags or project_id gives the task its
// priority, due date, tags or project, whether or not the template has a field of
// that name. A date field of another name stays in the text of the task
func TestTheValuesNamedForTheTaskGiveTheTaskItsOwnFields(t *testing.T) {
	ctx := context.Background()
	vy := openFileVeriYonetici(t)
	proje, err := vy.ProjeOlustur(ctx, "Templates", "")
	require.NoError(t, err)
	other, err := vy.ProjeOlustur(ctx, "Other", "")
	require.NoError(t, err)
	require.NoError(t, vy.AktifProjeAyarla(ctx, proje.ID))

	template := &GorevTemplate{
		ID:                  "named-for-the-task",
		Name:                "Named for the task",
		Alias:               "named-for-the-task",
		Active:              true,
		DefaultTitle:        "{{title}}",
		DescriptionTemplate: "{{title}}\nDeadline: {{deadline}}\nDue: {{due_date}}",
		Fields: []TemplateAlan{
			{Name: "title", Type: "text", Required: true},
			{Name: "deadline", Type: "date", Required: true},
		},
	}
	require.NoError(t, vy.TemplateOlustur(ctx, template))

	// A date field of another name stays in the text of the task
	gorev, err := vy.TemplatedenGorevOlustur(ctx, template.ID, map[string]string{"title": "A", "deadline": "2026-12-31"})
	require.NoError(t, err)
	assert.Nil(t, gorev.DueDate, "the field deadline is not the due date of the task")
	assert.Equal(t, constants.PriorityMedium, gorev.Priority)
	assert.Equal(t, proje.ID, gorev.ProjeID, "without a project the task goes to the active project")
	assert.Empty(t, gorev.Tags)
	assert.Contains(t, gorev.Description, "Deadline: 2026-12-31")

	// The names of the task give the task its own, though the template has no field
	// of those names
	gorev, err = vy.TemplatedenGorevOlustur(ctx, template.ID, map[string]string{
		"title": "A", "deadline": "2026-12-31", "due_date": "2027-01-15", "priority": "yuksek",
		"tags": "one,two", "project_id": other.ID,
	})
	require.NoError(t, err)
	require.NotNil(t, gorev.DueDate)
	assert.Equal(t, "2027-01-15", gorev.DueDate.Format(constants.DateFormatISO))
	assert.Equal(t, constants.PriorityHigh, gorev.Priority)
	assert.Equal(t, other.ID, gorev.ProjeID)
	names := make([]string, 0, len(gorev.Tags))
	for _, etiket := range gorev.Tags {
		names = append(names, etiket.Name)
	}
	assert.ElementsMatch(t, []string{"one", "two"}, names)
}
