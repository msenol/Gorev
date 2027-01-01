package i18n

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/msenol/gorev/internal/constants"
)

// ==================== CONTEXT HELPERS ====================

// DefaultLanguage is the language used when neither the context nor the process
// names one.
const DefaultLanguage = "tr"

// LanguageEnv is the environment variable that sets the language of the process.
const LanguageEnv = "GOREV_LANG"

// contextKey is a private type for context keys to avoid collisions
type contextKey string

// languageKey is the context key for language storage
const languageKey contextKey = "language"

// WithLanguage stores the language preference in context
func WithLanguage(ctx context.Context, lang string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, languageKey, lang)
}

// processLanguage is the language a process set for itself with SetLanguage: the
// one of its --lang flag or of a request to change it. Until a process sets one it
// is unset, and the environment names the language.
var processLanguage atomic.Value

// SupportedLanguages names the languages the bundles hold, in the order a message
// lists them. IsSupported, the --lang flag and the language endpoint all read it
func SupportedLanguages() []string {
	return []string{"tr", "en"}
}

// IsSupported says whether the bundles hold the language
func IsSupported(lang string) bool {
	return slices.Contains(SupportedLanguages(), lang)
}

// FromContext returns the language of a message: the one stored in the context,
// else the one the process set, else the one of the environment (DetectLanguage).
// It is the one rule for the language; TWithLang and T build on it.
func FromContext(ctx context.Context) string {
	if ctx != nil {
		if lang, ok := ctx.Value(languageKey).(string); ok && lang != "" {
			return lang
		}
	}

	if lang, ok := processLanguage.Load().(string); ok && lang != "" {
		return lang
	}

	return DetectLanguage()
}

// DetectLanguage names the language of the environment, in the documented order:
// GOREV_LANG when it names a supported language, else the LANG environment
// variable by its prefix, else DefaultLanguage. A LANG of one letter or none is
// not a language and names nothing.
func DetectLanguage() string {
	if lang := os.Getenv(LanguageEnv); IsSupported(lang) {
		return lang
	}
	if lang := os.Getenv("LANG"); len(lang) >= 2 && IsSupported(lang[:2]) {
		return lang[:2]
	}
	return DefaultLanguage
}

// SetLanguage sets the language of the process: the one T translates in and
// FromContext answers for a context that carries none. It is the language of the
// --lang flag and of a request to change the language at run time. An empty
// language leaves it to the environment again; one the bundles do not hold is an
// error.
func SetLanguage(lang string) error {
	if lang != "" && !IsSupported(lang) {
		return fmt.Errorf("unsupported language %q: supported languages are %s", lang, strings.Join(SupportedLanguages(), ", "))
	}
	processLanguage.Store(lang)
	return nil
}

// ==================== DRY i18n helper functions ====================

// TCommon gets a common pattern translation
func TCommon(lang string, key string, data map[string]interface{}) string {
	return TWithLang(lang, "common."+key, data)
}

// TParam gets parameter description using DRY patterns
func TParam(lang string, paramName string) string {
	// Check if specific param description exists
	specificKey := "tools.params.descriptions." + paramName
	if HasKey(specificKey) {
		return TWithLang(lang, specificKey, nil)
	}

	// Fallback to common field patterns
	commonKey := "common.fields." + paramName
	if HasKey(commonKey) {
		return TCommon(lang, "fields."+paramName, nil)
	}

	// Default fallback
	return paramName + " parameter"
}

// TValidation gets a validation message of the common patterns
func TValidation(lang string, validationType string, param string, extra map[string]interface{}) string {
	data := map[string]interface{}{
		"Param": param,
	}

	// Merge extra data if provided
	for k, v := range extra {
		data[k] = v
	}

	return TCommon(lang, "validation."+validationType, data)
}

// BuildFieldDescription builds field description using common patterns
func BuildFieldDescription(lang string, prefix, entity, field string) string {
	data := map[string]interface{}{
		"Prefix": TCommon(lang, "prefixes."+prefix, nil),
		"Entity": TCommon(lang, "entities."+entity, nil),
		"Field":  field,
	}

	return TCommon(lang, "patterns.new_field", data)
}

// BuildIDDescription builds ID description using DRY patterns
func BuildIDDescription(lang string, entity, idType string) string {
	data := map[string]interface{}{
		"Entity": entity,
		"Type":   idType,
	}

	if idType == "unique" {
		return TCommon(lang, "fields.task_id", map[string]interface{}{"Type": TCommon(lang, "fields.id_base", nil)})
	}

	return TCommon(lang, "fields.task_id", data)
}

// BuildPaginationDescription builds pagination descriptions using common patterns
func BuildPaginationDescription(lang string, paginationType, entity string, defaultVal, maxVal int) string {
	data := map[string]interface{}{
		"Entity":  entity,
		"Default": defaultVal,
		"Max":     maxVal,
	}

	return TCommon(lang, "pagination."+paginationType+"_pattern", data)
}

// BuildPrefixedDescription builds descriptions with common prefixes
func BuildPrefixedDescription(lang string, prefix, target string) string {
	prefixText := TCommon(lang, "prefixes."+prefix, nil)
	if prefixText == "" {
		prefixText = prefix
	}

	return fmt.Sprintf("%s %s", prefixText, target)
}

// GetCommonSuffix gets common suffix patterns
func GetCommonSuffix(lang string, suffixType string) string {
	return TCommon(lang, "suffixes."+suffixType, nil)
}

// HasKey says whether a loaded locale has the message key; TParam chooses with it
func HasKey(key string) bool {
	return globalManager != nil && globalManager.ids[key]
}

// GetEntityName gets entity name in current language
func GetEntityName(lang string, entity string) string {
	return TCommon(lang, "entities."+entity, nil)
}

// FormatParameterRequired formats the "parameter required" message
func FormatParameterRequired(lang string, paramName string) string {
	return fmt.Sprintf("%s %s", paramName, GetCommonSuffix(lang, "required"))
}

// FormatInvalidValue formats the "invalid value" message
func FormatInvalidValue(lang string, paramName, value string, validValues []string) string {
	return fmt.Sprintf("%s %s: %s. Geçerli değerler: %s",
		paramName,
		GetCommonSuffix(lang, "invalid"),
		value,
		strings.Join(validValues, ", "))
}

// FormatEntityNotFound formats the "entity not found" message
func FormatEntityNotFound(lang string, entityType, id string) string {
	return fmt.Sprintf("%s bulunamadı: %s", entityType, id)
}

// FormatOperationFailed formats the "operation failed" message
func FormatOperationFailed(lang string, operation string, err error) string {
	return fmt.Sprintf("%s işlemi başarısız: %v", operation, err)
}

// ==================== NEW DRY HELPER FUNCTIONS ====================

// TRequiredParam formats the "parameter required" message using DRY pattern
func TRequiredParam(lang string, param string) string {
	return TCommon(lang, "validation.required", map[string]interface{}{
		"Param": param,
	})
}

// TRequiredArray formats the "parameter required and must be array" message
func TRequiredArray(lang string, param string) string {
	return TCommon(lang, "validation.required_array", map[string]interface{}{
		"Param": param,
	})
}

// TRequiredObject formats the "parameter required and must be object" message
func TRequiredObject(lang string, param string) string {
	return TCommon(lang, "validation.required_object", map[string]interface{}{
		"Param": param,
	})
}

// TEntityNotFound formats the "entity not found" message using DRY pattern
func TEntityNotFound(lang string, entity string, err error) string {
	return TCommon(lang, "validation.not_found", map[string]interface{}{
		"Entity": TCommon(lang, "entities."+entity, nil),
		"Error":  err.Error(),
	})
}

// TEntityNotFoundByID formats the "entity not found by ID" message
func TEntityNotFoundByID(lang string, entity, id string) string {
	return TCommon(lang, "validation.not_found_id", map[string]interface{}{
		"Entity": TCommon(lang, "entities."+entity, nil),
		"Id":     id,
	})
}

// TOperationFailed formats operation failure messages using DRY pattern
func TOperationFailed(lang string, operation, entity string, err error) string {
	return TCommon(lang, "operations."+operation+"_failed", map[string]interface{}{
		"Entity": TCommon(lang, "entities."+entity, nil),
		"Error":  err.Error(),
	})
}

// TSuccess formats success messages using DRY pattern
func TSuccess(lang string, operation, entity string, details map[string]interface{}) string {
	data := map[string]interface{}{
		"Entity": TCommon(lang, "entities."+entity, nil),
	}

	// Merge details if provided
	for k, v := range details {
		data[k] = v
	}

	return TCommon(lang, "success."+operation, data)
}

// TInvalidValue formats invalid value messages using DRY pattern
func TInvalidValue(lang string, param, value string, validValues []string) string {
	return TCommon(lang, "validation.invalid_value", map[string]interface{}{
		"Param": param,
		"Value": value,
	}) + ". " + TCommon(lang, "validation.valid_values", map[string]interface{}{
		"Values": strings.Join(validValues, ", "),
	})
}

// TInvalidStatus formats invalid status messages
func TInvalidStatus(lang string, status string, validStatuses []string) string {
	return TCommon(lang, "validation.invalid_status", map[string]interface{}{
		"Status":        status,
		"ValidStatuses": strings.Join(validStatuses, ", "),
	})
}

// TInvalidPriority formats invalid priority messages
func TInvalidPriority(lang string, priority string) string {
	return TCommon(lang, "validation.invalid_priority", map[string]interface{}{
		"Priority": priority,
	})
}

// TInvalidDate formats invalid date messages
func TInvalidDate(lang string, dateValue string) string {
	return TCommon(lang, "validation.invalid_date", map[string]interface{}{
		"Date": dateValue,
	})
}

// TInvalidFormat formats invalid format messages
func TInvalidFormat(lang string, formatType, value string) string {
	return TCommon(lang, "validation.invalid_format", map[string]interface{}{
		"Type":  formatType,
		"Value": value,
	})
}

// Specific operation helpers for common patterns
func TCreateFailed(lang string, entity string, err error) string {
	return TOperationFailed(lang, "create", entity, err)
}

func TUpdateFailed(lang string, entity string, err error) string {
	return TOperationFailed(lang, "update", entity, err)
}

func TDeleteFailed(lang string, entity string, err error) string {
	return TOperationFailed(lang, "delete", entity, err)
}

func TFetchFailed(lang string, entity string, err error) string {
	return TOperationFailed(lang, "fetch", entity, err)
}

func TSaveFailed(lang string, entity string, err error) string {
	return TOperationFailed(lang, "save", entity, err)
}

func TSetFailed(lang string, entity string, err error) string {
	return TOperationFailed(lang, "set", entity, err)
}

func TInitFailed(lang string, entity string, err error) string {
	return TOperationFailed(lang, "init", entity, err)
}

func TCheckFailed(lang string, entity string, err error) string {
	return TOperationFailed(lang, "check", entity, err)
}

func TQueryFailed(lang string, entity string, err error) string {
	return TOperationFailed(lang, "query", entity, err)
}

func TProcessFailed(lang string, entity string, err error) string {
	return TOperationFailed(lang, "process", entity, err)
}

func TListFailed(lang string, entity string, err error) string {
	return TOperationFailed(lang, "list", entity, err)
}

func TAddFailed(lang string, entity string, err error) string {
	return TOperationFailed(lang, "add", entity, err)
}

func TRemoveFailed(lang string, entity string, err error) string {
	return TOperationFailed(lang, "remove", entity, err)
}

func TReadFailed(lang string, entity string, err error) string {
	return TOperationFailed(lang, "read", entity, err)
}

func TConvertFailed(lang string, entity, format string, err error) string {
	return TCommon(lang, "operations.convert_failed", map[string]interface{}{
		"Entity": TCommon(lang, "entities."+entity, nil),
		"Format": format,
		"Error":  err.Error(),
	})
}

func TParseFailed(lang string, entity string, err error) string {
	return TOperationFailed(lang, "parse", entity, err)
}

// Success message helpers
func TCreated(lang string, entity, title, id string) string {
	return TSuccess(lang, "created", entity, map[string]interface{}{
		"Title": title,
		"Id":    id,
	})
}

func TUpdated(lang string, entity, details string) string {
	return TSuccess(lang, "updated", entity, map[string]interface{}{
		"Details": details,
	})
}

func TDeleted(lang string, entity, title, id string) string {
	return TSuccess(lang, "deleted", entity, map[string]interface{}{
		"Title": title,
		"Id":    id,
	})
}

func TSet(lang string, entity, details string) string {
	return TSuccess(lang, "set", entity, map[string]interface{}{
		"Details": details,
	})
}

func TRemoved(lang string, entity string) string {
	return TSuccess(lang, "removed", entity, nil)
}

func TAdded(lang string, entity, details string) string {
	return TSuccess(lang, "added", entity, map[string]interface{}{
		"Details": details,
	})
}

func TMoved(lang string, entity string) string {
	return TSuccess(lang, "moved", entity, nil)
}

func TEdited(lang string, entity, title string) string {
	return TSuccess(lang, "edited", entity, map[string]interface{}{
		"Title": title,
	})
}

// ==================== FIELD DESCRIPTION HELPERS ====================

// TFieldID returns ID field descriptions using DRY patterns
func TFieldID(lang string, entityType, action string) string {
	key := fmt.Sprintf("common.fields.id_descriptions.%s_%s", entityType, action)
	return TWithLang(lang, key, nil)
}

// TTaskCount returns task count descriptions with defaults
func TTaskCount(lang string, countType string, defaultVal ...string) string {
	desc := TWithLang(lang, fmt.Sprintf("common.fields.task_count.%s", countType), nil)
	if len(defaultVal) > 0 {
		desc += " " + TWithLang(lang, fmt.Sprintf("common.fields.defaults.default_%s", defaultVal[0]), nil)
	}
	return desc
}

// TProjectField returns project field descriptions
func TProjectField(lang string, field string) string {
	return TWithLang(lang, fmt.Sprintf("common.fields.project.project_%s", field), nil)
}

// TSubtaskField returns subtask field descriptions using DRY patterns
func TSubtaskField(lang string, field string) string {
	return TWithLang(lang, fmt.Sprintf("common.fields.subtask.%s", field), nil)
}

// TCommaSeparated returns comma-separated list descriptions
func TCommaSeparated(lang string, entity string) string {
	return TWithLang(lang, "common.fields.patterns.comma_separated", map[string]interface{}{
		"Entity": entity,
	})
}

// TWithFormat returns description with format pattern
func TWithFormat(lang string, description, format string) string {
	return TWithLang(lang, "common.fields.patterns.with_format", map[string]interface{}{
		"Description": description,
		"Format":      format,
	})
}

// TFilePath returns file path descriptions
func TFilePath(lang string, action string) string {
	return TWithLang(lang, fmt.Sprintf("common.fields.patterns.file_path.%s", action), nil)
}

// TTemplate returns template-related descriptions
func TTemplate(lang string, templateType string) string {
	return TWithLang(lang, fmt.Sprintf("common.fields.patterns.template.%s", templateType), nil)
}

// TBatch returns batch operation descriptions
func TBatch(lang string, batchType string) string {
	return TWithLang(lang, fmt.Sprintf("common.fields.patterns.batch.%s", batchType), nil)
}

// ==================== MARKDOWN FORMATTING HELPERS ====================

// TLabel returns a translated label for markdown formatting
func TLabel(lang string, labelKey string) string {
	return TWithLang(lang, fmt.Sprintf("common.labels.%s", labelKey), nil)
}

// TMarkdownLabel formats a markdown label with value
func TMarkdownLabel(lang string, labelKey string, value interface{}) string {
	label := TLabel(lang, labelKey)
	return fmt.Sprintf("**%s:** %v", label, value)
}

// TMarkdownHeader formats a markdown header with translated text
func TMarkdownHeader(lang string, level int, labelKey string) string {
	label := TLabel(lang, labelKey)
	prefix := strings.Repeat("#", level)
	return fmt.Sprintf("%s %s", prefix, label)
}

// TMarkdownBold formats text as bold markdown
func TMarkdownBold(lang string, labelKey string) string {
	label := TLabel(lang, labelKey)
	return fmt.Sprintf("**%s**", label)
}

// TMarkdownSection formats a section header with emoji and text
func TMarkdownSection(lang string, emoji, labelKey string) string {
	label := TLabel(lang, labelKey)
	return fmt.Sprintf("### %s %s", emoji, label)
}

// TCount formats count messages with label
func TCount(lang string, labelKey string, count int) string {
	label := TLabel(lang, labelKey)
	return fmt.Sprintf("**%s:** %d", label, count)
}

// TDuration formats duration with label
func TDuration(lang string, labelKey string, duration interface{}) string {
	label := TLabel(lang, labelKey)
	return fmt.Sprintf("**%s:** %v", label, duration)
}

// TListItem formats a list item with label and value
func TListItem(lang string, labelKey string, value interface{}) string {
	label := TLabel(lang, labelKey)
	return fmt.Sprintf("- **%s:** %v", label, value)
}

// FormatDate writes a date the way a reader of the language expects
// ("15 Haz 2026, 10:30" in Turkish, "15 Jun 2026, 10:30" in English): the
// month is a key of the bundles, because a Go layout names it in English in
// every language
func FormatDate(lang string, t time.Time) string {
	month := TWithLang(lang, fmt.Sprintf("date.month%d", int(t.Month())), nil)
	return fmt.Sprintf("%02d %s %d, %02d:%02d", t.Day(), month, t.Year(), t.Hour(), t.Minute())
}

// ==================== STATUS/PRIORITY TRANSLATIONS ====================

// TStatus returns translated status text
func TStatus(lang string, status string) string {
	switch status {
	case constants.TaskStatusPending:
		return TCommon(lang, "status.pending", nil)
	case constants.TaskStatusInProgress:
		return TCommon(lang, "status.in_progress", nil)
	case constants.TaskStatusCompleted:
		return TCommon(lang, "status.completed", nil)
	case constants.TaskStatusCancelled:
		return TCommon(lang, "status.cancelled", nil)
	default:
		return status
	}
}

// TPriority returns translated priority text
func TPriority(lang string, priority string) string {
	switch priority {
	case constants.PriorityLow:
		return TCommon(lang, "priority.low", nil)
	case constants.PriorityMedium:
		return TCommon(lang, "priority.medium", nil)
	case constants.PriorityHigh:
		return TCommon(lang, "priority.high", nil)
	default:
		return priority
	}
}
