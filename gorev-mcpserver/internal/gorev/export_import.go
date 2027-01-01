package gorev

import (
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/msenol/gorev/internal/atomicfile"
	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/i18n"
)

// NormalizePath normalizes a file path by expanding home directory (~) and
// converting relative paths to absolute paths. The home directory is the one of
// the process, HOME: the daemon directory and the default database read it there
func NormalizePath(path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("path cannot be empty")
	}

	// Expand home directory (~)
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("failed to get home directory: %w", err)
		}
		path = filepath.Join(home, path[2:])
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
	ImportMode         string            `json:"import_mode"`         // merge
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

// DateRange represents a date range for filtering
type DateRange struct {
	From *time.Time `json:"from,omitempty"`
	To   *time.Time `json:"to,omitempty"`
}

// ConflictResolution represents conflicts during import
type ConflictResolution struct {
	Type       string      `json:"type"` // project, template, task
	Existing   interface{} `json:"existing"`
	Incoming   interface{} `json:"incoming"`
	Resolution string      `json:"resolution"` // skip, overwrite, prompt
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
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.dataManagerNotInitialized", nil))
	}

	if err := iy.validateExportDataOptions(ctx, options); err != nil {
		return nil, err
	}

	semaSurumu, err := iy.veriYonetici.SemaSurumu(ctx)
	if err != nil {
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.schemaVersionFailed", map[string]interface{}{"Error": err}))
	}

	exportData := &ExportFormat{
		Version: BuildVersion(),
		Metadata: ExportMetadata{
			ExportDate:      time.Now(),
			GorevVersion:    BuildVersion(),
			DatabaseVersion: semaSurumu,
			ExportedBy:      "gorev_export",
			Description:     i18n.TWithLang(i18n.FromContext(ctx), "export.generatedDescription", nil),
		},
	}

	// Export projects using IsYonetici method
	projects, err := iy.ProjeListele(ctx)
	if err != nil {
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.failedToExportProjects", map[string]interface{}{"Error": err}))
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
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.failedToExportTasks", map[string]interface{}{"Error": err}))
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
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.failedToExportTaskTags", map[string]interface{}{"Error": err}))
	}
	exportData.TaskTags = taskTags

	// Export dependencies if requested
	if options.IncludeDependencies {
		dependencies, err := iy.exportTaskDependencies(ctx, filteredTasks)
		if err != nil {
			return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.failedToExportDependencies", map[string]interface{}{"Error": err}))
		}
		exportData.Dependencies = dependencies
	}

	// Export templates if requested
	if options.IncludeTemplates {
		templates, err := iy.veriYonetici.TemplateListele(ctx, "")
		if err != nil {
			return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.failedToExportTemplates", map[string]interface{}{"Error": err}))
		}
		exportData.Templates = templates
	}

	// Export AI context if requested
	if options.IncludeAIContext {
		aiContext, err := iy.exportAIContext(ctx, filteredTasks)
		if err != nil {
			return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.failedToExportAIContext", map[string]interface{}{"Error": err}))
		}
		exportData.AIContext = aiContext
	}

	return exportData, nil
}

// SaveExportToFile saves export data to a file
func (iy *IsYonetici) SaveExportToFile(ctx context.Context, exportData *ExportFormat, options ExportOptions) error {
	if err := iy.validateExportFileOptions(ctx, options); err != nil {
		return err
	}

	// Normalize output path (expand ~ and resolve relative paths)
	outputPath, err := NormalizePath(options.OutputPath)
	if err != nil {
		return invalidInput(ctx, "error.invalidOutputPath", map[string]interface{}{"Error": err})
	}

	// Ensure output directory exists
	outputDir := filepath.Dir(outputPath)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("%s: %w", i18n.TWithLang(i18n.FromContext(ctx), "error.failedToCreateDirectory", map[string]interface{}{"Path": outputDir}), err)
	}

	switch options.Format {
	case "json", "":
		return iy.saveAsJSON(ctx, exportData, outputPath)
	case "csv":
		return iy.saveAsCSV(ctx, exportData, outputPath)
	default:
		return invalidInput(ctx, "error.unsupportedExportFormat", map[string]interface{}{"Format": options.Format})
	}
}

// saveExportFile writes the export to the path through a file staged next to it:
// a failed export leaves what was at the path, and nothing reads half of a file. A
// writer says itself what it could not write.
func (iy *IsYonetici) saveExportFile(ctx context.Context, outputPath string, write func(io.Writer) error) error {
	staged, err := atomicfile.Stage(outputPath)
	if err != nil {
		return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.failedToCreateFile", map[string]interface{}{"Path": outputPath, "Error": err}))
	}

	if err := staged.Finish(write(staged)); err != nil {
		staged.Discard()
		return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.failedToWriteFile", map[string]interface{}{"Path": outputPath, "Error": err}))
	}
	if err := staged.Commit(); err != nil {
		return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.failedToSaveFile", map[string]interface{}{"Path": outputPath, "Error": err}))
	}

	return nil
}

// saveAsJSON saves export data as JSON
func (iy *IsYonetici) saveAsJSON(ctx context.Context, exportData *ExportFormat, outputPath string) error {
	return iy.saveExportFile(ctx, outputPath, func(w io.Writer) error {
		encoder := json.NewEncoder(w)
		encoder.SetIndent("", "  ")
		return encoder.Encode(exportData)
	})
}

// csvColumns is the header of a CSV export
var csvColumns = []string{"ID", "Title", "Description", "Status", "Priority", "Project", "Created", "Updated", "Tags"}

// csvRows is the export as rows for a spreadsheet: one row per task, with the name
// of its project and the names of its tags in alphabetical order, separated by a
// semicolon
func csvRows(exportData *ExportFormat) [][]string {
	projectNames := make(map[string]string)
	for _, project := range exportData.Projects {
		projectNames[project.ID] = project.Name
	}
	tagNames := make(map[string]string)
	for _, tag := range exportData.Tags {
		tagNames[tag.ID] = tag.Name
	}
	tagIDsOf := make(map[string][]string)
	for _, taskTag := range exportData.TaskTags {
		tagIDsOf[taskTag.TaskID] = append(tagIDsOf[taskTag.TaskID], taskTag.TagID)
	}

	rows := [][]string{csvColumns}
	for _, task := range exportData.Tasks {
		names := make([]string, 0, len(tagIDsOf[task.ID]))
		for _, tagID := range tagIDsOf[task.ID] {
			names = append(names, tagNames[tagID])
		}
		slices.Sort(names)

		rows = append(rows, []string{
			task.ID, task.Title, task.Description, task.Status, task.Priority,
			projectNames[task.ProjeID],
			task.CreatedAt.Format(time.RFC3339), task.UpdatedAt.Format(time.RFC3339),
			strings.Join(names, ";"),
		})
	}

	return rows
}

// saveAsCSV saves the tasks of the export as CSV
func (iy *IsYonetici) saveAsCSV(ctx context.Context, exportData *ExportFormat, outputPath string) error {
	return iy.saveExportFile(ctx, outputPath, func(w io.Writer) error {
		return csv.NewWriter(w).WriteAll(csvRows(exportData))
	})
}

// validateExportDataOptions rejects the options of the data of an export that
// cannot be worked with
func (iy *IsYonetici) validateExportDataOptions(ctx context.Context, options ExportOptions) error {
	if options.DateRange != nil {
		if options.DateRange.From != nil && options.DateRange.To != nil {
			if options.DateRange.From.After(*options.DateRange.To) {
				return invalidInput(ctx, "error.invalidDateRange", nil)
			}
		}
	}

	return nil
}

// validateExportFileOptions rejects the options of an export that cannot be worked
// with: the data of it, and the file it is written to
func (iy *IsYonetici) validateExportFileOptions(ctx context.Context, options ExportOptions) error {
	if options.OutputPath == "" {
		return invalidInput(ctx, "error.outputPathRequired", nil)
	}

	if options.Format != "" && options.Format != "json" && options.Format != "csv" {
		return invalidInput(ctx, "error.invalidFormat", map[string]interface{}{"Format": options.Format})
	}

	return iy.validateExportDataOptions(ctx, options)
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

// exportAIContext lists the AI interactions about the exported tasks
func (iy *IsYonetici) exportAIContext(ctx context.Context, tasks []*Gorev) ([]*AIInteraction, error) {
	gorevIDleri := make([]string, len(tasks))
	for i, task := range tasks {
		gorevIDleri[i] = task.ID
	}

	return iy.veriYonetici.GorevAIInteraksiyonlariGetir(ctx, gorevIDleri)
}

// ImportData imports data from a file according to the given options
func (iy *IsYonetici) ImportData(ctx context.Context, options ImportOptions) (*ImportResult, error) {
	if iy.veriYonetici == nil {
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.dataManagerNotInitialized", nil))
	}

	if err := iy.validateImportOptions(ctx, options); err != nil {
		return nil, err
	}

	importData, err := iy.loadImportData(ctx, options.FilePath)
	if err != nil {
		return nil, err
	}

	if err := iy.validateImportData(ctx, importData); err != nil {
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
	plan, err := iy.importPlani(ctx, importData, options)
	if err != nil {
		return nil, err
	}

	// A dry run reports what an import would run into; it changes nothing
	if options.DryRun {
		conflicts, err := iy.analyzeImportConflicts(ctx, importData, options, plan)
		if err != nil {
			return nil, err
		}
		result.Conflicts = conflicts
		return result, nil
	}

	// The import runs in one transaction, on a copy of the data manager which
	// reads and writes in it: a step which fails is reported in result.Errors
	// and the transaction is rolled back, so the steps before it leave
	// nothing behind. The methods the steps call join the transaction
	// instead of committing their own.
	clone, commit, rollback, err := iy.veriYonetici.TransaksiyonBaslat(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin the import transaction: %w", err)
	}
	kopya := YeniIsYoneticiWithWorkspaceID(clone, iy.workspaceID)

	// In the order of the references between the records: a task names its project,
	// a task-tag link names its task and its tag, a dependency names its two tasks.
	// A step that fails is named in the language of the request
	mesaj := func(key string, err error) string {
		return i18n.TWithLang(i18n.FromContext(ctx), key, map[string]interface{}{"Error": err})
	}

	// The counts are the import's own until the transaction commits: they
	// are published in the result only then, so a rolled-back import reports
	// nothing written. A required step which fails ends the import there:
	// what follows would only write work the rollback undoes.
	var ithalProjeler, ithalEtiketler, ithalTemplateler, ithalGorevler int

	if result.Success {
		imported, conflicts, err := kopya.importProjects(ctx, importData.Projects, options, plan)
		if err != nil {
			result.Errors = append(result.Errors, mesaj("import.projectsFailed", err))
			result.Success = false
		} else {
			ithalProjeler = imported
			result.Conflicts = append(result.Conflicts, conflicts...)
		}
	}

	if result.Success {
		imported, err := kopya.importTags(ctx, importData.Tags, plan)
		if err != nil {
			result.Errors = append(result.Errors, mesaj("import.tagsFailed", err))
			result.Success = false
		} else {
			ithalEtiketler = imported
		}
	}

	if result.Success {
		imported, conflicts, err := kopya.importTemplates(ctx, importData.Templates, options, plan)
		if err != nil {
			result.Errors = append(result.Errors, mesaj("import.templatesFailed", err))
			result.Success = false
		} else {
			ithalTemplateler = imported
			result.Conflicts = append(result.Conflicts, conflicts...)
		}
	}

	// The tasks the import created and the ones it overwrote: the file defines their tags
	var olusturulan, uzerineYazilan []string
	if result.Success {
		var conflicts []ConflictResolution
		var gorevHatasi error
		olusturulan, uzerineYazilan, conflicts, gorevHatasi = kopya.importTasks(ctx, importData.Tasks, options, plan)
		if gorevHatasi != nil {
			result.Errors = append(result.Errors, mesaj("import.tasksFailed", gorevHatasi))
			result.Success = false
		} else {
			ithalGorevler = len(olusturulan) + len(uzerineYazilan)
			result.Conflicts = append(result.Conflicts, conflicts...)
		}
	}

	// A step after the tasks that fails is reported as a warning; its work
	// still commits with the import, as one that is left skipped is reported.
	if result.Success {
		if err := kopya.importTaskTagAssociations(ctx, importData.TaskTags, plan, olusturulan, uzerineYazilan); err != nil {
			result.Warnings = append(result.Warnings, mesaj("import.taskTagsFailed", err))
		}
	}

	// A dependency names two tasks of the file and an AI interaction names one: both
	// are written once all of the tasks are in the workspace
	if result.Success {
		uyarilar, err := kopya.importDependencies(ctx, importData.Dependencies, plan)
		if err != nil {
			result.Warnings = append(result.Warnings, mesaj("import.dependenciesFailed", err))
		}
		result.Warnings = append(result.Warnings, uyarilar...)
		if err := kopya.importAIContext(ctx, importData.AIContext, plan, olusturulan); err != nil {
			result.Warnings = append(result.Warnings, mesaj("import.aiContextFailed", err))
		}
	}

	// Commit, or roll the whole import back. The conflicts stand either way,
	// as the report of what the import ran into.
	if !result.Success {
		_ = rollback()
		return result, nil
	}
	if err := commit(); err != nil {
		result.Errors = append(result.Errors, mesaj("import.commitFailed", err))
		result.Success = false
		_ = rollback()
		return result, nil
	}
	result.ImportedProjects = ithalProjeler
	result.ImportedTags = ithalEtiketler
	result.ImportedTemplates = ithalTemplateler
	result.ImportedTasks = ithalGorevler

	return result, nil
}

// planKimlik is the ID a record of the file has in the workspace. An ID that the
// import generated cannot be in the workspace already.
type planKimlik struct {
	id   string
	yeni bool
}

// importPlan holds, by the ID a record has in the file, the record in the workspace
// it stands for: every project, template and task by its ID, and every tag by the
// tag of the workspace with the same name.
type importPlan struct {
	projects  map[string]planKimlik
	templates map[string]planKimlik
	tasks     map[string]planKimlik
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
	if kimlik, ok := p.templates[*base]; ok {
		return &kimlik.id
	}
	if eslesen != nil {
		return eslesen.BaseTemplateID
	}
	return nil
}

// idInWorkspace is the ID a record of the file gets when the workspace has no such
// record: its own when the IDs are preserved, a new one otherwise
func idInWorkspace(id string, options ImportOptions) string {
	if options.PreserveIDs {
		return id
	}
	return uuid.New().String()
}

// importPlani gives every project, template and task in the file its ID in the
// workspace, chosen before anything is written so that a task can name its parent.
// A template is known by its alias in its language: the database allows one template
// per alias and language, so a template the workspace has under the same alias,
// active or not, takes the ID of that one. A template without an alias takes the ID
// idInWorkspace gives it. The tags are added to the plan as they are matched by name.
func (iy *IsYonetici) importPlani(ctx context.Context, importData *ExportFormat, options ImportOptions) (*importPlan, error) {
	plan := &importPlan{
		projects:  make(map[string]planKimlik, len(importData.Projects)),
		templates: make(map[string]planKimlik, len(importData.Templates)),
		tasks:     make(map[string]planKimlik, len(importData.Tasks)),
		tags:      make(map[string]*Etiket, len(importData.Tags)),
	}
	kimlik := func(id string) planKimlik {
		return planKimlik{id: idInWorkspace(id, options), yeni: !options.PreserveIDs}
	}
	for _, project := range importData.Projects {
		plan.projects[project.ID] = kimlik(project.ID)
	}
	for _, task := range importData.Tasks {
		plan.tasks[task.ID] = kimlik(task.ID)
	}
	for _, template := range importData.Templates {
		id := kimlik(template.ID)
		if template.Alias != "" {
			existing, err := iy.veriYonetici.TemplateAliasVeDilIleGetir(ctx, template.Alias, template.LanguageCode)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return nil, err
			}
			if existing != nil {
				id = planKimlik{id: existing.ID}
			}
		}
		plan.templates[template.ID] = id
	}

	return plan, nil
}

// mevcutKayitlar looks every record of the file up in the workspace under the ID the
// plan gives it, except the IDs the import generated, which cannot be there. It
// returns, by the ID the record has in the file, the records that exist already. A
// lookup that fails for another reason than a missing record is returned.
func mevcutKayitlar[T any](ctx context.Context, ids map[string]planKimlik, getir func(context.Context, string) (*T, error)) (map[string]*T, error) {
	mevcut := make(map[string]*T, len(ids))
	for fileID, kimlik := range ids {
		if kimlik.yeni {
			continue
		}
		existing, err := getir(ctx, kimlik.id)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		if existing != nil {
			mevcut[fileID] = existing
		}
	}

	return mevcut, nil
}

// cakismaKarari says what happens to a record of the file that exists in the
// workspace already, as the conflict resolution of the options says: it is
// overwritten, skipped, or reported for a decision.
func cakismaKarari(tur string, existing, incoming interface{}, options ImportOptions) ConflictResolution {
	cakisma := ConflictResolution{Type: tur, Existing: existing, Incoming: incoming}

	switch options.ConflictResolution {
	case "overwrite":
		cakisma.Resolution = "overwrite"
		cakisma.NewValue = incoming
	case "prompt":
		cakisma.Resolution = "prompt"
	default:
		cakisma.Resolution = "skip"
	}

	return cakisma
}

// cakismalari lists the records of the file that exist in the workspace already,
// each with what an import would do with it
func cakismalari[T any](ctx context.Context, kayitlar []*T, ids map[string]planKimlik, idOf func(*T) string, tur string, options ImportOptions, getir func(context.Context, string) (*T, error)) ([]ConflictResolution, error) {
	mevcut, err := mevcutKayitlar(ctx, ids, getir)
	if err != nil {
		return nil, err
	}

	conflicts := make([]ConflictResolution, 0, len(mevcut))
	for _, kayit := range kayitlar {
		if existing, ok := mevcut[idOf(kayit)]; ok {
			conflicts = append(conflicts, cakismaKarari(tur, existing, kayit, options))
		}
	}

	return conflicts, nil
}

// loadImportData loads and parses the import file. A file that is not there and a
// file that is not JSON are the fault of the caller, like the options are.
func (iy *IsYonetici) loadImportData(ctx context.Context, filePath string) (*ExportFormat, error) {
	// Normalize input path (expand ~ and resolve relative paths)
	normalizedPath, err := NormalizePath(filePath)
	if err != nil {
		return nil, invalidInput(ctx, "error.invalidFilePath", map[string]interface{}{"Error": err})
	}

	file, err := os.Open(normalizedPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, invalidInput(ctx, "error.fileNotFound", map[string]interface{}{"Path": normalizedPath})
		}
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.failedToOpenFile", map[string]interface{}{"Path": normalizedPath, "Error": err}))
	}
	// A file that was only read loses nothing by a failed close
	defer func() { _ = file.Close() }()

	var importData ExportFormat
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&importData); err != nil {
		return nil, invalidInput(ctx, "error.failedToDecodeJSON", map[string]interface{}{"Error": err})
	}

	return &importData, nil
}

// validateImportOptions rejects the options an import cannot work with
func (iy *IsYonetici) validateImportOptions(ctx context.Context, options ImportOptions) error {
	if options.FilePath == "" {
		return invalidInput(ctx, "error.filePathRequired", nil)
	}

	// Merging is the only mode an import has: an import never replaces the data of
	// the workspace
	if options.ImportMode != "" && options.ImportMode != "merge" {
		return invalidInput(ctx, "error.invalidImportMode", map[string]interface{}{"Mode": options.ImportMode})
	}

	if options.ConflictResolution != "" &&
		options.ConflictResolution != "skip" &&
		options.ConflictResolution != "overwrite" &&
		options.ConflictResolution != "prompt" {
		return invalidInput(ctx, "error.invalidConflictResolution", map[string]interface{}{"Resolution": options.ConflictResolution})
	}

	return nil
}

// validateImportData validates the structure of import data
func (iy *IsYonetici) validateImportData(ctx context.Context, importData *ExportFormat) error {
	if importData.Version == "" {
		return invalidInput(ctx, "error.missingVersion", nil)
	}

	// Validate that all task project references exist in projects list
	projectIDMap := make(map[string]bool)
	for _, project := range importData.Projects {
		projectIDMap[project.ID] = true
	}

	for _, task := range importData.Tasks {
		if task.ProjeID != "" && !projectIDMap[task.ProjeID] {
			return invalidInput(ctx, "error.invalidTaskProjectReference",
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
			return invalidInput(ctx, "error.invalidTaskTagTaskReference",
				map[string]interface{}{"TaskID": taskTag.TaskID})
		}
		if !tagIDMap[taskTag.TagID] {
			return invalidInput(ctx, "error.invalidTaskTagTagReference",
				map[string]interface{}{"TagID": taskTag.TagID})
		}
	}

	// Validate dependencies
	for _, dep := range importData.Dependencies {
		if !taskIDMap[dep.SourceID] {
			return invalidInput(ctx, "error.invalidDependencySourceReference",
				map[string]interface{}{"SourceID": dep.SourceID})
		}
		if !taskIDMap[dep.TargetID] {
			return invalidInput(ctx, "error.invalidDependencyTargetReference",
				map[string]interface{}{"TargetID": dep.TargetID})
		}
	}

	// Validate that the AI interactions are about tasks of the file
	for _, interaction := range importData.AIContext {
		if !taskIDMap[interaction.GorevID] {
			return invalidInput(ctx, "error.invalidAIContextTaskReference",
				map[string]interface{}{"TaskID": interaction.GorevID})
		}
	}

	return nil
}

// analyzeImportConflicts reports what an import would run into: every project,
// template and task of the file that exists in the workspace already, with what
// would happen to it. Nothing is written.
func (iy *IsYonetici) analyzeImportConflicts(ctx context.Context, importData *ExportFormat, options ImportOptions, plan *importPlan) ([]ConflictResolution, error) {
	projeler, err := cakismalari(ctx, importData.Projects, plan.projects, func(project *Proje) string { return project.ID }, "project", options, iy.veriYonetici.ProjeGetir)
	if err != nil {
		return nil, err
	}
	sablonlar, err := cakismalari(ctx, importData.Templates, plan.templates, func(template *GorevTemplate) string { return template.ID }, "template", options, iy.veriYonetici.TemplateGetir)
	if err != nil {
		return nil, err
	}
	gorevler, err := cakismalari(ctx, importData.Tasks, plan.tasks, func(task *Gorev) string { return task.ID }, "task", options, iy.veriYonetici.GorevGetir)
	if err != nil {
		return nil, err
	}

	return append(append(projeler, sablonlar...), gorevler...), nil
}

// importProjects imports the projects of the file under the IDs the plan gives
// them. A project that exists already is overwritten, skipped or reported for a
// decision, as the conflict resolution says.
func (iy *IsYonetici) importProjects(ctx context.Context, projects []*Proje, options ImportOptions, plan *importPlan) (int, []ConflictResolution, error) {
	mevcut, err := mevcutKayitlar(ctx, plan.projects, iy.veriYonetici.ProjeGetir)
	if err != nil {
		return 0, nil, err
	}

	imported, conflicts := 0, []ConflictResolution{}
	for _, project := range projects {
		existing := mevcut[project.ID]
		project.ID = plan.projects[project.ID].id
		// The project belongs to the workspace that imports it, not to the one of the file
		project.WorkspaceID = iy.workspaceID

		if existing != nil {
			cakisma := cakismaKarari("project", existing, project, options)
			conflicts = append(conflicts, cakisma)
			if cakisma.Resolution != "overwrite" {
				continue
			}
			if err := iy.veriYonetici.ProjeGuncelle(ctx, project); err != nil {
				return imported, conflicts, err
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
	if len(tags) == 0 {
		return 0, nil
	}

	isimler := make([]string, 0, len(tags))
	for _, tag := range tags {
		isimler = append(isimler, tag.Name)
	}
	olusan, err := iy.veriYonetici.EtiketleriGetirVeyaOlustur(ctx, isimler)
	if err != nil {
		return 0, err
	}
	byName := make(map[string]*Etiket, len(olusan))
	for _, etiket := range olusan {
		byName[etiket.Name] = etiket
	}

	imported := 0
	for _, tag := range tags {
		if etiket := byName[strings.TrimSpace(tag.Name)]; etiket != nil {
			plan.tags[tag.ID] = etiket
			imported++
		}
	}

	return imported, nil
}

// importTemplates imports the templates of the file under the IDs the plan gives
// them. A template that exists already is overwritten, skipped or reported for a
// decision, as the conflict resolution says.
func (iy *IsYonetici) importTemplates(ctx context.Context, templates []*GorevTemplate, options ImportOptions, plan *importPlan) (int, []ConflictResolution, error) {
	mevcut, err := mevcutKayitlar(ctx, plan.templates, iy.veriYonetici.TemplateGetir)
	if err != nil {
		return 0, nil, err
	}

	imported, conflicts := 0, []ConflictResolution{}
	for _, template := range templates {
		existing := mevcut[template.ID]
		// A template names its base under the ID it got in the workspace
		template.BaseTemplateID = plan.tabanID(template.BaseTemplateID, existing)
		template.ID = plan.templates[template.ID].id

		if existing != nil {
			cakisma := cakismaKarari("template", existing, template, options)
			conflicts = append(conflicts, cakisma)
			if cakisma.Resolution != "overwrite" {
				continue
			}
			if err := iy.veriYonetici.TemplateGuncelle(ctx, template); err != nil {
				return imported, conflicts, err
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

// importTasks imports the tasks of the file under the IDs the plan gives them. It
// returns the tasks it created and the tasks it overwrote, by their ID in the
// workspace. A task names its project and its parent under the ID they got in the
// workspace; an entry of the project mapping of the options wins over the project
// of the file. A task that exists already is overwritten, skipped or reported for
// a decision, as the conflict resolution says.
func (iy *IsYonetici) importTasks(ctx context.Context, tasks []*Gorev, options ImportOptions, plan *importPlan) ([]string, []string, []ConflictResolution, error) {
	mevcut, err := mevcutKayitlar(ctx, plan.tasks, iy.veriYonetici.GorevGetir)
	if err != nil {
		return nil, nil, nil, err
	}

	olusturulan, uzerineYazilan := []string{}, []string{}
	conflicts := []ConflictResolution{}
	for _, task := range ustGorevleriOnce(tasks) {
		existing := mevcut[task.ID]
		task.ID = plan.tasks[task.ID].id
		// The task belongs to the workspace that imports it, not to the one of the file
		task.WorkspaceID = iy.workspaceID

		if task.ProjeID != "" {
			if mapped, ok := options.ProjectMapping[task.ProjeID]; ok {
				task.ProjeID = mapped
			} else if kimlik, ok := plan.projects[task.ProjeID]; ok {
				task.ProjeID = kimlik.id
			}
		}
		if parent, ok := plan.tasks[task.ParentID]; ok {
			task.ParentID = parent.id
		}

		if existing != nil {
			cakisma := cakismaKarari("task", existing, task, options)
			conflicts = append(conflicts, cakisma)
			if cakisma.Resolution != "overwrite" {
				continue
			}
			if err := iy.veriYonetici.GorevGuncelle(ctx, task.ID, map[string]interface{}{
				"title":       task.Title,
				"description": task.Description,
				"status":      task.Status,
				"priority":    task.Priority,
				"project_id":  referansYoksaNULL(task.ProjeID),
				"parent_id":   referansYoksaNULL(task.ParentID),
				"due_date":    task.DueDate,
			}); err != nil {
				return olusturulan, uzerineYazilan, conflicts, err
			}
			uzerineYazilan = append(uzerineYazilan, task.ID)
		} else if err := iy.veriYonetici.GorevKaydet(ctx, task); err != nil {
			return olusturulan, uzerineYazilan, conflicts, err
		} else {
			olusturulan = append(olusturulan, task.ID)
		}
	}

	return olusturulan, uzerineYazilan, conflicts, nil
}

// importTaskTagAssociations gives every task the import created or overwrote the
// tags the file links it to, and no others. A task the import skipped keeps its
// tags.
func (iy *IsYonetici) importTaskTagAssociations(ctx context.Context, taskTags []TaskTagAssociation, plan *importPlan, olusturulan, uzerineYazilan []string) error {
	etiketler := make(map[string][]*Etiket, len(taskTags))
	for _, taskTag := range taskTags {
		etiket := plan.tags[taskTag.TagID]
		if etiket == nil {
			continue // a tag without a name (see importTags)
		}
		taskID := plan.tasks[taskTag.TaskID].id
		etiketler[taskID] = append(etiketler[taskID], etiket)
	}

	// A task that was overwritten may have tags the file does not give it
	for _, taskID := range uzerineYazilan {
		if err := iy.veriYonetici.GorevEtiketleriniAyarla(ctx, taskID, etiketler[taskID]); err != nil {
			return err
		}
	}
	// A task the import created has no tags: it is written only when the file gives it any
	for _, taskID := range olusturulan {
		if len(etiketler[taskID]) == 0 {
			continue
		}
		if err := iy.veriYonetici.GorevEtiketleriniAyarla(ctx, taskID, etiketler[taskID]); err != nil {
			return err
		}
	}

	return nil
}

// importAIContext gives the tasks the import created the AI interactions the file
// holds about them, under the IDs the tasks got in the workspace and with the
// timestamps of the file. A task the import skipped or overwrote keeps its history as
// it is, so that a file can be imported again.
func (iy *IsYonetici) importAIContext(ctx context.Context, interactions []*AIInteraction, plan *importPlan, olusturulan []string) error {
	olusturulmus := make(map[string]bool, len(olusturulan))
	for _, taskID := range olusturulan {
		olusturulmus[taskID] = true
	}

	var yeni []*AIInteraction
	for _, interaction := range interactions {
		taskID := plan.tasks[interaction.GorevID].id
		if !olusturulmus[taskID] {
			continue
		}
		yeni = append(yeni, &AIInteraction{
			GorevID:    taskID,
			ActionType: interaction.ActionType,
			Context:    interaction.Context,
			Timestamp:  interaction.Timestamp,
		})
	}

	return iy.veriYonetici.AIInteraksiyonlariEkle(ctx, yeni)
}

// importDependencies adds the dependencies between the tasks of the file, under the IDs
// the tasks got in the workspace, the way a link made one by one is added. A dependency
// that exists already is left as it is, so that a file can be imported again. One that
// would make a task wait for itself or for a task that waits for it, or that is of a
// type the server does not know, is refused while the others are written: the first
// value holds a warning that names them
func (iy *IsYonetici) importDependencies(ctx context.Context, dependencies []*Baglanti, plan *importPlan) ([]string, error) {
	baglantilar := make([]*Baglanti, 0, len(dependencies))
	for _, dep := range dependencies {
		baglantilar = append(baglantilar, &Baglanti{
			ID:             uuid.New().String(),
			SourceID:       plan.tasks[dep.SourceID].id,
			TargetID:       plan.tasks[dep.TargetID].id,
			ConnectionType: dep.ConnectionType,
		})
	}

	reddedilen, err := iy.baglantilariEkle(ctx, baglantilar)
	if err != nil || len(reddedilen) == 0 {
		return nil, err
	}

	adlar := make([]string, 0, len(reddedilen))
	for _, redd := range reddedilen {
		adlar = append(adlar, redd.baglanti.SourceID+" → "+redd.baglanti.TargetID)
	}

	return []string{i18n.TWithLang(i18n.FromContext(ctx), "import.dependenciesRefused", map[string]interface{}{
		"Count": len(reddedilen),
		"Links": strings.Join(adlar, ", "),
	})}, nil
}
