package gorev

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/i18n"
)

// setupTestI18n initializes the i18n system for tests
func setupTestI18n() {
	// Initialize i18n with Turkish (default) for tests
	_ = i18n.Initialize()
}

// MockVeriYonetici is a mock implementation of VeriYonetici for testing
type MockVeriYonetici struct {
	gorevler      map[string]*Gorev
	projeler      map[string]*Proje
	baglantilar   []*Baglanti
	aktifProjeID  string
	aktifProjeSet bool

	// AI Context specific data for tests
	aiContext         *AIContext
	interactions      []*AIInteraction
	todayInteractions []*AIInteraction
	allTasks          []*Gorev
	tags              map[string]*Etiket

	// AI Configuration specific data for tests (keyed by project ID)
	aiProviderConfigs map[string]*AIProviderYap

	// Control behavior
	shouldFailGorevKaydet    bool
	shouldFailGorevGetir     bool
	shouldFailGorevGuncelle  bool
	shouldFailGorevSil       bool
	shouldFailProjeKaydet    bool
	shouldFailProjeGetir     bool
	shouldFailGorevleriGetir bool
	shouldFailProjeleriGetir bool
	shouldFailGorevListele   bool
	shouldFailAktifProje     bool
	shouldFailBaglantiEkle   bool
	shouldReturnError        bool
	errorToReturn            error

	// Additional mock data for coverage tests
	etiketler map[string]*Etiket

	// Filter profiles and the searches made, by workspace
	filterProfiles map[string][]*FilterProfile
	searchHistory  map[string][]*SearchHistoryEntry
}

// Test additional IsYonetici functions for better coverage

func TestIsYonetici_VeriYonetici(t *testing.T) {
	setupTestI18n()

	mockVeri := &MockVeriYonetici{
		gorevler: make(map[string]*Gorev),
		projeler: make(map[string]*Proje),
	}

	iy := YeniIsYonetici(mockVeri)

	// Test that VeriYonetici returns the same instance
	result := iy.VeriYonetici()
	if result != mockVeri {
		t.Error("VeriYonetici() should return the same instance that was passed to constructor")
	}
}

func TestIsYonetici_GorevOlustur_DateParsing(t *testing.T) {
	setupTestI18n()

	tests := []struct {
		name       string
		sonTarih   string
		expectErr  bool
		expectDate bool
	}{
		{
			name:       "Valid date",
			sonTarih:   "2024-12-31",
			expectErr:  false,
			expectDate: true,
		},
		{
			name:      "Invalid date format",
			sonTarih:  "31-12-2024",
			expectErr: true,
		},
		{
			name:       "Empty date",
			sonTarih:   "",
			expectErr:  false,
			expectDate: false,
		},
		{
			name:      "Invalid date",
			sonTarih:  "2024-13-01",
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockVeri := &MockVeriYonetici{
				gorevler:  make(map[string]*Gorev),
				etiketler: make(map[string]*Etiket),
			}
			iy := YeniIsYonetici(mockVeri)

			gorev, err := iy.GorevOlustur(context.Background(), "Test Task", "Test Description", "yuksek", "", tt.sonTarih, nil)

			if tt.expectErr {
				if err == nil {
					t.Error("Expected error for invalid date format")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if tt.expectDate {
				if gorev.DueDate == nil {
					t.Error("Expected SonTarih to be set")
				}
			} else {
				if gorev.DueDate != nil {
					t.Error("Expected SonTarih to be nil")
				}
			}
		})
	}
}

func TestIsYonetici_GorevOlustur_WithTags(t *testing.T) {
	setupTestI18n()

	mockVeri := &MockVeriYonetici{
		gorevler: make(map[string]*Gorev),
		tags:     make(map[string]*Etiket),
	}
	iy := YeniIsYonetici(mockVeri)

	etiketIsimleri := []string{"urgent", "bug"}

	gorev, err := iy.GorevOlustur(context.Background(), "Test Task", "Test Description", "yuksek", "", "", etiketIsimleri)

	if err != nil {
		t.Errorf("Unexpected error: %v", err)
		return
	}

	if len(gorev.Tags) != len(etiketIsimleri) {
		t.Errorf("Expected %d tags, got %d", len(etiketIsimleri), len(gorev.Tags))
	}
}

func TestIsYonetici_GorevOlustur_SaveError(t *testing.T) {
	setupTestI18n()

	mockVeri := &MockVeriYonetici{
		gorevler:              make(map[string]*Gorev),
		shouldFailGorevKaydet: true,
		errorToReturn:         errors.New("database error"),
	}
	iy := YeniIsYonetici(mockVeri)

	_, err := iy.GorevOlustur(context.Background(), "Test Task", "Test Description", "yuksek", "", "", nil)

	if err == nil {
		t.Error("Expected error when GorevKaydet fails")
	}
}

func TestIsYonetici_GorevListele_EmptyList(t *testing.T) {
	setupTestI18n()

	mockVeri := &MockVeriYonetici{
		gorevler: make(map[string]*Gorev),
	}
	iy := YeniIsYonetici(mockVeri)

	filters := make(map[string]interface{})
	gorevler, err := iy.GorevListele(context.Background(), filters)

	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if len(gorevler) != 0 {
		t.Errorf("Expected empty list, got %d items", len(gorevler))
	}
}

func TestIsYonetici_GorevListele_WithBulkDependencies(t *testing.T) {
	setupTestI18n()

	// task1 depends on two tasks of which one is completed; task2 depends on task1
	mockVeri := &MockVeriYonetici{
		gorevler: map[string]*Gorev{
			"task1":       {ID: "task1", Title: "Task 1", Status: constants.TaskStatusPending},
			"task2":       {ID: "task2", Title: "Task 2", Status: constants.TaskStatusPending},
			"prereq-done": {ID: "prereq-done", Title: "Completed prerequisite", Status: constants.TaskStatusCompleted},
			"prereq-open": {ID: "prereq-open", Title: "Open prerequisite", Status: constants.TaskStatusPending},
		},
		baglantilar: []*Baglanti{
			// A link means that its target task depends on its source task;
			// the mock derives the dependency counts from these links
			{ID: "b1", SourceID: "prereq-done", TargetID: "task1", ConnectionType: "onceki"},
			{ID: "b2", SourceID: "prereq-open", TargetID: "task1", ConnectionType: "onceki"},
			{ID: "b3", SourceID: "task1", TargetID: "task2", ConnectionType: "onceki"},
		},
	}

	iy := YeniIsYonetici(mockVeri)

	filters := make(map[string]interface{})
	gorevler, err := iy.GorevListele(context.Background(), filters)
	if err != nil {
		t.Fatalf("GorevListele failed: %v", err)
	}

	// Every task of the store is listed with the counts derived from the links
	type counts struct {
		dependencies, uncompleted, dependents int
	}
	expectedCounts := map[string]counts{
		"task1":       {dependencies: 2, uncompleted: 1, dependents: 1},
		"task2":       {dependencies: 1, uncompleted: 1, dependents: 0},
		"prereq-done": {dependencies: 0, uncompleted: 0, dependents: 1},
		"prereq-open": {dependencies: 0, uncompleted: 0, dependents: 1},
	}

	if len(gorevler) != len(expectedCounts) {
		t.Errorf("Expected %d tasks, got %d", len(expectedCounts), len(gorevler))
	}

	for _, gorev := range gorevler {
		expected, known := expectedCounts[gorev.ID]
		if !known {
			t.Errorf("Unexpected task %s in the list", gorev.ID)
			continue
		}
		got := counts{gorev.DependencyCount, gorev.UncompletedDependencyCount, gorev.DependentOnThisCount}
		if got != expected {
			t.Errorf("%s: got %+v, want %+v", gorev.ID, got, expected)
		}
	}
}

// Test additional functions that need coverage

func TestIsYonetici_GorevGetir(t *testing.T) {
	setupTestI18n()

	task := &Gorev{
		ID:     "test-id",
		Title:  "Test Task",
		Status: "beklemede",
	}

	mockVeri := &MockVeriYonetici{
		gorevler: map[string]*Gorev{
			"test-id": task,
		},
	}
	iy := YeniIsYonetici(mockVeri)

	// Test successful get
	result, err := iy.GorevGetir(context.Background(), "test-id")
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if result.ID != "test-id" {
		t.Errorf("Expected ID 'test-id', got '%s'", result.ID)
	}

	// Test not found
	_, err = iy.GorevGetir(context.Background(), "non-existent")
	if err == nil {
		t.Error("Expected error for non-existent task")
	}
}

func TestIsYonetici_ProjeGetir(t *testing.T) {
	setupTestI18n()

	proje := &Proje{
		ID:         "test-proje",
		Name:       "Test Project",
		Definition: "Test Description",
	}

	mockVeri := &MockVeriYonetici{
		projeler: map[string]*Proje{
			"test-proje": proje,
		},
	}
	iy := YeniIsYonetici(mockVeri)

	// Test successful get
	result, err := iy.ProjeGetir(context.Background(), "test-proje")
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if result.ID != "test-proje" {
		t.Errorf("Expected ID 'test-proje', got '%s'", result.ID)
	}

	// Test not found
	_, err = iy.ProjeGetir(context.Background(), "non-existent")
	if err == nil {
		t.Error("Expected error for non-existent project")
	}
}

func TestIsYonetici_AktifProjeAyarla(t *testing.T) {
	setupTestI18n()

	proje := &Proje{
		ID:   "test-proje",
		Name: "Test Project",
	}

	mockVeri := &MockVeriYonetici{
		projeler: map[string]*Proje{
			"test-proje": proje,
		},
	}
	iy := YeniIsYonetici(mockVeri)

	// Test setting active project
	err := iy.AktifProjeAyarla(context.Background(), "test-proje")
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	// Test setting non-existent project
	err = iy.AktifProjeAyarla(context.Background(), "non-existent")
	if err == nil {
		t.Error("Expected error for non-existent project")
	}
}

func TestIsYonetici_AktifProjeGetir(t *testing.T) {
	setupTestI18n()

	proje := &Proje{
		ID:   "test-proje",
		Name: "Test Project",
	}

	mockVeri := &MockVeriYonetici{
		projeler: map[string]*Proje{
			"test-proje": proje,
		},
		aktifProjeID:  "test-proje",
		aktifProjeSet: true,
	}
	iy := YeniIsYonetici(mockVeri)

	// Test getting active project
	result, err := iy.AktifProjeGetir(context.Background())
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if result.ID != "test-proje" {
		t.Errorf("Expected ID 'test-proje', got '%s'", result.ID)
	}

	// Test no active project
	mockVeri.aktifProjeSet = false
	_, err = iy.AktifProjeGetir(context.Background())
	if err == nil {
		t.Error("Expected error when no active project is set")
	}
}

func TestIsYonetici_AktifProjeKaldir(t *testing.T) {
	setupTestI18n()

	mockVeri := &MockVeriYonetici{
		aktifProjeID:  "test-proje",
		aktifProjeSet: true,
	}
	iy := YeniIsYonetici(mockVeri)

	// Test removing active project
	err := iy.AktifProjeKaldir(context.Background())
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
}

func TestIsYonetici_ProjeGorevleri(t *testing.T) {
	setupTestI18n()

	task1 := &Gorev{
		ID:      "task1",
		Title:   "Task 1",
		ProjeID: "proje1",
	}
	task2 := &Gorev{
		ID:      "task2",
		Title:   "Task 2",
		ProjeID: "proje1",
	}
	task3 := &Gorev{
		ID:      "task3",
		Title:   "Task 3",
		ProjeID: "proje2",
	}

	mockVeri := &MockVeriYonetici{
		gorevler: map[string]*Gorev{
			"task1": task1,
			"task2": task2,
			"task3": task3,
		},
	}
	iy := YeniIsYonetici(mockVeri)

	// Test getting tasks for project
	result, err := iy.ProjeGorevleri(context.Background(), "proje1")
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if len(result) != 2 {
		t.Errorf("Expected 2 tasks, got %d", len(result))
	}

	// Check that returned tasks belong to the correct project
	for _, gorev := range result {
		if gorev.ProjeID != "proje1" {
			t.Errorf("Expected ProjeID 'proje1', got '%s'", gorev.ProjeID)
		}
	}
}

func TestIsYonetici_ProjeGorevSayisi(t *testing.T) {
	setupTestI18n()

	task1 := &Gorev{ID: "task1", ProjeID: "proje1"}
	task2 := &Gorev{ID: "task2", ProjeID: "proje1"}
	task3 := &Gorev{ID: "task3", ProjeID: "proje2"}

	mockVeri := &MockVeriYonetici{
		gorevler: map[string]*Gorev{
			"task1": task1,
			"task2": task2,
			"task3": task3,
		},
	}
	iy := YeniIsYonetici(mockVeri)

	// Test getting task count for project
	count, err := iy.ProjeGorevSayisi(context.Background(), "proje1")
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if count != 2 {
		t.Errorf("Expected count 2, got %d", count)
	}

	// Test empty project
	count, err = iy.ProjeGorevSayisi(context.Background(), "empty-proje")
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if count != 0 {
		t.Errorf("Expected count 0, got %d", count)
	}
}

func NewMockVeriYonetici() *MockVeriYonetici {
	return &MockVeriYonetici{
		gorevler:          make(map[string]*Gorev),
		projeler:          make(map[string]*Proje),
		baglantilar:       make([]*Baglanti, 0),
		tags:              make(map[string]*Etiket),
		aiContext:         &AIContext{RecentTasks: []string{}, SessionData: make(map[string]interface{})},
		interactions:      []*AIInteraction{},
		todayInteractions: []*AIInteraction{},
		shouldReturnError: false,
	}
}
func (m *MockVeriYonetici) AktifProjeAyarla(ctx context.Context, projeID string) error {
	if m.shouldFailAktifProje {
		return errors.New("mock error")
	}
	// Check if project exists (like real implementation)
	if _, exists := m.projeler[projeID]; !exists {
		return fmt.Errorf("proje bulunamadı: %s", projeID)
	}
	m.aktifProjeID = projeID
	m.aktifProjeSet = true
	return nil
}

func (m *MockVeriYonetici) AktifProjeGetir(ctx context.Context) (string, error) {
	if m.shouldFailAktifProje {
		return "", errors.New("mock error")
	}
	if !m.aktifProjeSet {
		return "", errors.New("aktif proje bulunamadı")
	}
	return m.aktifProjeID, nil
}

func (m *MockVeriYonetici) AktifProjeKaldir(ctx context.Context) error {
	if m.shouldFailAktifProje {
		return errors.New("mock error")
	}
	m.aktifProjeID = ""
	m.aktifProjeSet = false
	return nil
}

func (m *MockVeriYonetici) GorevKaydet(ctx context.Context, gorev *Gorev) error {
	if m.shouldFailGorevKaydet {
		return errors.New("mock error: gorev kaydet failed")
	}
	m.gorevler[gorev.ID] = gorev
	return nil
}

func (m *MockVeriYonetici) GorevGetir(ctx context.Context, id string) (*Gorev, error) {
	if m.shouldFailGorevGetir {
		return nil, errors.New("mock error: gorev getir failed")
	}
	gorev, ok := m.gorevler[id]
	if !ok {
		return nil, m.gorevYok()
	}
	return gorev, nil
}

// GorevTamIDGetir names a task by its ID or, from constants.ShortIDLength characters on,
// by the start of the only ID that has them, as VeriYonetici.GorevTamIDGetir does
func (m *MockVeriYonetici) GorevTamIDGetir(ctx context.Context, id string) (string, error) {
	if m.shouldFailGorevGetir {
		return "", errors.New("mock error: gorev getir failed")
	}
	if _, ok := m.gorevler[id]; ok {
		return id, nil
	}

	var eslesenler []string
	if len(id) >= constants.ShortIDLength {
		for gorevID := range m.gorevler {
			if strings.HasPrefix(gorevID, id) {
				eslesenler = append(eslesenler, gorevID)
			}
		}
	}
	switch len(eslesenler) {
	case 0:
		return "", m.gorevYok()
	case 1:
		return eslesenler[0], nil
	}
	slices.Sort(eslesenler)
	return "", &InvalidInputError{Message: i18n.TWithLang(i18n.FromContext(ctx), "error.ambiguousTaskId", map[string]interface{}{
		"Id":      id,
		"Matches": strings.Join(eslesenler, ", "),
	})}
}

// gorevYok is the error of the mock for a task it does not hold
func (m *MockVeriYonetici) gorevYok() error {
	return &NotFoundError{Message: i18n.TEntityNotFound("tr", "task", errors.New("not found"))}
}

func (m *MockVeriYonetici) GorevleriGetir(ctx context.Context, durum, sirala, filtre string) ([]*Gorev, error) {
	if m.shouldFailGorevleriGetir {
		return nil, errors.New("mock error: gorevleri getir failed")
	}
	if m.shouldReturnError {
		return nil, m.errorToReturn
	}

	// If allTasks is populated (for tests), use that
	if len(m.allTasks) > 0 {
		return m.allTasks, nil
	}

	// Otherwise, use the map
	var result []*Gorev
	for _, gorev := range m.gorevler {
		if durum == "" || gorev.Status == durum {
			result = append(result, gorev)
		}
	}
	return result, nil
}

func (m *MockVeriYonetici) GorevGuncelle(ctx context.Context, taskID string, params interface{}) error {
	if m.shouldFailGorevGuncelle {
		return errors.New("mock error: gorev guncelle failed")
	}
	gorev, ok := m.gorevler[taskID]
	if !ok {
		return errors.New("görev bulunamadı")
	}

	// Apply updates from params map
	if updateParams, ok := params.(map[string]interface{}); ok {
		for key, value := range updateParams {
			switch key {
			case "title":
				if val, ok := value.(string); ok {
					gorev.Title = val
				}
			case "description":
				if val, ok := value.(string); ok {
					gorev.Description = val
				}
			case "status":
				if val, ok := value.(string); ok {
					gorev.Status = val
				}
			case "priority":
				if val, ok := value.(string); ok {
					gorev.Priority = val
				}
			case "project_id":
				if val, ok := value.(string); ok {
					gorev.ProjeID = val
				}
			case "parent_id":
				if val, ok := value.(string); ok {
					gorev.ParentID = val
				}
			case "updated_at":
				if val, ok := value.(time.Time); ok {
					gorev.UpdatedAt = val
				}
			}
		}
	}
	return nil
}

func (m *MockVeriYonetici) GorevSil(ctx context.Context, id string) error {
	if m.shouldFailGorevSil {
		return errors.New("mock error: gorev sil failed")
	}
	if _, ok := m.gorevler[id]; !ok {
		return errors.New("görev bulunamadı")
	}
	delete(m.gorevler, id)
	return nil
}

func (m *MockVeriYonetici) ProjeKaydet(ctx context.Context, proje *Proje) error {
	if m.shouldFailProjeKaydet {
		return errors.New("mock error: proje kaydet failed")
	}
	m.projeler[proje.ID] = proje
	return nil
}

func (m *MockVeriYonetici) ProjeGuncelle(ctx context.Context, proje *Proje) error {
	m.projeler[proje.ID] = proje
	return nil
}

func (m *MockVeriYonetici) ProjeGetir(ctx context.Context, id string) (*Proje, error) {
	if m.shouldFailProjeGetir {
		return nil, errors.New("mock error: proje getir failed")
	}
	proje, ok := m.projeler[id]
	if !ok {
		return nil, errors.New("proje bulunamadı")
	}
	return proje, nil
}

func (m *MockVeriYonetici) ProjeleriGetir(ctx context.Context) ([]*Proje, error) {
	if m.shouldFailProjeleriGetir {
		return nil, errors.New("mock error: projeleri getir failed")
	}
	var result []*Proje
	for _, proje := range m.projeler {
		result = append(result, proje)
	}
	return result, nil
}

func (m *MockVeriYonetici) ProjeGorevleriGetir(ctx context.Context, projeID string) ([]*Gorev, error) {
	var result []*Gorev
	for _, gorev := range m.gorevler {
		if gorev.ProjeID == projeID {
			result = append(result, gorev)
		}
	}
	return result, nil
}

func (m *MockVeriYonetici) BulkBagimlilikSayilariGetir(gorevIDs []string) (map[string]int, error) {
	// Simple mock implementation
	result := make(map[string]int)
	for _, id := range gorevIDs {
		// Count total dependencies - tasks that this task depends on
		count := 0
		for _, b := range m.baglantilar {
			if b.TargetID == id && b.ConnectionType == "onceki" { // This task depends on the source task
				count++
			}
		}
		result[id] = count
	}
	return result, nil
}

func (m *MockVeriYonetici) BulkTamamlanmamiaBagimlilikSayilariGetir(gorevIDs []string) (map[string]int, error) {
	// Simple mock implementation
	result := make(map[string]int)
	for _, id := range gorevIDs {
		// Count uncompleted dependencies - tasks that this task depends on
		count := 0
		for _, b := range m.baglantilar {
			if b.TargetID == id && b.ConnectionType == "onceki" { // This task depends on the source task
				if kaynakGorev, exists := m.gorevler[b.SourceID]; exists {
					if kaynakGorev.Status != "tamamlandi" {
						count++
					}
				}
			}
		}
		result[id] = count
	}
	return result, nil
}

func (m *MockVeriYonetici) Kapat() error {
	return nil
}

func (m *MockVeriYonetici) EtiketleriGetir() ([]*Etiket, error) {
	if m.shouldReturnError {
		return nil, m.errorToReturn
	}
	var result []*Etiket
	for _, tag := range m.tags {
		result = append(result, tag)
	}
	return result, nil
}

func (m *MockVeriYonetici) EtiketOlustur(isim string) (*Etiket, error) {
	if m.shouldReturnError {
		return nil, m.errorToReturn
	}
	tag := &Etiket{ID: "tag-" + isim, Name: isim}
	m.tags[tag.ID] = tag
	return tag, nil
}

func (m *MockVeriYonetici) EtiketleriGetirVeyaOlustur(ctx context.Context, isimler []string) ([]*Etiket, error) {
	if m.shouldReturnError {
		return nil, m.errorToReturn
	}
	var result []*Etiket
	for _, isim := range isimler {
		// Try to find existing tag
		var found *Etiket
		for _, tag := range m.tags {
			if tag.Name == isim {
				found = tag
				break
			}
		}
		if found != nil {
			result = append(result, found)
		} else {
			// Create new tag
			tag, _ := m.EtiketOlustur(isim)
			result = append(result, tag)
		}
	}
	return result, nil
}

func (m *MockVeriYonetici) GorevEtiketleriniGetir(gorevID string) ([]*Etiket, error) {
	if m.shouldReturnError {
		return nil, m.errorToReturn
	}
	gorev, exists := m.gorevler[gorevID]
	if !exists {
		return nil, errors.New("task not found")
	}
	return gorev.Tags, nil
}

func (m *MockVeriYonetici) GorevEtiketleriniAyarla(ctx context.Context, gorevID string, etiketler []*Etiket) error {
	if m.shouldReturnError {
		return m.errorToReturn
	}
	gorev, exists := m.gorevler[gorevID]
	if !exists {
		return errors.New("task not found")
	}
	gorev.Tags = etiketler
	return nil
}

func (m *MockVeriYonetici) BaglantiEkle(ctx context.Context, baglanti *Baglanti) error {
	if m.shouldFailBaglantiEkle {
		return errors.New("mock error: baglanti ekle failed")
	}
	m.baglantilar = append(m.baglantilar, baglanti)
	return nil
}

func (m *MockVeriYonetici) BaglantiEkleYoksa(ctx context.Context, baglanti *Baglanti) error {
	if m.shouldFailBaglantiEkle {
		return errors.New("mock error: baglanti ekle failed")
	}
	for _, varolan := range m.baglantilar {
		if varolan.SourceID == baglanti.SourceID && varolan.TargetID == baglanti.TargetID && varolan.ConnectionType == baglanti.ConnectionType {
			return nil
		}
	}
	m.baglantilar = append(m.baglantilar, baglanti)
	return nil
}

func (m *MockVeriYonetici) BaglantiSil(ctx context.Context, kaynakID, hedefID string) error {
	for i, b := range m.baglantilar {
		if b.SourceID == kaynakID && b.TargetID == hedefID {
			m.baglantilar = append(m.baglantilar[:i], m.baglantilar[i+1:]...)
			return nil
		}
	}
	return errors.New("dependency not found")
}

func (m *MockVeriYonetici) BaglantilariGetir(ctx context.Context, gorevID string) ([]*Baglanti, error) {
	var result []*Baglanti
	for _, b := range m.baglantilar {
		if b.SourceID == gorevID || b.TargetID == gorevID {
			result = append(result, b)
		}
	}
	return result, nil
}

func (m *MockVeriYonetici) BaglantilariGorevlerleGetir(ctx context.Context, gorevID string) ([]*BaglantiDetay, error) {
	baglantilar, err := m.BaglantilariGetir(ctx, gorevID)
	if err != nil {
		return nil, err
	}

	var result []*BaglantiDetay
	for _, b := range baglantilar {
		result = append(result, &BaglantiDetay{Baglanti: *b, Kaynak: m.gorevler[b.SourceID], Hedef: m.gorevler[b.TargetID]})
	}
	return result, nil
}

func (m *MockVeriYonetici) EngelleyenBaglantilar(ctx context.Context) ([]*Baglanti, error) {
	var result []*Baglanti
	for _, b := range m.baglantilar {
		if !constants.IsRelationDependency(b.ConnectionType) {
			result = append(result, b)
		}
	}
	return result, nil
}

// Template mock methods
func (m *MockVeriYonetici) TemplateOlustur(ctx context.Context, template *GorevTemplate) error {
	return nil
}

func (m *MockVeriYonetici) TemplateGuncelle(ctx context.Context, template *GorevTemplate) error {
	return nil
}

func (m *MockVeriYonetici) TemplateListele(ctx context.Context, kategori string) ([]*GorevTemplate, error) {
	return []*GorevTemplate{}, nil
}

func (m *MockVeriYonetici) TemplateGetir(ctx context.Context, templateID string) (*GorevTemplate, error) {
	return &GorevTemplate{}, nil
}

func (m *MockVeriYonetici) TemplateAliasVeDilIleGetir(ctx context.Context, alias, languageCode string) (*GorevTemplate, error) {
	return &GorevTemplate{}, nil
}

func (m *MockVeriYonetici) TemplateAliasIleGetir(ctx context.Context, alias string) (*GorevTemplate, error) {
	return &GorevTemplate{}, nil
}

func (m *MockVeriYonetici) TemplateIDVeyaAliasIleGetir(ctx context.Context, idOrAlias string) (*GorevTemplate, error) {
	return &GorevTemplate{}, nil
}

func (m *MockVeriYonetici) TemplatedenGorevOlustur(ctx context.Context, templateID string, degerler map[string]string) (*Gorev, error) {
	return &Gorev{}, nil
}

func (m *MockVeriYonetici) VarsayilanTemplateleriOlustur(ctx context.Context) error {
	return nil
}

func (m *MockVeriYonetici) AltGorevleriGetir(ctx context.Context, parentID string) ([]*Gorev, error) {
	var result []*Gorev
	for _, gorev := range m.gorevler {
		if gorev.ParentID == parentID {
			result = append(result, gorev)
		}
	}
	return result, nil
}

func (m *MockVeriYonetici) UstGorevleriGetir(ctx context.Context, gorevID string) ([]*Gorev, error) {
	var result []*Gorev
	gorev, ok := m.gorevler[gorevID]
	if !ok || gorev.ParentID == "" {
		return result, nil
	}

	parent, ok := m.gorevler[gorev.ParentID]
	if ok {
		result = append(result, parent)
	}
	return result, nil
}

func (m *MockVeriYonetici) GorevHiyerarsiGetir(ctx context.Context, gorevID string) (*GorevHiyerarsi, error) {
	gorev, err := m.GorevGetir(context.Background(), gorevID)
	if err != nil {
		return nil, err
	}

	return &GorevHiyerarsi{
		Gorev:              gorev,
		ParentTasks:        []*Gorev{},
		TotalSubtasks:      0,
		CompletedSubtasks:  0,
		InProgressSubtasks: 0,
		PendingSubtasks:    0,
		ProgressPercentage: 0,
	}, nil
}

func (m *MockVeriYonetici) ParentIDGuncelle(ctx context.Context, gorevID, yeniParentID string) error {
	gorev, ok := m.gorevler[gorevID]
	if !ok {
		return errors.New("görev bulunamadı")
	}
	gorev.ParentID = yeniParentID
	return nil
}

// AI Context Management methods
func (m *MockVeriYonetici) AIContextGetir(ctx context.Context) (*AIContext, error) {
	if m.shouldReturnError {
		return nil, m.errorToReturn
	}
	return m.aiContext, nil
}

func (m *MockVeriYonetici) AIContextKaydet(ctx context.Context, context *AIContext) error {
	if m.shouldReturnError {
		return m.errorToReturn
	}
	m.aiContext = context
	return nil
}

func (m *MockVeriYonetici) AIInteractionKaydet(ctx context.Context, interaction *AIInteraction) error {
	if m.shouldReturnError {
		return m.errorToReturn
	}
	m.interactions = append(m.interactions, interaction)
	return nil
}

func (m *MockVeriYonetici) GorevAIInteraksiyonlariGetir(ctx context.Context, gorevIDleri []string) ([]*AIInteraction, error) {
	if m.shouldReturnError {
		return nil, m.errorToReturn
	}

	var interactions []*AIInteraction
	for _, interaction := range m.interactions {
		if slices.Contains(gorevIDleri, interaction.GorevID) {
			interactions = append(interactions, interaction)
		}
	}

	return interactions, nil
}

func (m *MockVeriYonetici) AIInteraksiyonlariEkle(ctx context.Context, interactions []*AIInteraction) error {
	if m.shouldReturnError {
		return m.errorToReturn
	}
	m.interactions = append(m.interactions, interactions...)

	return nil
}

func (m *MockVeriYonetici) AIInteractionlariGetir(ctx context.Context, limit int) ([]*AIInteraction, error) {
	if m.shouldReturnError {
		return nil, m.errorToReturn
	}
	if limit <= 0 || limit >= len(m.interactions) {
		return m.interactions, nil
	}
	return m.interactions[:limit], nil
}

func (m *MockVeriYonetici) AITodayInteractionlariGetir(ctx context.Context) ([]*AIInteraction, error) {
	if m.shouldReturnError {
		return nil, m.errorToReturn
	}
	return m.todayInteractions, nil
}

func (m *MockVeriYonetici) AILastInteractionGuncelle(ctx context.Context, taskID string, timestamp time.Time) error {
	return nil
}

func (m *MockVeriYonetici) AltGorevOlustur(ctx context.Context, parentID, baslik, aciklama, oncelik, sonTarihStr string, etiketIsimleri []string) (*Gorev, error) {
	return nil, nil
}

func (m *MockVeriYonetici) GorevDosyaYoluEkle(ctx context.Context, gorevID, dosyaYolu string) error {
	return nil
}

func (m *MockVeriYonetici) GorevDosyaYoluSil(ctx context.Context, gorevID, dosyaYolu string) error {
	return nil
}

func (m *MockVeriYonetici) GorevDosyaYollariGetir(gorevID string) ([]string, error) {
	return nil, nil
}

func (m *MockVeriYonetici) DosyaYoluGorevleriGetir(dosyaYolu string) ([]string, error) {
	return nil, nil
}

func (m *MockVeriYonetici) AIEtkilemasimKaydet(ctx context.Context, taskID string, interactionType, data, sessionID string) error {
	return nil
}

func (m *MockVeriYonetici) GorevSonAIEtkilesiminiGuncelle(ctx context.Context, gorevID string, timestamp time.Time) error {
	return nil
}

func (m *MockVeriYonetici) GorevDetay(ctx context.Context, id string) (*Gorev, error) {
	return m.GorevGetir(context.Background(), id)
}

func (m *MockVeriYonetici) GorevListele(ctx context.Context, filters map[string]interface{}) ([]*Gorev, error) {
	if m.shouldFailGorevListele {
		return nil, errors.New("mock error: gorev listele failed")
	}

	var result []*Gorev
	durum := ""
	if v, ok := filters["durum"]; ok {
		if s, ok := v.(string); ok {
			durum = s
		}
	}

	for _, gorev := range m.gorevler {
		// Apply durum filter if specified
		if durum == "" || gorev.Status == durum {
			result = append(result, gorev)
		}
	}
	return result, nil
}

func (m *MockVeriYonetici) GorevOlustur(ctx context.Context, params map[string]interface{}) (string, error) {
	gorev := &Gorev{ID: "test-id", Status: constants.TaskStatusPending, CreatedAt: time.Now()}
	if title, ok := params["title"].(string); ok {
		gorev.Title = title
	}
	if priority, ok := params["priority"].(string); ok {
		gorev.Priority = priority
	}
	m.gorevler[gorev.ID] = gorev
	return gorev.ID, nil
}

func (m *MockVeriYonetici) GorevBagimlilikGetir(ctx context.Context, gorevID string) ([]*Gorev, error) {
	var result []*Gorev
	for _, b := range m.baglantilar {
		if b.TargetID != gorevID || constants.IsRelationDependency(b.ConnectionType) {
			continue
		}
		if gorev, ok := m.gorevler[b.SourceID]; ok {
			result = append(result, gorev)
		}
	}
	return result, nil
}

// AI Configuration methods (same contract as VeriYonetici)

func (m *MockVeriYonetici) AISAProviderKaydet(ctx context.Context, projectID, provider, apiKey, model string, temperature float64, maxTokens int) error {
	if m.shouldReturnError {
		return m.errorToReturn
	}
	if m.aiProviderConfigs == nil {
		m.aiProviderConfigs = make(map[string]*AIProviderYap)
	}
	// Upsert, like the real implementation's INSERT ... ON CONFLICT
	m.aiProviderConfigs[projectID] = &AIProviderYap{
		ID:              fmt.Sprintf("mock-ai-provider-%s", projectID),
		ProjectID:       projectID,
		Provider:        provider,
		APIKeyEncrypted: apiKey,
		Model:           model,
		Temperature:     temperature,
		MaxTokens:       maxTokens,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	return nil
}

func (m *MockVeriYonetici) AISAProviderGetir(ctx context.Context, projectID string) (*AIProviderYap, error) {
	if m.shouldReturnError {
		return nil, m.errorToReturn
	}
	config, exists := m.aiProviderConfigs[projectID]
	if !exists {
		return nil, nil // Not configured
	}
	return config, nil
}

func (m *MockVeriYonetici) AISAConfigureKontrol(ctx context.Context, projectID string) bool {
	config, err := m.AISAProviderGetir(ctx, projectID)
	if err != nil || config == nil {
		return false
	}
	return config.Provider != ""
}

func (m *MockVeriYonetici) BulkBuGoreveBagimliSayilariGetir(gorevIDs []string) (map[string]int, error) {
	result := make(map[string]int)
	for _, id := range gorevIDs {
		// Count how many tasks depend on this task (this task as source)
		count := 0
		for _, b := range m.baglantilar {
			if b.SourceID == id && b.ConnectionType == "onceki" { // Other tasks depend on this task
				count++
			}
		}
		result[id] = count
	}
	return result, nil
}

func (m *MockVeriYonetici) GetDB() (*sql.DB, error) {
	// Return a mock DB connection or nil for testing
	// In real tests that need DB access, this should be mocked appropriately
	return nil, nil
}

// FilterProfileKaydet stores the profile under its workspace and name, as the data
// layer does
func (m *MockVeriYonetici) FilterProfileKaydet(ctx context.Context, workspaceID, name, description string, filters map[string]interface{}) (*FilterProfile, error) {
	if m.filterProfiles == nil {
		m.filterProfiles = map[string][]*FilterProfile{}
	}
	for _, profile := range m.filterProfiles[workspaceID] {
		if profile.Name == name {
			profile.Description, profile.Filters = description, filters
			return profile, nil
		}
	}
	profile := &FilterProfile{ID: len(m.filterProfiles[workspaceID]) + 1, Name: name, Description: description, Filters: filters}
	m.filterProfiles[workspaceID] = append(m.filterProfiles[workspaceID], profile)
	return profile, nil
}

// FilterProfileIDileGetir returns the profile of the workspace with the ID, or
// sql.ErrNoRows as the data layer does
func (m *MockVeriYonetici) FilterProfileIDileGetir(ctx context.Context, workspaceID string, id int) (*FilterProfile, error) {
	for _, profile := range m.filterProfiles[workspaceID] {
		if profile.ID == id {
			return profile, nil
		}
	}
	return nil, sql.ErrNoRows
}

func (m *MockVeriYonetici) FilterProfileIsimIleGetir(ctx context.Context, workspaceID, name string) (*FilterProfile, error) {
	for _, profile := range m.filterProfiles[workspaceID] {
		if profile.Name == name {
			return profile, nil
		}
	}
	return nil, sql.ErrNoRows
}

func (m *MockVeriYonetici) FilterProfileleriGetir(ctx context.Context, workspaceID string) ([]*FilterProfile, error) {
	return append([]*FilterProfile(nil), m.filterProfiles[workspaceID]...), nil
}

func (m *MockVeriYonetici) FilterProfileSil(ctx context.Context, workspaceID string, id int) error {
	profiles := m.filterProfiles[workspaceID]
	for i, profile := range profiles {
		if profile.ID == id {
			m.filterProfiles[workspaceID] = append(profiles[:i], profiles[i+1:]...)
			return nil
		}
	}
	return sql.ErrNoRows
}

func (m *MockVeriYonetici) FilterProfileKullanildi(ctx context.Context, workspaceID string, id int) error {
	for _, profile := range m.filterProfiles[workspaceID] {
		if profile.ID == id {
			profile.UseCount++
			return nil
		}
	}
	return sql.ErrNoRows
}

// Tests

func TestYeniIsYonetici(t *testing.T) {
	mockVY := NewMockVeriYonetici()
	iy := YeniIsYonetici(mockVY)

	if iy == nil {
		t.Fatal("YeniIsYonetici returned nil")
	}
	if iy.veriYonetici == nil {
		t.Error("veriYonetici not properly set")
	}
}

// TestMockVeriYonetici_AISAProvider verifies that the mock honours the same contract as
// VeriYonetici: an unconfigured project yields (nil, nil) and false, saving is an upsert
// per project, and shouldReturnError is honoured.
func TestMockVeriYonetici_AISAProvider(t *testing.T) {
	setupTestI18n()
	ctx := context.Background()

	t.Run("unconfigured project is not configured", func(t *testing.T) {
		m := NewMockVeriYonetici()

		config, err := m.AISAProviderGetir(ctx, "proje-1")
		if err != nil {
			t.Fatalf("AISAProviderGetir() error = %v, want nil", err)
		}
		if config != nil {
			t.Errorf("AISAProviderGetir() = %+v, want nil", config)
		}
		if m.AISAConfigureKontrol(ctx, "proje-1") {
			t.Error("AISAConfigureKontrol() = true, want false")
		}
	})

	t.Run("saved provider is returned and marks the project configured", func(t *testing.T) {
		// Struct literal without the constructor: the map must be created lazily
		m := &MockVeriYonetici{}
		if err := m.AISAProviderKaydet(ctx, "proje-1", "openrouter", "anahtar", "model-x", 0.5, 1024); err != nil {
			t.Fatalf("AISAProviderKaydet() error = %v", err)
		}

		config, err := m.AISAProviderGetir(ctx, "proje-1")
		if err != nil {
			t.Fatalf("AISAProviderGetir() error = %v", err)
		}
		if config == nil {
			t.Fatal("AISAProviderGetir() = nil, want the saved config")
		}
		if config.ProjectID != "proje-1" || config.Provider != "openrouter" || config.Model != "model-x" {
			t.Errorf("saved config = %+v, want proje-1/openrouter/model-x", config)
		}
		if config.Temperature != 0.5 || config.MaxTokens != 1024 {
			t.Errorf("saved config = %+v, want temperature 0.5 and maxTokens 1024", config)
		}
		if !m.AISAConfigureKontrol(ctx, "proje-1") {
			t.Error("AISAConfigureKontrol() = false, want true")
		}
		if m.AISAConfigureKontrol(ctx, "proje-2") {
			t.Error("AISAConfigureKontrol() = true for another project, want false")
		}
	})

	t.Run("saving again replaces the configuration", func(t *testing.T) {
		m := NewMockVeriYonetici()
		if err := m.AISAProviderKaydet(ctx, "proje-1", "openrouter", "anahtar", "model-x", 0.5, 1024); err != nil {
			t.Fatalf("AISAProviderKaydet() error = %v", err)
		}
		if err := m.AISAProviderKaydet(ctx, "proje-1", "anannas", "anahtar-2", "model-y", 0.1, 512); err != nil {
			t.Fatalf("AISAProviderKaydet() error = %v", err)
		}

		config, err := m.AISAProviderGetir(ctx, "proje-1")
		if err != nil {
			t.Fatalf("AISAProviderGetir() error = %v", err)
		}
		if len(m.aiProviderConfigs) != 1 {
			t.Errorf("stored configs = %d, want 1", len(m.aiProviderConfigs))
		}
		if config == nil || config.Provider != "anannas" || config.Model != "model-y" {
			t.Errorf("config = %+v, want the replaced anannas/model-y config", config)
		}
	})

	t.Run("shouldReturnError is honoured", func(t *testing.T) {
		expectedErr := errors.New("mock error")
		m := NewMockVeriYonetici()
		m.shouldReturnError = true
		m.errorToReturn = expectedErr

		if err := m.AISAProviderKaydet(ctx, "proje-1", "openrouter", "anahtar", "model-x", 0.5, 1024); !errors.Is(err, expectedErr) {
			t.Errorf("AISAProviderKaydet() error = %v, want %v", err, expectedErr)
		}
		if config, err := m.AISAProviderGetir(ctx, "proje-1"); !errors.Is(err, expectedErr) || config != nil {
			t.Errorf("AISAProviderGetir() = (%+v, %v), want (nil, %v)", config, err, expectedErr)
		}
		if m.AISAConfigureKontrol(ctx, "proje-1") {
			t.Error("AISAConfigureKontrol() = true on error, want false")
		}
	})
}

func TestIsYonetici_GorevOlustur(t *testing.T) {
	testCases := []struct {
		name             string
		baslik           string
		aciklama         string
		oncelik          string
		projeID          string
		shouldFailKaydet bool
		wantErr          bool
	}{
		{
			name:     "valid task creation",
			baslik:   "Test Görevi",
			aciklama: "Test açıklaması",
			oncelik:  "orta",
			projeID:  "proje-1",
			wantErr:  false,
		},
		{
			name:     "empty title",
			baslik:   "",
			aciklama: "Açıklama",
			oncelik:  "yuksek",
			projeID:  "",
			wantErr:  false, // Business logic doesn't validate empty titles
		},
		{
			name:             "database error",
			baslik:           "Test",
			aciklama:         "Test",
			oncelik:          "orta",
			projeID:          "",
			shouldFailKaydet: true,
			wantErr:          true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockVY := NewMockVeriYonetici()
			mockVY.shouldFailGorevKaydet = tc.shouldFailKaydet
			iy := YeniIsYonetici(mockVY)

			gorev, err := iy.GorevOlustur(context.Background(), tc.baslik, tc.aciklama, tc.oncelik, tc.projeID, "", nil)
			if tc.wantErr {
				if err == nil {
					t.Error("expected error but got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			// Verify the created task
			if gorev.Title != tc.baslik {
				t.Errorf("expected Baslik %s, got %s", tc.baslik, gorev.Title)
			}
			if gorev.Description != tc.aciklama {
				t.Errorf("expected Aciklama %s, got %s", tc.aciklama, gorev.Description)
			}
			if gorev.Priority != tc.oncelik {
				t.Errorf("expected Oncelik %s, got %s", tc.oncelik, gorev.Priority)
			}
			if gorev.Status != "beklemede" {
				t.Errorf("expected Durum 'beklemede', got %s", gorev.Status)
			}
			if gorev.ID == "" {
				t.Error("ID should not be empty")
			}

			// Verify it was saved
			if _, ok := mockVY.gorevler[gorev.ID]; !ok {
				t.Error("task was not saved to database")
			}
		})
	}
}

func TestIsYonetici_GorevListele(t *testing.T) {
	mockVY := NewMockVeriYonetici()
	iy := YeniIsYonetici(mockVY)

	// Add test data
	testGorevler := []*Gorev{
		{ID: "1", Title: "Görev 1", Status: "beklemede"},
		{ID: "2", Title: "Görev 2", Status: "devam-ediyor"},
		{ID: "3", Title: "Görev 3", Status: "tamamlandi"},
		{ID: "4", Title: "Görev 4", Status: "beklemede"},
	}
	for _, g := range testGorevler {
		mockVY.gorevler[g.ID] = g
	}

	testCases := []struct {
		name          string
		durum         string
		expectedCount int
		shouldFail    bool
		wantErr       bool
	}{
		{
			name:          "list all tasks",
			durum:         "",
			expectedCount: 4,
		},
		{
			name:          "list beklemede tasks",
			durum:         "beklemede",
			expectedCount: 2,
		},
		{
			name:          "list devam-ediyor tasks",
			durum:         "devam-ediyor",
			expectedCount: 1,
		},
		{
			name:       "database error",
			durum:      "",
			shouldFail: true,
			wantErr:    true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockVY.shouldFailGorevListele = tc.shouldFail

			gorevler, err := iy.GorevListele(context.Background(), map[string]interface{}{"durum": tc.durum})
			if tc.wantErr {
				if err == nil {
					t.Error("expected error but got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if len(gorevler) != tc.expectedCount {
				t.Errorf("expected %d tasks, got %d", tc.expectedCount, len(gorevler))
			}
		})
	}
}

func TestIsYonetici_GorevDurumGuncelle(t *testing.T) {
	setupTestI18n() // Initialize i18n for tests
	testCases := []struct {
		name             string
		gorevID          string
		yeniDurum        string
		shouldFailGetir  bool
		shouldFailUpdate bool
		wantErr          bool
		expectedError    string
	}{
		{
			name:      "update existing task",
			gorevID:   "existing-task",
			yeniDurum: "devam_ediyor",
			wantErr:   false,
		},
		{
			name:          "non-existing task",
			gorevID:       "non-existing",
			yeniDurum:     "tamamlandi",
			wantErr:       true,
			expectedError: "not found", // Will be compared after i18n initialization
		},
		{
			name:            "database getir error",
			gorevID:         "existing-task",
			yeniDurum:       "tamamlandi",
			shouldFailGetir: true,
			wantErr:         true,
		},
		{
			name:             "database update error",
			gorevID:          "existing-task",
			yeniDurum:        "tamamlandi",
			shouldFailUpdate: true,
			wantErr:          true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockVY := NewMockVeriYonetici()
			iy := YeniIsYonetici(mockVY)

			// Add test task
			if tc.gorevID == "existing-task" {
				mockVY.gorevler["existing-task"] = &Gorev{
					ID:       "existing-task",
					Title:    "Test Task",
					Status:   "beklemede",
					Priority: "orta",
				}
			}

			mockVY.shouldFailGorevGetir = tc.shouldFailGetir
			mockVY.shouldFailGorevGuncelle = tc.shouldFailUpdate

			err := iy.GorevDurumGuncelle(context.Background(), tc.gorevID, tc.yeniDurum)
			if tc.wantErr {
				if err == nil {
					t.Error("expected error but got nil")
				} else if tc.expectedError != "" {
					expectedTranslated := i18n.T(tc.expectedError)
					if !strings.Contains(err.Error(), expectedTranslated) {
						t.Errorf("expected error containing '%s', got '%s'", expectedTranslated, err.Error())
					}
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			// Verify update
			gorev := mockVY.gorevler["existing-task"]
			if gorev.Status != tc.yeniDurum {
				t.Errorf("expected Durum %s, got %s", tc.yeniDurum, gorev.Status)
			}
		})
	}
}

func TestIsYonetici_ProjeOlustur(t *testing.T) {
	testCases := []struct {
		name             string
		isim             string
		tanim            string
		shouldFailKaydet bool
		wantErr          bool
	}{
		{
			name:    "valid project creation",
			isim:    "Test Projesi",
			tanim:   "Test proje açıklaması",
			wantErr: false,
		},
		{
			name:    "empty name",
			isim:    "",
			tanim:   "Açıklama",
			wantErr: false, // Business logic doesn't validate empty names
		},
		{
			name:             "database error",
			isim:             "Test",
			tanim:            "Test",
			shouldFailKaydet: true,
			wantErr:          true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockVY := NewMockVeriYonetici()
			mockVY.shouldFailProjeKaydet = tc.shouldFailKaydet
			iy := YeniIsYonetici(mockVY)

			proje, err := iy.ProjeOlustur(context.Background(), tc.isim, tc.tanim)
			if tc.wantErr {
				if err == nil {
					t.Error("expected error but got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			// Verify the created project
			if proje.Name != tc.isim {
				t.Errorf("expected Isim %s, got %s", tc.isim, proje.Name)
			}
			if proje.Definition != tc.tanim {
				t.Errorf("expected Tanim %s, got %s", tc.tanim, proje.Definition)
			}
			if proje.ID == "" {
				t.Error("ID should not be empty")
			}

			// Verify it was saved
			if _, ok := mockVY.projeler[proje.ID]; !ok {
				t.Error("project was not saved to database")
			}
		})
	}
}

func TestIsYonetici_GorevDuzenle(t *testing.T) {
	testCases := []struct {
		name             string
		gorevID          string
		baslik           string
		aciklama         string
		oncelik          string
		projeID          string
		baslikVar        bool
		aciklamaVar      bool
		oncelikVar       bool
		projeVar         bool
		shouldFailGetir  bool
		shouldFailUpdate bool
		wantErr          bool
	}{
		{
			name:      "update only title",
			gorevID:   "existing-task",
			baslik:    "Yeni Başlık",
			baslikVar: true,
			wantErr:   false,
		},
		{
			name:        "update only description",
			gorevID:     "existing-task",
			aciklama:    "Yeni Açıklama",
			aciklamaVar: true,
			wantErr:     false,
		},
		{
			name:        "update all fields",
			gorevID:     "existing-task",
			baslik:      "Yeni Başlık",
			aciklama:    "Yeni Açıklama",
			oncelik:     "yuksek",
			projeID:     "proje-1",
			baslikVar:   true,
			aciklamaVar: true,
			oncelikVar:  true,
			projeVar:    true,
			wantErr:     false,
		},
		{
			name:      "non-existing task",
			gorevID:   "non-existing",
			baslik:    "Test",
			baslikVar: true,
			wantErr:   true,
		},
		{
			name:            "database getir error",
			gorevID:         "existing-task",
			baslik:          "Test",
			baslikVar:       true,
			shouldFailGetir: true,
			wantErr:         true,
		},
		{
			name:             "database update error",
			gorevID:          "existing-task",
			baslik:           "Test",
			baslikVar:        true,
			shouldFailUpdate: true,
			wantErr:          true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockVY := NewMockVeriYonetici()
			iy := YeniIsYonetici(mockVY)

			// Add test task
			originalTask := &Gorev{
				ID:          "existing-task",
				Title:       "Original Title",
				Description: "Original Description",
				Status:      "beklemede",
				Priority:    "orta",
				ProjeID:     "",
			}
			mockVY.gorevler["existing-task"] = originalTask

			mockVY.shouldFailGorevGetir = tc.shouldFailGetir
			mockVY.shouldFailGorevGuncelle = tc.shouldFailUpdate

			err := iy.GorevDuzenle(context.Background(), tc.gorevID, tc.baslik, tc.aciklama, tc.oncelik, tc.projeID, "",
				tc.baslikVar, tc.aciklamaVar, tc.oncelikVar, tc.projeVar, false)

			if tc.wantErr {
				if err == nil {
					t.Error("expected error but got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			// Verify updates
			gorev := mockVY.gorevler["existing-task"]
			if tc.baslikVar && tc.baslik != "" {
				if gorev.Title != tc.baslik {
					t.Errorf("expected Baslik %s, got %s", tc.baslik, gorev.Title)
				}
			} else {
				if gorev.Title != originalTask.Title {
					t.Error("Baslik should not have changed")
				}
			}

			if tc.aciklamaVar {
				if gorev.Description != tc.aciklama {
					t.Errorf("expected Aciklama %s, got %s", tc.aciklama, gorev.Description)
				}
			} else {
				if gorev.Description != originalTask.Description {
					t.Error("Aciklama should not have changed")
				}
			}
		})
	}
}

func TestIsYonetici_GorevSil(t *testing.T) {
	testCases := []struct {
		name            string
		gorevID         string
		shouldFailGetir bool
		shouldFailSil   bool
		wantErr         bool
	}{
		{
			name:    "delete existing task",
			gorevID: "existing-task",
			wantErr: false,
		},
		{
			name:    "delete non-existing task",
			gorevID: "non-existing",
			wantErr: true,
		},
		{
			name:            "database getir error",
			gorevID:         "existing-task",
			shouldFailGetir: true,
			wantErr:         true,
		},
		{
			name:          "database sil error",
			gorevID:       "existing-task",
			shouldFailSil: true,
			wantErr:       true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockVY := NewMockVeriYonetici()
			iy := YeniIsYonetici(mockVY)

			// Add test task
			if tc.gorevID == "existing-task" {
				mockVY.gorevler["existing-task"] = &Gorev{
					ID:    "existing-task",
					Title: "Test Task",
				}
			}

			mockVY.shouldFailGorevGetir = tc.shouldFailGetir
			mockVY.shouldFailGorevSil = tc.shouldFailSil

			err := iy.GorevSil(context.Background(), tc.gorevID)
			if tc.wantErr {
				if err == nil {
					t.Error("expected error but got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			// Verify deletion
			if _, ok := mockVY.gorevler["existing-task"]; ok {
				t.Error("task should have been deleted")
			}
		})
	}
}

func TestIsYonetici_OzetAl(t *testing.T) {
	testCases := []struct {
		name                     string
		gorevler                 []*Gorev
		projeler                 []*Proje
		shouldFailGorevleriGetir bool
		shouldFailProjeleriGetir bool
		wantErr                  bool
		expectedOzet             *Ozet
	}{
		{
			name: "calculate summary correctly",
			gorevler: []*Gorev{
				{ID: "1", Status: "beklemede", Priority: "yuksek"},
				{ID: "2", Status: "beklemede", Priority: "orta"},
				{ID: "3", Status: "devam_ediyor", Priority: "orta"},
				{ID: "4", Status: "tamamlandi", Priority: "dusuk"},
				{ID: "5", Status: "tamamlandi", Priority: "yuksek"},
			},
			projeler: []*Proje{
				{ID: "p1", Name: "Proje 1"},
				{ID: "p2", Name: "Proje 2"},
			},
			expectedOzet: &Ozet{
				TotalProjects:       2,
				TotalTasks:          5,
				PendingTasks:        2,
				InProgressTasks:     1,
				CompletedTasks:      2,
				HighPriorityTasks:   2,
				MediumPriorityTasks: 2,
				LowPriorityTasks:    1,
			},
		},
		{
			name:                     "database gorevler error",
			shouldFailGorevleriGetir: true,
			wantErr:                  true,
		},
		{
			name:                     "database projeler error",
			gorevler:                 []*Gorev{},
			shouldFailProjeleriGetir: true,
			wantErr:                  true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockVY := NewMockVeriYonetici()
			iy := YeniIsYonetici(mockVY)

			// Add test data
			for _, g := range tc.gorevler {
				mockVY.gorevler[g.ID] = g
			}
			for _, p := range tc.projeler {
				mockVY.projeler[p.ID] = p
			}

			mockVY.shouldFailGorevleriGetir = tc.shouldFailGorevleriGetir
			mockVY.shouldFailProjeleriGetir = tc.shouldFailProjeleriGetir

			ozet, err := iy.OzetAl(context.Background())
			if tc.wantErr {
				if err == nil {
					t.Error("expected error but got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			// Verify summary
			if tc.expectedOzet != nil {
				if ozet.TotalProjects != tc.expectedOzet.TotalProjects {
					t.Errorf("expected ToplamProje %d, got %d", tc.expectedOzet.TotalProjects, ozet.TotalProjects)
				}
				if ozet.TotalTasks != tc.expectedOzet.TotalTasks {
					t.Errorf("expected ToplamGorev %d, got %d", tc.expectedOzet.TotalTasks, ozet.TotalTasks)
				}
				if ozet.PendingTasks != tc.expectedOzet.PendingTasks {
					t.Errorf("expected BeklemedeGorev %d, got %d", tc.expectedOzet.PendingTasks, ozet.PendingTasks)
				}
				if ozet.InProgressTasks != tc.expectedOzet.InProgressTasks {
					t.Errorf("expected DevamEdenGorev %d, got %d", tc.expectedOzet.InProgressTasks, ozet.InProgressTasks)
				}
				if ozet.CompletedTasks != tc.expectedOzet.CompletedTasks {
					t.Errorf("expected TamamlananGorev %d, got %d", tc.expectedOzet.CompletedTasks, ozet.CompletedTasks)
				}
				if ozet.HighPriorityTasks != tc.expectedOzet.HighPriorityTasks {
					t.Errorf("expected YuksekOncelik %d, got %d", tc.expectedOzet.HighPriorityTasks, ozet.HighPriorityTasks)
				}
				if ozet.MediumPriorityTasks != tc.expectedOzet.MediumPriorityTasks {
					t.Errorf("expected OrtaOncelik %d, got %d", tc.expectedOzet.MediumPriorityTasks, ozet.MediumPriorityTasks)
				}
				if ozet.LowPriorityTasks != tc.expectedOzet.LowPriorityTasks {
					t.Errorf("expected DusukOncelik %d, got %d", tc.expectedOzet.LowPriorityTasks, ozet.LowPriorityTasks)
				}
			}
		})
	}
}

func TestIsYonetici_GorevBagimliMi(t *testing.T) {
	mockVY := NewMockVeriYonetici()
	iy := YeniIsYonetici(mockVY)

	// Test görevleri ekle
	mockVY.gorevler["gorev1"] = &Gorev{ID: "gorev1", Title: "Görev 1", Status: "tamamlandi"}
	mockVY.gorevler["gorev2"] = &Gorev{ID: "gorev2", Title: "Görev 2", Status: "beklemede"}
	mockVY.gorevler["gorev3"] = &Gorev{ID: "gorev3", Title: "Görev 3", Status: "devam_ediyor"}
	mockVY.gorevler["gorev4"] = &Gorev{ID: "gorev4", Title: "Görev 4", Status: "beklemede"}

	// Bağımlılıklar: gorev4, gorev1 ve gorev2'ye bağımlı
	mockVY.baglantilar = []*Baglanti{
		{ID: "b1", SourceID: "gorev1", TargetID: "gorev4", ConnectionType: "onceki"},
		{ID: "b2", SourceID: "gorev2", TargetID: "gorev4", ConnectionType: "onceki"},
	}

	testCases := []struct {
		name                  string
		gorevID               string
		expectedBagimli       bool
		expectedTamamlanmamis []string
	}{
		{
			name:                  "no dependencies",
			gorevID:               "gorev1",
			expectedBagimli:       true,
			expectedTamamlanmamis: nil,
		},
		{
			name:                  "all dependencies completed",
			gorevID:               "gorev3",
			expectedBagimli:       true,
			expectedTamamlanmamis: nil,
		},
		{
			name:                  "some dependencies not completed",
			gorevID:               "gorev4",
			expectedBagimli:       false,
			expectedTamamlanmamis: []string{"Görev 2"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			bagimli, tamamlanmamislar, err := iy.GorevBagimliMi(context.Background(), tc.gorevID)

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if bagimli != tc.expectedBagimli {
				t.Errorf("expected bagimli=%v, got %v", tc.expectedBagimli, bagimli)
			}

			if len(tamamlanmamislar) != len(tc.expectedTamamlanmamis) {
				t.Errorf("expected %d tamamlanmamis, got %d", len(tc.expectedTamamlanmamis), len(tamamlanmamislar))
			}

			for i, expected := range tc.expectedTamamlanmamis {
				if i < len(tamamlanmamislar) && tamamlanmamislar[i] != expected {
					t.Errorf("expected tamamlanmamis[%d]=%s, got %s", i, expected, tamamlanmamislar[i])
				}
			}
		})
	}
}

func TestIsYonetici_GorevDurumGuncelle_WithDependencies(t *testing.T) {
	setupTestI18n() // Initialize i18n for tests
	mockVY := NewMockVeriYonetici()
	iy := YeniIsYonetici(mockVY)

	// Test görevleri ekle
	mockVY.gorevler["gorev1"] = &Gorev{ID: "gorev1", Title: "Görev 1", Status: "beklemede"}
	mockVY.gorevler["gorev2"] = &Gorev{ID: "gorev2", Title: "Görev 2", Status: "beklemede"}

	// gorev2, gorev1'e bağımlı
	mockVY.baglantilar = []*Baglanti{
		{ID: "b1", SourceID: "gorev1", TargetID: "gorev2", ConnectionType: "onceki"},
	}

	// gorev2'yi devam_ediyor yapmaya çalış (gorev1 henüz tamamlanmadı)
	err := iy.GorevDurumGuncelle(context.Background(), "gorev2", "devam_ediyor")
	if err == nil {
		t.Error("expected error when trying to start task with incomplete dependencies")
	}
	// Check for the i18n key (translation may not be loaded in test environment)
	if !strings.Contains(err.Error(), "taskCannotStartDependencies") && !strings.Contains(err.Error(), "bu görev başlatılamaz") {
		t.Errorf("unexpected error message: %v", err)
	}

	// gorev1'i tamamla
	err = iy.GorevDurumGuncelle(context.Background(), "gorev1", "tamamlandi")
	if err != nil {
		t.Errorf("unexpected error completing gorev1: %v", err)
	}

	// Şimdi gorev2'yi başlatabilmeli
	err = iy.GorevDurumGuncelle(context.Background(), "gorev2", "devam_ediyor")
	if err != nil {
		t.Errorf("unexpected error starting gorev2 after dependencies completed: %v", err)
	}
}

// AramaGecmisiKaydet appends the search to the ones made in its workspace
func (m *MockVeriYonetici) AramaGecmisiKaydet(ctx context.Context, workspaceID, query string, filters map[string]interface{}, resultCount int, executionTime time.Duration) error {
	if m.searchHistory == nil {
		m.searchHistory = map[string][]*SearchHistoryEntry{}
	}
	m.searchHistory[workspaceID] = append(m.searchHistory[workspaceID], &SearchHistoryEntry{
		ID:              len(m.searchHistory[workspaceID]) + 1,
		Query:           query,
		Filters:         filters,
		ResultCount:     resultCount,
		ExecutionTimeMs: int(executionTime.Milliseconds()),
		CreatedAt:       time.Now(),
	})
	return nil
}

// AramaGecmisiGetir returns the searches of the workspace, the most recent first
func (m *MockVeriYonetici) AramaGecmisiGetir(ctx context.Context, workspaceID string, limit int) ([]*SearchHistoryEntry, error) {
	history := m.searchHistory[workspaceID]
	var recent []*SearchHistoryEntry
	for i := len(history) - 1; i >= 0 && len(recent) < limit; i-- {
		recent = append(recent, history[i])
	}
	return recent, nil
}
