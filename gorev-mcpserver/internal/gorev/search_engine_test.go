package gorev

import (
	"reflect"
	"testing"
	"time"

	"github.com/msenol/gorev/internal/constants"
	"github.com/stretchr/testify/assert"
)

// TestSearchEngineMatchesFilters pins the filters gorev_search applies to a task,
// one at a time and together
func TestSearchEngineMatchesFilters(t *testing.T) {
	setupTestI18n()
	due := time.Date(2030, 1, 2, 0, 0, 0, 0, time.UTC)
	task := &Gorev{
		Status:   constants.TaskStatusInProgress,
		Priority: constants.PriorityHigh,
		ProjeID:  "proje-1",
		DueDate:  &due,
		Tags:     []*Etiket{{Name: "acil"}},
	}

	tests := []struct {
		name    string
		filters map[string]interface{}
		want    bool
	}{
		{name: "no filter", filters: nil, want: true},
		{name: "the status", filters: map[string]interface{}{"durum": "devam_ediyor"}, want: true},
		{name: "another status", filters: map[string]interface{}{"durum": "beklemede"}, want: false},
		{name: "the priority", filters: map[string]interface{}{"oncelik": "yuksek"}, want: true},
		{name: "the project", filters: map[string]interface{}{"proje_id": "proje-1"}, want: true},
		{name: "another project", filters: map[string]interface{}{"proje_id": "proje-2"}, want: false},
		{name: "the tag", filters: map[string]interface{}{"etiket": "acil"}, want: true},
		{name: "another tag", filters: map[string]interface{}{"etiket": "dusuk"}, want: false},
		{name: "the due date", filters: map[string]interface{}{"son_tarih": "upcoming"}, want: true},
		{name: "a task with a due date has no no_date", filters: map[string]interface{}{"son_tarih": "no_date"}, want: false},
		{name: "several filters, one of which fails", filters: map[string]interface{}{"durum": "devam_ediyor", "oncelik": "dusuk"}, want: false},
		{name: "a filter of another name is not applied", filters: map[string]interface{}{"status": "open"}, want: true},
		{name: "a value that is not a text is not applied", filters: map[string]interface{}{"durum": []string{"beklemede"}}, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, matchesFilters(task, tt.filters))
		})
	}
}

// TestSearchFilterSpecsNamesTheDueDateFilters pins that the values the son_tarih
// filter names are the ones its matcher knows
func TestSearchFilterSpecsNamesTheDueDateFilters(t *testing.T) {
	for _, value := range searchFilterSpecs["son_tarih"].values {
		assert.Contains(t, validDueDateFilters, value)
	}
	assert.Equal(t, validDueDateFilters, searchFilterSpecs["son_tarih"].values)
}

// TestSearchOptionsCarriesOnlyWhatTheEngineReads pins the fields of SearchOptions: the
// engine reads each one. include_completed and search_fields were carried and never
// read, so a caller could set them to no effect
func TestSearchOptionsCarriesOnlyWhatTheEngineReads(t *testing.T) {
	var names []string
	for _, field := range reflect.VisibleFields(reflect.TypeOf(SearchOptions{})) {
		names = append(names, field.Name)
	}
	assert.Equal(t, []string{"Query", "Filters", "UseFuzzySearch", "FuzzyThreshold", "MaxResults", "SortBy", "SortDirection"}, names)
}
