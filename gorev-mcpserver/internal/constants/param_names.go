package constants

// MCP tool parameter names to eliminate hardcoded strings throughout the codebase
const (
	// Core task parameters
	ParamID          = "id"
	ParamTitle       = "title"
	ParamDescription = "description"
	ParamPriority    = "priority"
	ParamStatus      = "status"
	ParamParentID    = "parent_id"
	ParamGorevID     = "gorev_id"

	// Task management parameters
	ParamAllProjects = "all_projects"
	ParamSort        = "sort"
	ParamFilter      = "filter"
	ParamTag         = "tag"
	ParamLimit       = "limit"
	ParamOffset      = "offset"
	ParamConfirm     = "confirm"

	// Dependency parameters
	ParamSourceID       = "source_id"
	ParamTargetID       = "target_id"
	ParamConnectionType = "connection_type"
	ParamNewParentID    = "new_parent_id"

	// Project parameters
	ParamName       = "name"
	ParamDefinition = "definition"

	// Template parameters
	ParamTemplateID = "template_id"
	ParamValues     = "values"
	ParamCategory   = "category"

	// AI context parameters
	ParamTaskID = "task_id"

	// The sort of the advanced mode of gorev_search
	ParamSortBy        = "sort_by"
	ParamSortDirection = "sort_direction"
)

// MCP tool names to eliminate hardcoded strings
const (
	ToolGorevDetay      = "gorev_detay"
	ToolGorevGuncelle   = "gorev_guncelle"
	ToolTemplateListele = "template_listele"
)

// Sort parameter values
const (
	SortDueDateAsc  = "due_date_asc"
	SortDueDateDesc = "due_date_desc"
)

// Filter parameter values
const (
	FilterUrgent  = "urgent"
	FilterOverdue = "overdue"
)

// taskListValue is a value the schema of gorev_listele offers, with the one the data
// layer reads for it: under sirala for a sort order, under filtre for a quick filter
type taskListValue struct {
	offered string
	read    string
}

// taskListSortOrders and taskListQuickFilters list the values the schema of
// gorev_listele offers, in its order, each with the one
// VeriYonetici.GorevleriGetirWithWorkspace reads for it. The REST route
// GET /api/v1/tasks takes the latter as they are.
var (
	taskListSortOrders   = []taskListValue{{SortDueDateAsc, "son_tarih_asc"}, {SortDueDateDesc, "son_tarih_desc"}}
	taskListQuickFilters = []taskListValue{{FilterUrgent, "acil"}, {FilterOverdue, "gecmis"}}
)

// TaskListSortOrders lists the sort orders the schema of gorev_listele offers
func TaskListSortOrders() []string { return offered(taskListSortOrders) }

// TaskListSortOrder gives the sort order the data layer reads for one the schema of
// gorev_listele offers, "" for any other value
func TaskListSortOrder(sortOrder string) string { return readAs(taskListSortOrders, sortOrder) }

// TaskListFilters lists the quick filters the schema of gorev_listele offers
func TaskListFilters() []string { return offered(taskListQuickFilters) }

// TaskListFilter gives the quick filter the data layer reads for one the schema of
// gorev_listele offers, "" for any other value
func TaskListFilter(quickFilter string) string { return readAs(taskListQuickFilters, quickFilter) }

// offered lists the values the schema offers, in order
func offered(values []taskListValue) []string {
	names := make([]string, len(values))
	for i, value := range values {
		names[i] = value.offered
	}
	return names
}

// readAs gives the value the data layer reads for the one the schema offers, "" when
// the schema does not offer it
func readAs(values []taskListValue, offeredValue string) string {
	for _, value := range values {
		if value.offered == offeredValue {
			return value.read
		}
	}
	return ""
}
