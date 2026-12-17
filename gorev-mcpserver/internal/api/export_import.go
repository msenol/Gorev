package api

import (
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/msenol/gorev/internal/gorev"
)

// ExportRequest is the body of an export request. A flag that is left out takes the
// default of an export (see gorev.DefaultExportOptions).
type ExportRequest struct {
	OutputPath          string   `json:"output_path"`
	Format              string   `json:"format"`
	IncludeCompleted    *bool    `json:"include_completed"`
	IncludeDependencies *bool    `json:"include_dependencies"`
	IncludeTemplates    *bool    `json:"include_templates"`
	IncludeAIContext    *bool    `json:"include_ai_context"`
	ProjectFilter       []string `json:"project_filter"`
}

// options returns the export options of the request: the defaults, with every field
// that was given in place of its default
func (r ExportRequest) options() gorev.ExportOptions {
	options := gorev.DefaultExportOptions(r.OutputPath)
	if r.Format != "" {
		options.Format = r.Format
	}
	if r.IncludeCompleted != nil {
		options.IncludeCompleted = *r.IncludeCompleted
	}
	if r.IncludeDependencies != nil {
		options.IncludeDependencies = *r.IncludeDependencies
	}
	if r.IncludeTemplates != nil {
		options.IncludeTemplates = *r.IncludeTemplates
	}
	if r.IncludeAIContext != nil {
		options.IncludeAIContext = *r.IncludeAIContext
	}
	options.ProjectFilter = r.ProjectFilter
	return options
}

// ImportRequest is the body of an import request
type ImportRequest struct {
	FilePath           string            `json:"file_path"`
	ImportMode         string            `json:"import_mode"`
	ConflictResolution string            `json:"conflict_resolution"`
	DryRun             bool              `json:"dry_run"`
	PreserveIDs        bool              `json:"preserve_ids"`
	ProjectMapping     map[string]string `json:"project_mapping"`
}

// options returns the import options of the request: the defaults, with every field
// that was given in place of its default
func (r ImportRequest) options() gorev.ImportOptions {
	options := gorev.DefaultImportOptions(r.FilePath)
	if r.ImportMode != "" {
		options.ImportMode = r.ImportMode
	}
	if r.ConflictResolution != "" {
		options.ConflictResolution = r.ConflictResolution
	}
	options.DryRun = r.DryRun
	options.PreserveIDs = r.PreserveIDs
	options.ProjectMapping = r.ProjectMapping
	return options
}

// exportData writes the data of the workspace to a file. The path is one on the
// machine of the server; a relative path is resolved against its working directory.
func (s *APIServer) exportData(c *fiber.Ctx) error {
	var req ExportRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, fmt.Sprintf("invalid request body: %v", err))
	}

	iy := s.getIsYoneticiFromContext(c)
	ctx := s.getContextFromRequest(c)

	options := req.options()
	if err := iy.ValidateExportOptions(options); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	exported, err := iy.ExportData(ctx, options)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, fmt.Sprintf("failed to export: %v", err))
	}
	if err := iy.SaveExportToFile(ctx, exported, options); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, fmt.Sprintf("failed to write the export to %s: %v", req.OutputPath, err))
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Export completed successfully",
		"data": fiber.Map{
			"path":      req.OutputPath,
			"format":    options.Format,
			"tasks":     exported.Metadata.TotalTasks,
			"projects":  exported.Metadata.TotalProjects,
			"tags":      len(exported.Tags),
			"templates": len(exported.Templates),
		},
	})
}

// importData reads a file written by an export into the workspace. A dry run reports
// what the file holds and where it conflicts with the workspace, and changes nothing.
func (s *APIServer) importData(c *fiber.Ctx) error {
	var req ImportRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, fmt.Sprintf("invalid request body: %v", err))
	}

	iy := s.getIsYoneticiFromContext(c)
	ctx := s.getContextFromRequest(c)

	options := req.options()
	if err := iy.ValidateImportOptions(options); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	result, err := iy.ImportData(ctx, options)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, fmt.Sprintf("failed to import: %v", err))
	}
	if !result.Success {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": strings.Join(result.Errors, "; "),
			"data":    result,
		})
	}

	message := "Import completed successfully"
	if options.DryRun {
		message = "Dry run completed: nothing was imported"
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": message,
		"data":    result,
	})
}
