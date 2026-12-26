# DRY Pattern Library: The i18n Helpers

**Version**: v0.18.1
**Last Updated**: December 26, 2026
**Purpose**: Reference guide to the i18n helpers which build the messages of a request in its language

---

## Executive Summary

This document is the reference for the **existing** i18n helpers in Gorev. A message built for a request goes
through these helpers (or through `i18n.TWithLang(i18n.FromContext(ctx), "key", data)`, in an MCP handler `lang`);
`i18n.T("key", data)` is for a message outside a request (command line, start-up, tool descriptions). Every helper
takes the language first and resolves its key from the locale files:

- `internal/i18n/helpers.go`
- `internal/i18n/locales/tr.json` and `internal/i18n/locales/tr_flat.json` (Turkish, nested and flat)
- `internal/i18n/locales/en.json` and `internal/i18n/locales/en_flat.json` (English, nested and flat)

**Rule**: A new key goes into all four files in `internal/i18n/locales/` (Turkish and English, nested and flat).

---

## Table of Contents

1. [Quick Reference](#quick-reference)
2. [Core Helper Functions](#core-helper-functions)
3. [Migration Patterns](#migration-patterns)
4. [Entity Type Mapping](#entity-type-mapping)
5. [Real-World Examples](#real-world-examples)
6. [Common Mistakes to Avoid](#common-mistakes-to-avoid)

---

## Quick Reference

### Most Common Migrations

| Hardcoded Pattern | Helper Function | Usage |
|-------------------|----------------|-------|
| `"{{param}} gerekli"` | `TRequiredParam()` | `i18n.TRequiredParam(lang, "id")` |
| `"{{entity}} bulunamadı"` | `TEntityNotFound()` | `i18n.TEntityNotFound(lang, "task", err)` |
| `"{{entity}} oluşturulamadı"` | `TCreateFailed()` | `i18n.TCreateFailed(lang, "task", err)` |
| `"{{entity}} güncellenemedi"` | `TUpdateFailed()` | `i18n.TUpdateFailed(lang, "task", err)` |
| `"✓ {{entity}} oluşturuldu"` | `TCreated()` | `i18n.TCreated(lang, "task", title, id)` |
| `"geçersiz durum: {{status}}"` | `TInvalidStatus()` | `i18n.TInvalidStatus(lang, status, validStatuses)` |

### Import Statement

```go
import "github.com/msenol/gorev/internal/i18n"
```

Every helper takes `lang string` as its first parameter. An MCP handler passes `lang` (`h.extractLanguage()` in
`internal/mcp/handlers.go`); other code passes `i18n.FromContext(ctx)`.

---

## Core Helper Functions

### 1. Validation Helpers

#### `TRequiredParam(lang string, param string) string`

**Translation Key**: `common.validation.required`
**Turkish**: `"{{.Param}} parametresi gerekli"`
**English**: `"{{.Param}} parameter is required"`

```go
// BEFORE
return mcp.NewToolResultError("id parametresi gerekli")

// AFTER
return mcp.NewToolResultError(i18n.TRequiredParam(lang, "id"))
```

#### `TRequiredArray(lang string, param string) string`

**Translation Key**: `common.validation.required_array`
**Turkish**: `"{{.Param}} parametresi gerekli ve dizi olmalı"`

```go
// BEFORE
return mcp.NewToolResultError("ids gerekli ve dizi olmalı")

// AFTER
return mcp.NewToolResultError(i18n.TRequiredArray(lang, "ids"))
```

#### `TRequiredObject(lang string, param string) string`

**Translation Key**: `common.validation.required_object`
**Turkish**: `"{{.Param}} parametresi gerekli ve obje tipinde olmalı"`

```go
// BEFORE
return mcp.NewToolResultError("data gerekli ve obje tipinde olmalı")

// AFTER
return mcp.NewToolResultError(i18n.TRequiredObject(lang, "data"))
```

#### `TEntityNotFound(lang string, entity string, err error) string`

**Translation Key**: `common.validation.not_found`
**Turkish**: `"{{.Entity}} bulunamadı: {{.Error}}"`

```go
// BEFORE
return mcp.NewToolResultError("görev bulunamadı: " + err.Error())

// AFTER
return mcp.NewToolResultError(i18n.TEntityNotFound(lang, "task", err))
```

#### `TEntityNotFoundByID(lang string, entity, id string) string`

**Translation Key**: `common.validation.not_found_id`
**Turkish**: `"{{.Entity}} bulunamadı: {{.Id}}"`

```go
// BEFORE
return mcp.NewToolResultError(fmt.Sprintf("proje bulunamadı (ID: %s)", id))

// AFTER
return mcp.NewToolResultError(i18n.TEntityNotFoundByID(lang, "project", id))
```

#### `TInvalidValue(lang string, param, value string, validValues []string) string`

**Translation Keys**: `common.validation.invalid_value`, `common.validation.valid_values`
**Turkish**: `"{{.Param}} için geçersiz değer: '{{.Value}}'. Geçerli değerler: {{.Values}}"`

```go
// BEFORE
return mcp.NewToolResultError(fmt.Sprintf(
    "status için geçersiz değer: '%s'. Geçerli değerler: beklemede, devam_ediyor, tamamlandi, iptal",
    status))

// AFTER
return mcp.NewToolResultError(i18n.TInvalidValue(lang, "status", status, validStatuses))
```

#### `TInvalidStatus(lang string, status string, validStatuses []string) string`

**Translation Key**: `common.validation.invalid_status`

```go
// BEFORE
return mcp.NewToolResultError("geçersiz durum: " + status)

// AFTER
return mcp.NewToolResultError(i18n.TInvalidStatus(lang, status, constants.GetValidTaskStatuses()))
```

#### `TInvalidPriority(lang string, priority string) string`

**Translation Key**: `common.validation.invalid_priority`

```go
// BEFORE
return mcp.NewToolResultError("geçersiz öncelik: " + priority)

// AFTER
return mcp.NewToolResultError(i18n.TInvalidPriority(lang, priority))
```

#### `TInvalidDate(lang string, dateValue string) string`

**Translation Key**: `common.validation.invalid_date`

```go
// BEFORE
return mcp.NewToolResultError("geçersiz tarih formatı: " + date)

// AFTER
return mcp.NewToolResultError(i18n.TInvalidDate(lang, date))
```

### 2. Operation Failure Helpers

#### `TOperationFailed(lang string, operation, entity string, err error) string`

**Generic helper** - builds `common.operations.<operation>_failed` for an operation without a specific helper.
The edit handler uses it with operation `"edit"` through `islemHatasi(lang, "edit", "task", err)`
(`internal/mcp/handlers.go`).

#### `TCreateFailed(lang string, entity string, err error) string`

**Translation Key**: `common.operations.create_failed`

```go
// BEFORE
return mcp.NewToolResultError("görev oluşturulamadı: " + err.Error())

// AFTER
return mcp.NewToolResultError(i18n.TCreateFailed(lang, "task", err))
```

#### `TUpdateFailed(lang string, entity string, err error) string`

**Translation Key**: `common.operations.update_failed`

```go
// BEFORE
return mcp.NewToolResultError("proje güncellenemedi: " + err.Error())

// AFTER
return mcp.NewToolResultError(i18n.TUpdateFailed(lang, "project", err))
```

#### `TDeleteFailed(lang string, entity string, err error) string`

**Translation Key**: `common.operations.delete_failed`

```go
// BEFORE
return mcp.NewToolResultError("görev silinemedi: " + err.Error())

// AFTER
return mcp.NewToolResultError(i18n.TDeleteFailed(lang, "task", err))
```

#### `TFetchFailed(lang string, entity string, err error) string`

**Translation Key**: `common.operations.fetch_failed`

```go
// BEFORE
return mcp.NewToolResultError("görevler getirilemedi: " + err.Error())

// AFTER
return mcp.NewToolResultError(i18n.TFetchFailed(lang, "task", err))
```

#### `TSaveFailed(lang string, entity string, err error) string`

**Translation Key**: `common.operations.save_failed`

```go
// BEFORE
return mcp.NewToolResultError("proje kaydedilemedi: " + err.Error())

// AFTER
return mcp.NewToolResultError(i18n.TSaveFailed(lang, "project", err))
```

#### `TAddFailed(lang string, entity string, err error) string`

**Translation Key**: `common.operations.add_failed`

```go
// BEFORE
return mcp.NewToolResultError("bağımlılık eklenemedi: " + err.Error())

// AFTER
return mcp.NewToolResultError(i18n.TAddFailed(lang, "dependency", err))
```

#### `TRemoveFailed(lang string, entity string, err error) string`

**Translation Key**: `common.operations.remove_failed`

```go
// BEFORE
return mcp.NewToolResultError("aktif proje kaldırılamadı: " + err.Error())

// AFTER
return mcp.NewToolResultError(i18n.TRemoveFailed(lang, "active_project", err))
```

#### `TListFailed(lang string, entity string, err error) string`

**Translation Key**: `common.operations.list_failed`

```go
// BEFORE
return mcp.NewToolResultError("projeler listelenirken hata: " + err.Error())

// AFTER
return mcp.NewToolResultError(i18n.TListFailed(lang, "project", err))
```

#### `TQueryFailed(lang string, entity string, err error) string`

**Translation Key**: `common.operations.query_failed`

```go
// BEFORE
return mcp.NewToolResultError("NLP sorgusu başarısız: " + err.Error())

// AFTER
return mcp.NewToolResultError(i18n.TQueryFailed(lang, "nlp_query", err))
```

#### `TParseFailed(lang string, entity string, err error) string`

**Translation Key**: `common.operations.parse_failed`

```go
// BEFORE
return mcp.NewToolResultError("JSON parse hatası: " + err.Error())

// AFTER
return mcp.NewToolResultError(i18n.TParseFailed(lang, "fields", err))
```

### 3. Success Message Helpers

#### `TCreated(lang string, entity, title, id string) string`

**Translation Key**: `common.success.created`
**Turkish**: `"✓ {{.Entity}} oluşturuldu: {{.Title}} (ID: {{.Id}})"`

```go
// BEFORE
return mcp.NewToolResultText(fmt.Sprintf("✓ Görev oluşturuldu: %s (ID: %s)", title, id))

// AFTER
return mcp.NewToolResultText(i18n.TCreated(lang, "task", title, id))
```

#### `TUpdated(lang string, entity, details string) string`

**Translation Key**: `common.success.updated`

```go
// BEFORE
return mcp.NewToolResultText("✓ Görev güncellendi: " + details)

// AFTER
return mcp.NewToolResultText(i18n.TUpdated(lang, "task", details))
```

#### `TDeleted(lang string, entity, title, id string) string`

**Translation Key**: `common.success.deleted`

```go
// BEFORE
return mcp.NewToolResultText(fmt.Sprintf("✓ Görev silindi: %s (ID: %s)", title, id))

// AFTER
return mcp.NewToolResultText(i18n.TDeleted(lang, "task", title, id))
```

#### `TSet(lang string, entity, details string) string`

**Translation Key**: `common.success.set`

```go
// BEFORE
return mcp.NewToolResultText("✓ Aktif görev ayarlandı: " + taskID)

// AFTER
return mcp.NewToolResultText(i18n.TSet(lang, "active_task", taskID))
```

#### `TRemoved(lang string, entity string) string`

**Translation Key**: `common.success.removed`

```go
// BEFORE
return mcp.NewToolResultText("✓ Aktif proje kaldırıldı")

// AFTER
return mcp.NewToolResultText(i18n.TRemoved(lang, "active_project"))
```

#### `TAdded(lang string, entity, details string) string`

**Translation Key**: `common.success.added`

```go
// BEFORE
return mcp.NewToolResultText("✓ Bağımlılık eklendi: " + targetTitle)

// AFTER
return mcp.NewToolResultText(i18n.TAdded(lang, "dependency", targetTitle))
```

#### `TEdited(lang string, entity, title string) string`

**Translation Key**: `common.success.edited`

```go
// BEFORE
return mcp.NewToolResultText("✓ Görev düzenlendi: " + title)

// AFTER
return mcp.NewToolResultText(i18n.TEdited(lang, "task", title))
```

### 4. Status/Priority Translation Helpers

#### `TStatus(lang string, status string) string`

**Translation Keys**: `common.status.pending`, `common.status.in_progress`,
`common.status.completed`, `common.status.cancelled`

```go
// BEFORE
var statusText string
switch status {
case "beklemede": statusText = "Beklemede"
case "devam_ediyor": statusText = "Devam Ediyor"
case "tamamlandi": statusText = "Tamamlandı"
case "iptal": statusText = "İptal"
}

// AFTER
statusText := i18n.TStatus(lang, status)
```

#### `TPriority(lang string, priority string) string`

**Translation Keys**: `common.priority.low`, `common.priority.medium`, `common.priority.high`

```go
// BEFORE
var priorityText string
switch priority {
case "dusuk": priorityText = "Düşük"
case "orta": priorityText = "Orta"
case "yuksek": priorityText = "Yüksek"
}

// AFTER
priorityText := i18n.TPriority(lang, priority)
```

### 5. Markdown Formatting Helpers

#### `TLabel(lang string, labelKey string) string`

**Translation Key**: `common.labels.{{labelKey}}`

```go
// BEFORE
updates = append(updates, "Durum: "+status)

// AFTER
updates = append(updates, i18n.TLabel(lang, "durum")+": "+status)
```

#### `TMarkdownLabel(lang string, labelKey string, value interface{}) string`

Returns: `"**Label:** value"`

```go
// BEFORE
fmt.Sprintf("**Durum:** %s", status)

// AFTER
i18n.TMarkdownLabel(lang, "durum", status)
```

#### `TMarkdownHeader(lang string, level int, labelKey string) string`

Returns: `"## Label"` (level controls number of #)

```go
// BEFORE
"### Sistem Yapılandırması"

// AFTER
i18n.TMarkdownHeader(lang, 3, "file_watch_config")
```

#### `TCount(lang string, labelKey string, count int) string`

Returns: `"**Label:** count"`

```go
// BEFORE
fmt.Sprintf("**Toplam:** %d", count)

// AFTER
i18n.TCount(lang, "toplam", count)
```

---

## Migration Patterns

### Pattern 1: Simple Parameter Validation

**Before**:

```go
if id == "" {
    return mcp.NewToolResultError("id parametresi gerekli")
}
```

**After**:

```go
if id == "" {
    return mcp.NewToolResultError(i18n.TRequiredParam(lang, "id"))
}
```

### Pattern 2: Entity Not Found with Error Context

**Before**:

```go
gorev, err := gorevStore.GetByID(gorevID)
if err != nil {
    return mcp.NewToolResultError("görev bulunamadı: " + err.Error())
}
```

**After**:

```go
gorev, err := gorevStore.GetByID(gorevID)
if err != nil {
    return mcp.NewToolResultError(i18n.TEntityNotFound(lang, "task", err))
}
```

### Pattern 3: CRUD Operation Failures

**Before**:

```go
if err := gorevStore.Create(yeniGorev); err != nil {
    return mcp.NewToolResultError("görev oluşturulamadı: " + err.Error())
}
```

**After**:

```go
if err := gorevStore.Create(yeniGorev); err != nil {
    return mcp.NewToolResultError(i18n.TCreateFailed(lang, "task", err))
}
```

### Pattern 4: Success Messages

**Before**:

```go
return mcp.NewToolResultText(fmt.Sprintf("✓ Görev oluşturuldu: %s (ID: %s)",
    yeniGorev.Title, yeniGorev.ID))
```

**After**:

```go
return mcp.NewToolResultText(i18n.TCreated(lang, "task", yeniGorev.Title, yeniGorev.ID))
```

### Pattern 5: Invalid Value with Valid Options

**Before**:

```go
validStatuses := constants.GetValidTaskStatuses()
if !slices.Contains(validStatuses, status) {
    return mcp.NewToolResultError(fmt.Sprintf(
        "status için geçersiz değer: '%s'. Geçerli değerler: %s",
        status, strings.Join(validStatuses, ", ")))
}
```

**After**:

```go
validStatuses := constants.GetValidTaskStatuses()
if !slices.Contains(validStatuses, status) {
    return mcp.NewToolResultError(i18n.TInvalidValue(lang, "status", status, validStatuses))
}
```

### Pattern 6: Complex Validation (Multiple Required Params)

**Before**:

```go
if status == "" && priority == "" {
    return mcp.NewToolResultError("status veya priority parametresi gerekli")
}
```

**After** (Option 1 - the key `common.validation.one_of_required` exists in all four locale files):

```go
if status == "" && priority == "" {
    return mcp.NewToolResultError(i18n.TWithLang(lang, "common.validation.one_of_required",
        map[string]interface{}{"Params": "status, priority"}))
}
```

**After** (Option 2 - when both parameters are required, one message each):

```go
if status == "" {
    return mcp.NewToolResultError(i18n.TRequiredParam(lang, "status"))
}
if priority == "" {
    return mcp.NewToolResultError(i18n.TRequiredParam(lang, "priority"))
}
```

### Pattern 7: Markdown Output with Labels

**Before**:

```go
output := "## 📋 Genel Bilgiler\n\n"
output += fmt.Sprintf("**Başlık:** %s\n", gorev.Title)
output += fmt.Sprintf("**Durum:** %s\n", gorev.Status)
output += fmt.Sprintf("**Öncelik:** %s\n", gorev.Priority)
```

**After**:

```go
output := i18n.TWithLang(lang, "headers.generalInfo") + "\n\n"
output += i18n.TMarkdownLabel(lang, "baslik", gorev.Title) + "\n"
output += i18n.TMarkdownLabel(lang, "durum", i18n.TStatus(lang, gorev.Status)) + "\n"
output += i18n.TMarkdownLabel(lang, "oncelik", i18n.TPriority(lang, gorev.Priority)) + "\n"
```

---

## Entity Type Mapping

When using helper functions, pass these entity identifiers (they map to `common.entities.*` keys):

| English Entity | Helper Parameter | TR Translation | EN Translation |
|----------------|------------------|----------------|----------------|
| Task | `"task"` | `görev` | `task` |
| Project | `"project"` | `proje` | `project` |
| Template | `"template"` | `template` | `template` |
| Dependency | `"dependency"` | `bağımlılık` | `dependency` |
| Tag | `"tag"` | `etiket` | `tag` |
| Active Project | `"active_project"` | `aktif proje` | `active project` |
| Subtask | `"subtask"` | `alt görev` | `subtask` |
| AI Context | `"ai_context"` | `AI context` | `AI context` |
| Filter Profile | `"filter_profile"` | `filtre profili` | `filter profile` |
| NLP Query | `"nlp_query"` | `doğal dil sorgusu` | `natural language query` |

**Usage Example**:

```go
// For task operations
i18n.TCreateFailed(lang, "task", err)           // "görev oluşturulamadı: ..."
i18n.TEntityNotFound(lang, "project", err)      // "proje bulunamadı: ..."
i18n.TUpdateFailed(lang, "template", err)       // "template güncellenemedi: ..."
```

---

## Real-World Examples

### Example 1: handlers.go - Remove Active Project

**BEFORE**:

```go
func (h *Handlers) AktifProjeKaldir(params map[string]interface{}) (*mcp.CallToolResult, error) {
    lang := h.extractLanguage()
    ctx := i18n.WithLanguage(context.Background(), lang)

    if err := h.isYonetici.AktifProjeKaldir(ctx); err != nil {
        return mcp.NewToolResultError("aktif proje kaldırılamadı: " + err.Error()), nil
    }

    return mcp.NewToolResultText("✓ Aktif proje kaldırıldı"), nil
}
```

**AFTER**:

```go
func (h *Handlers) AktifProjeKaldir(params map[string]interface{}) (*mcp.CallToolResult, error) {
    lang := h.extractLanguage()
    ctx := i18n.WithLanguage(context.Background(), lang)

    if err := h.isYonetici.AktifProjeKaldir(ctx); err != nil {
        return mcp.NewToolResultError(i18n.TRemoveFailed(lang, "active_project", err)), nil
    }

    return mcp.NewToolResultText(i18n.TRemoved(lang, "active_project")), nil
}
```

**Changes**: 2 strings use `TRemoveFailed(lang, ...)` and `TRemoved(lang, ...)` (matches `handlers.go`)

---

### Example 2: handlers.go - Bulk Update Validation

**BEFORE**:

```go
func (h *Handlers) GorevBulk(params map[string]interface{}) (*mcp.CallToolResult, error) {
    lang := h.extractLanguage()

    // ... argument parsing ...
    idsRaw, ok := params["ids"]
    if !ok {
        return mcp.NewToolResultError("ids gerekli ve dizi olmalı"), nil
    }

    data, hasData := params["data"].(map[string]interface{})
    if !hasData || len(data) == 0 {
        return mcp.NewToolResultError("data gerekli ve obje tipinde olmalı"), nil
    }

    // ... rest of logic ...
}
```

**AFTER**:

```go
func (h *Handlers) GorevBulk(params map[string]interface{}) (*mcp.CallToolResult, error) {
    lang := h.extractLanguage()
    operation, result := h.toolAction(params, "operation", constants.ValidBulkOperationActions)
    if result != nil {
        return result, nil
    }

    idsRaw, ok := params["ids"]
    if !ok {
        return mcp.NewToolResultError(i18n.TRequiredArray(lang, "ids")), nil
    }

    data, hasData := params["data"].(map[string]interface{})
    if operation == "update" && (!hasData || len(data) == 0) {
        return mcp.NewToolResultError(i18n.TRequiredObject(lang, "data")), nil
    }

    // ... rest of logic ...
}
```

**Changes**: 2 strings use `TRequiredArray(lang, ...)` and `TRequiredObject(lang, ...)` (`GorevBulk` in `handlers.go`)

---

### Example 3: handlers.go - Edit Task Complex Validation

**BEFORE**:

```go
func (h *Handlers) GorevDuzenle(params map[string]interface{}) (*mcp.CallToolResult, error) {
    lang := h.extractLanguage()
    ctx := i18n.WithLanguage(context.Background(), lang)

    // ... argument parsing ...
    if !baslikVar && !aciklamaVar && !oncelikVar && !projeVar && !sonTarihVar {
        return mcp.NewToolResultError(
            "en az bir alan belirtilmeli: title, description, priority, project_id, due_date"), nil
    }

    // ... update logic ...
    if err != nil {
        return mcp.NewToolResultError("görev düzenlenemedi: " + err.Error()), nil
    }

    return mcp.NewToolResultText("✓ Görev düzenlendi: " + gorev.Title), nil
}
```

**AFTER**:

```go
func (h *Handlers) GorevDuzenle(params map[string]interface{}) (*mcp.CallToolResult, error) {
    lang := h.extractLanguage()
    ctx := i18n.WithLanguage(context.Background(), lang)

    // ... argument parsing ...
    if !baslikVar && !aciklamaVar && !oncelikVar && !projeVar && !sonTarihVar {
        return mcp.NewToolResultError(i18n.TWithLang(lang, "common.validation.at_least_one_field",
            map[string]interface{}{
                "Fields": "title, description, priority, project_id, due_date",
            })), nil
    }

    // ... update logic ...
    if err != nil {
        return islemHatasi(lang, "edit", "task", err), nil
    }

    return mcp.NewToolResultText(i18n.TEdited(lang, "task", gorev.Title)), nil
}
```

**Changes**: 3 strings use `TWithLang(lang, ...)`, `islemHatasi` (`TOperationFailed` with operation `"edit"`) and
`TEdited(lang, ...)`

---

### Example 4: Complex Markdown Output

**BEFORE** (typical summary output):

```go
func formatTaskSummary(gorev *gorev.Gorev, lang string) string {
    output := "## 📋 Genel Bilgiler\n\n"
    output += fmt.Sprintf("**ID:** %s\n", gorev.ID)
    output += fmt.Sprintf("**Başlık:** %s\n", gorev.Title)
    output += fmt.Sprintf("**Durum:** %s\n", gorev.Status)
    output += fmt.Sprintf("**Öncelik:** %s\n", gorev.Priority)

    if gorev.Description != "" {
        output += fmt.Sprintf("**Açıklama:** %s\n", gorev.Description)
    }

    if gorev.DueDate != nil {
        output += fmt.Sprintf("**Son Tarih:** %s\n", gorev.DueDate.Format("2006-01-02"))
    }

    if len(gorev.Tags) > 0 {
        etiketler := make([]string, len(gorev.Tags))
        for i, e := range gorev.Tags {
            etiketler[i] = e.Name
        }
        output += fmt.Sprintf("**Etiketler:** %s\n", strings.Join(etiketler, ", "))
    }

    return output
}
```

**AFTER**:

```go
func formatTaskSummary(gorev *gorev.Gorev, lang string) string {
    output := i18n.TWithLang(lang, "headers.generalInfo") + "\n\n"
    output += i18n.TMarkdownLabel(lang, "id_field", gorev.ID) + "\n"
    output += i18n.TMarkdownLabel(lang, "baslik", gorev.Title) + "\n"
    output += i18n.TMarkdownLabel(lang, "durum", i18n.TStatus(lang, gorev.Status)) + "\n"
    output += i18n.TMarkdownLabel(lang, "oncelik", i18n.TPriority(lang, gorev.Priority)) + "\n"

    if gorev.Description != "" {
        output += i18n.TMarkdownLabel(lang, "aciklama", gorev.Description) + "\n"
    }

    if gorev.DueDate != nil {
        output += i18n.TMarkdownLabel(lang, "son_tarih", gorev.DueDate.Format("2006-01-02")) + "\n"
    }

    if len(gorev.Tags) > 0 {
        etiketler := make([]string, len(gorev.Tags))
        for i, e := range gorev.Tags {
            etiketler[i] = e.Name
        }
        output += i18n.TMarkdownLabel(lang, "etiketler", strings.Join(etiketler, ", ")) + "\n"
    }

    return output
}
```

**Changes**: 8 strings use markdown helpers + `TStatus(lang, ...)`/`TPriority(lang, ...)`

---

## Common Mistakes to Avoid

### ❌ Mistake 1: Creating New Translation Keys Instead of Using Helpers

**DON'T DO THIS**:

```go
// Creating new specific keys for every variation
return mcp.NewToolResultError(i18n.T("errors.task_not_found", nil))
return mcp.NewToolResultError(i18n.T("errors.project_not_found", nil))
return mcp.NewToolResultError(i18n.T("errors.template_not_found", nil))
```

**DO THIS INSTEAD**:

```go
// Use the generic helper with entity parameter
return mcp.NewToolResultError(i18n.TEntityNotFound(lang, "task", err))
return mcp.NewToolResultError(i18n.TEntityNotFound(lang, "project", err))
return mcp.NewToolResultError(i18n.TEntityNotFound(lang, "template", err))
```

**Why**: DRY principle - one translation key serves all entities via parameter injection.

---

### ❌ Mistake 2: Ignoring Error Context

**DON'T DO THIS**:

```go
if err != nil {
    return mcp.NewToolResultError(i18n.T("errors.generic_failure", nil))
}
```

**DO THIS INSTEAD**:

```go
if err != nil {
    return mcp.NewToolResultError(i18n.TCreateFailed(lang, "task", err))
}
```

**Why**: Error context is essential for debugging - helpers include `{{.Error}}` in translations.

---

### ❌ Mistake 3: Hardcoding Entity Names

**DON'T DO THIS**:

```go
return mcp.NewToolResultError(i18n.TEntityNotFound(lang, "Görev", err)) // Hardcoded Turkish
```

**DO THIS INSTEAD**:

```go
return mcp.NewToolResultError(i18n.TEntityNotFound(lang, "task", err)) // Key identifier
```

**Why**: The helper resolves `"task"` through `common.entities.task` to `"görev"` (TR) or `"task"` (EN).

---

### ❌ Mistake 4: Mixing Direct T() Calls with Helpers

**DON'T DO THIS** (inconsistent):

```go
if id == "" {
    return mcp.NewToolResultError(i18n.T("common.validation.required",
        map[string]interface{}{"Param": "id"}))
}
```

**DO THIS INSTEAD** (consistent):

```go
if id == "" {
    return mcp.NewToolResultError(i18n.TRequiredParam(lang, "id"))
}
```

**Why**: Helpers provide consistent usage patterns and reduce boilerplate.

---

### ❌ Mistake 5: Not Using Status/Priority Helpers in Output

**DON'T DO THIS**:

```go
output += fmt.Sprintf("**Durum:** %s\n", gorev.Status) // "beklemede" (raw value)
```

**DO THIS INSTEAD**:

```go
output += i18n.TMarkdownLabel(lang, "durum", i18n.TStatus(lang, gorev.Status)) // "Beklemede"
```

**Why**: Status/priority values are stored as constants but should display localized.

---

### ❌ Mistake 6: Duplicating Label Strings

**DON'T DO THIS**:

```go
output += "**Başlık:** " + gorev.Title + "\n"
output += "**Açıklama:** " + gorev.Description + "\n"
output += "**Durum:** " + gorev.Status + "\n"
```

**DO THIS INSTEAD**:

```go
output += i18n.TMarkdownLabel(lang, "baslik", gorev.Title) + "\n"
output += i18n.TMarkdownLabel(lang, "aciklama", gorev.Description) + "\n"
output += i18n.TMarkdownLabel(lang, "durum", i18n.TStatus(lang, gorev.Status)) + "\n"
```

**Why**: Labels are defined once in `common.labels.*` and reused everywhere.

---

### ❌ Mistake 7: Creating Single-Use Translation Keys

**DON'T ADD THIS to the locale files**:

```json
{
  "tools": {
    "gorev_olustur": {
      "task_created_successfully": "✓ Görev başarıyla oluşturuldu: {{.Title}}"
    },
    "proje_olustur": {
      "project_created_successfully": "✓ Proje başarıyla oluşturuldu: {{.Name}}"
    }
  }
}
```

**USE EXISTING KEY INSTEAD**:

```json
{
  "common": {
    "success": {
      "created": "✓ {{.Entity}} oluşturuldu: {{.Title}} (ID: {{.Id}})"
    }
  }
}
```

**Why**: One `common.success.created` key serves all entity types - pure DRY.

---

## Validation Checklist

Before committing changes to request messages, verify:

- [ ] **No new translation keys added** unless absolutely necessary (99% should use existing `common.*`)
- [ ] **All helpers imported**: `import "github.com/msenol/gorev/internal/i18n"`
- [ ] **Language passed**: every helper takes `lang` first; `i18n.TWithLang(i18n.FromContext(ctx), ...)` for a
      request message, `i18n.T(...)` only outside a request
- [ ] **Entity identifiers correct**: `"task"`, `"project"`, not `"Görev"`, `"Proje"`
- [ ] **Error context preserved**: `TOperationFailed(lang, ...)` calls include the operation, the entity and `err`
- [ ] **Status/Priority localized**: Use `TStatus(lang, ...)`/`TPriority(lang, ...)` in output, not raw values
- [ ] **Markdown labels consistent**: Use `TMarkdownLabel(lang, ...)`, not hardcoded `"**Label:**"`
- [ ] **No duplicated patterns**: Check if existing helper covers the case
- [ ] **New keys in all four locale files**: Turkish and English, nested and flat
- [ ] **Tests updated**: Integration tests should verify translated output

---

## Additional Resources

- **Translation Files**:
  - `internal/i18n/locales/tr.json` and `internal/i18n/locales/tr_flat.json` (Turkish, nested and flat)
  - `internal/i18n/locales/en.json` and `internal/i18n/locales/en_flat.json` (English, nested and flat)

- **Helper Functions**:
  - `internal/i18n/helpers.go` (all DRY helpers)
  - `internal/i18n/manager.go` (base `T()` and `TWithLang()` functions)

- **Entity Constants**:
  - `internal/constants/constants.go` (status/priority constants)

- **Task Document**:
  - `docs/tasks/I18N_TRANSLATION_REFACTORING.md` (the original migration plan)

---

## Quick Migration Workflow

1. **Identify the message** in code
2. **Check this document** for the matching helper
3. **Use the helper** with the language first (`lang` in an MCP handler, `i18n.FromContext(ctx)` elsewhere)
4. **Only if there is no helper**: use `i18n.TWithLang(lang, "key", data)` for a request message and add the
   key to all four locale files
5. **Test bilingual output**: `GOREV_LANG=tr` and `GOREV_LANG=en`
6. **Verify no duplication**: Search all four locale files for similar keys before adding new ones

---

## Summary Statistics

- **Helper Functions**: 68 in `internal/i18n/helpers.go` (75 exported functions with the six language functions and
  `HasKey`)
- **Common Translation Keys**: 199 in `common.*`, the same in all four locale files
- **Entity Types Supported**: 33 in `common.entities`
- **DRY Principle**: One key serves all entities via parameters
- **Rule**: Every message built for a request uses these helpers, or `TWithLang` for a key without one (`CLAUDE.md`)

---

**Last Updated**: December 26, 2026
**Document Version**: 1.1.0
**Status**: Complete
