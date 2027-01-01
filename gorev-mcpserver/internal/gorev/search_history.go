package gorev

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/msenol/gorev/internal/i18n"
)

// SearchHistoryEntry is one search that was made in a workspace: what was
// searched for, with which filters, how many tasks it found and how long it took
type SearchHistoryEntry struct {
	ID              int                    `json:"id"`
	Query           string                 `json:"query"`
	Filters         map[string]interface{} `json:"filters,omitempty"`
	ResultCount     int                    `json:"result_count"`
	ExecutionTimeMs int                    `json:"execution_time_ms"`
	CreatedAt       time.Time              `json:"created_at"`
}

// defaultSearchHistoryLimit is how many searches the history shows when the
// client does not name a limit
const defaultSearchHistoryLimit = 20

// maxSearchHistoryLimit is the most searches the history shows
const maxSearchHistoryLimit = 100

// SearchHistoryLimit returns the limit of the history from what the client gave:
// the default when nothing or a number that is not positive was given, and at
// most maxSearchHistoryLimit
func SearchHistoryLimit(given int) int {
	switch {
	case given <= 0:
		return defaultSearchHistoryLimit
	case given > maxSearchHistoryLimit:
		return maxSearchHistoryLimit
	}
	return given
}

// AramaGecmisiKaydet records a search made in the workspace
func (vy *VeriYonetici) AramaGecmisiKaydet(ctx context.Context, workspaceID, query string, filters map[string]interface{}, resultCount int, executionTime time.Duration) error {
	lang := i18n.FromContext(ctx)

	filtersJSON := ""
	if len(filters) > 0 {
		encoded, err := json.Marshal(filters)
		if err != nil {
			return errors.New(i18n.TWithLang(lang, "error.searchHistoryFailed", map[string]interface{}{"Error": err}))
		}
		filtersJSON = string(encoded)
	}

	_, err := vy.executor().ExecContext(ctx, `
		INSERT INTO search_history (query, filters, result_count, execution_time_ms, workspace_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		query, filtersJSON, resultCount, executionTime.Milliseconds(), storedWorkspaceID(workspaceID), time.Now())
	if err != nil {
		return errors.New(i18n.TWithLang(lang, "error.searchHistoryFailed", map[string]interface{}{"Error": err}))
	}
	return nil
}

// AramaGecmisiGetir returns the searches made in the workspace, the most recent
// first, at most limit of them
func (vy *VeriYonetici) AramaGecmisiGetir(ctx context.Context, workspaceID string, limit int) ([]*SearchHistoryEntry, error) {
	lang := i18n.FromContext(ctx)

	rows, err := vy.executor().QueryContext(ctx, `
		SELECT id, query, filters, result_count, execution_time_ms, created_at
		FROM search_history
		WHERE workspace_id = ?
		ORDER BY created_at DESC, id DESC
		LIMIT ?`,
		storedWorkspaceID(workspaceID), SearchHistoryLimit(limit))
	if err != nil {
		return nil, errors.New(i18n.TWithLang(lang, "error.searchHistoryFailed", map[string]interface{}{"Error": err}))
	}
	defer releaseCursor(rows)

	var history []*SearchHistoryEntry
	for rows.Next() {
		var entry SearchHistoryEntry
		var filters sql.NullString
		if err := rows.Scan(&entry.ID, &entry.Query, &filters, &entry.ResultCount, &entry.ExecutionTimeMs, &entry.CreatedAt); err != nil {
			return nil, errors.New(i18n.TWithLang(lang, "error.searchHistoryReadFailed", map[string]interface{}{"Error": err}))
		}
		if filters.Valid && filters.String != "" && filters.String != "null" {
			if err := json.Unmarshal([]byte(filters.String), &entry.Filters); err != nil {
				return nil, errors.New(i18n.TWithLang(lang, "error.searchHistoryReadFailed", map[string]interface{}{"Error": err}))
			}
		}
		history = append(history, &entry)
	}
	if err := rows.Err(); err != nil {
		return nil, errors.New(i18n.TWithLang(lang, "error.searchHistoryFailed", map[string]interface{}{"Error": err}))
	}
	return history, nil
}
