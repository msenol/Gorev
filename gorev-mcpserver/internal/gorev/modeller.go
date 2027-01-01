package gorev

import (
	"time"

	"github.com/msenol/gorev/internal/constants"
)

// Gorev temel görev yapısı (task structure)
type Gorev struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	Priority    string     `json:"priority"`
	ProjeID     string     `json:"proje_id,omitempty"`
	ProjeName   string     `json:"proje_name,omitempty"` // Project name for Web UI/VS Code
	ParentID    string     `json:"parent_id,omitempty"`
	WorkspaceID string     `json:"workspace_id,omitempty"` // Workspace ID for centralized mode
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DueDate     *time.Time `json:"due_date,omitempty"`
	Tags        []*Etiket  `json:"tags,omitempty"`
	Subtasks    []*Gorev   `json:"subtasks,omitempty"`
	Level       int        `json:"level,omitempty"`
	// Dependency counters - For TreeView display (omitempty removed - send 0 values too)
	DependencyCount            int `json:"dependency_count"`
	UncompletedDependencyCount int `json:"uncompleted_dependency_count"`
	DependentOnThisCount       int `json:"dependent_on_this_count"`
	// Dependencies - For task detail panel (Turkish field names for VS Code extension)
	Bagimliliklar []Bagimlilik `json:"bagimliliklar,omitempty"`
}

// Bagimlilik bağımlılık bilgisi (dependency info for VS Code extension)
type Bagimlilik struct {
	KaynakID    string `json:"kaynak_id"`
	HedefID     string `json:"hedef_id"`
	BaglantiTip string `json:"baglanti_tip"`
	HedefBaslik string `json:"hedef_baslik,omitempty"`
	HedefDurum  string `json:"hedef_durum,omitempty"`
}

// Etiket görevleri kategorize etmek için kullanılır (tag for categorizing tasks)
type Etiket struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Proje görevleri gruplamak için kullanılır (project for grouping tasks)
type Proje struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Definition  string    `json:"definition"`
	WorkspaceID string    `json:"workspace_id,omitempty"` // Workspace ID for centralized mode
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	TaskCount   int       `json:"task_count"`
}

// Ozet sistem durumu özeti (summary of system status)
type Ozet struct {
	TotalProjects       int `json:"total_projects"`
	TotalTasks          int `json:"total_tasks"`
	PendingTasks        int `json:"pending_tasks"`
	InProgressTasks     int `json:"in_progress_tasks"`
	CompletedTasks      int `json:"completed_tasks"`
	HighPriorityTasks   int `json:"high_priority_tasks"`
	MediumPriorityTasks int `json:"medium_priority_tasks"`
	LowPriorityTasks    int `json:"low_priority_tasks"`
}

// Baglanti is a link between two tasks. The source task is done first and the target
// task waits for it, unless the type of the link is a relation, which only says that
// the two tasks have to do with each other
type Baglanti struct {
	ID             string `json:"id"`
	SourceID       string `json:"source_id"`
	TargetID       string `json:"target_id"`
	ConnectionType string `json:"connection_type"`
}

// BekletirMi says whether the link holds its target back: every link but a relation does
func (b *Baglanti) BekletirMi() bool {
	return !constants.IsRelationDependency(b.ConnectionType)
}

// taramaHedefleri is where the columns of a link are read, in the order the queries of
// the links select them
func (b *Baglanti) taramaHedefleri() []interface{} {
	return []interface{}{&b.ID, &b.SourceID, &b.TargetID, &b.ConnectionType}
}

// BaglantiDetay is a link with the tasks at its two ends, as VeriYonetici.
// BaglantilariGorevlerleGetir answers it. The tasks are read without their tags. A task
// that is gone is nil
type BaglantiDetay struct {
	Baglanti
	Kaynak *Gorev // the task that is done first
	Hedef  *Gorev // the task that waits
}

// DigerTarafi answers the task a link names next to the task gorevID: the one that is
// done first when the task waits for it, else the one that waits for the task. It is
// nil when that task is gone
func (b *BaglantiDetay) DigerTarafi(gorevID string) *Gorev {
	if b.TargetID == gorevID {
		return b.Kaynak
	}
	return b.Hedef
}

// GorevTemplate görev oluşturma şablonu (task creation template). Its Fields and
// SampleValues are never nil: a template without them has an empty list and an empty map.
type GorevTemplate struct {
	ID                  string            `json:"id"`
	Name                string            `json:"name"`
	Definition          string            `json:"definition"`
	Alias               string            `json:"alias"` // Short alias (e.g. bug, feature, research)
	DefaultTitle        string            `json:"default_title"`
	DescriptionTemplate string            `json:"description_template"`
	Fields              []TemplateAlan    `json:"fields"`
	SampleValues        map[string]string `json:"sample_values"`
	Category            string            `json:"category"`
	Active              bool              `json:"active"`
	// Multi-language support
	LanguageCode   string  `json:"language_code"`    // tr, en, etc.
	BaseTemplateID *string `json:"base_template_id"` // Groups templates by language
	// WorkspaceID is the workspace the template is stored under in the centralized
	// mode; the built-in templates stand under the default workspace and belong to all
	WorkspaceID string `json:"workspace_id,omitempty"`
}

// TemplateAlan template'deki özelleştirilebilir alanlar (customizable template fields)
type TemplateAlan struct {
	Name     string   `json:"name"`
	Type     string   `json:"type"` // text, select, date, number
	Required bool     `json:"required"`
	Default  string   `json:"default"`
	Options  []string `json:"options,omitempty"`
}

// GorevHiyerarsi görev hiyerarşi bilgilerini tutar (task hierarchy information)
type GorevHiyerarsi struct {
	Gorev              *Gorev   `json:"gorev"`
	ParentTasks        []*Gorev `json:"parent_tasks,omitempty"`
	TotalSubtasks      int      `json:"total_subtasks"`
	CompletedSubtasks  int      `json:"completed_subtasks"`
	InProgressSubtasks int      `json:"in_progress_subtasks"`
	PendingSubtasks    int      `json:"pending_subtasks"`
	ProgressPercentage float64  `json:"progress_percentage"`
}

// Note: AIInteraction and AIContext are defined in ai_context_yonetici.go, where
// their tables are read and written

// FileWatch dosya izleme kaydı (file watch record)
type FileWatch struct {
	ID        string    `json:"id"`
	FilePath  string    `json:"file_path"`
	TaskID    string    `json:"task_id"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// FileChange dosya değişikliği kaydı (file change record)
type FileChange struct {
	ID         string    `json:"id"`
	WatchID    string    `json:"watch_id"`
	ChangeType string    `json:"change_type"` // created, modified, deleted
	Timestamp  time.Time `json:"timestamp"`
}
