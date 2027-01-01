package gorev

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/msenol/gorev/internal/i18n"
)

// FilterProfile is a set of search filters saved under a name in a workspace. Its
// filters are the ones gorev_search accepts, see searchFilterSpecs.
type FilterProfile struct {
	ID          int                    `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Filters     map[string]interface{} `json:"filters"`
	IsDefault   bool                   `json:"is_default"`
	UseCount    int                    `json:"use_count"`
	LastUsedAt  *time.Time             `json:"last_used_at,omitempty"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// filterProfileColumns is what every read of a profile selects, in the order the
// scan reads them
const filterProfileColumns = "id, name, description, filters, is_default, use_count, last_used_at, created_at, updated_at"

// ValidateSearchFilters reports whether the filters are ones gorev_search accepts:
// at least one, every key one of searchFilterSpecs, every value a text that is not
// empty and, for an enumerated filter, one of its values. Anything else is the
// caller's mistake and is not stored.
func ValidateSearchFilters(ctx context.Context, filters map[string]interface{}) error {
	if len(filters) == 0 {
		return invalidInput(ctx, "error.filter_profile_filters_required", map[string]interface{}{
			"Keys": knownSearchFilters(),
		})
	}

	for _, key := range slices.Sorted(maps.Keys(filters)) {
		spec, known := searchFilterSpecs[key]
		if !known {
			return invalidInput(ctx, "error.filter_profile_filter_unknown", map[string]interface{}{
				"Key":  key,
				"Keys": knownSearchFilters(),
			})
		}
		value, isText := filters[key].(string)
		if !isText || strings.TrimSpace(value) == "" {
			return invalidInput(ctx, "error.filter_profile_filter_value_text", map[string]interface{}{
				"Key": key,
			})
		}
		if spec.values != nil && !slices.Contains(spec.values, value) {
			return invalidInput(ctx, "error.filter_profile_filter_value_invalid", map[string]interface{}{
				"Key":    key,
				"Value":  value,
				"Values": strings.Join(spec.values, ", "),
			})
		}
	}

	return nil
}

// knownSearchFilters names the filters of searchFilterSpecs, by name
func knownSearchFilters() string {
	return strings.Join(slices.Sorted(maps.Keys(searchFilterSpecs)), ", ")
}

// storedWorkspaceID is the workspace a row is stored under: the one of the manager,
// or default when the manager is not in centralized mode, as the tasks are stored
func storedWorkspaceID(workspaceID string) string {
	if workspaceID == "" {
		return "default"
	}
	return workspaceID
}

// FilterProfileKaydet stores the filters under the name in the workspace: a new
// profile when the workspace has none of that name, else in place of that one. The
// name and the filters are checked before anything is stored.
func (vy *VeriYonetici) FilterProfileKaydet(ctx context.Context, workspaceID, name, description string, filters map[string]interface{}) (*FilterProfile, error) {
	lang := i18n.FromContext(ctx)

	name = strings.TrimSpace(name)
	if name == "" {
		return nil, invalidInput(ctx, "error.filter_profile_name_required", nil)
	}
	if err := ValidateSearchFilters(ctx, filters); err != nil {
		return nil, err
	}

	filtersJSON, err := json.Marshal(filters)
	if err != nil {
		return nil, errors.New(i18n.TWithLang(lang, "error.filterProfileMarshalFailed", map[string]interface{}{"Error": err}))
	}

	workspace := storedWorkspaceID(workspaceID)
	id, err := vy.filterProfileIDByName(ctx, workspace, name)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		id, err = vy.filterProfileEkle(ctx, workspace, name, description, string(filtersJSON))
	case err == nil:
		err = vy.filterProfileGuncelle(ctx, id, description, string(filtersJSON))
	}
	if err != nil {
		return nil, err
	}

	return vy.FilterProfileIDileGetir(ctx, workspace, id)
}

// FilterProfileIDileGetir returns the profile of the workspace with the ID
func (vy *VeriYonetici) FilterProfileIDileGetir(ctx context.Context, workspaceID string, id int) (*FilterProfile, error) {
	lang := i18n.FromContext(ctx)

	profile, err := scanFilterProfile(vy.executor().QueryRowContext(ctx,
		"SELECT "+filterProfileColumns+" FROM filter_profiles WHERE id = ? AND workspace_id = ?",
		id, storedWorkspaceID(workspaceID)), lang)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, filterProfileNotFound(lang, strconv.Itoa(id))
	case err != nil:
		return nil, errors.New(i18n.TFetchFailed(lang, "filter_profile", err))
	}
	return profile, nil
}

// FilterProfileIsimIleGetir returns the profile of the workspace with the name
func (vy *VeriYonetici) FilterProfileIsimIleGetir(ctx context.Context, workspaceID, name string) (*FilterProfile, error) {
	lang := i18n.FromContext(ctx)

	profile, err := scanFilterProfile(vy.executor().QueryRowContext(ctx,
		"SELECT "+filterProfileColumns+" FROM filter_profiles WHERE name = ? AND workspace_id = ?",
		name, storedWorkspaceID(workspaceID)), lang)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, filterProfileNotFound(lang, name)
	case err != nil:
		return nil, errors.New(i18n.TFetchFailed(lang, "filter_profile", err))
	}
	return profile, nil
}

// FilterProfileleriGetir returns the profiles of the workspace, by name
func (vy *VeriYonetici) FilterProfileleriGetir(ctx context.Context, workspaceID string) ([]*FilterProfile, error) {
	lang := i18n.FromContext(ctx)

	rows, err := vy.executor().QueryContext(ctx,
		"SELECT "+filterProfileColumns+" FROM filter_profiles WHERE workspace_id = ? ORDER BY name",
		storedWorkspaceID(workspaceID))
	if err != nil {
		return nil, errors.New(i18n.TListFailed(lang, "filter_profile", err))
	}
	defer releaseCursor(rows)

	var profiles []*FilterProfile
	for rows.Next() {
		profile, err := scanFilterProfile(rows, lang)
		if err != nil {
			return nil, errors.New(i18n.TReadFailed(lang, "filter_profile", err))
		}
		profiles = append(profiles, profile)
	}
	if err := rows.Err(); err != nil {
		return nil, errors.New(i18n.TListFailed(lang, "filter_profile", err))
	}
	return profiles, nil
}

// FilterProfileSil deletes the profile of the workspace with the ID. A profile the
// workspace does not have is not found.
func (vy *VeriYonetici) FilterProfileSil(ctx context.Context, workspaceID string, id int) error {
	lang := i18n.FromContext(ctx)

	result, err := vy.executor().ExecContext(ctx, "DELETE FROM filter_profiles WHERE id = ? AND workspace_id = ?", id, storedWorkspaceID(workspaceID))
	if err != nil {
		return errors.New(i18n.TDeleteFailed(lang, "filter_profile", err))
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return errors.New(i18n.TDeleteFailed(lang, "filter_profile", err))
	}
	if affected == 0 {
		return filterProfileNotFound(lang, strconv.Itoa(id))
	}
	return nil
}

// FilterProfileKullanildi counts a use of the profile and notes its time. A profile
// the workspace does not have is not found.
func (vy *VeriYonetici) FilterProfileKullanildi(ctx context.Context, workspaceID string, id int) error {
	lang := i18n.FromContext(ctx)

	result, err := vy.executor().ExecContext(ctx,
		"UPDATE filter_profiles SET use_count = use_count + 1, last_used_at = ? WHERE id = ? AND workspace_id = ?",
		time.Now(), id, storedWorkspaceID(workspaceID))
	if err != nil {
		return errors.New(i18n.TUpdateFailed(lang, "filter_profile", err))
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return errors.New(i18n.TUpdateFailed(lang, "filter_profile", err))
	}
	if affected == 0 {
		return filterProfileNotFound(lang, strconv.Itoa(id))
	}
	return nil
}

// filterProfileIDByName returns the ID of the profile of the workspace with the
// name; sql.ErrNoRows when the workspace has none
func (vy *VeriYonetici) filterProfileIDByName(ctx context.Context, workspaceID, name string) (int, error) {
	lang := i18n.FromContext(ctx)

	var id int
	err := vy.executor().QueryRowContext(ctx,
		"SELECT id FROM filter_profiles WHERE name = ? AND workspace_id = ?", name, workspaceID).Scan(&id)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return 0, err
	case err != nil:
		return 0, errors.New(i18n.TFetchFailed(lang, "filter_profile", err))
	}
	return id, nil
}

// filterProfileEkle inserts the profile and returns its ID
func (vy *VeriYonetici) filterProfileEkle(ctx context.Context, workspaceID, name, description, filtersJSON string) (int, error) {
	lang := i18n.FromContext(ctx)

	result, err := vy.executor().ExecContext(ctx, `
		INSERT INTO filter_profiles (name, description, filters, is_default, workspace_id, created_at, updated_at)
		VALUES (?, ?, ?, FALSE, ?, ?, ?)`,
		name, description, filtersJSON, workspaceID, time.Now(), time.Now())
	if err != nil {
		return 0, errors.New(i18n.TCreateFailed(lang, "filter_profile", err))
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, errors.New(i18n.TCreateFailed(lang, "filter_profile", err))
	}
	return int(id), nil
}

// filterProfileGuncelle sets the description and the filters of the profile and
// notes the time
func (vy *VeriYonetici) filterProfileGuncelle(ctx context.Context, id int, description, filtersJSON string) error {
	lang := i18n.FromContext(ctx)

	_, err := vy.executor().ExecContext(ctx,
		"UPDATE filter_profiles SET description = ?, filters = ?, updated_at = ? WHERE id = ?",
		description, filtersJSON, time.Now(), id)
	if err != nil {
		return errors.New(i18n.TUpdateFailed(lang, "filter_profile", err))
	}
	return nil
}

// filterProfileNotFound is the error for a profile the workspace does not have
func filterProfileNotFound(lang, idOrName string) error {
	return &NotFoundError{Message: i18n.TEntityNotFoundByID(lang, "filter_profile", idOrName)}
}

// scanFilterProfile reads one profile row; sql.ErrNoRows when there is none
func scanFilterProfile(row rowScanner, lang string) (*FilterProfile, error) {
	var profile FilterProfile
	var description sql.NullString
	var filtersJSON string
	var lastUsedAt sql.NullTime

	err := row.Scan(&profile.ID, &profile.Name, &description, &filtersJSON, &profile.IsDefault,
		&profile.UseCount, &lastUsedAt, &profile.CreatedAt, &profile.UpdatedAt)
	if err != nil {
		return nil, err
	}

	profile.Description = description.String
	if err := json.Unmarshal([]byte(filtersJSON), &profile.Filters); err != nil {
		return nil, errors.New(i18n.TWithLang(lang, "error.filterProfileParseFailed", map[string]interface{}{"Error": err}))
	}
	if lastUsedAt.Valid {
		profile.LastUsedAt = &lastUsedAt.Time
	}
	return &profile, nil
}
