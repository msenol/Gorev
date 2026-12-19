package mcp

import (
	"context"
	"log/slog"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/i18n"
)

// ToolRegistry defines the MCP tools: the schema of each and the handler of its
// calls. It is the one place a tool is registered.
type ToolRegistry struct {
	handlers *Handlers
	tools    []mcp.Tool               // the tools defined, in the order of their definition
	calls    []server.ToolHandlerFunc // the handler of each tool's calls
}

// NewToolRegistry creates a new tool registry
func NewToolRegistry(handlers *Handlers) *ToolRegistry {
	return &ToolRegistry{
		handlers: handlers,
	}
}

// RegisterAllTools registers every tool with the server
func (tr *ToolRegistry) RegisterAllTools(s *server.MCPServer) {
	tr.defineTools()
	for i := range tr.tools {
		s.AddTool(tr.tools[i], tr.calls[i])
	}
}

// defineTools notes every tool with its handler. The descriptions follow the
// language of the process (GOREV_LANG).
func (tr *ToolRegistry) defineTools() {
	tr.tools, tr.calls = nil, nil
	lang := i18n.FromContext(context.Background())
	tr.registerTaskManagementTools(lang)
	tr.registerProjectManagementTools(lang)
	tr.registerTemplateTools(lang)
	tr.registerUnifiedTools(lang) // 8 unified tools replacing 27 individual tools
	tr.registerFileWatcherTools(lang)
	tr.registerAdvancedTools(lang)
}

// add notes a tool and the handler of its calls
func (tr *ToolRegistry) add(tool mcp.Tool, call server.ToolHandlerFunc) {
	tr.tools = append(tr.tools, tool)
	tr.calls = append(tr.calls, call)
}

// registerTaskManagementTools registers core task management tools
func (tr *ToolRegistry) registerTaskManagementTools(lang string) {
	// Note: gorev_olustur was deprecated in v0.10.0 and removed in v0.11.1
	// Use templateden_gorev_olustur instead

	// Görev listele
	tr.add(mcp.Tool{
		Name:        "gorev_listele",
		Description: i18n.T("tools.descriptions.gorev_listele", nil),
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"status": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "durum_filter"),
					"enum":        constants.GetValidTaskStatuses(),
				},
				"sort": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "sirala"),
					"enum":        constants.TaskListSortOrders(),
				},
				"filter": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "filtre"),
					"enum":        constants.TaskListFilters(),
				},
				"tag": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "etiket"),
				},
				"all_projects": map[string]interface{}{
					"type":        "boolean",
					"description": i18n.TParam(lang, "tum_projeler"),
				},
				"limit": map[string]interface{}{
					"type":        "number",
					"description": i18n.TParam(lang, "limit"),
				},
				"offset": map[string]interface{}{
					"type":        "number",
					"description": i18n.TParam(lang, "offset"),
				},
			},
		},
	}, tr.handlers.GorevListele)

	// Görev detay
	tr.add(mcp.Tool{
		Name:        "gorev_detay",
		Description: i18n.T("tools.descriptions.gorev_detay", nil),
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"id": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "id_field"),
				},
			},
			Required: []string{"id"},
		},
	}, tr.handlers.GorevDetay)

	// Görev güncelle (status update)
	tr.add(mcp.Tool{
		Name:        "gorev_guncelle",
		Description: i18n.T("tools.descriptions.gorev_guncelle", nil),
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"id": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "id_field"),
				},
				"status": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "durum"),
					"enum":        constants.GetValidTaskStatuses(),
				},
				"priority": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "oncelik"),
					"enum":        constants.GetValidPriorities(),
				},
			},
			Required: []string{"id"},
		},
	}, tr.handlers.GorevGuncelle)

	// Görev düzenle (content edit)
	tr.add(mcp.Tool{
		Name:        "gorev_duzenle",
		Description: i18n.T("tools.descriptions.gorev_duzenle", nil),
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"id": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "id_field"),
				},
				"title": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "baslik"),
				},
				"description": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "aciklama"),
				},
				"priority": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "oncelik"),
					"enum":        constants.GetValidPriorities(),
				},
				"due_date": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "son_tarih"),
				},
				"project_id": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "project_id"),
				},
			},
			Required: []string{"id"},
		},
	}, tr.handlers.GorevDuzenle)

	// Görev sil
	tr.add(mcp.Tool{
		Name:        "gorev_sil",
		Description: i18n.T("tools.descriptions.gorev_sil", nil),
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"id": map[string]interface{}{
					"type":        "string",
					"description": i18n.TFieldID(lang, "task", "delete"),
				},
				"confirm": map[string]interface{}{
					"type":        "boolean",
					"description": i18n.TParam(lang, "confirm"),
				},
			},
			Required: []string{"id", "confirm"},
		},
	}, tr.handlers.GorevSil)
}

// registerProjectManagementTools registers project management tools
func (tr *ToolRegistry) registerProjectManagementTools(lang string) {
	// Proje oluştur
	tr.add(mcp.Tool{
		Name:        "proje_olustur",
		Description: i18n.T("tools.descriptions.proje_olustur", nil),
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"name": map[string]interface{}{
					"type":        "string",
					"description": i18n.TProjectField(lang, "name"),
				},
				"definition": map[string]interface{}{
					"type":        "string",
					"description": i18n.TProjectField(lang, "description"),
				},
			},
			Required: []string{"name"},
		},
	}, tr.handlers.ProjeOlustur)

	// Proje listele
	tr.add(mcp.Tool{
		Name:        "proje_listele",
		Description: i18n.T("tools.descriptions.proje_listele", nil),
		InputSchema: mcp.ToolInputSchema{
			Type:       "object",
			Properties: map[string]interface{}{},
		},
	}, tr.handlers.ProjeListele)

	// Proje görevleri
	tr.add(mcp.Tool{
		Name:        "proje_gorevleri",
		Description: i18n.T("tools.descriptions.proje_gorevleri", nil),
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"project_id": map[string]interface{}{
					"type":        "string",
					"description": i18n.TFieldID(lang, "project", "unique"),
				},
				"limit": map[string]interface{}{
					"type":        "number",
					"description": i18n.TTaskCount(lang, "return_max", "fifty"),
				},
				"offset": map[string]interface{}{
					"type":        "number",
					"description": i18n.TTaskCount(lang, "skip", "zero"),
				},
			},
			Required: []string{"project_id"},
		},
	}, tr.handlers.ProjeGorevleri)

	// Active project tools replaced by unified "aktif_proje" tool with actions: set|get|clear
}

// registerTemplateTools registers template-related tools
func (tr *ToolRegistry) registerTemplateTools(lang string) {
	// Template listele
	tr.add(mcp.Tool{
		Name:        "template_listele",
		Description: i18n.T("tools.descriptions.template_listele", nil),
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"category": map[string]interface{}{
					"type":        "string",
					"description": i18n.TTemplate(lang, "filter"),
				},
			},
		},
	}, tr.handlers.TemplateListele)

	// Template'den görev oluştur
	tr.add(mcp.Tool{
		Name:        "templateden_gorev_olustur",
		Description: i18n.T("tools.descriptions.templateden_gorev_olustur", nil),
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				constants.ParamTemplateID: map[string]interface{}{
					"type":        "string",
					"description": i18n.TTemplate(lang, "template_id"),
				},
				constants.ParamValues: map[string]interface{}{
					"type":        "object",
					"description": i18n.TTemplate(lang, "fields"),
				},
			},
			Required: []string{constants.ParamTemplateID, constants.ParamValues},
		},
	}, tr.handlers.TemplatedenGorevOlustur)
}

// registerAIContextTools was removed - AI context tools now use unified handlers
// All AI context tools replaced by unified handlers:
// - gorev_set_active, gorev_get_active, gorev_recent, gorev_context_summary → gorev_context
// - gorev_batch_update → gorev_bulk (operation: update)
// - gorev_nlp_query → gorev_search (mode: nlp)

// registerFileWatcherTools registers file watcher tools
func (tr *ToolRegistry) registerFileWatcherTools(lang string) {
	// Dosya izleme ekle
	tr.add(mcp.Tool{
		Name:        "gorev_file_watch_add",
		Description: i18n.T("tools.descriptions.gorev_file_watch_add", nil),
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"task_id": map[string]interface{}{
					"type":        "string",
					"description": i18n.TFieldID(lang, "task", "simple"),
				},
				"file_path": map[string]interface{}{
					"type":        "string",
					"description": i18n.TFilePath(lang, "watch"),
				},
			},
			Required: []string{"task_id", "file_path"},
		},
	}, tr.handlers.GorevFileWatchAdd)

	// Dosya izleme kaldır
	tr.add(mcp.Tool{
		Name:        "gorev_file_watch_remove",
		Description: i18n.T("tools.descriptions.gorev_file_watch_remove", nil),
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"task_id": map[string]interface{}{
					"type":        "string",
					"description": i18n.TFieldID(lang, "task", "simple"),
				},
				"file_path": map[string]interface{}{
					"type":        "string",
					"description": i18n.TFilePath(lang, "remove"),
				},
			},
			Required: []string{"task_id", "file_path"},
		},
	}, tr.handlers.GorevFileWatchRemove)

	// Dosya izleme listesi: görev verilmezse tüm izlenen yollar listelenir
	tr.add(mcp.Tool{
		Name:        "gorev_file_watch_list",
		Description: i18n.T("tools.descriptions.gorev_file_watch_list", nil),
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"task_id": map[string]interface{}{
					"type":        "string",
					"description": i18n.TFieldID(lang, "task", "simple"),
				},
			},
		},
	}, tr.handlers.GorevFileWatchList)

	// Dosya izleme istatistikleri
	tr.add(mcp.Tool{
		Name:        "gorev_file_watch_stats",
		Description: i18n.T("tools.descriptions.gorev_file_watch_stats", nil),
		InputSchema: mcp.ToolInputSchema{
			Type:       "object",
			Properties: map[string]interface{}{},
		},
	}, tr.handlers.GorevFileWatchStats)
}

// registerSearchTools was removed - search tools now use unified handlers
// All search tools replaced by unified handlers:
// - gorev_search_advanced, gorev_nlp_query, gorev_search_history → gorev_search (modes: advanced|nlp|history)
// - gorev_filter_profile_save, gorev_filter_profile_load, gorev_filter_profile_list, gorev_filter_profile_delete → gorev_filter_profile

// registerAdvancedTools registers advanced and hierarchy tools
func (tr *ToolRegistry) registerAdvancedTools(lang string) {
	if tr.handlers.debug {
		slog.Debug("Registering advanced tools")
	}

	// Hierarchy tools replaced by unified "gorev_hierarchy" tool with actions: create_subtask|change_parent|show

	// Bağımlılık ekle
	tr.add(mcp.Tool{
		Name:        "gorev_bagimlilik_ekle",
		Description: i18n.T("tools.descriptions.gorev_bagimlilik_ekle", nil),
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"source_id": map[string]interface{}{
					"type":        "string",
					"description": i18n.TFieldID(lang, "task", "prerequisite"),
				},
				"target_id": map[string]interface{}{
					"type":        "string",
					"description": i18n.TFieldID(lang, "task", "dependent"),
				},
				"connection_type": map[string]interface{}{
					"type":        "string",
					"description": i18n.TBatch(lang, "dependency_type"),
					"enum":        constants.OfferedDependencyTypes(),
				},
			},
			Required: []string{"source_id", "target_id"},
		},
	}, tr.handlers.GorevBagimlilikEkle)

	// Özet göster
	tr.add(mcp.Tool{
		Name:        "ozet_goster",
		Description: i18n.T("tools.descriptions.ozet_goster", nil),
		InputSchema: mcp.ToolInputSchema{
			Type:       "object",
			Properties: map[string]interface{}{},
		},
	}, tr.handlers.OzetGoster)

	// Gorev Suggestions - AI-powered task suggestions
	tr.add(mcp.Tool{
		Name:        "gorev_suggestions",
		Description: i18n.T("tools.descriptions.gorev_suggestions", nil),
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"limit": map[string]interface{}{
					"type":        "number",
					"description": i18n.TParam(lang, "suggestion_limit"),
				},
				"types": map[string]interface{}{
					"type":        "array",
					"description": i18n.TParam(lang, "suggestion_types"),
					"items": map[string]interface{}{
						"type": "string",
						"enum": constants.ValidSuggestionTypes,
					},
				},
			},
		},
	}, tr.handlers.GorevSuggestions)

	// Gorev Export - Data export tool
	if tr.handlers.debug {
		slog.Debug("Registering gorev_export tool")
	}
	tr.add(mcp.Tool{
		Name:        "gorev_export",
		Description: i18n.T("tools.descriptions.gorev_export", nil),
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"output_path": map[string]interface{}{
					"type":        "string",
					"description": i18n.T("tools.params.export.output_path", nil),
				},
				"format": map[string]interface{}{
					"type":        "string",
					"description": i18n.T("tools.params.export.format", nil),
					"enum":        []string{"json", "csv"},
					"default":     "json",
				},
				"include_completed": map[string]interface{}{
					"type":        "boolean",
					"description": i18n.T("tools.params.export.include_completed", nil),
					"default":     true,
				},
				"include_dependencies": map[string]interface{}{
					"type":        "boolean",
					"description": i18n.T("tools.params.export.include_dependencies", nil),
					"default":     true,
				},
				"include_templates": map[string]interface{}{
					"type":        "boolean",
					"description": i18n.T("tools.params.export.include_templates", nil),
					"default":     false,
				},
				"include_ai_context": map[string]interface{}{
					"type":        "boolean",
					"description": i18n.T("tools.params.export.include_ai_context", nil),
					"default":     false,
				},
				"project_filter": map[string]interface{}{
					"type":        "array",
					"description": i18n.T("tools.params.export.project_filter", nil),
					"items": map[string]interface{}{
						"type": "string",
					},
				},
				"date_range": map[string]interface{}{
					"type":        "object",
					"description": i18n.T("tools.params.export.date_range", nil),
					"properties": map[string]interface{}{
						"from": map[string]interface{}{
							"type":        "string",
							"description": i18n.T("tools.params.export.date_from", nil),
							"format":      "date-time",
						},
						"to": map[string]interface{}{
							"type":        "string",
							"description": i18n.T("tools.params.export.date_to", nil),
							"format":      "date-time",
						},
					},
				},
			},
			Required: []string{"output_path"},
		},
	}, tr.handlers.GorevExport)

	// Gorev Import - Data import tool
	if tr.handlers.debug {
		slog.Debug("Registering gorev_import tool")
	}
	tr.add(mcp.Tool{
		Name:        "gorev_import",
		Description: i18n.T("tools.descriptions.gorev_import", nil),
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"file_path": map[string]interface{}{
					"type":        "string",
					"description": i18n.T("tools.params.import.file_path", nil),
				},
				"import_mode": map[string]interface{}{
					"type":        "string",
					"description": i18n.T("tools.params.import.import_mode", nil),
					"enum":        []string{"merge"},
					"default":     "merge",
				},
				"conflict_resolution": map[string]interface{}{
					"type":        "string",
					"description": i18n.T("tools.params.import.conflict_resolution", nil),
					"enum":        []string{"skip", "overwrite", "prompt"},
					"default":     "skip",
				},
				"preserve_ids": map[string]interface{}{
					"type":        "boolean",
					"description": i18n.T("tools.params.import.preserve_ids", nil),
					"default":     false,
				},
				"dry_run": map[string]interface{}{
					"type":        "boolean",
					"description": i18n.T("tools.params.import.dry_run", nil),
					"default":     false,
				},
				"project_mapping": map[string]interface{}{
					"type":        "object",
					"description": i18n.T("tools.params.import.project_mapping", nil),
					"additionalProperties": map[string]interface{}{
						"type": "string",
					},
				},
			},
			Required: []string{"file_path"},
		},
	}, tr.handlers.GorevImport)

	// IDE Management tools replaced by unified "gorev_ide" tool with actions: detect|install|uninstall|status|update
}

// registerUnifiedTools registers optimized unified handlers
// This replaces 27 individual tools with 7 unified handlers (37% reduction)
func (tr *ToolRegistry) registerUnifiedTools(lang string) {
	if tr.handlers.debug {
		slog.Debug("Registering unified tools - 7 tools replacing 27 individual tools")
	}

	// ========================================
	// Active Project Management (1 tool replaces 3)
	// ========================================

	tr.add(mcp.Tool{
		Name:        "aktif_proje",
		Description: i18n.T("tools.descriptions.aktif_proje", nil),
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"action": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "active_project_action"),
					"enum":        constants.ValidActiveProjectActions,
				},
				"project_id": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "project_id"),
				},
			},
			Required: []string{"action"},
		},
	}, tr.handlers.AktifProje)

	// ========================================
	// Bulk Operations (1 tool replaces 3)
	// ========================================

	tr.add(mcp.Tool{
		Name:        "gorev_bulk",
		Description: i18n.T("tools.descriptions.gorev_bulk", nil),
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"operation": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "bulk_operation"),
					"enum":        constants.ValidBulkOperationActions,
				},
				"ids": map[string]interface{}{
					"type":        "array",
					"items":       map[string]interface{}{"type": "string"},
					"description": i18n.TParam(lang, "task_ids"),
				},
				"data": map[string]interface{}{
					"type":        "object",
					"description": i18n.TParam(lang, "bulk_data"),
				},
			},
			Required: []string{"operation", "ids", "data"},
		},
	}, tr.handlers.GorevBulk)

	// ========================================
	// Hierarchy Management (1 tool replaces 3)
	// ========================================

	tr.add(mcp.Tool{
		Name:        "gorev_hierarchy",
		Description: i18n.T("tools.descriptions.gorev_hierarchy", nil),
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"action": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "hierarchy_action"),
					"enum":        constants.ValidHierarchyActions,
				},
				"task_id": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "hierarchy_task_id"),
				},
				"parent_id": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "hierarchy_parent_id"),
				},
				"title": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "title"),
				},
				"description": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "description"),
				},
				// The fields of the subtask create_subtask makes
				"priority": map[string]interface{}{
					"type":        "string",
					"description": i18n.TSubtaskField(lang, "priority"),
					"enum":        constants.GetValidPriorities(),
				},
				"due_date": map[string]interface{}{
					"type":        "string",
					"description": i18n.TWithFormat(lang, i18n.TSubtaskField(lang, "due_date"), constants.DateFormatISO),
				},
				"tags": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "hierarchy_tags"),
				},
			},
			Required: []string{"action"},
		},
	}, tr.handlers.GorevHierarchy)

	// ========================================
	// Filter Profile Management (1 tool replaces 4)
	// ========================================

	tr.add(mcp.Tool{
		Name:        "gorev_filter_profile",
		Description: i18n.T("tools.descriptions.gorev_filter_profile", nil),
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"action": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "filter_profile_action"),
					"enum":        constants.ValidFilterProfileActions,
				},
				"profile_id": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "profile_id"),
				},
				"profile_name": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "profile_name"),
				},
				"name": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "filter_profile_name"),
				},
				"filters": map[string]interface{}{
					"type":        "object",
					"description": i18n.TParam(lang, "filters"),
				},
				"description": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "description"),
				},
			},
			Required: []string{"action"},
		},
	}, tr.handlers.GorevFilterProfile)

	// ========================================
	// IDE Management (1 tool replaces 5)
	// ========================================

	tr.add(mcp.Tool{
		Name:        "gorev_ide",
		Description: i18n.T("tools.descriptions.gorev_ide", nil),
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"action": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "ide_action"),
					"enum":        constants.ValidIDEActions,
				},
				"ide_type": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "ide_type"),
					"enum":        constants.IDETypesWithAll,
				},
				"extension_id": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "extension_id"),
				},
			},
			Required: []string{"action"},
		},
	}, tr.handlers.IDEManage)

	// ========================================
	// AI Context Management (1 tool replaces 4)
	// ========================================

	tr.add(mcp.Tool{
		Name:        "gorev_context",
		Description: i18n.T("tools.descriptions.gorev_context", nil),
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"action": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "context_action"),
					"enum":        constants.ValidContextActions,
				},
				"task_id": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "task_id"),
				},
				"limit": map[string]interface{}{
					"type":        "number",
					"description": i18n.TParam(lang, "limit"),
				},
			},
			Required: []string{"action"},
		},
	}, tr.handlers.GorevContext)

	// ========================================
	// Search Operations (1 tool replaces 3)
	// ========================================

	tr.add(mcp.Tool{
		Name:        "gorev_search",
		Description: i18n.T("tools.descriptions.gorev_search", nil),
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"mode": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "search_mode"),
					"enum":        constants.ValidSearchModes,
				},
				"query": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "query"),
				},
				"filters": map[string]interface{}{
					"type":        "object",
					"description": i18n.TParam(lang, "filters"),
				},
				"limit": map[string]interface{}{
					"type":        "number",
					"description": i18n.TParam(lang, "history_limit"),
				},
				// The options of the advanced mode
				"max_results": map[string]interface{}{
					"type":        "number",
					"description": i18n.TParam(lang, "search_max_results"),
				},
				"sort_by": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "search_sort_by"),
					"enum":        constants.ValidSearchSortBy,
				},
				"sort_direction": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "search_sort_direction"),
					"enum":        constants.ValidSearchSortDirections,
				},
				"use_fuzzy_search": map[string]interface{}{
					"type":        "boolean",
					"description": i18n.TParam(lang, "search_use_fuzzy_search"),
				},
				"fuzzy_threshold": map[string]interface{}{
					"type":        "number",
					"description": i18n.TParam(lang, "search_fuzzy_threshold"),
				},
			},
			Required: []string{"mode"},
		},
	}, tr.handlers.GorevSearch)

	// ========================================
	// AI-Powered Operations (1 tool with 8 actions)
	// ========================================

	tr.add(mcp.Tool{
		Name:        "gorev_ai",
		Description: i18n.T("tools.descriptions.gorev_ai", nil),
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"action": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "ai_action"),
					"enum":        constants.ValidAIActions,
				},
				// Common parameters for all actions
				"project_id": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "ai_project_id"),
				},
				// Configure action parameters
				"provider": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "ai_provider"),
					"enum":        []string{"openrouter", "anannas"},
				},
				"api_key": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "ai_api_key"),
				},
				"model": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "ai_model"),
				},
				"temperature": map[string]interface{}{
					"type":        "number",
					"description": i18n.TParam(lang, "ai_temperature"),
				},
				"max_tokens": map[string]interface{}{
					"type":        "number",
					"description": i18n.TParam(lang, "ai_max_tokens"),
				},
				// Chat action parameters
				"message": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "ai_message"),
				},
				// Suggest action parameters
				"max_results": map[string]interface{}{
					"type":        "number",
					"description": i18n.TParam(lang, "ai_max_results"),
				},
				"context": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "ai_context"),
				},
				// Decompose action parameters
				"task_id": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "ai_task_id"),
				},
				"max_depth": map[string]interface{}{
					"type":        "number",
					"description": i18n.TParam(lang, "ai_max_depth"),
				},
				// Estimate action parameters
				"title": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "ai_title"),
				},
				"description": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "ai_description"),
				},
				"tags": map[string]interface{}{
					"type":        "array",
					"description": i18n.TParam(lang, "ai_tags"),
					"items": map[string]interface{}{
						"type": "string",
					},
				},
				// Search action parameters
				"query": map[string]interface{}{
					"type":        "string",
					"description": i18n.TParam(lang, "ai_query"),
				},
				"limit": map[string]interface{}{
					"type":        "number",
					"description": i18n.TParam(lang, "ai_limit"),
				},
			},
			Required: []string{"action"},
		},
	}, tr.handlers.GorevAI)
}
