package gorev

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/i18n"
)

// NormalizePath normalizes a file path by expanding home directory (~)
// and converting relative paths to absolute paths
func NormalizePath(path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("path cannot be empty")
	}

	// Expand home directory (~)
	if strings.HasPrefix(path, "~/") {
		usr, err := user.Current()
		if err != nil {
			return "", fmt.Errorf("failed to get home directory: %w", err)
		}
		path = filepath.Join(usr.HomeDir, path[2:])
	}

	// Convert relative paths to absolute
	if !filepath.IsAbs(path) {
		absPath, err := filepath.Abs(path)
		if err != nil {
			return "", fmt.Errorf("failed to resolve absolute path: %w", err)
		}
		path = absPath
	}

	return path, nil
}

// ExportFormat defines the structure of exported data
type ExportFormat struct {
	Version      string               `json:"version"`
	Metadata     ExportMetadata       `json:"metadata"`
	Projects     []*Proje             `json:"projects"`
	Tasks        []*Gorev             `json:"tasks"`
	Tags         []*Etiket            `json:"tags"`
	TaskTags     []TaskTagAssociation `json:"task_tags"`
	Templates    []*GorevTemplate     `json:"templates"`
	Dependencies []*Baglanti          `json:"dependencies"`
	AIContext    []*AIInteraction     `json:"ai_context,omitempty"`
}

// ExportMetadata contains metadata about the export
type ExportMetadata struct {
	ExportDate      time.Time `json:"export_date"`
	GorevVersion    string    `json:"gorev_version"`
	DatabaseVersion string    `json:"database_version"`
	TotalTasks      int       `json:"total_tasks"`
	TotalProjects   int       `json:"total_projects"`
	ExportedBy      string    `json:"exported_by,omitempty"`
	Description     string    `json:"description,omitempty"`
}

// TaskTagAssociation represents the many-to-many relationship between tasks and tags
type TaskTagAssociation struct {
	TaskID string `json:"task_id"`
	TagID  string `json:"tag_id"`
}

// ExportOptions contains options for data export
type ExportOptions struct {
	Format              string     `json:"format"` // json, csv
	OutputPath          string     `json:"output_path"`
	DateRange           *DateRange `json:"date_range,omitempty"`
	ProjectFilter       []string   `json:"project_filter,omitempty"`
	IncludeCompleted    bool       `json:"include_completed"`
	IncludeDependencies bool       `json:"include_dependencies"`
	IncludeAIContext    bool       `json:"include_ai_context"`
	IncludeTemplates    bool       `json:"include_templates"`
}

// ImportOptions contains options for data import
type ImportOptions struct {
	FilePath           string            `json:"file_path"`
	ImportMode         string            `json:"import_mode"`         // merge, replace
	ConflictResolution string            `json:"conflict_resolution"` // skip, overwrite, prompt
	PreserveIDs        bool              `json:"preserve_ids"`
	ProjectMapping     map[string]string `json:"project_mapping,omitempty"`
	DryRun             bool              `json:"dry_run"`
}

// DefaultExportOptions returns the options of an export for which only the path was
// given: JSON with the completed tasks and the dependencies, without the templates
// and without the AI context. The MCP tool and the REST API both start from them.
func DefaultExportOptions(outputPath string) ExportOptions {
	return ExportOptions{
		Format:              "json",
		OutputPath:          outputPath,
		IncludeCompleted:    true,
		IncludeDependencies: true,
	}
}

// DefaultImportOptions returns the options of an import for which only the path was
// given: the file is merged into the workspace and a task that exists already is
// skipped. The MCP tool and the REST API both start from them.
func DefaultImportOptions(filePath string) ImportOptions {
	return ImportOptions{
		FilePath:           filePath,
		ImportMode:         "merge",
		ConflictResolution: "skip",
	}
}

// InvalidInputError reports options or a file that an export or an import cannot
// work with, such as a path that is missing or a format that is unknown. The fault
// is the caller's: the REST API answers it with 400.
type InvalidInputError struct {
	Message string
}

func (e *InvalidInputError) Error() string {
	return e.Message
}

// invalidInput reports a caller's mistake in the language of the server
func invalidInput(key string, data map[string]interface{}) error {
	return &InvalidInputError{Message: i18n.T(key, data)}
}

// DateRange represents a date range for filtering
type DateRange struct {
	From *time.Time `json:"from,omitempty"`
	To   *time.Time `json:"to,omitempty"`
}

// ConflictResolution represents conflicts during import
type ConflictResolution struct {
	Type       string      `json:"type"` // task, project, tag, template
	Existing   interface{} `json:"existing"`
	Incoming   interface{} `json:"incoming"`
	Resolution string      `json:"resolution"` // skip, overwrite, rename
	NewValue   interface{} `json:"new_value,omitempty"`
}

// ImportResult contains the result of an import operation
type ImportResult struct {
	Success           bool                 `json:"success"`
	TotalTasks        int                  `json:"total_tasks"`    // tasks in the file
	TotalProjects     int                  `json:"total_projects"` // projects in the file
	ImportedTasks     int                  `json:"imported_tasks"`
	ImportedProjects  int                  `json:"imported_projects"`
	ImportedTags      int                  `json:"imported_tags"`
	ImportedTemplates int                  `json:"imported_templates"`
	Conflicts         []ConflictResolution `json:"conflicts,omitempty"`
	Errors            []string             `json:"errors,omitempty"`
	Warnings          []string             `json:"warnings,omitempty"`
}

// ExportData exports data from the database according to the given options
func (iy *IsYonetici) ExportData(ctx context.Context, options ExportOptions) (*ExportFormat, error) {
	if iy.veriYonetici == nil {
		return nil, errors.New(i18n.T("error.dataManagerNotInitialized", nil))
	}

	if err := iy.validateExportDataOptions(options); err != nil {
		return nil, err
	}

	exportData := &ExportFormat{
		Version: "v0.11.1",
		Metadata: ExportMetadata{
			ExportDate:      time.Now(),
			GorevVersion:    "v0.11.1",
			DatabaseVersion: "1.9", // Current migration version
			ExportedBy:      "gorev_export",
			Description:     i18n.T("export.generatedDescription", nil),
		},
	}

	// Export projects using IsYonetici method
	projects, err := iy.ProjeListele(ctx)
	if err != nil {
		return nil, errors.New(i18n.T("error.failedToExportProjects", map[string]interface{}{"Error": err}))
	}

	// Filter projects if specified
	if len(options.ProjectFilter) > 0 {
		filteredProjects := []*Proje{}
		projectFilterMap := make(map[string]bool)
		for _, pid := range options.ProjectFilter {
			projectFilterMap[pid] = true
		}
		for _, project := range projects {
			if projectFilterMap[project.ID] {
				filteredProjects = append(filteredProjects, project)
			}
		}
		projects = filteredProjects
	}

	exportData.Projects = projects
	exportData.Metadata.TotalProjects = len(projects)

	// Create project ID map for task filtering
	projectIDMap := make(map[string]bool)
	for _, project := range projects {
		projectIDMap[project.ID] = true
	}

	// Export tasks with filters
	filters := make(map[string]interface{})

	// Get all tasks first: GorevListele supports neither several projects nor a date
	// range, so both filters are applied below
	allTasks, err := iy.veriYonetici.GorevListele(ctx, filters)
	if err != nil {
		return nil, errors.New(i18n.T("error.failedToExportTasks", map[string]interface{}{"Error": err}))
	}

	// Filter tasks based on options
	filteredTasks := []*Gorev{}
	for _, task := range allTasks {
		// Filter by project if specified
		if len(options.ProjectFilter) > 0 {
			if task.ProjeID == "" || !projectIDMap[task.ProjeID] {
				continue
			}
		}

		// Filter by completed status
		if !options.IncludeCompleted && task.Status == constants.TaskStatusCompleted {
			continue
		}

		// Filter by date range
		if options.DateRange != nil {
			if options.DateRange.From != nil && task.CreatedAt.Before(*options.DateRange.From) {
				continue
			}
			if options.DateRange.To != nil && task.CreatedAt.After(*options.DateRange.To) {
				continue
			}
		}

		filteredTasks = append(filteredTasks, task)
	}

	exportData.Tasks = filteredTasks
	exportData.Metadata.TotalTasks = len(filteredTasks)

	// Export tags - collect unique tags from all filtered tasks
	tagMap := make(map[string]*Etiket)
	for _, task := range filteredTasks {
		if task.Tags != nil {
			for _, tag := range task.Tags {
				tagMap[tag.ID] = tag
			}
		}
	}

	// Convert map to slice
	tags := []*Etiket{}
	for _, tag := range tagMap {
		tags = append(tags, tag)
	}
	exportData.Tags = tags

	// Export task-tag associations
	taskTags, err := iy.exportTaskTagAssociations(ctx, filteredTasks)
	if err != nil {
		return nil, errors.New(i18n.T("error.failedToExportTaskTags", map[string]interface{}{"Error": err}))
	}
	exportData.TaskTags = taskTags

	// Export dependencies if requested
	if options.IncludeDependencies {
		dependencies, err := iy.exportTaskDependencies(ctx, filteredTasks)
		if err != nil {
			return nil, errors.New(i18n.T("error.failedToExportDependencies", map[string]interface{}{"Error": err}))
		}
		exportData.Dependencies = dependencies
	}

	// Export templates if requested
	if options.IncludeTemplates {
		templates, err := iy.veriYonetici.TemplateListele(ctx, "")
		if err != nil {
			return nil, errors.New(i18n.T("error.failedToExportTemplates", map[string]interface{}{"Error": err}))
		}
		exportData.Templates = templates
	}

	// Export AI context if requested
	if options.IncludeAIContext {
		aiContext, err := iy.exportAIContext(ctx, filteredTasks)
		if err != nil {
			// Log warning but continue with export - AI context is optional
			fmt.Printf("Warning: AI context export failed: %v\n", err)
			exportData.AIContext = []*AIInteraction{}
		} else {
			exportData.AIContext = aiContext
		}
	}

	return exportData, nil
}

// SaveExportToFile saves export data to a file
func (iy *IsYonetici) SaveExportToFile(ctx context.Context, exportData *ExportFormat, options ExportOptions) error {
	if err := iy.validateExportFileOptions(options); err != nil {
		return err
	}

	// Normalize output path (expand ~ and resolve relative paths)
	outputPath, err := NormalizePath(options.OutputPath)
	if err != nil {
		return invalidInput("error.invalidOutputPath", map[string]interface{}{"Error": err})
	}

	// Ensure output directory exists
	outputDir := filepath.Dir(outputPath)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return errors.New(i18n.T("error.failedToCreateDirectory", map[string]interface{}{"Path": outputDir, "Error": err}))
	}

	switch options.Format {
	case "json", "":
		return iy.saveAsJSON(exportData, outputPath)
	case "csv":
		return iy.saveAsCSV(exportData, outputPath)
	default:
		return invalidInput("error.unsupportedExportFormat", map[string]interface{}{"Format": options.Format})
	}
}

// saveAsJSON saves export data as JSON
func (iy *IsYonetici) saveAsJSON(exportData *ExportFormat, outputPath string) error {
	file, err := os.Create(outputPath)
	if err != nil {
		return errors.New(i18n.T("error.failedToCreateFile", map[string]interface{}{"Path": outputPath, "Error": err}))
	}
	defer func() {
		if cerr := file.Close(); cerr != nil {
			fmt.Printf("Warning: failed to close file %s: %v\n", outputPath, cerr)
		}
	}()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(exportData); err != nil {
		return errors.New(i18n.T("error.failedToEncodeJSON", map[string]interface{}{"Error": err}))
	}

	return nil
}

// saveAsCSV saves export data as CSV (simplified format)
func (iy *IsYonetici) saveAsCSV(exportData *ExportFormat, outputPath string) error {
	file, err := os.Create(outputPath)
	if err != nil {
		return errors.New(i18n.T("error.failedToCreateFile", map[string]interface{}{"Path": outputPath, "Error": err}))
	}
	defer func() {
		if cerr := file.Close(); cerr != nil {
			fmt.Printf("Warning: failed to close file %s: %v\n", outputPath, cerr)
		}
	}()

	// Write CSV header
	header := "ID,Title,Description,Status,Priority,Project,Created,Updated,Tags\n"
	if _, err := file.WriteString(header); err != nil {
		return errors.New(i18n.T("error.failedToWriteFile", map[string]interface{}{"Error": err}))
	}

	// Create project name map
	projectNames := make(map[string]string)
	for _, project := range exportData.Projects {
		projectNames[project.ID] = project.Name
	}

	// Create task tag map
	taskTagMap := make(map[string][]string)
	for _, taskTag := range exportData.TaskTags {
		taskTagMap[taskTag.TaskID] = append(taskTagMap[taskTag.TaskID], taskTag.TagID)
	}

	// Create tag name map
	tagNames := make(map[string]string)
	for _, tag := range exportData.Tags {
		tagNames[tag.ID] = tag.Name
	}

	// Write task data
	for _, task := range exportData.Tasks {
		projectName := ""
		if task.ProjeID != "" {
			projectName = projectNames[task.ProjeID]
		}

		// Build tags string
		taskTagNames := []string{}
		for _, tagID := range taskTagMap[task.ID] {
			if tagName, exists := tagNames[tagID]; exists {
				taskTagNames = append(taskTagNames, tagName)
			}
		}
		tagsStr := ""
		if len(taskTagNames) > 0 {
			tagsStr = "\"" + fmt.Sprintf("%v", taskTagNames) + "\""
		}

		// Escape CSV values
		title := escapeCSVValue(task.Title)
		description := escapeCSVValue(task.Description)

		line := fmt.Sprintf("%s,%s,%s,%s,%s,%s,%s,%s,%s\n",
			task.ID,
			title,
			description,
			task.Status,
			task.Priority,
			escapeCSVValue(projectName),
			task.CreatedAt.Format(time.RFC3339),
			task.UpdatedAt.Format(time.RFC3339),
			tagsStr,
		)

		if _, err := file.WriteString(line); err != nil {
			return errors.New(i18n.T("error.failedToWriteFile", map[string]interface{}{"Error": err}))
		}
	}

	return nil
}

// escapeCSVValue escapes a string value for CSV
func escapeCSVValue(value string) string {
	if value == "" {
		return ""
	}
	// If value contains comma, quote, or newline, wrap in quotes and escape internal quotes
	needsQuoting := false
	for _, char := range value {
		if char == ',' || char == '"' || char == '\n' || char == '\r' {
			needsQuoting = true
			break
		}
	}

	if needsQuoting {
		// Escape internal quotes by doubling them
		escaped := ""
		for _, char := range value {
			if char == '"' {
				escaped += "\"\""
			} else {
				escaped += string(char)
			}
		}
		return "\"" + escaped + "\""
	}

	return value
}

// validateExportDataOptions rejects the options of the data of an export that
// cannot be worked with
func (iy *IsYonetici) validateExportDataOptions(options ExportOptions) error {
	if options.DateRange != nil {
		if options.DateRange.From != nil && options.DateRange.To != nil {
			if options.DateRange.From.After(*options.DateRange.To) {
				return invalidInput("error.invalidDateRange", nil)
			}
		}
	}

	return nil
}

// validateExportFileOptions rejects the options of an export that cannot be worked
// with: the data of it, and the file it is written to
func (iy *IsYonetici) validateExportFileOptions(options ExportOptions) error {
	if options.OutputPath == "" {
		return invalidInput("error.outputPathRequired", nil)
	}

	if options.Format != "" && options.Format != "json" && options.Format != "csv" {
		return invalidInput("error.invalidFormat", map[string]interface{}{"Format": options.Format})
	}

	return iy.validateExportDataOptions(options)
}

// exportTaskTagAssociations exports task-tag associations
func (iy *IsYonetici) exportTaskTagAssociations(ctx context.Context, tasks []*Gorev) ([]TaskTagAssociation, error) {
	taskTags := []TaskTagAssociation{}

	for _, task := range tasks {
		if task.Tags != nil {
			for _, tag := range task.Tags {
				taskTags = append(taskTags, TaskTagAssociation{
					TaskID: task.ID,
					TagID:  tag.ID,
				})
			}
		}
	}

	return taskTags, nil
}

// exportTaskDependencies exports task dependencies
func (iy *IsYonetici) exportTaskDependencies(ctx context.Context, tasks []*Gorev) ([]*Baglanti, error) {
	// Create a map of task IDs for filtering
	taskIDMap := make(map[string]bool)
	for _, task := range tasks {
		taskIDMap[task.ID] = true
	}

	// Get dependencies for each task and combine them
	dependencies := []*Baglanti{}
	for _, task := range tasks {
		taskDeps, err := iy.veriYonetici.BaglantilariGetir(ctx, task.ID)
		if err != nil {
			continue // Skip on error
		}
		dependencies = append(dependencies, taskDeps...)
	}

	// Filter dependencies to only include those between exported tasks. The lookup
	// of a task returns every link that names it, so a link between two exported
	// tasks came back twice: it is kept once.
	filteredDependencies := []*Baglanti{}
	seen := make(map[string]bool)
	for _, dep := range dependencies {
		if seen[dep.ID] || !taskIDMap[dep.SourceID] || !taskIDMap[dep.TargetID] {
			continue
		}
		seen[dep.ID] = true
		filteredDependencies = append(filteredDependencies, dep)
	}

	return filteredDependencies, nil
}

// exportAIContext exports AI context data
func (iy *IsYonetici) exportAIContext(ctx context.Context, tasks []*Gorev) ([]*AIInteraction, error) {
	// Create a map of task IDs for filtering
	taskIDMap := make(map[string]bool)
	for _, task := range tasks {
		taskIDMap[task.ID] = true
	}

	// This would require implementing GetAIInteractions in AIContextYonetici
	// For now, return empty slice
	return []*AIInteraction{}, nil
}

// ImportData imports data from a file according to the given options
func (iy *IsYonetici) ImportData(ctx context.Context, options ImportOptions) (*ImportResult, error) {
	if iy.veriYonetici == nil {
		return nil, errors.New(i18n.T("error.dataManagerNotInitialized", nil))
	}

	if err := iy.validateImportOptions(options); err != nil {
		return nil, err
	}

	importData, err := iy.loadImportData(options.FilePath)
	if err != nil {
		return nil, err
	}

	if err := iy.validateImportData(importData); err != nil {
		return nil, err
	}

	result := &ImportResult{
		Success:       true,
		TotalTasks:    len(importData.Tasks),
		TotalProjects: len(importData.Projects),
		Conflicts:     []ConflictResolution{},
		Errors:        []string{},
		Warnings:      []string{},
	}

	// The ID in the workspace of every record in the file
	plan := yeniImportPlan(importData, options)
	iy.sablonlariPlanla(ctx, importData.Templates, options, plan)

	// A dry run reports what an import would run into; it changes nothing
	if options.DryRun {
		conflicts, err := iy.analyzeImportConflicts(ctx, importData, options, plan)
		if err != nil {
			return nil, errors.New(i18n.T("error.failedToAnalyzeConflicts", map[string]interface{}{"Error": err}))
		}
		result.Conflicts = conflicts
		return result, nil
	}

	// The data manager offers no way to run its methods in one transaction (each of
	// them writes on the pooled connection it gets, and some open a transaction of
	// their own), so the import runs step by step: a step that fails is reported in
	// result.Errors and leaves what the steps before it wrote.

	// Import in the order of the references between the records: a task names its
	// project, a task-tag link names its task and its tag, a dependency names its
	// two tasks
	if len(importData.Projects) > 0 {
		imported, conflicts, err := iy.importProjects(ctx, importData.Projects, options, plan)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("Projects: %v", err))
			result.Success = false
		} else {
			result.ImportedProjects = imported
			result.Conflicts = append(result.Conflicts, conflicts...)
		}
	}

	if len(importData.Tags) > 0 {
		imported, err := iy.importTags(ctx, importData.Tags, plan)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("Tags: %v", err))
			result.Success = false
		} else {
			result.ImportedTags = imported
		}
	}

	if len(importData.Templates) > 0 {
		imported, conflicts, err := iy.importTemplates(ctx, importData.Templates, options, plan)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("Templates: %v", err))
			result.Success = false
		} else {
			result.ImportedTemplates = imported
			result.Conflicts = append(result.Conflicts, conflicts...)
		}
	}

	// The tasks the import created or overwrote: the file defines their tags
	importedTasks := []string{}
	if len(importData.Tasks) > 0 {
		imported, conflicts, err := iy.importTasks(ctx, importData.Tasks, options, plan)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("Tasks: %v", err))
			result.Success = false
		} else {
			importedTasks = imported
			result.ImportedTasks = len(imported)
			result.Conflicts = append(result.Conflicts, conflicts...)
		}
	}

	if len(importedTasks) > 0 {
		if err := iy.importTaskTagAssociations(ctx, importData.TaskTags, plan, importedTasks); err != nil {
			result.Warnings = append(result.Warnings, fmt.Sprintf("Task-Tag associations: %v", err))
		}
	}

	if len(importData.Dependencies) > 0 {
		if err := iy.importDependencies(ctx, importData.Dependencies, plan); err != nil {
			result.Warnings = append(result.Warnings, fmt.Sprintf("Dependencies: %v", err))
		}
	}

	return result, nil
}

// importPlan holds, for one import, the record in the workspace of every record in
// the file, by the ID the record has in the file. With preserved IDs a project, a
// template or a task keeps its ID; otherwise each of them gets a new ID, chosen
// before anything is written so that a task can name its parent. A template that
// the workspace has under the same alias keeps the ID of that template. A tag is
// matched by its name, so its record in the workspace is the tag with that name.
type importPlan struct {
	projects  map[string]string
	templates map[string]string
	tasks     map[string]string
	tags      map[string]*Etiket
}

// tabanID returns the ID in the workspace of the template that a template of the
// file names as its base: the base under the ID it got in the workspace when the
// file holds it, else the base of the template in the workspace that the template
// matched by alias, else none.
func (p *importPlan) tabanID(base *string, eslesen *GorevTemplate) *string {
	if base == nil {
		return nil
	}
	if id, ok := p.templates[*base]; ok {
		return &id
	}
	if eslesen != nil {
		return eslesen.BaseTemplateID
	}
	return nil
}

// idInWorkspace is the ID a record of the file gets in the workspace: its own when
// the IDs are preserved, a new one otherwise
func idInWorkspace(id string, options ImportOptions) string {
	if options.PreserveIDs {
		return id
	}
	return uuid.New().String()
}

// yeniImportPlan gives every project and task in the file its ID in the workspace.
// The templates get theirs from sablonlariPlanla, and the tags are added to the
// plan as they are matched by name.
func yeniImportPlan(importData *ExportFormat, options ImportOptions) *importPlan {
	plan := &importPlan{
		projects:  make(map[string]string, len(importData.Projects)),
		templates: make(map[string]string, len(importData.Templates)),
		tasks:     make(map[string]string, len(importData.Tasks)),
		tags:      make(map[string]*Etiket, len(importData.Tags)),
	}
	for _, project := range importData.Projects {
		plan.projects[project.ID] = idInWorkspace(project.ID, options)
	}
	for _, task := range importData.Tasks {
		plan.tasks[task.ID] = idInWorkspace(task.ID, options)
	}

	return plan
}

// sablonlariPlanla gives every template of the file its ID in the workspace. A
// template is known by its alias in its language: the database allows one template
// per alias and language, so the template of the file takes the ID of the one the
// workspace has, active or not. A template without an alias, and one the workspace
// does not have, takes the ID the options give it.
func (iy *IsYonetici) sablonlariPlanla(ctx context.Context, templates []*GorevTemplate, options ImportOptions, plan *importPlan) {
	for _, template := range templates {
		id := idInWorkspace(template.ID, options)
		if template.Alias != "" {
			if eslesen, err := iy.veriYonetici.TemplateAliasVeDilIleGetir(ctx, template.Alias, template.LanguageCode); err == nil && eslesen != nil {
				id = eslesen.ID
			}
		}
		plan.templates[template.ID] = id
	}
}

// mevcutKayitlar looks every record of the file up in the workspace under the ID the
// plan gives it. It returns, by the ID the record has in the file, the records that
// exist already. A lookup that fails counts as a missing record: writing the record
// reports why, if it cannot be written.
func mevcutKayitlar[T any](ctx context.Context, kayitlar []*T, ids map[string]string, idOf func(*T) string, getir func(context.Context, string) (*T, error)) map[string]*T {
	mevcut := make(map[string]*T, len(kayitlar))
	for _, kayit := range kayitlar {
		id := idOf(kayit)
		if existing, err := getir(ctx, ids[id]); err == nil && existing != nil {
			mevcut[id] = existing
		}
	}

	return mevcut
}

// cakismaKarari says what happens to a record of the file that exists in the
// workspace already, as the conflict resolution of the options says: it is
// overwritten through uzerineYaz, skipped, or reported for a decision. It returns
// whether the record counts as imported.
func cakismaKarari(tur string, existing, incoming interface{}, options ImportOptions, uzerineYaz func() error) (bool, ConflictResolution, error) {
	cakisma := ConflictResolution{Type: tur, Existing: existing, Incoming: incoming}

	switch options.ConflictResolution {
	case "overwrite":
		if err := uzerineYaz(); err != nil {
			return false, cakisma, err
		}
		cakisma.Resolution = "overwrite"
		cakisma.NewValue = incoming
		return true, cakisma, nil
	case "prompt":
		cakisma.Resolution = "prompt"
	default:
		cakisma.Resolution = "skip"
	}

	return false, cakisma, nil
}

// loadImportData loads and parses the import file. A file that is not there and a
// file that is not JSON are the fault of the caller, like the options are.
func (iy *IsYonetici) loadImportData(filePath string) (*ExportFormat, error) {
	// Normalize input path (expand ~ and resolve relative paths)
	normalizedPath, err := NormalizePath(filePath)
	if err != nil {
		return nil, invalidInput("error.invalidFilePath", map[string]interface{}{"Error": err})
	}

	file, err := os.Open(normalizedPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, invalidInput("error.fileNotFound", map[string]interface{}{"Path": normalizedPath})
		}
		return nil, errors.New(i18n.T("error.failedToOpenFile", map[string]interface{}{"Path": normalizedPath, "Error": err}))
	}
	defer func() {
		if cerr := file.Close(); cerr != nil {
			fmt.Printf("Warning: failed to close file %s: %v\n", normalizedPath, cerr)
		}
	}()

	var importData ExportFormat
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&importData); err != nil {
		return nil, invalidInput("error.failedToDecodeJSON", map[string]interface{}{"Error": err})
	}

	return &importData, nil
}

// validateImportOptions rejects the options an import cannot work with
func (iy *IsYonetici) validateImportOptions(options ImportOptions) error {
	if options.FilePath == "" {
		return invalidInput("error.filePathRequired", nil)
	}

	// Merging is the only mode an import has: an import never replaces the data of
	// the workspace
	if options.ImportMode != "" && options.ImportMode != "merge" {
		return invalidInput("error.invalidImportMode", map[string]interface{}{"Mode": options.ImportMode})
	}

	if options.ConflictResolution != "" &&
		options.ConflictResolution != "skip" &&
		options.ConflictResolution != "overwrite" &&
		options.ConflictResolution != "prompt" {
		return invalidInput("error.invalidConflictResolution", map[string]interface{}{"Resolution": options.ConflictResolution})
	}

	return nil
}

// validateImportData validates the structure of import data
func (iy *IsYonetici) validateImportData(importData *ExportFormat) error {
	if importData.Version == "" {
		return invalidInput("error.missingVersion", nil)
	}

	// Validate that all task project references exist in projects list
	projectIDMap := make(map[string]bool)
	for _, project := range importData.Projects {
		projectIDMap[project.ID] = true
	}

	for _, task := range importData.Tasks {
		if task.ProjeID != "" && !projectIDMap[task.ProjeID] {
			return invalidInput("error.invalidTaskProjectReference",
				map[string]interface{}{"TaskID": task.ID, "ProjectID": task.ProjeID})
		}
	}

	// Validate that all task-tag references exist
	taskIDMap := make(map[string]bool)
	for _, task := range importData.Tasks {
		taskIDMap[task.ID] = true
	}

	tagIDMap := make(map[string]bool)
	for _, tag := range importData.Tags {
		tagIDMap[tag.ID] = true
	}

	for _, taskTag := range importData.TaskTags {
		if !taskIDMap[taskTag.TaskID] {
			return invalidInput("error.invalidTaskTagTaskReference",
				map[string]interface{}{"TaskID": taskTag.TaskID})
		}
		if !tagIDMap[taskTag.TagID] {
			return invalidInput("error.invalidTaskTagTagReference",
				map[string]interface{}{"TagID": taskTag.TagID})
		}
	}

	// Validate dependencies
	for _, dep := range importData.Dependencies {
		if !taskIDMap[dep.SourceID] {
			return invalidInput("error.invalidDependencySourceReference",
				map[string]interface{}{"SourceID": dep.SourceID})
		}
		if !taskIDMap[dep.TargetID] {
			return invalidInput("error.invalidDependencyTargetReference",
				map[string]interface{}{"TargetID": dep.TargetID})
		}
	}

	return nil
}

// analyzeImportConflicts reports what an import would run into: every project,
// template and task of the file that exists in the workspace already, with what
// would happen to it. Nothing is written.
func (iy *IsYonetici) analyzeImportConflicts(ctx context.Context, importData *ExportFormat, options ImportOptions, plan *importPlan) ([]ConflictResolution, error) {
	conflicts := []ConflictResolution{}
	hicbirSeyYazmaz := func() error { return nil }

	projeler := mevcutKayitlar(ctx, importData.Projects, plan.projects, func(project *Proje) string { return project.ID }, iy.veriYonetici.ProjeGetir)
	for _, project := range importData.Projects {
		if existing, ok := projeler[project.ID]; ok {
			_, cakisma, _ := cakismaKarari("project", existing, project, options, hicbirSeyYazmaz)
			conflicts = append(conflicts, cakisma)
		}
	}

	sablonlar := mevcutKayitlar(ctx, importData.Templates, plan.templates, func(template *GorevTemplate) string { return template.ID }, iy.veriYonetici.TemplateGetir)
	for _, template := range importData.Templates {
		if existing, ok := sablonlar[template.ID]; ok {
			_, cakisma, _ := cakismaKarari("template", existing, template, options, hicbirSeyYazmaz)
			conflicts = append(conflicts, cakisma)
		}
	}

	gorevler := mevcutKayitlar(ctx, importData.Tasks, plan.tasks, func(task *Gorev) string { return task.ID }, iy.veriYonetici.GorevGetir)
	for _, task := range importData.Tasks {
		if existing, ok := gorevler[task.ID]; ok {
			_, cakisma, _ := cakismaKarari("task", existing, task, options, hicbirSeyYazmaz)
			conflicts = append(conflicts, cakisma)
		}
	}

	return conflicts, nil
}

// importProjects imports the projects of the file under the IDs the plan gives
// them. A project that exists already is skipped, overwritten or reported for a
// decision, as the conflict resolution says.
func (iy *IsYonetici) importProjects(ctx context.Context, projects []*Proje, options ImportOptions, plan *importPlan) (int, []ConflictResolution, error) {
	imported := 0
	conflicts := []ConflictResolution{}
	mevcut := mevcutKayitlar(ctx, projects, plan.projects, func(project *Proje) string { return project.ID }, iy.veriYonetici.ProjeGetir)

	for _, project := range projects {
		existing := mevcut[project.ID]
		project.ID = plan.projects[project.ID]
		// The project belongs to the workspace that imports it, not to the one of the file
		project.WorkspaceID = iy.workspaceID

		if existing != nil {
			yazildi, cakisma, err := cakismaKarari("project", existing, project, options, func() error {
				return iy.veriYonetici.ProjeGuncelle(ctx, project)
			})
			if err != nil {
				return imported, conflicts, err
			}
			conflicts = append(conflicts, cakisma)
			if !yazildi {
				continue
			}
		} else if err := iy.veriYonetici.ProjeKaydet(ctx, project); err != nil {
			return imported, conflicts, err
		}

		imported++
	}

	return imported, conflicts, nil
}

// importTags matches every tag of the file by its name, creating the tag when the
// workspace has no tag with that name, and records the tag in the workspace in the
// plan. A tag has nothing but its name, so a tag that exists already is the tag of
// the file: there is nothing to skip or to overwrite. A tag without a name cannot
// be matched and gets no entry in the plan.
func (iy *IsYonetici) importTags(ctx context.Context, tags []*Etiket, plan *importPlan) (int, error) {
	imported := 0

	for _, tag := range tags {
		// EtiketleriGetirVeyaOlustur handles duplicates by name
		matched, err := iy.veriYonetici.EtiketleriGetirVeyaOlustur(ctx, []string{tag.Name})
		if err != nil {
			return imported, err
		}
		if len(matched) == 0 {
			continue
		}
		plan.tags[tag.ID] = matched[0]
		imported++
	}

	return imported, nil
}

// importTemplates imports the templates of the file under the IDs the plan gives
// them. A template that exists already is skipped, overwritten or reported for a
// decision, as the conflict resolution says.
func (iy *IsYonetici) importTemplates(ctx context.Context, templates []*GorevTemplate, options ImportOptions, plan *importPlan) (int, []ConflictResolution, error) {
	imported := 0
	conflicts := []ConflictResolution{}
	mevcut := mevcutKayitlar(ctx, templates, plan.templates, func(template *GorevTemplate) string { return template.ID }, iy.veriYonetici.TemplateGetir)

	for _, template := range templates {
		existing := mevcut[template.ID]
		// A template names its base under the ID it got in the workspace
		template.BaseTemplateID = plan.tabanID(template.BaseTemplateID, existing)
		template.ID = plan.templates[template.ID]

		if existing != nil {
			yazildi, cakisma, err := cakismaKarari("template", existing, template, options, func() error {
				return iy.veriYonetici.TemplateGuncelle(ctx, template)
			})
			if err != nil {
				return imported, conflicts, err
			}
			conflicts = append(conflicts, cakisma)
			if !yazildi {
				continue
			}
		} else if err := iy.veriYonetici.TemplateOlustur(ctx, template); err != nil {
			return imported, conflicts, err
		}

		imported++
	}

	return imported, conflicts, nil
}

// referansYoksaNULL returns the value an update gives a column that names a record
// when there is no record to name: NULL, which the database accepts, where an
// empty string would be checked against the table the column refers to
func referansYoksaNULL(id string) interface{} {
	if id == "" {
		return nil
	}
	return id
}

// ustGorevleriOnce returns the tasks with every task after its parent in the
// file: the database requires the parent of a task to exist when the task is
// written, and an export lists the newest task first, which is the subtask.
// Tasks that are not subtasks of each other keep their order.
func ustGorevleriOnce(tasks []*Gorev) []*Gorev {
	byID := make(map[string]*Gorev, len(tasks))
	for _, task := range tasks {
		byID[task.ID] = task
	}

	sirali := make([]*Gorev, 0, len(tasks))
	eklendi := make(map[string]bool, len(tasks))
	var ekle func(task *Gorev)
	ekle = func(task *Gorev) {
		if eklendi[task.ID] {
			return
		}
		eklendi[task.ID] = true
		if parent, ok := byID[task.ParentID]; ok {
			ekle(parent)
		}
		sirali = append(sirali, task)
	}
	for _, task := range tasks {
		ekle(task)
	}

	return sirali
}

// importTasks imports the tasks of the file under the IDs the plan gives them and
// returns the IDs in the workspace of the tasks it created or overwrote. A task
// names its project and its parent under the ID they got in the workspace; an
// entry of the project mapping of the options wins over the project of the file.
// A task that exists already is skipped, overwritten or reported for a decision,
// as the conflict resolution says.
func (iy *IsYonetici) importTasks(ctx context.Context, tasks []*Gorev, options ImportOptions, plan *importPlan) ([]string, []ConflictResolution, error) {
	imported := []string{}
	conflicts := []ConflictResolution{}
	mevcut := mevcutKayitlar(ctx, tasks, plan.tasks, func(task *Gorev) string { return task.ID }, iy.veriYonetici.GorevGetir)

	for _, task := range ustGorevleriOnce(tasks) {
		existing := mevcut[task.ID]
		task.ID = plan.tasks[task.ID]
		// The task belongs to the workspace that imports it, not to the one of the file
		task.WorkspaceID = iy.workspaceID

		if task.ProjeID != "" {
			if mapped, ok := options.ProjectMapping[task.ProjeID]; ok {
				task.ProjeID = mapped
			} else if mapped, ok := plan.projects[task.ProjeID]; ok {
				task.ProjeID = mapped
			}
		}
		if parentID, ok := plan.tasks[task.ParentID]; ok {
			task.ParentID = parentID
		}

		if existing != nil {
			yazildi, cakisma, err := cakismaKarari("task", existing, task, options, func() error {
				return iy.veriYonetici.GorevGuncelle(ctx, task.ID, map[string]interface{}{
					"title":       task.Title,
					"description": task.Description,
					"status":      task.Status,
					"priority":    task.Priority,
					"project_id":  referansYoksaNULL(task.ProjeID),
					"parent_id":   referansYoksaNULL(task.ParentID),
					"due_date":    task.DueDate,
				})
			})
			if err != nil {
				return imported, conflicts, err
			}
			conflicts = append(conflicts, cakisma)
			if !yazildi {
				continue
			}
		} else if err := iy.veriYonetici.GorevKaydet(ctx, task); err != nil {
			return imported, conflicts, err
		}

		imported = append(imported, task.ID)
	}

	return imported, conflicts, nil
}

// importTaskTagAssociations gives every task the import created or overwrote the
// tags the file links it to, and no others. A task the import skipped keeps its
// tags.
func (iy *IsYonetici) importTaskTagAssociations(ctx context.Context, taskTags []TaskTagAssociation, plan *importPlan, importedTasks []string) error {
	etiketler := make(map[string][]*Etiket, len(importedTasks))
	for _, taskTag := range taskTags {
		etiket := plan.tags[taskTag.TagID]
		if etiket == nil {
			continue // a tag without a name (see importTags)
		}
		taskID := plan.tasks[taskTag.TaskID]
		etiketler[taskID] = append(etiketler[taskID], etiket)
	}

	for _, taskID := range importedTasks {
		if err := iy.veriYonetici.GorevEtiketleriniAyarla(ctx, taskID, etiketler[taskID]); err != nil {
			return err
		}
	}

	return nil
}

// importDependencies imports the dependencies between the tasks of the file, under
// the IDs the tasks got in the workspace. A dependency that exists already is
// left as it is, so that a file can be imported again.
func (iy *IsYonetici) importDependencies(ctx context.Context, dependencies []*Baglanti, plan *importPlan) error {
	for _, dep := range dependencies {
		sourceID := plan.tasks[dep.SourceID]
		targetID := plan.tasks[dep.TargetID]

		// Verify both tasks exist
		source, err := iy.veriYonetici.GorevGetir(ctx, sourceID)
		if err != nil || source == nil {
			continue // Skip if source task doesn't exist
		}

		target, err := iy.veriYonetici.GorevGetir(ctx, targetID)
		if err != nil || target == nil {
			continue // Skip if target task doesn't exist
		}

		baglantilar, err := iy.veriYonetici.BaglantilariGetir(ctx, sourceID)
		if err != nil {
			return errors.New(i18n.TFetchFailed(i18n.FromContext(ctx), "dependency", err))
		}
		if baglantiVar(baglantilar, sourceID, targetID, dep.ConnectionType) {
			continue
		}

		newDep := &Baglanti{
			ID:             uuid.New().String(),
			SourceID:       sourceID,
			TargetID:       targetID,
			ConnectionType: dep.ConnectionType,
		}
		if err := iy.veriYonetici.BaglantiEkle(ctx, newDep); err != nil {
			return errors.New(i18n.TAddFailed(i18n.FromContext(ctx), "dependency", err))
		}
	}

	return nil
}

// baglantiVar tells whether the dependencies hold a link of the given type from
// the source to the target
func baglantiVar(baglantilar []*Baglanti, sourceID, targetID, connectionType string) bool {
	for _, baglanti := range baglantilar {
		if baglanti.SourceID == sourceID && baglanti.TargetID == targetID && baglanti.ConnectionType == connectionType {
			return true
		}
	}
	return false
}
