package constants

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsValidTaskStatus(t *testing.T) {
	tests := []struct {
		name     string
		status   string
		expected bool
	}{
		{"Valid pending status", TaskStatusPending, true},
		{"Valid in progress status", TaskStatusInProgress, true},
		{"Valid completed status", TaskStatusCompleted, true},
		{"Valid cancelled status", TaskStatusCancelled, true},
		{"Invalid status", "invalid_status", false},
		{"Empty status", "", false},
		{"Case sensitive test", "PENDING", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsValidTaskStatus(tt.status)
			if result != tt.expected {
				t.Errorf("IsValidTaskStatus(%q) = %v, want %v", tt.status, result, tt.expected)
			}
		})
	}
}

func TestIsValidPriority(t *testing.T) {
	tests := []struct {
		name     string
		priority string
		expected bool
	}{
		{"Valid high priority", PriorityHigh, true},
		{"Valid medium priority", PriorityMedium, true},
		{"Valid low priority", PriorityLow, true},
		{"Invalid priority", "invalid_priority", false},
		{"Empty priority", "", false},
		{"Case sensitive test", "HIGH", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsValidPriority(tt.priority)
			if result != tt.expected {
				t.Errorf("IsValidPriority(%q) = %v, want %v", tt.priority, result, tt.expected)
			}
		})
	}
}

func TestIsRelationDependency(t *testing.T) {
	tests := []struct {
		name     string
		depType  string
		expected bool
	}{
		{"A link that only relates two tasks", DependencyTypeRelated, true},
		{"The same type under its Turkish name", DependencyTypeIliskili, true},
		{"A link that holds its target back", DependencyTypeDependsOn, false},
		{"The type the tool answered first", DependencyTypeBlocker, false},
		{"A type from before the rule was written down", "onceki", false},
		{"An unknown type", "invalid_type", false},
		{"No type", "", false},
		{"The type is read as it is written", "RELATED", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsRelationDependency(tt.depType)
			if result != tt.expected {
				t.Errorf("IsRelationDependency(%q) = %v, want %v", tt.depType, result, tt.expected)
			}
		})
	}
}

func TestGetValidTaskStatuses(t *testing.T) {
	statuses := GetValidTaskStatuses()

	// Check that it contains expected statuses
	expectedStatuses := []string{TaskStatusPending, TaskStatusInProgress, TaskStatusCompleted, TaskStatusCancelled}
	if len(statuses) != len(expectedStatuses) {
		t.Errorf("GetValidTaskStatuses() returned %d statuses, expected %d", len(statuses), len(expectedStatuses))
	}

	// Check each expected status is present
	for _, expected := range expectedStatuses {
		found := false
		for _, status := range statuses {
			if status == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("GetValidTaskStatuses() missing expected status: %s", expected)
		}
	}
}

func TestGetValidPriorities(t *testing.T) {
	priorities := GetValidPriorities()

	// Check that it contains expected priorities
	expectedPriorities := []string{PriorityHigh, PriorityMedium, PriorityLow}
	if len(priorities) != len(expectedPriorities) {
		t.Errorf("GetValidPriorities() returned %d priorities, expected %d", len(priorities), len(expectedPriorities))
	}

	// Check each expected priority is present
	for _, expected := range expectedPriorities {
		found := false
		for _, priority := range priorities {
			if priority == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("GetValidPriorities() missing expected priority: %s", expected)
		}
	}
}

func TestOfferedDependencyTypes(t *testing.T) {
	depTypes := OfferedDependencyTypes()

	// Check that it contains expected dependency types
	expectedTypes := []string{DependencyTypeDependsOn, DependencyTypeRelated, DependencyTypeIliskili, DependencyTypeBlocker}
	if len(depTypes) != len(expectedTypes) {
		t.Errorf("OfferedDependencyTypes() returned %d types, expected %d", len(depTypes), len(expectedTypes))
	}

	// Check each expected type is present
	for _, expected := range expectedTypes {
		found := false
		for _, depType := range depTypes {
			if depType == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("OfferedDependencyTypes() missing expected type: %s", expected)
		}
	}
}

func TestKnownDependencyTypes(t *testing.T) {
	known := KnownDependencyTypes()

	// The four the schema offers and the three written before the model
	expected := []string{DependencyTypeDependsOn, DependencyTypeRelated, DependencyTypeIliskili, DependencyTypeBlocker,
		DependencyTypeOnceki, DependencyTypeBagimli, DependencyTypeBlocks}
	if len(known) != len(expected) {
		t.Errorf("KnownDependencyTypes() returned %d types, expected %d", len(known), len(expected))
	}
	for _, want := range expected {
		if !slices.Contains(known, want) {
			t.Errorf("KnownDependencyTypes() missing expected type: %s", want)
		}
	}
	for _, offered := range OfferedDependencyTypes() {
		if !slices.Contains(known, offered) {
			t.Errorf("KnownDependencyTypes() does not know a type the schema offers: %s", offered)
		}
	}

	tests := []struct {
		name     string
		depType  string
		expected bool
	}{
		{"A type the schema offers", DependencyTypeBlocker, true},
		{"A type written before the model", DependencyTypeBlocks, true},
		{"A typo", "relted", false},
		{"No type", "", false},
		{"A type is read as it is written", "RELATED", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if result := IsKnownDependencyType(tt.depType); result != tt.expected {
				t.Errorf("IsKnownDependencyType(%q) = %v, want %v", tt.depType, result, tt.expected)
			}
		})
	}
}

// TestTaskListSortOrdersAndFilters pins the mapping of gorev_listele: every sort order
// and quick filter the schema offers reaches the data layer under the value it reads,
// which the REST route GET /api/v1/tasks takes as it is
func TestTaskListSortOrdersAndFilters(t *testing.T) {
	sortOrders := map[string]string{SortDueDateAsc: "son_tarih_asc", SortDueDateDesc: "son_tarih_desc"}
	quickFilters := map[string]string{FilterUrgent: "acil", FilterOverdue: "gecmis"}

	var offeredSort, offeredFilter []string
	for offered, read := range sortOrders {
		assert.Equal(t, read, TaskListSortOrder(offered), "the sort order %s", offered)
		offeredSort = append(offeredSort, offered)
	}
	for offered, read := range quickFilters {
		assert.Equal(t, read, TaskListFilter(offered), "the quick filter %s", offered)
		offeredFilter = append(offeredFilter, offered)
	}
	slices.Sort(offeredSort)
	slices.Sort(offeredFilter)
	assert.Equal(t, offeredSort, slices.Sorted(slices.Values(TaskListSortOrders())), "the schema offers the mapped sort orders")
	assert.Equal(t, offeredFilter, slices.Sorted(slices.Values(TaskListFilters())), "the schema offers the mapped quick filters")

	// A value the schema does not offer maps onto nothing
	for _, value := range []string{"", "son_tarih_asc", "acil", SortDueDateAsc + " "} {
		assert.Empty(t, TaskListSortOrder(value), "%q", value)
		assert.Empty(t, TaskListFilter(value), "%q", value)
	}
}
