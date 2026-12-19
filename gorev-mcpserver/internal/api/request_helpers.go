package api

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
)

// Request bodies and queries may name a field either the way the responses do
// (English) or the way older clients still do (Turkish). The helpers below accept
// both spellings, so that no client has to translate.

// stringField returns the string that body stores under the first of names that
// it holds as a string.
func stringField(body map[string]interface{}, names ...string) (string, bool) {
	for _, name := range names {
		if value, ok := body[name].(string); ok {
			return value, true
		}
	}
	return "", false
}

// copyString stores under key the string that body holds under one of names. The
// key is left out when the request does not carry the field.
func copyString(params map[string]interface{}, body map[string]interface{}, key string, names ...string) {
	if value, ok := stringField(body, names...); ok {
		params[key] = value
	}
}

// queryFilters fills filters with the query parameters, looking each filter up
// under the names it goes by.
func queryFilters(c *fiber.Ctx, filters map[string]interface{}, names map[string][]string) {
	for key, aliases := range names {
		for _, alias := range aliases {
			if value := c.Query(alias); value != "" {
				filters[key] = value
				break
			}
		}
	}
}

// parseDueDate turns the due date of a request into a time. The request gives a
// date in the ISO form, or a timestamp as the API returns one, of which only the
// day is kept. An empty date means that the task has none (nil).
func parseDueDate(dueDate string) (*time.Time, error) {
	dueDate = strings.TrimSpace(dueDate)
	if dueDate == "" {
		return nil, nil
	}

	if len(dueDate) > len(constants.DateFormatISO) {
		dueDate = dueDate[:len(constants.DateFormatISO)]
	}
	tarih, err := time.Parse(constants.DateFormatISO, dueDate)
	if err != nil {
		return nil, err
	}
	return &tarih, nil
}

// tagNames returns the tag names that body holds under one of names, and whether
// the request carries one of them at all. A list holds the names, or objects with
// an "isim" or "name"; a string holds the names separated by commas.
func tagNames(body map[string]interface{}, names ...string) ([]string, bool) {
	for _, name := range names {
		value, exists := body[name]
		if !exists {
			continue
		}
		switch value := value.(type) {
		case string:
			return splitTags(value), true
		case []interface{}:
			var list []string
			for _, item := range value {
				switch item := item.(type) {
				case string:
					list = append(list, item)
				case map[string]interface{}:
					if isim, ok := stringField(item, "isim", "name"); ok {
						list = append(list, isim)
					}
				}
			}
			return splitTags(strings.Join(list, ",")), true
		}
	}
	return nil, false
}

// splitTags returns the names of a comma separated list, without the empty ones
func splitTags(list string) []string {
	var tags []string
	for _, tag := range strings.Split(list, ",") {
		if tag = strings.TrimSpace(tag); tag != "" {
			tags = append(tags, tag)
		}
	}
	return tags
}

// gorevBul returns the task that a route addresses by its ID in the URL or in the
// body: a full ID, or a short one that exactly one task has (see
// gorev.IsYonetici.GorevGetir). The route passes the full ID of the task on to what
// it calls. The returned error is the answer of the handler when there is no such
// task (404) or when a short ID names more than one of them (the mistake of the
// caller, which the error handler answers with 400); nil means the task exists
func gorevBul(ctx context.Context, iy *gorev.IsYonetici, taskID string) (*gorev.Gorev, error) {
	task, err := iy.GorevGetir(ctx, taskID)
	switch {
	case err == nil:
		return task, nil
	case gorev.IsInvalidInput(err):
		return nil, err
	case errors.Is(err, sql.ErrNoRows):
		return nil, fiber.NewError(fiber.StatusNotFound, fmt.Sprintf("task with ID %s not found", taskID))
	default:
		return nil, fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
}

// projectNotFound answers with 404 when the workspace does not hold the project
// with the ID. The returned error is the answer of the handler; nil means the
// project exists.
func projectNotFound(ctx context.Context, vy gorev.VeriYoneticiInterface, projeID string) error {
	if _, err := vy.ProjeGetir(ctx, projeID); err != nil {
		return fiber.NewError(fiber.StatusNotFound, fmt.Sprintf("project with ID %s not found", projeID))
	}
	return nil
}

// dependencyNotFound answers with 404 when the task does not depend on the source
// task. The returned error is the answer of the handler; nil means it does.
func dependencyNotFound(ctx context.Context, vy gorev.VeriYoneticiInterface, hedefID, kaynakID string) error {
	baglantilar, err := vy.BaglantilariGetir(ctx, hedefID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, fmt.Sprintf("failed to find the dependency from %s to %s: %v", kaynakID, hedefID, err))
	}
	for _, baglanti := range baglantilar {
		if baglanti.SourceID == kaynakID && baglanti.TargetID == hedefID {
			return nil
		}
	}
	return fiber.NewError(fiber.StatusNotFound, fmt.Sprintf("task %s does not depend on task %s", hedefID, kaynakID))
}

// missingRequiredField returns the first required field of the template that the
// values do not carry, or "" when they carry all of them.
func missingRequiredField(template *gorev.GorevTemplate, values map[string]string) string {
	for _, alan := range template.Fields {
		if _, ok := values[alan.Name]; alan.Required && !ok {
			return alan.Name
		}
	}
	return ""
}

// paging returns the page the request asks for. A limit or offset that the request
// does not carry is not applied, so that clients which never asked for a page keep
// receiving the whole list.
func paging(c *fiber.Ctx) (limit int, offset int) {
	limit, offset = -1, 0
	query := c.Queries()
	if _, ok := query["limit"]; ok {
		if n := c.QueryInt("limit", -1); n > 0 {
			limit = n
		}
	}
	if _, ok := query["offset"]; ok {
		if n := c.QueryInt("offset", 0); n >= 0 {
			offset = n
		}
	}
	return limit, offset
}

// paginate returns the page of at most limit tasks that starts at offset, where a
// negative limit means no limit, together with the total number of tasks.
func paginate(tasks []*gorev.Gorev, limit, offset int) (page []*gorev.Gorev, total int) {
	total = len(tasks)
	if limit < 0 && offset <= 0 {
		return tasks, total
	}

	if offset > total {
		offset = total
	}
	end := total
	if limit >= 0 && offset+limit < end {
		end = offset + limit
	}
	return tasks[offset:end], total
}

// jsonList returns a non-nil slice, so that an empty list is encoded as [] instead of null
func jsonList[T any](items []T) []T {
	if items == nil {
		return []T{}
	}
	return items
}
