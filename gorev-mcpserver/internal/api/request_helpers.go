package api

import (
	"github.com/gofiber/fiber/v2"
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
