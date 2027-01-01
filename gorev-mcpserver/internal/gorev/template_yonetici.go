package gorev

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/i18n"
)

// sablonDili returns the language of a template: a template without a language is
// Turkish
func sablonDili(languageCode string) string {
	if languageCode == "" {
		return "tr"
	}
	return languageCode
}

// sablonKoleksiyonlari gives a template the empty list and the empty map that a template
// without fields or without sample values has, in place. A template holds `[]` and `{}`
// and answers the same, never null, whatever its columns hold.
func sablonKoleksiyonlari(template *GorevTemplate) {
	if template.Fields == nil {
		template.Fields = []TemplateAlan{}
	}
	if template.SampleValues == nil {
		template.SampleValues = map[string]string{}
	}
}

// templateDegerleri encodes the two JSON columns of a template and fills what a
// template leaves open with its defaults: its language is Turkish, a template without a
// base template is the base of its own group, and a template without fields or sample
// values has an empty list and an empty map. The template is changed in place, so the
// defaults are part of it afterwards.
func templateDegerleri(ctx context.Context, template *GorevTemplate) (alanlar, ornekDegerler string, err error) {
	sablonKoleksiyonlari(template)

	alanlarJSON, err := json.Marshal(template.Fields)
	if err != nil {
		return "", "", errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.fieldsJsonFailed", map[string]interface{}{"Error": err}))
	}

	ornekDegerlerJSON, err := json.Marshal(template.SampleValues)
	if err != nil {
		return "", "", errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.exampleValuesJsonFailed", map[string]interface{}{"Error": err}))
	}

	template.LanguageCode = sablonDili(template.LanguageCode)
	if template.BaseTemplateID == nil {
		template.BaseTemplateID = &template.ID
	}

	return string(alanlarJSON), string(ornekDegerlerJSON), nil
}

// TemplateOlustur stores a template under its ID; a template without one gets a new ID
func (vy *VeriYonetici) TemplateOlustur(ctx context.Context, template *GorevTemplate) error {
	if template.ID == "" {
		template.ID = uuid.New().String()
	}

	alanlar, ornekDegerler, err := templateDegerleri(ctx, template)
	if err != nil {
		return err
	}

	template.WorkspaceID = storedWorkspaceID(template.WorkspaceID)
	sorgu := `INSERT INTO gorev_templateleri
		(id, name, definition, alias, default_title, description_template, fields, sample_values, category, active, language_code, base_template_id, workspace_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err = vy.executor().Exec(sorgu, template.ID, template.Name, template.Definition, template.Alias,
		template.DefaultTitle, template.DescriptionTemplate,
		alanlar, ornekDegerler, template.Category, template.Active,
		template.LanguageCode, template.BaseTemplateID, template.WorkspaceID)

	if err != nil {
		return errors.New(i18n.TCreateFailed(i18n.FromContext(ctx), "template", err))
	}

	return nil
}

// TemplateGuncelle updates a template with the given one; its ID stays as it is
func (vy *VeriYonetici) TemplateGuncelle(ctx context.Context, template *GorevTemplate) error {
	alanlar, ornekDegerler, err := templateDegerleri(ctx, template)
	if err != nil {
		return err
	}

	sorgu := `UPDATE gorev_templateleri
		SET name = ?, definition = ?, alias = ?, default_title = ?, description_template = ?,
			fields = ?, sample_values = ?, category = ?, active = ?, language_code = ?, base_template_id = ?
		WHERE id = ?`

	_, err = vy.executor().Exec(sorgu, template.Name, template.Definition, template.Alias,
		template.DefaultTitle, template.DescriptionTemplate,
		alanlar, ornekDegerler, template.Category, template.Active,
		template.LanguageCode, template.BaseTemplateID, template.ID)

	if err != nil {
		return errors.New(i18n.TUpdateFailed(i18n.FromContext(ctx), "template", err))
	}

	return nil
}

// templateSorgusu lists every column of a template
const templateSorgusu = `SELECT id, name, definition, alias, default_title, description_template,
	fields, sample_values, category, active, language_code, base_template_id, workspace_id
	FROM gorev_templateleri`

// rowScanner is what a single row and the rows of a query have in common
type rowScanner interface {
	Scan(dest ...any) error
}

// templateOku reads the template of the row. A row that selects no template is
// reported with notFound; a row that cannot be read with the error of the read.
func templateOku(ctx context.Context, row rowScanner, notFound error) (*GorevTemplate, error) {
	template := &GorevTemplate{}
	var alanlarJSON, ornekDegerlerJSON string

	err := row.Scan(
		&template.ID, &template.Name, &template.Definition, &template.Alias,
		&template.DefaultTitle, &template.DescriptionTemplate,
		&alanlarJSON, &ornekDegerlerJSON, &template.Category, &template.Active,
		&template.LanguageCode, &template.BaseTemplateID, &template.WorkspaceID)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, notFound
	case err != nil:
		return nil, errors.New(i18n.TFetchFailed(i18n.FromContext(ctx), "template", err))
	}

	// Alanları parse et
	if err := json.Unmarshal([]byte(alanlarJSON), &template.Fields); err != nil {
		return nil, errors.New(i18n.TParseFailed(i18n.FromContext(ctx), "fields", err))
	}

	// Örnek değerleri parse et
	if err := json.Unmarshal([]byte(ornekDegerlerJSON), &template.SampleValues); err != nil {
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.exampleValuesParseFailed", map[string]interface{}{"Error": err}))
	}

	// A row that holds null is a template without them
	sablonKoleksiyonlari(template)

	return template, nil
}

// TemplateListele tüm active template'leri listeler (language-aware)
func (vy *VeriYonetici) TemplateListele(ctx context.Context, category string) ([]*GorevTemplate, error) {
	lang := i18n.FromContext(ctx)

	var sorgu string
	var args []interface{}

	if category != "" {
		sorgu = templateSorgusu + " WHERE active = 1 AND category = ? AND language_code = ? ORDER BY name"
		args = append(args, category, lang)
	} else {
		sorgu = templateSorgusu + " WHERE active = 1 AND language_code = ? ORDER BY category, name"
		args = append(args, lang)
	}

	rows, err := vy.executor().Query(sorgu, args...)
	if err != nil {
		return nil, errors.New(i18n.TListFailed(i18n.FromContext(ctx), "template", err))
	}
	defer releaseCursor(rows)

	var templates []*GorevTemplate
	for rows.Next() {
		template, err := templateOku(ctx, rows, sql.ErrNoRows)
		if err != nil {
			return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.templateReadFailed", map[string]interface{}{"Error": err}))
		}

		templates = append(templates, template)
	}
	if err := rows.Err(); err != nil {
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.templateReadFailed", map[string]interface{}{"Error": err}))
	}

	return templates, nil
}

// TemplateGetir belirli bir template'i getirir
func (vy *VeriYonetici) TemplateGetir(ctx context.Context, templateID string) (*GorevTemplate, error) {
	template, err := templateOku(ctx, vy.executor().QueryRow(templateSorgusu+" WHERE id = ?", templateID),
		&NotFoundError{Message: i18n.TWithLang(i18n.FromContext(ctx), "error.templateNotFoundId", map[string]interface{}{"Id": templateID})})
	if err != nil {
		return nil, err
	}

	return template, nil
}

// TemplateAliasVeDilIleGetir returns the template with the alias in the language,
// active or not: the database allows one such template. A template without a
// language is Turkish.
func (vy *VeriYonetici) TemplateAliasVeDilIleGetir(ctx context.Context, alias, languageCode string) (*GorevTemplate, error) {
	template, err := templateOku(ctx, vy.executor().QueryRow(templateSorgusu+" WHERE alias = ? AND language_code = ?", alias, sablonDili(languageCode)),
		&NotFoundError{Message: i18n.TWithLang(i18n.FromContext(ctx), "error.templateNotFoundAlias", map[string]interface{}{"Alias": alias})})
	if err != nil {
		return nil, err
	}

	return template, nil
}

// TemplateAliasIleGetir alias ile aktif template getirir (language-aware)
func (vy *VeriYonetici) TemplateAliasIleGetir(ctx context.Context, alias string) (*GorevTemplate, error) {
	template, err := vy.TemplateAliasVeDilIleGetir(ctx, alias, i18n.FromContext(ctx))
	if err != nil {
		return nil, err
	}
	if !template.Active {
		return nil, &NotFoundError{Message: i18n.TWithLang(i18n.FromContext(ctx), "error.templateNotFoundAlias", map[string]interface{}{"Alias": alias})}
	}

	return template, nil
}

// TemplateIDVeyaAliasIleGetir ID veya alias ile template getirir
func (vy *VeriYonetici) TemplateIDVeyaAliasIleGetir(ctx context.Context, idOrAlias string) (*GorevTemplate, error) {
	// Önce ID olarak dene
	template, err := vy.TemplateGetir(ctx, idOrAlias)
	if err == nil {
		return template, nil
	}

	// Sonra alias olarak dene
	return vy.TemplateAliasIleGetir(ctx, idOrAlias)
}

// YerTutuculariYerineKoy writes the values of the fields in place of their
// placeholders in a template, in one pass: a value that holds the placeholder of
// another field is written as it is, whatever order the fields come in
func YerTutuculariYerineKoy(sablon string, degerler map[string]string) string {
	return strings.NewReplacer(yerTutucuCiftleri(degerler)...).Replace(sablon)
}

// yerTutucuCiftleri lists, for strings.NewReplacer, the placeholder of every value of
// the fields followed by the value which goes in its place
func yerTutucuCiftleri(degerler map[string]string) []string {
	ciftler := make([]string, 0, 2*len(degerler))
	for name, value := range degerler {
		ciftler = append(ciftler, "{{"+name+"}}", value)
	}
	return ciftler
}

// sablonunDegerleri checks the values of the fields of a template and completes them, and
// answers a copy of the values. A field which is required has to be given and not blank,
// and the fields which are missing are reported together. A field of type select takes one
// of its options and a field of type date a date as YYYY-MM-DD. A field which is not
// required takes its default when it is left out, and an empty value when it has none:
// the placeholder of a field the caller left out leaves the text. The keys which are
// not fields of the template, such as project_id, stay as they are
func sablonunDegerleri(ctx context.Context, template *GorevTemplate, degerler map[string]string) (map[string]string, error) {
	lang := i18n.FromContext(ctx)
	degerler = maps.Clone(degerler)
	if degerler == nil {
		degerler = map[string]string{}
	}

	var eksikler []string
	for _, alan := range template.Fields {
		deger, verilmis := degerler[alan.Name]
		switch {
		case alan.Required:
			if !verilmis || strings.TrimSpace(deger) == "" {
				eksikler = append(eksikler, alan.Name)
			}
		case !verilmis:
			degerler[alan.Name] = alan.Default
		}
	}
	if len(eksikler) > 0 {
		return nil, &TemplateValuesError{
			Message:       i18n.TWithLang(lang, "error.requiredFieldsMissing", map[string]interface{}{"Fields": strings.Join(eksikler, ", ")}),
			MissingFields: eksikler,
		}
	}

	for _, alan := range template.Fields {
		deger := degerler[alan.Name]
		if alan.Type == "select" && len(alan.Options) > 0 && deger != "" && !slices.Contains(alan.Options, deger) {
			return nil, &TemplateValuesError{Message: i18n.TInvalidValue(lang, alan.Name, deger, alan.Options)}
		}
		if alan.Type == "date" {
			if _, err := tarihOku(ctx, deger); err != nil {
				return nil, err
			}
		}
	}

	return degerler, nil
}

// tarihOku parses a date as YYYY-MM-DD and reports the mistake of a caller that gives it
// in another form. An empty value is no date and no mistake: it answers nil
func tarihOku(ctx context.Context, deger string) (*time.Time, error) {
	if deger == "" {
		return nil, nil
	}
	tarih, err := time.Parse(constants.DateFormatISO, deger)
	if err != nil {
		return nil, invalidInput(ctx, "error.invalidDateFormat", map[string]interface{}{"Error": err})
	}
	return &tarih, nil
}

// TemplatedenGorevOlustur template kullanarak görev oluşturur
func (vy *VeriYonetici) TemplatedenGorevOlustur(ctx context.Context, templateID string, degerler map[string]string) (*Gorev, error) {
	// Template'i ID veya alias ile getir
	template, err := vy.TemplateIDVeyaAliasIleGetir(ctx, templateID)
	if err != nil {
		return nil, err
	}

	// The workspace the manager injected is the one the task is made in: a template
	// stored under another workspace is not there for it, and the built-in templates
	// stored under the default workspace work for every workspace
	if calismaAlani, ok := degerler["_workspace_id"]; ok && calismaAlani != "" &&
		template.WorkspaceID != "" && template.WorkspaceID != "default" && template.WorkspaceID != calismaAlani {
		return nil, &NotFoundError{Message: i18n.TEntityNotFoundByID(i18n.FromContext(ctx), "template", templateID)}
	}

	// The rules of the fields of a template hold here, whichever way a task is made from
	// it, through a tool of the MCP server or through a route of the REST API
	degerler, err = sablonunDegerleri(ctx, template, degerler)
	if err != nil {
		return nil, err
	}

	// The values go in place of the placeholders in one pass: a value which holds
	// the placeholder of another field is written as it is, whatever order the
	// fields come in
	baslik := YerTutuculariYerineKoy(template.DefaultTitle, degerler)
	aciklama := YerTutuculariYerineKoy(template.DescriptionTemplate, degerler)

	// A task takes one of the three priorities, and the middle one when none is given
	oncelik := constants.PriorityMedium
	if val, ok := degerler["priority"]; ok && val != "" {
		oncelik = val
	}
	if err := oncelikHatasi(ctx, oncelik); err != nil {
		return nil, err
	}

	// The due date of the task goes in the task, not in the text of the template
	sonTarih, err := tarihOku(ctx, degerler["due_date"])
	if err != nil {
		return nil, err
	}

	// Etiketleri ayır
	var etiketler []string
	if val, ok := degerler["tags"]; ok {
		etiketler = strings.Split(val, ",")
		for i := range etiketler {
			etiketler[i] = strings.TrimSpace(etiketler[i])
		}
	}

	// Get workspace_id if injected by IsYonetici
	workspaceID := ""
	if val, ok := degerler["_workspace_id"]; ok {
		workspaceID = val
		delete(degerler, "_workspace_id") // Clean up internal key
	}

	// Görev oluştur
	gorev := &Gorev{
		Title:       baslik,
		Description: aciklama,
		Priority:    oncelik,
		Status:      constants.TaskStatusPending,
		WorkspaceID: workspaceID,
	}

	// ProjeID'yi ayarla
	if val, ok := degerler["project_id"]; ok && val != "" {
		gorev.ProjeID = val
	} else {
		// Aktif projeyi kullan
		aktifProjeID, err := vy.AktifProjeGetir(ctx)
		if err != nil {
			return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.activeProjectFetchFailed", map[string]interface{}{"Error": err}))
		}
		if aktifProjeID == "" {
			return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.noActiveProjectSet"))
		}
		gorev.ProjeID = aktifProjeID
	}

	// ID ve tarihler ayarla
	gorev.ID = uuid.New().String()
	gorev.CreatedAt = time.Now()
	gorev.UpdatedAt = time.Now()
	gorev.DueDate = sonTarih

	// Görevi kaydet
	err = vy.GorevKaydet(ctx, gorev)
	if err != nil {
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.taskSaveFromTemplateFailed", map[string]interface{}{"Error": err}))
	}

	// Etiketleri ayarla
	if len(etiketler) > 0 {
		etiketNesneleri, err := vy.EtiketleriGetirVeyaOlustur(ctx, etiketler)
		if err != nil {
			return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.tagsCreateFromTemplateFailed", map[string]interface{}{"Error": err}))
		}

		err = vy.GorevEtiketleriniAyarla(ctx, gorev.ID, etiketNesneleri)
		if err != nil {
			return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.taskTagsSetFromTemplateFailed", map[string]interface{}{"Error": err}))
		}

		gorev.Tags = etiketNesneleri
	}

	return gorev, nil
}

// varsayilanSablonuOlustur stores a default template when the workspace has no
// template with its alias in its language, active or not: the database allows one.
func (vy *VeriYonetici) varsayilanSablonuOlustur(ctx context.Context, template *GorevTemplate) error {
	_, err := vy.TemplateAliasVeDilIleGetir(ctx, template.Alias, template.LanguageCode)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		if err := vy.TemplateOlustur(ctx, template); err != nil {
			return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.defaultTemplateCreateFailed", map[string]interface{}{"Template": template.Name, "Error": err}))
		}
	case err != nil:
		return err
	}

	return nil
}

// VarsayilanTemplateleriOlustur varsayılan template'leri TR/EN çifti olarak oluşturur
func (vy *VeriYonetici) VarsayilanTemplateleriOlustur(ctx context.Context) error {
	// Define all template groups with base IDs
	templateGroups := []struct {
		BaseTemplateID string
		TR             *GorevTemplate
		EN             *GorevTemplate
	}{
		// Bug Report Template
		{
			BaseTemplateID: "bug-report",
			TR: &GorevTemplate{
				Name:         "Bug Raporu",
				Definition:   "Yazılım hatası bildirimi için detaylı template",
				Alias:        "bug",
				DefaultTitle: "🐛 [{{module}}] {{title}}",
				DescriptionTemplate: `## 🐛 Hata Açıklaması
{{description}}

## 📍 Nerede Oluşuyor?
**Modül/Bileşen:** {{module}}
**Ortam:** {{environment}}

## 🔄 Tekrar Üretme Adımları
{{steps}}

## ✅ Beklenen Davranış
{{expected}}

## ❌ Mevcut Davranış
{{actual}}

## 📸 Ekran Görüntüleri/Loglar
{{attachments}}

## 🔧 Olası Çözüm
{{solution}}

## 📊 Öncelik: {{priority}}
## 🏷️ Tags: {{tags}}`,
				Fields: []TemplateAlan{
					{Name: "title", Type: "text", Required: true},
					{Name: "description", Type: "text", Required: true},
					{Name: "module", Type: "text", Required: true},
					{Name: "environment", Type: "select", Required: true, Options: constants.ValidEnvironments},
					{Name: "steps", Type: "text", Required: true},
					{Name: "expected", Type: "text", Required: true},
					{Name: "actual", Type: "text", Required: true},
					{Name: "attachments", Type: "text", Required: false},
					{Name: "solution", Type: "text", Required: false},
					{Name: "priority", Type: "select", Required: true, Default: constants.PriorityMedium, Options: constants.GetValidPriorities()},
					{Name: "tags", Type: "text", Required: false, Default: "bug"},
				},
				Category: "Teknik",
				Active:   true,
			},
			EN: &GorevTemplate{
				Name:         "Bug Report",
				Definition:   "Detailed template for software bug reporting",
				Alias:        "bug",
				DefaultTitle: "🐛 [{{module}}] {{title}}",
				DescriptionTemplate: `## 🐛 Bug Description
{{description}}

## 📍 Where Does It Occur?
**Module/Component:** {{module}}
**Environment:** {{environment}}

## 🔄 Reproduction Steps
{{steps}}

## ✅ Expected Behavior
{{expected}}

## ❌ Actual Behavior
{{actual}}

## 📸 Screenshots/Logs
{{attachments}}

## 🔧 Possible Solution
{{solution}}

## 📊 Priority: {{priority}}
## 🏷️ Tags: {{tags}}`,
				Fields: []TemplateAlan{
					{Name: "title", Type: "text", Required: true},
					{Name: "description", Type: "text", Required: true},
					{Name: "module", Type: "text", Required: true},
					{Name: "environment", Type: "select", Required: true, Options: constants.ValidEnvironments},
					{Name: "steps", Type: "text", Required: true},
					{Name: "expected", Type: "text", Required: true},
					{Name: "actual", Type: "text", Required: true},
					{Name: "attachments", Type: "text", Required: false},
					{Name: "solution", Type: "text", Required: false},
					{Name: "priority", Type: "select", Required: true, Default: constants.PriorityMedium, Options: constants.GetValidPriorities()},
					{Name: "tags", Type: "text", Required: false, Default: "bug"},
				},
				Category: "Technical",
				Active:   true,
			},
		},
		// Feature Request Template
		{
			BaseTemplateID: "feature-request",
			TR: &GorevTemplate{
				Name:         "Özellik İsteği",
				Definition:   "Yeni özellik veya geliştirme isteği için template",
				Alias:        "feature",
				DefaultTitle: "✨ {{title}}",
				DescriptionTemplate: `## ✨ Özellik Açıklaması
{{description}}

## 🎯 Amaç ve Faydalar
{{purpose}}

## 👥 Hedef Kullanıcılar
{{users}}

## 📋 Kabul Kriterleri
{{criteria}}

## 🎨 UI/UX Düşünceleri
{{ui_ux}}

## 🔗 İlgili Özellikler/Modüller
{{related}}

## 📊 Tahmini Efor
{{effort}}

## 🏷️ Tags: {{tags}}`,
				Fields: []TemplateAlan{
					{Name: "title", Type: "text", Required: true},
					{Name: "description", Type: "text", Required: true},
					{Name: "purpose", Type: "text", Required: true},
					{Name: "users", Type: "text", Required: true},
					{Name: "criteria", Type: "text", Required: true},
					{Name: "ui_ux", Type: "text", Required: false},
					{Name: "related", Type: "text", Required: false},
					{Name: "effort", Type: "select", Required: false, Options: constants.ValidEffortLevels},
					{Name: "due_date", Type: "date", Required: false},
					{Name: "priority", Type: "select", Required: true, Default: constants.PriorityMedium, Options: constants.GetValidPriorities()},
					{Name: "tags", Type: "text", Required: false, Default: "özellik"},
				},
				Category: "Özellik",
				Active:   true,
			},
			EN: &GorevTemplate{
				Name:         "Feature Request",
				Definition:   "Template for new feature or enhancement requests",
				Alias:        "feature",
				DefaultTitle: "✨ {{title}}",
				DescriptionTemplate: `## ✨ Feature Description
{{description}}

## 🎯 Purpose and Benefits
{{purpose}}

## 👥 Target Users
{{users}}

## 📋 Acceptance Criteria
{{criteria}}

## 🎨 UI/UX Thoughts
{{ui_ux}}

## 🔗 Related Features/Modules
{{related}}

## 📊 Estimated Effort
{{effort}}

## 🏷️ Tags: {{tags}}`,
				Fields: []TemplateAlan{
					{Name: "title", Type: "text", Required: true},
					{Name: "description", Type: "text", Required: true},
					{Name: "purpose", Type: "text", Required: true},
					{Name: "users", Type: "text", Required: true},
					{Name: "criteria", Type: "text", Required: true},
					{Name: "ui_ux", Type: "text", Required: false},
					{Name: "related", Type: "text", Required: false},
					{Name: "effort", Type: "select", Required: false, Options: constants.ValidEffortLevels},
					{Name: "due_date", Type: "date", Required: false},
					{Name: "priority", Type: "select", Required: true, Default: constants.PriorityMedium, Options: constants.GetValidPriorities()},
					{Name: "tags", Type: "text", Required: false, Default: "feature"},
				},
				Category: "Feature",
				Active:   true,
			},
		},
		// Technical Debt Template (old version, Turkish only, no English translation needed for legacy)
		{
			BaseTemplateID: "technical-debt",
			TR: &GorevTemplate{
				Name:         "Teknik Borç",
				Definition:   "Refaktöring veya teknik iyileştirme için template",
				Alias:        "debt",
				DefaultTitle: "🔧 [{{alan}}] {{title}}",
				DescriptionTemplate: `## 🔧 Teknik Borç Açıklaması
{{description}}

## 📍 Etkilenen Alan
**Alan/Modül:** {{alan}}
**Dosyalar:** {{dosyalar}}

## ❓ Neden Gerekli?
{{neden}}

## 📊 Mevcut Durum Analizi
{{analiz}}

## 🎯 Önerilen Çözüm
{{cozum}}

## ⚠️ Riskler
{{riskler}}

## 📈 Beklenen İyileştirmeler
{{iyilestirmeler}}

## ⏱️ Tahmini Süre: {{sure}}
## 🏷️ Tags: {{tags}}`,
				Fields: []TemplateAlan{
					{Name: "title", Type: "text", Required: true},
					{Name: "description", Type: "text", Required: true},
					{Name: "alan", Type: "text", Required: true},
					{Name: "dosyalar", Type: "text", Required: false},
					{Name: "neden", Type: "text", Required: true},
					{Name: "analiz", Type: "text", Required: true},
					{Name: "cozum", Type: "text", Required: true},
					{Name: "riskler", Type: "text", Required: false},
					{Name: "iyilestirmeler", Type: "text", Required: true},
					{Name: "sure", Type: "select", Required: false, Options: []string{"1 gün", "2-3 gün", "1 hafta", "2+ hafta"}},
					{Name: "priority", Type: "select", Required: true, Default: constants.PriorityMedium, Options: constants.GetValidPriorities()},
					{Name: "tags", Type: "text", Required: false, Default: "teknik-borç,refaktöring"},
				},
				Category: "Teknik",
				Active:   true,
			},
			EN: &GorevTemplate{
				Name:         "Technical Debt",
				Definition:   "Template for refactoring or technical improvements",
				Alias:        "debt",
				DefaultTitle: "🔧 [{{alan}}] {{title}}",
				DescriptionTemplate: `## 🔧 Technical Debt Description
{{description}}

## 📍 Affected Area
**Area/Module:** {{alan}}
**Files:** {{dosyalar}}

## ❓ Why Is It Needed?
{{neden}}

## 📊 Current State Analysis
{{analiz}}

## 🎯 Proposed Solution
{{cozum}}

## ⚠️ Risks
{{riskler}}

## 📈 Expected Improvements
{{iyilestirmeler}}

## ⏱️ Estimated Time: {{sure}}
## 🏷️ Tags: {{tags}}`,
				Fields: []TemplateAlan{
					{Name: "title", Type: "text", Required: true},
					{Name: "description", Type: "text", Required: true},
					{Name: "alan", Type: "text", Required: true},
					{Name: "dosyalar", Type: "text", Required: false},
					{Name: "neden", Type: "text", Required: true},
					{Name: "analiz", Type: "text", Required: true},
					{Name: "cozum", Type: "text", Required: true},
					{Name: "riskler", Type: "text", Required: false},
					{Name: "iyilestirmeler", Type: "text", Required: true},
					{Name: "sure", Type: "select", Required: false, Options: []string{"1 day", "2-3 days", "1 week", "2+ weeks"}},
					{Name: "priority", Type: "select", Required: true, Default: constants.PriorityMedium, Options: constants.GetValidPriorities()},
					{Name: "tags", Type: "text", Required: false, Default: "tech-debt,refactoring"},
				},
				Category: "Technical",
				Active:   true,
			},
		},
		// Research Template
		{
			BaseTemplateID: "research-task",
			TR: &GorevTemplate{
				Name:         "Araştırma Görevi",
				Definition:   "Teknoloji veya çözüm araştırması için template",
				Alias:        "research",
				DefaultTitle: "🔍 {{topic}} Araştırması",
				DescriptionTemplate: `## 🔍 Araştırma Konusu
{{topic}}

## 🎯 Araştırma Amacı
{{purpose}}

## ❓ Cevaplanması Gereken Sorular
{{questions}}

## 📚 Araştırılacak Kaynaklar
{{sources}}

## 🔄 Alternatifler
{{alternatives}}

## ⚖️ Değerlendirme Kriterleri
{{criteria}}

## 📅 Bitiş Tarihi: {{due_date}}
## 🏷️ Tags: {{tags}}`,
				Fields: []TemplateAlan{
					{Name: "topic", Type: "text", Required: true},
					{Name: "purpose", Type: "text", Required: true},
					{Name: "questions", Type: "text", Required: true},
					{Name: "sources", Type: "text", Required: false},
					{Name: "alternatives", Type: "text", Required: false},
					{Name: "criteria", Type: "text", Required: true},
					{Name: "due_date", Type: "date", Required: false},
					{Name: "priority", Type: "select", Required: true, Default: constants.PriorityMedium, Options: constants.GetValidPriorities()},
					{Name: "tags", Type: "text", Required: false, Default: "araştırma"},
				},
				Category: "Araştırma",
				Active:   true,
			},
			EN: &GorevTemplate{
				Name:         "Research Task",
				Definition:   "Template for technology or solution research",
				Alias:        "research",
				DefaultTitle: "🔍 {{topic}} Research",
				DescriptionTemplate: `## 🔍 Research Topic
{{topic}}

## 🎯 Research Purpose
{{purpose}}

## ❓ Questions to Answer
{{questions}}

## 📚 Sources to Research
{{sources}}

## 🔄 Alternatives
{{alternatives}}

## ⚖️ Evaluation Criteria
{{criteria}}

## 📅 Due Date: {{due_date}}
## 🏷️ Tags: {{tags}}`,
				Fields: []TemplateAlan{
					{Name: "topic", Type: "text", Required: true},
					{Name: "purpose", Type: "text", Required: true},
					{Name: "questions", Type: "text", Required: true},
					{Name: "sources", Type: "text", Required: false},
					{Name: "alternatives", Type: "text", Required: false},
					{Name: "criteria", Type: "text", Required: true},
					{Name: "due_date", Type: "date", Required: false},
					{Name: "priority", Type: "select", Required: true, Default: constants.PriorityMedium, Options: constants.GetValidPriorities()},
					{Name: "tags", Type: "text", Required: false, Default: "research"},
				},
				Category: "Research",
				Active:   true,
			},
		},
		// Bug Report v2 Template (Enhanced)
		{
			BaseTemplateID: "bug-report-v2",
			TR: &GorevTemplate{
				Name:         "Bug Raporu v2",
				Definition:   "Gelişmiş bug raporu - detaylı adımlar ve environment bilgisi",
				Alias:        "bug2",
				DefaultTitle: "🐛 [{{severity}}] {{modul}}: {{title}}",
				DescriptionTemplate: `## 🐛 Hata Özeti
{{description}}

## 🔄 Tekrar Üretme Adımları
{{steps_to_reproduce}}

## ✅ Beklenen Davranış
{{expected_behavior}}

## ❌ Gerçekleşen Davranış
{{actual_behavior}}

## 💻 Ortam Bilgileri
- **İşletim Sistemi:** {{os_version}}
- **Tarayıcı/Client:** {{client_info}}
- **Server Version:** {{server_version}}
- **Database:** {{db_info}}

## 🚨 Hata Derecesi
**Severity:** {{severity}}
**Etkilenen Kullanıcı Sayısı:** {{affected_users}}

## 📸 Ekler
{{attachments}}

## 🔧 Geçici Çözüm
{{workaround}}`,
				Fields: []TemplateAlan{
					{Name: "title", Type: "text", Required: true},
					{Name: "description", Type: "text", Required: true},
					{Name: "modul", Type: "text", Required: true},
					{Name: "steps_to_reproduce", Type: "text", Required: true},
					{Name: "expected_behavior", Type: "text", Required: true},
					{Name: "actual_behavior", Type: "text", Required: true},
					{Name: "os_version", Type: "text", Required: true},
					{Name: "client_info", Type: "text", Required: true},
					{Name: "server_version", Type: "text", Required: true},
					{Name: "db_info", Type: "text", Required: false},
					{Name: "severity", Type: "select", Required: true, Options: []string{"critical", "high", "medium", "low"}},
					{Name: "affected_users", Type: "text", Required: true},
					{Name: "attachments", Type: "text", Required: false},
					{Name: "workaround", Type: "text", Required: false},
					{Name: "priority", Type: "select", Required: true, Default: constants.PriorityHigh, Options: constants.GetValidPriorities()},
					{Name: "tags", Type: "text", Required: false, Default: "bug,production"},
				},
				Category: "Bug",
				Active:   true,
			},
			EN: &GorevTemplate{
				Name:         "Bug Report v2",
				Definition:   "Enhanced bug report - detailed steps and environment info",
				Alias:        "bug2",
				DefaultTitle: "🐛 [{{severity}}] {{modul}}: {{title}}",
				DescriptionTemplate: `## 🐛 Bug Summary
{{description}}

## 🔄 Steps to Reproduce
{{steps_to_reproduce}}

## ✅ Expected Behavior
{{expected_behavior}}

## ❌ Actual Behavior
{{actual_behavior}}

## 💻 Environment Info
- **Operating System:** {{os_version}}
- **Browser/Client:** {{client_info}}
- **Server Version:** {{server_version}}
- **Database:** {{db_info}}

## 🚨 Bug Severity
**Severity:** {{severity}}
**Affected Users:** {{affected_users}}

## 📸 Attachments
{{attachments}}

## 🔧 Workaround
{{workaround}}`,
				Fields: []TemplateAlan{
					{Name: "title", Type: "text", Required: true},
					{Name: "description", Type: "text", Required: true},
					{Name: "modul", Type: "text", Required: true},
					{Name: "steps_to_reproduce", Type: "text", Required: true},
					{Name: "expected_behavior", Type: "text", Required: true},
					{Name: "actual_behavior", Type: "text", Required: true},
					{Name: "os_version", Type: "text", Required: true},
					{Name: "client_info", Type: "text", Required: true},
					{Name: "server_version", Type: "text", Required: true},
					{Name: "db_info", Type: "text", Required: false},
					{Name: "severity", Type: "select", Required: true, Options: []string{"critical", "high", "medium", "low"}},
					{Name: "affected_users", Type: "text", Required: true},
					{Name: "attachments", Type: "text", Required: false},
					{Name: "workaround", Type: "text", Required: false},
					{Name: "priority", Type: "select", Required: true, Default: constants.PriorityHigh, Options: constants.GetValidPriorities()},
					{Name: "tags", Type: "text", Required: false, Default: "bug,production"},
				},
				Category: "Bug",
				Active:   true,
			},
		},
		// Spike Research Template
		{
			BaseTemplateID: "spike-research",
			TR: &GorevTemplate{
				Name:         "Spike Araştırma",
				Definition:   "Time-boxed teknik araştırma ve proof-of-concept çalışmaları",
				Alias:        "spike",
				DefaultTitle: "🔬 [SPIKE] {{research_question}}",
				DescriptionTemplate: `## 🔬 Araştırma Sorusu
{{research_question}}

## 🎯 Başarı Kriterleri
{{success_criteria}}

## ⏰ Time Box
**Maksimum Süre:** {{time_box}}
**Karar Tarihi:** {{decision_deadline}}

## 🔍 Araştırma Planı
{{research_plan}}

## 📊 Beklenen Çıktılar
{{expected_outputs}}

## ⚡ Riskler ve Varsayımlar
{{risks_assumptions}}

## 🏷️ Tags: {{tags}}`,
				Fields: []TemplateAlan{
					{Name: "research_question", Type: "text", Required: true},
					{Name: "success_criteria", Type: "text", Required: true},
					{Name: "time_box", Type: "select", Required: true, Options: []string{"4 saat", "1 gün", "2 gün", "3 gün", "1 hafta"}},
					{Name: "decision_deadline", Type: "date", Required: true},
					{Name: "research_plan", Type: "text", Required: true},
					{Name: "expected_outputs", Type: "text", Required: true},
					{Name: "risks_assumptions", Type: "text", Required: false},
					{Name: "priority", Type: "select", Required: true, Default: constants.PriorityHigh, Options: constants.GetValidPriorities()},
					{Name: "tags", Type: "text", Required: false, Default: "spike,research,poc"},
				},
				Category: "Araştırma",
				Active:   true,
			},
			EN: &GorevTemplate{
				Name:         "Spike Research",
				Definition:   "Time-boxed technical research and proof-of-concept work",
				Alias:        "spike",
				DefaultTitle: "🔬 [SPIKE] {{research_question}}",
				DescriptionTemplate: `## 🔬 Research Question
{{research_question}}

## 🎯 Success Criteria
{{success_criteria}}

## ⏰ Time Box
**Maximum Duration:** {{time_box}}
**Decision Deadline:** {{decision_deadline}}

## 🔍 Research Plan
{{research_plan}}

## 📊 Expected Outputs
{{expected_outputs}}

## ⚡ Risks and Assumptions
{{risks_assumptions}}

## 🏷️ Tags: {{tags}}`,
				Fields: []TemplateAlan{
					{Name: "research_question", Type: "text", Required: true},
					{Name: "success_criteria", Type: "text", Required: true},
					{Name: "time_box", Type: "select", Required: true, Options: []string{"4 hours", "1 day", "2 days", "3 days", "1 week"}},
					{Name: "decision_deadline", Type: "date", Required: true},
					{Name: "research_plan", Type: "text", Required: true},
					{Name: "expected_outputs", Type: "text", Required: true},
					{Name: "risks_assumptions", Type: "text", Required: false},
					{Name: "priority", Type: "select", Required: true, Default: constants.PriorityHigh, Options: constants.GetValidPriorities()},
					{Name: "tags", Type: "text", Required: false, Default: "spike,research,poc"},
				},
				Category: "Research",
				Active:   true,
			},
		},
		// Performance Issue Template
		{
			BaseTemplateID: "performance-issue",
			TR: &GorevTemplate{
				Name:         "Performans Sorunu",
				Definition:   "Performans problemleri ve optimizasyon görevleri",
				Alias:        "performance",
				DefaultTitle: "⚡ [PERF] {{metric_affected}}: {{title}}",
				DescriptionTemplate: `## ⚡ Performans Sorunu
{{description}}

## 📊 Etkilenen Metrik
**Metrik:** {{metric_affected}}
**Mevcut Değer:** {{current_value}}
**Hedef Değer:** {{target_value}}
**Kabul Edilebilir Değer:** {{acceptable_value}}

## 📏 Ölçüm Yöntemi
{{measurement_method}}

## 👥 Kullanıcı Etkisi
{{user_impact}}

## 🔍 Kök Neden Analizi
{{root_cause}}

## 💡 Önerilen Çözümler
{{proposed_solutions}}

## ⚠️ Trade-offs
{{tradeoffs}}

## 🏷️ Tags: {{tags}}`,
				Fields: []TemplateAlan{
					{Name: "title", Type: "text", Required: true},
					{Name: "description", Type: "text", Required: true},
					{Name: "metric_affected", Type: "select", Required: true, Options: []string{"response_time", "throughput", "cpu_usage", "memory_usage", "database_query", "page_load", "api_latency"}},
					{Name: "current_value", Type: "text", Required: true},
					{Name: "target_value", Type: "text", Required: true},
					{Name: "acceptable_value", Type: "text", Required: false},
					{Name: "measurement_method", Type: "text", Required: true},
					{Name: "user_impact", Type: "text", Required: true},
					{Name: "root_cause", Type: "text", Required: false},
					{Name: "proposed_solutions", Type: "text", Required: true},
					{Name: "tradeoffs", Type: "text", Required: false},
					{Name: "priority", Type: "select", Required: true, Default: constants.PriorityHigh, Options: constants.GetValidPriorities()},
					{Name: "tags", Type: "text", Required: false, Default: "performance,optimization"},
				},
				Category: "Teknik",
				Active:   true,
			},
			EN: &GorevTemplate{
				Name:         "Performance Issue",
				Definition:   "Performance problems and optimization tasks",
				Alias:        "performance",
				DefaultTitle: "⚡ [PERF] {{metric_affected}}: {{title}}",
				DescriptionTemplate: `## ⚡ Performance Issue
{{description}}

## 📊 Affected Metric
**Metric:** {{metric_affected}}
**Current Value:** {{current_value}}
**Target Value:** {{target_value}}
**Acceptable Value:** {{acceptable_value}}

## 📏 Measurement Method
{{measurement_method}}

## 👥 User Impact
{{user_impact}}

## 🔍 Root Cause Analysis
{{root_cause}}

## 💡 Proposed Solutions
{{proposed_solutions}}

## ⚠️ Trade-offs
{{tradeoffs}}

## 🏷️ Tags: {{tags}}`,
				Fields: []TemplateAlan{
					{Name: "title", Type: "text", Required: true},
					{Name: "description", Type: "text", Required: true},
					{Name: "metric_affected", Type: "select", Required: true, Options: []string{"response_time", "throughput", "cpu_usage", "memory_usage", "database_query", "page_load", "api_latency"}},
					{Name: "current_value", Type: "text", Required: true},
					{Name: "target_value", Type: "text", Required: true},
					{Name: "acceptable_value", Type: "text", Required: false},
					{Name: "measurement_method", Type: "text", Required: true},
					{Name: "user_impact", Type: "text", Required: true},
					{Name: "root_cause", Type: "text", Required: false},
					{Name: "proposed_solutions", Type: "text", Required: true},
					{Name: "tradeoffs", Type: "text", Required: false},
					{Name: "priority", Type: "select", Required: true, Default: constants.PriorityHigh, Options: constants.GetValidPriorities()},
					{Name: "tags", Type: "text", Required: false, Default: "performance,optimization"},
				},
				Category: "Technical",
				Active:   true,
			},
		},
		// Security Fix Template
		{
			BaseTemplateID: "security-fix",
			TR: &GorevTemplate{
				Name:         "Güvenlik Düzeltmesi",
				Definition:   "Güvenlik açıkları ve düzeltmeleri için özel template",
				Alias:        "security",
				DefaultTitle: "🔒 [SEC-{{severity}}] {{vulnerability_type}}: {{title}}",
				DescriptionTemplate: `## 🔒 Güvenlik Açığı
{{description}}

## 🎯 Açık Tipi
**Category:** {{vulnerability_type}}
**CVSS Score:** {{cvss_score}}
**Severity:** {{severity}}

## 🔍 Etkilenen Bileşenler
{{affected_components}}

## 💥 Potansiyel Etki
{{potential_impact}}

## 🛡️ Azaltma Adımları
{{mitigation_steps}}

## ✅ Test Gereksinimleri
{{testing_requirements}}

## 📋 Güvenlik Kontrol Listesi
- [ ] Güvenlik testi yapıldı
- [ ] Penetrasyon testi gerekli mi?
- [ ] Security review tamamlandı
- [ ] Dokümantasyon güncellendi

## 🚨 Disclosure Timeline
{{disclosure_timeline}}

## 🏷️ Tags: {{tags}}`,
				Fields: []TemplateAlan{
					{Name: "title", Type: "text", Required: true},
					{Name: "description", Type: "text", Required: true},
					{Name: "vulnerability_type", Type: "select", Required: true, Options: []string{"SQL Injection", "XSS", "CSRF", "Authentication", "Authorization", "Data Exposure", "Misconfiguration", "Dependency", "Other"}},
					{Name: "cvss_score", Type: "text", Required: false},
					{Name: "severity", Type: "select", Required: true, Options: []string{"critical", "high", "medium", "low"}},
					{Name: "affected_components", Type: "text", Required: true},
					{Name: "potential_impact", Type: "text", Required: true},
					{Name: "mitigation_steps", Type: "text", Required: true},
					{Name: "testing_requirements", Type: "text", Required: true},
					{Name: "disclosure_timeline", Type: "text", Required: false},
					{Name: "priority", Type: "select", Required: true, Default: constants.PriorityHigh, Options: []string{constants.PriorityHigh}},
					{Name: "tags", Type: "text", Required: false, Default: "security,vulnerability"},
				},
				Category: "Güvenlik",
				Active:   true,
			},
			EN: &GorevTemplate{
				Name:         "Security Fix",
				Definition:   "Special template for security vulnerabilities and fixes",
				Alias:        "security",
				DefaultTitle: "🔒 [SEC-{{severity}}] {{vulnerability_type}}: {{title}}",
				DescriptionTemplate: `## 🔒 Security Vulnerability
{{description}}

## 🎯 Vulnerability Type
**Category:** {{vulnerability_type}}
**CVSS Score:** {{cvss_score}}
**Severity:** {{severity}}

## 🔍 Affected Components
{{affected_components}}

## 💥 Potential Impact
{{potential_impact}}

## 🛡️ Mitigation Steps
{{mitigation_steps}}

## ✅ Testing Requirements
{{testing_requirements}}

## 📋 Security Checklist
- [ ] Security testing completed
- [ ] Penetration testing required?
- [ ] Security review completed
- [ ] Documentation updated

## 🚨 Disclosure Timeline
{{disclosure_timeline}}

## 🏷️ Tags: {{tags}}`,
				Fields: []TemplateAlan{
					{Name: "title", Type: "text", Required: true},
					{Name: "description", Type: "text", Required: true},
					{Name: "vulnerability_type", Type: "select", Required: true, Options: []string{"SQL Injection", "XSS", "CSRF", "Authentication", "Authorization", "Data Exposure", "Misconfiguration", "Dependency", "Other"}},
					{Name: "cvss_score", Type: "text", Required: false},
					{Name: "severity", Type: "select", Required: true, Options: []string{"critical", "high", "medium", "low"}},
					{Name: "affected_components", Type: "text", Required: true},
					{Name: "potential_impact", Type: "text", Required: true},
					{Name: "mitigation_steps", Type: "text", Required: true},
					{Name: "testing_requirements", Type: "text", Required: true},
					{Name: "disclosure_timeline", Type: "text", Required: false},
					{Name: "priority", Type: "select", Required: true, Default: constants.PriorityHigh, Options: []string{constants.PriorityHigh}},
					{Name: "tags", Type: "text", Required: false, Default: "security,vulnerability"},
				},
				Category: "Security",
				Active:   true,
			},
		},
		// Refactoring Template
		{
			BaseTemplateID: "refactoring",
			TR: &GorevTemplate{
				Name:         "Yeniden Düzenleme",
				Definition:   "Kod kalitesi ve mimari iyileştirmeler",
				Alias:        "refactor",
				DefaultTitle: "♻️ [REFACTOR] {{code_smell}}: {{title}}",
				DescriptionTemplate: `## ♻️ Refactoring Özeti
{{description}}

## 🦨 Code Smell Tipi
{{code_smell_type}}

## 📁 Etkilenen Dosyalar
{{affected_files}}

## 🎯 Refactoring Stratejisi
{{refactoring_strategy}}

## ✅ Başarı Kriterleri
- [ ] Tüm testler geçiyor
- [ ] Kod coverage düşmedi
- [ ] Performance etkilenmedi
- [ ] API uyumluluğu korundu

## ⚠️ Risk Değerlendirmesi
**Risk Seviyesi:** {{risk_level}}
**Etki Alanı:** {{impact_scope}}

## 🔄 Rollback Planı
{{rollback_plan}}

## 📊 Metrikler
- **Mevcut Cyclomatic Complexity:** {{current_complexity}}
- **Hedef Complexity:** {{target_complexity}}
- **Mevcut Code Coverage:** {{current_coverage}}

## 🏷️ Tags: {{tags}}`,
				Fields: []TemplateAlan{
					{Name: "title", Type: "text", Required: true},
					{Name: "description", Type: "text", Required: true},
					{Name: "code_smell", Type: "select", Required: true, Options: []string{"Long Method", "Large Class", "Duplicate Code", "Dead Code", "Complex Conditionals", "Feature Envy", "Data Clumps", "Primitive Obsession", "Switch Statements", "Parallel Inheritance", "Lazy Class", "Speculative Generality", "Message Chains", "Middle Man", "Other"}},
					{Name: "code_smell_type", Type: "text", Required: true},
					{Name: "affected_files", Type: "text", Required: true},
					{Name: "refactoring_strategy", Type: "text", Required: true},
					{Name: "risk_level", Type: "select", Required: true, Options: []string{"low", "medium", "high"}},
					{Name: "impact_scope", Type: "text", Required: true},
					{Name: "rollback_plan", Type: "text", Required: true},
					{Name: "current_complexity", Type: "text", Required: false},
					{Name: "target_complexity", Type: "text", Required: false},
					{Name: "current_coverage", Type: "text", Required: false},
					{Name: "priority", Type: "select", Required: true, Default: constants.PriorityMedium, Options: constants.GetValidPriorities()},
					{Name: "tags", Type: "text", Required: false, Default: "refactoring,code-quality"},
				},
				Category: "Teknik",
				Active:   true,
			},
			EN: &GorevTemplate{
				Name:         "Refactoring",
				Definition:   "Code quality and architectural improvements",
				Alias:        "refactor",
				DefaultTitle: "♻️ [REFACTOR] {{code_smell}}: {{title}}",
				DescriptionTemplate: `## ♻️ Refactoring Summary
{{description}}

## 🦨 Code Smell Type
{{code_smell_type}}

## 📁 Affected Files
{{affected_files}}

## 🎯 Refactoring Strategy
{{refactoring_strategy}}

## ✅ Success Criteria
- [ ] All tests passing
- [ ] Code coverage not decreased
- [ ] Performance not affected
- [ ] API compatibility maintained

## ⚠️ Risk Assessment
**Risk Level:** {{risk_level}}
**Impact Scope:** {{impact_scope}}

## 🔄 Rollback Plan
{{rollback_plan}}

## 📊 Metrics
- **Current Cyclomatic Complexity:** {{current_complexity}}
- **Target Complexity:** {{target_complexity}}
- **Current Code Coverage:** {{current_coverage}}

## 🏷️ Tags: {{tags}}`,
				Fields: []TemplateAlan{
					{Name: "title", Type: "text", Required: true},
					{Name: "description", Type: "text", Required: true},
					{Name: "code_smell", Type: "select", Required: true, Options: []string{"Long Method", "Large Class", "Duplicate Code", "Dead Code", "Complex Conditionals", "Feature Envy", "Data Clumps", "Primitive Obsession", "Switch Statements", "Parallel Inheritance", "Lazy Class", "Speculative Generality", "Message Chains", "Middle Man", "Other"}},
					{Name: "code_smell_type", Type: "text", Required: true},
					{Name: "affected_files", Type: "text", Required: true},
					{Name: "refactoring_strategy", Type: "text", Required: true},
					{Name: "risk_level", Type: "select", Required: true, Options: []string{"low", "medium", "high"}},
					{Name: "impact_scope", Type: "text", Required: true},
					{Name: "rollback_plan", Type: "text", Required: true},
					{Name: "current_complexity", Type: "text", Required: false},
					{Name: "target_complexity", Type: "text", Required: false},
					{Name: "current_coverage", Type: "text", Required: false},
					{Name: "priority", Type: "select", Required: true, Default: constants.PriorityMedium, Options: constants.GetValidPriorities()},
					{Name: "tags", Type: "text", Required: false, Default: "refactoring,code-quality"},
				},
				Category: "Technical",
				Active:   true,
			},
		},
	}

	// Create templates for each language, when the workspace has none with the alias
	for _, group := range templateGroups {
		group.TR.BaseTemplateID = &group.BaseTemplateID
		group.TR.LanguageCode = "tr"
		if err := vy.varsayilanSablonuOlustur(i18n.WithLanguage(ctx, "tr"), group.TR); err != nil {
			return err
		}

		if group.EN != nil {
			group.EN.BaseTemplateID = &group.BaseTemplateID
			group.EN.LanguageCode = "en"
			if err := vy.varsayilanSablonuOlustur(i18n.WithLanguage(ctx, "en"), group.EN); err != nil {
				return err
			}
		}
	}

	return nil
}
