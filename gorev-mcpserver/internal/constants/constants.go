package constants

import "slices"

// DefaultAPIPort is the port the server listens on unless GOREV_API_PORT or the
// command that starts it names one
const DefaultAPIPort = "5082"

// Task status constants to eliminate hardcoded strings throughout the codebase
const (
	// TaskStatusPending represents a task that is waiting to be started
	TaskStatusPending = "beklemede"

	// TaskStatusInProgress represents a task that is currently being worked on
	TaskStatusInProgress = "devam_ediyor"

	// TaskStatusCompleted represents a task that has been completed
	TaskStatusCompleted = "tamamlandi"

	// TaskStatusCancelled represents a task that has been cancelled
	TaskStatusCancelled = "iptal"
)

// Priority constants to eliminate hardcoded strings throughout the codebase
const (
	// PriorityLow represents low priority tasks
	PriorityLow = "dusuk"

	// PriorityMedium represents medium priority tasks
	PriorityMedium = "orta"

	// PriorityHigh represents high priority tasks
	PriorityHigh = "yuksek"
)

// Dependency type constants. The direction of a link is the same for every type: the
// source task is done first and the target task waits for it. What a type says is
// whether the link holds its target back (IsRelationDependency).
const (
	// DependencyTypeDependsOn is the type of a link that holds its target back
	DependencyTypeDependsOn = "depends_on"

	// DependencyTypeRelated is the type of a link between two tasks that only have to
	// do with each other. DependencyTypeIliskili is the same type under its Turkish name
	DependencyTypeRelated  = "related"
	DependencyTypeIliskili = "iliskili"

	// DependencyTypeBlocker is the type the MCP tool answered under its first name
	DependencyTypeBlocker = "blocker"

	// DependencyTypeOnceki, DependencyTypeBagimli and DependencyTypeBlocks are the
	// types a link was written with before this model. They hold their target back
	// like depends_on, and a new link can still be made with them
	DependencyTypeOnceki  = "onceki"
	DependencyTypeBagimli = "bagimli"
	DependencyTypeBlocks  = "blocks"
)

// Common task limits and defaults
const (
	// DefaultTaskLimit is the default number of tasks to return in listings
	DefaultTaskLimit = 50

	// MaxTaskLimit is the maximum number of tasks allowed in a single request
	MaxTaskLimit = 200

	// DefaultRecentTaskLimit is the default number of recent tasks to return
	DefaultRecentTaskLimit = 5

	// DefaultPaginationOffset is the default pagination offset
	DefaultPaginationOffset = 0

	// MaxInlineDescriptionLength is the maximum length for inline task descriptions
	MaxInlineDescriptionLength = 50

	// TagSizeConstant is the constant added to tag name length for calculations
	TagSizeConstant = 5

	// TruncatedDescriptionLength is the length for truncated descriptions
	TruncatedDescriptionLength = 47

	// DefaultSuggestionLimit is the default number of suggestions to return
	DefaultSuggestionLimit = 10

	// BaseResponseSize is the base size estimate for formatting responses
	BaseResponseSize = 100

	// DependencyInfoSize is the size estimate for dependency information
	DependencyInfoSize = 100

	// MaxDescriptionDisplayLength is the maximum length for displaying descriptions
	MaxDescriptionDisplayLength = 100

	// MaxRecentTasks is the maximum number of recent tasks to keep in AI context
	MaxRecentTasks = 10

	// MaxSummaryItems is the maximum number of items to show in AI context summaries
	MaxSummaryItems = 5

	// MaxInteractionHistory is the maximum number of AI interactions to retrieve
	MaxInteractionHistory = 50

	// DateFormatSize is the estimated size for date formatting
	DateFormatSize = 30

	// ShortIDLength is the length for truncated task IDs
	ShortIDLength = 8

	// MaxResponseSize is the maximum size for MCP responses
	MaxResponseSize = 20000

	// MaxDescriptionLength is the maximum length before truncating descriptions
	MaxDescriptionLength = 2000

	// MaxDescriptionTruncateLength is the length to truncate to (with ... added)
	MaxDescriptionTruncateLength = 1997

	// LastCreatedCount is the number for "last created" queries
	LastCreatedCount = 1

	// RecentlyCreatedCount is the number for "recently created" queries
	RecentlyCreatedCount = 5

	// MaxCommonWordsDisplay is the maximum common words to display before "and X more"
	MaxCommonWordsDisplay = 3

	// MaxEstimatedHours is the maximum hours for task estimation
	MaxEstimatedHours = 40
)

// Date format constants to eliminate hardcoded date formats
const (
	// DateFormatISO is the standard ISO date format YYYY-MM-DD
	DateFormatISO = "2006-01-02"

	// DateTimeFormatFull is the full datetime format
	DateTimeFormatFull = "2006-01-02 15:04:05"

	// DateTimeFormatMinute is the datetime to the minute
	DateTimeFormatMinute = "2006-01-02 15:04"

	// DateFormatDisplay is the human-readable date format
	DateFormatDisplay = "02 Jan 2006, 15:04"

	// DateFormatShort is the short date format for compact display
	DateFormatShort = "02/01"
)

// Confidence score constants for AI/ML operations
const (
	// ConfidenceVeryHigh for extremely reliable suggestions
	ConfidenceVeryHigh = 0.9

	// ConfidenceHigh for reliable suggestions
	ConfidenceHigh = 0.8

	// ConfidenceMedium for moderately reliable suggestions
	ConfidenceMedium = 0.7

	// ConfidenceLow for less reliable suggestions
	ConfidenceLow = 0.6

	// ConfidenceVeryLow for minimal confidence suggestions
	ConfidenceVeryLow = 0.3

	// ConfidenceThreshold minimum confidence for suggestions
	ConfidenceThreshold = 0.3

	// ConfidenceWeightHigh for high-importance NLP factors
	ConfidenceWeightHigh = 0.4

	// ConfidenceWeightMedium for medium-importance NLP factors
	ConfidenceWeightMedium = 0.3

	// ConfidenceWeightLow for low-importance NLP factors
	ConfidenceWeightLow = 0.2

	// ConfidenceWeightMinimal for minimal confidence adjustments
	ConfidenceWeightMinimal = 0.1

	// DefaultConfidence when no specific confidence can be calculated
	DefaultConfidence = 0.5
)

// Limit and threshold constants for various operations
const (
	// MaxTagsToDisplay maximum tags to show before summarizing
	MaxTagsToDisplay = 3

	// MaxSuggestionsToShow maximum suggestions to display
	MaxSuggestionsToShow = 3

	// SimilarityThreshold minimum similarity score for task matching
	SimilarityThreshold = 0.3

	// MinWordLength minimum word length for keyword extraction
	MinWordLength = 2

	// ConfidenceNormalizer for normalizing confidence scores
	ConfidenceNormalizer = 10.0

	// MaxSubtasksAuto maximum subtasks to auto-generate
	MaxSubtasksAuto = 5

	// WordsPerHourEstimate words per hour for time estimation
	WordsPerHourEstimate = 20.0

	// ComplexityWordCountHigh word count threshold for high complexity
	ComplexityWordCountHigh = 100

	// ComplexityWordCountMedium word count threshold for medium complexity
	ComplexityWordCountMedium = 30

	// ComplexityIndicatorMinimum minimum indicators for complexity detection
	ComplexityIndicatorMinimum = 3

	// MinimumTaskTimeHours minimum hours for task estimation
	MinimumTaskTimeHours = 0.5
)

// Priority scoring constants for suggestion ranking
const (
	// PriorityScoreHigh numeric value for high priority ranking
	PriorityScoreHigh = 3

	// PriorityScoreMedium numeric value for medium priority ranking
	PriorityScoreMedium = 2

	// PriorityScoreLow numeric value for low priority ranking
	PriorityScoreLow = 1
)

// GetValidTaskStatuses returns all valid task status values
func GetValidTaskStatuses() []string {
	return []string{
		TaskStatusPending,
		TaskStatusInProgress,
		TaskStatusCompleted,
		TaskStatusCancelled,
	}
}

// GetValidPriorities returns all valid priority values
func GetValidPriorities() []string {
	return []string{
		PriorityLow,
		PriorityMedium,
		PriorityHigh,
	}
}

// RelationDependencyTypes lists the types of a link that holds nothing back
func RelationDependencyTypes() []string {
	return []string{DependencyTypeRelated, DependencyTypeIliskili}
}

// IsRelationDependency says whether a link of the type holds nothing back. A link of
// any other type holds its target back until its source is completed: depends_on and
// blocker, onceki, bagimli and blocks, which were written before this rule, and a type
// the server does not know, which only a link written before the check of the type can
// have (see KnownDependencyTypes)
func IsRelationDependency(dependencyType string) bool {
	for _, relationType := range RelationDependencyTypes() {
		if dependencyType == relationType {
			return true
		}
	}
	return false
}

// OfferedDependencyTypes lists the four types the schema of gorev_bagimlilik_ekle
// offers. A new link can be made with three more, see KnownDependencyTypes
func OfferedDependencyTypes() []string {
	return []string{
		DependencyTypeDependsOn,
		DependencyTypeRelated,
		DependencyTypeIliskili,
		DependencyTypeBlocker,
	}
}

// KnownDependencyTypes lists the types a new link can be made with: the four the
// schema of gorev_bagimlilik_ekle offers and the three written before this model. A
// link of any other type is refused, nothing is stored
func KnownDependencyTypes() []string {
	return append(OfferedDependencyTypes(),
		DependencyTypeOnceki,
		DependencyTypeBagimli,
		DependencyTypeBlocks,
	)
}

// IsKnownDependencyType says whether a new link can be made with the type
func IsKnownDependencyType(dependencyType string) bool {
	return slices.Contains(KnownDependencyTypes(), dependencyType)
}

// IsValidTaskStatus checks if a given status is valid
func IsValidTaskStatus(status string) bool {
	for _, validStatus := range GetValidTaskStatuses() {
		if status == validStatus {
			return true
		}
	}
	return false
}

// IsValidPriority checks if a given priority is valid
func IsValidPriority(priority string) bool {
	for _, validPriority := range GetValidPriorities() {
		if priority == validPriority {
			return true
		}
	}
	return false
}

// Template-related constants for form options
var (
	// ValidEnvironments for deployment environments in templates
	ValidEnvironments = []string{"development", "staging", "production"}

	// ValidEffortLevels for effort estimation in templates
	ValidEffortLevels = []string{"küçük", "orta", "büyük"}
)

// Error format constants to eliminate duplicated error patterns
const (
	// ErrorFormatValidation for validation errors
	ErrorFormatValidation = "validation failed: %v"

	// ErrorFormatTool for tool operation errors
	ErrorFormatTool = "tool error: %v"

	// ErrorFormatDatabase for database operation errors
	ErrorFormatDatabase = "database error: %v"

	// ErrorFormatMigration for migration errors
	ErrorFormatMigration = "migration failed: %v"

	// ErrorFormatTemplate for template errors
	ErrorFormatTemplate = "template error: %v"

	// ErrorFormatParamRequired for required parameter errors
	ErrorFormatParamRequired = "required parameter missing: %s"

	// ErrorFormatParamInvalid for invalid parameter errors
	ErrorFormatParamInvalid = "invalid parameter value: %s = %v"

	// ErrorFormatTaskNotFound for task not found errors
	ErrorFormatTaskNotFound = "task not found: %s"

	// ErrorFormatProjectNotFound for project not found errors
	ErrorFormatProjectNotFound = "project not found: %s"

	// ErrorFormatUnauthorized for authorization errors
	ErrorFormatUnauthorized = "unauthorized operation: %s"

	// ErrorFormatTimeout for timeout errors
	ErrorFormatTimeout = "operation timeout: %s"

	// ErrorFormatUnexpected for unexpected errors
	ErrorFormatUnexpected = "unexpected error in %s: %v"
)

// Common error prefix patterns
const (
	// ErrorPrefixFailed for "Failed to..." patterns
	ErrorPrefixFailed = "Failed to %s"

	// ErrorPrefixCannot for "Cannot..." patterns
	ErrorPrefixCannot = "Cannot %s"

	// ErrorPrefixUnable for "Unable to..." patterns
	ErrorPrefixUnable = "Unable to %s"
)

// ============================================================================
// Unified Tool Action Constants
// ============================================================================

// Action constants for unified MCP tools to eliminate magic strings
const (
	// Common CRUD actions
	ActionSet    = "set"
	ActionGet    = "get"
	ActionClear  = "clear"
	ActionSave   = "save"
	ActionLoad   = "load"
	ActionList   = "list"
	ActionDelete = "delete"
	ActionAdd    = "add"
	ActionRemove = "remove"
	ActionShow   = "show"
	ActionStats  = "stats"

	// IDE management actions
	ActionDetect    = "detect"
	ActionInstall   = "install"
	ActionUninstall = "uninstall"
	ActionStatus    = "status"
	ActionUpdate    = "update"

	// What an interaction with a task records (ai_interactions.action_type). The summary
	// of a session counts the tasks which were created, updated and completed
	InteractionViewed    = "viewed"
	InteractionSetActive = "set_active"
	InteractionCreated   = "created"
	InteractionUpdated   = "updated"
	InteractionCompleted = "completed"

	// AI context actions
	ActionSetActive = "set_active"
	ActionGetActive = "get_active"
	ActionRecent    = "recent"
	ActionSummary   = "summary"

	// Bulk operation actions
	ActionTransition = "transition"
	ActionTag        = "tag"
	ActionBulkUpdate = "update"

	// Hierarchy actions
	ActionCreateSubtask = "create_subtask"
	ActionChangeParent  = "change_parent"

	// Search modes
	ModeNLP      = "nlp"
	ModeAdvanced = "advanced"
	ModeHistory  = "history"

	// The sorts of the advanced mode of gorev_search: what the results are sorted by,
	// and in which direction. SearchEngine.sortResults reads the same values
	SearchSortRelevance = "relevance"
	SearchSortCreated   = "created"
	SearchSortUpdated   = "updated"
	SearchSortDueDate   = "due_date"
	SearchSortPriority  = "priority"

	SearchSortAscending  = "asc"
	SearchSortDescending = "desc"

	// AI actions
	ActionConfigure = "configure"
	ActionChat      = "chat"
	ActionSuggest   = "suggest"
	ActionAnalyze   = "analyze"
	ActionDecompose = "decompose"
	ActionSearchAI  = "search" // "search" to avoid conflict with gorev_search tool
	ActionEstimate  = "estimate"
)

// Valid action sets for unified tool validation
var (
	// ValidActiveProjectActions for aktif_proje tool
	ValidActiveProjectActions = []string{ActionSet, ActionGet, ActionClear}

	// ValidBulkOperationActions for gorev_bulk tool
	ValidBulkOperationActions = []string{ActionTransition, ActionTag, ActionBulkUpdate}

	// ValidHierarchyActions for gorev_hierarchy tool
	ValidHierarchyActions = []string{ActionCreateSubtask, ActionChangeParent, ActionShow}

	// ValidFilterProfileActions for gorev_filter_profile tool
	ValidFilterProfileActions = []string{ActionSave, ActionLoad, ActionList, ActionDelete}

	// ValidIDEActions for gorev_ide tool
	ValidIDEActions = []string{ActionDetect, ActionInstall, ActionUninstall, ActionStatus, ActionUpdate}

	// IDETypes are the IDEs the gorev_ide tool works with
	IDETypes = []string{"vscode", "cursor", "windsurf"}

	// IDETypesWithAll is IDETypes and "all", for every detected IDE
	IDETypesWithAll = []string{"vscode", "cursor", "windsurf", "all"}

	// ValidContextActions for gorev_context tool
	ValidContextActions = []string{ActionSetActive, ActionGetActive, ActionRecent, ActionSummary}

	// ValidSearchModes for gorev_search tool
	ValidSearchModes = []string{ModeNLP, ModeAdvanced, ModeHistory}

	// ValidSearchSortBy lists what the advanced mode of gorev_search sorts its results
	// by: the relevance score, the creation or the update time, the due date or the priority
	ValidSearchSortBy = []string{SearchSortRelevance, SearchSortCreated, SearchSortUpdated, SearchSortDueDate, SearchSortPriority}

	// ValidSearchSortDirections lists the directions the advanced mode of gorev_search
	// sorts its results in
	ValidSearchSortDirections = []string{SearchSortAscending, SearchSortDescending}

	// ValidSuggestionTypes lists the types gorev_suggestions can be asked for; the
	// suggestion engine has one group of suggestions per type
	ValidSuggestionTypes = []string{"deadline_risk", "next_action", "similar_task", "template"}

	// ValidAIActions for gorev_ai tool
	ValidAIActions = []string{ActionConfigure, ActionChat, ActionSuggest, ActionAnalyze, ActionDecompose, ActionSearchAI, ActionEstimate, ActionStatus}
)
