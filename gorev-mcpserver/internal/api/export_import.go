package api

import (
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/msenol/gorev/internal/gorev"
)

// exportData writes the data of the workspace to a file. The path is one on the
// machine of the server; a relative path is resolved against its working directory.
// A field the body leaves out keeps the default of an export. What the caller got
// wrong comes back as a gorev.InvalidInputError, which the error handler answers
// with 400.
func (s *APIServer) exportData(c *fiber.Ctx) error {
	iy, err := s.workspaceOf(c)
	if err != nil {
		return err
	}
	ctx := s.getContextFromRequest(c)

	options := gorev.DefaultExportOptions("")
	if err := c.BodyParser(&options); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, fmt.Sprintf("invalid request body: %v", err))
	}

	exported, err := iy.ExportData(ctx, options)
	if err == nil {
		err = iy.SaveExportToFile(ctx, exported, options)
	}
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Export completed successfully",
		"data": fiber.Map{
			"path":      options.OutputPath,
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
// A field the body leaves out keeps the default of an import.
func (s *APIServer) importData(c *fiber.Ctx) error {
	iy, err := s.workspaceOf(c)
	if err != nil {
		return err
	}
	ctx := s.getContextFromRequest(c)

	options := gorev.DefaultImportOptions("")
	if err := c.BodyParser(&options); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, fmt.Sprintf("invalid request body: %v", err))
	}

	result, err := iy.ImportData(ctx, options)
	if err != nil {
		return err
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
