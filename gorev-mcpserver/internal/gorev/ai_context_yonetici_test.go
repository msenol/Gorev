package gorev

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockVeriYoneticiAI is a mock implementation of VeriYoneticiInterface for AI tests
type MockVeriYoneticiAI struct {
	mock.Mock
}

// setupBasicAIContextMocks sets up the common mock expectations for AI context operations
func setupBasicAIContextMocks(mockVY *MockVeriYoneticiAI) {
	// Mock AIContextGetir to return a default context
	mockContext := &AIContext{
		RecentTasks: []string{},
		SessionData: make(map[string]interface{}),
		LastUpdated: time.Now(),
	}
	mockVY.On("AIContextGetir").Return(mockContext, nil).Maybe()

	// Mock AIContextKaydet
	mockVY.On("AIContextKaydet", mock.AnythingOfType("*gorev.AIContext")).Return(nil).Maybe()

	// Mock AIInteractionKaydet
	mockVY.On("AIInteractionKaydet", mock.AnythingOfType("*gorev.AIInteraction")).Return(nil).Maybe()

	// Mock AIInteractionlariGetir
	mockVY.On("AIInteractionlariGetir", mock.AnythingOfType("int")).Return([]*AIInteraction{}, nil).Maybe()

	// Mock AITodayInteractionlariGetir
	mockVY.On("AITodayInteractionlariGetir").Return([]*AIInteraction{}, nil).Maybe()

	// Mock AILastInteractionGuncelle
	mockVY.On("AILastInteractionGuncelle", mock.AnythingOfType("string"), mock.AnythingOfType("time.Time")).Return(nil).Maybe()
}

// beklenenGorev makes the mock name the task by its ID, as a full ID does, and read it
func beklenenGorev(mockVY *MockVeriYoneticiAI, task *Gorev) {
	mockVY.On("GorevGetir", task.ID).Return(task, nil)
}

// beklenenYokGorev makes the mock answer that no task has the ID, as the data layer
// does: a NotFoundError, which is sql.ErrNoRows too
func beklenenYokGorev(mockVY *MockVeriYoneticiAI, taskID string) {
	mockVY.On("GorevGetir", taskID).Return(nil, &NotFoundError{Message: "task " + taskID + " not found"})
}

// beklenenBekleyenler makes the mock answer with the tasks the task waits for
func beklenenBekleyenler(mockVY *MockVeriYoneticiAI, taskID string, bekleyenler ...*Gorev) {
	mockVY.On("GorevBagimlilikGetir", taskID).Return(bekleyenler, nil)
}

// beklenenAltGorevler makes the mock answer with the subtasks of a task
func beklenenAltGorevler(mockVY *MockVeriYoneticiAI, taskID string, altGorevler ...*Gorev) {
	mockVY.On("AltGorevleriGetir", taskID).Return(altGorevler, nil)
}

func (m *MockVeriYoneticiAI) GorevKaydet(ctx context.Context, gorev *Gorev) error {
	args := m.Called(gorev)
	return args.Error(0)
}

func (m *MockVeriYoneticiAI) GorevTamIDGetir(ctx context.Context, id string) (string, error) {
	args := m.Called(id)
	return args.String(0), args.Error(1)
}

func (m *MockVeriYoneticiAI) GorevGetirWithWorkspace(ctx context.Context, id, workspaceID string) (*Gorev, error) {
	return m.GorevGetir(ctx, id)
}

func (m *MockVeriYoneticiAI) GorevTamIDGetirWithWorkspace(ctx context.Context, id, workspaceID string) (string, error) {
	return m.GorevTamIDGetir(ctx, id)
}

func (m *MockVeriYoneticiAI) GorevleriGetirWithWorkspace(ctx context.Context, durum, sirala, filtre, workspaceID string) ([]*Gorev, error) {
	return m.GorevleriGetir(ctx, durum, sirala, filtre)
}

func (m *MockVeriYoneticiAI) GorevGetir(ctx context.Context, id string) (*Gorev, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Gorev), args.Error(1)
}

func (m *MockVeriYoneticiAI) GorevGuncelle(ctx context.Context, taskID string, params interface{}) error {
	args := m.Called(taskID, params)
	return args.Error(0)
}

func (m *MockVeriYoneticiAI) GorevSil(ctx context.Context, id string) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockVeriYoneticiAI) GorevleriGetir(ctx context.Context, durum, sirala, filtre string) ([]*Gorev, error) {
	args := m.Called(durum, sirala, filtre)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*Gorev), args.Error(1)
}

func (m *MockVeriYoneticiAI) ProjeKaydet(ctx context.Context, proje *Proje) error {
	args := m.Called(proje)
	return args.Error(0)
}

func (m *MockVeriYoneticiAI) ProjeGuncelle(ctx context.Context, proje *Proje) error {
	args := m.Called(proje)
	return args.Error(0)
}

func (m *MockVeriYoneticiAI) ProjeGetir(ctx context.Context, id string) (*Proje, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Proje), args.Error(1)
}

func (m *MockVeriYoneticiAI) ProjeleriGetir(ctx context.Context) ([]*Proje, error) {
	args := m.Called()
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*Proje), args.Error(1)
}

func (m *MockVeriYoneticiAI) ProjeGorevleriGetir(ctx context.Context, projeID string) ([]*Gorev, error) {
	args := m.Called(projeID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*Gorev), args.Error(1)
}

func (m *MockVeriYoneticiAI) AktifProjeAyarla(ctx context.Context, projeID string) error {
	args := m.Called(projeID)
	return args.Error(0)
}

func (m *MockVeriYoneticiAI) AktifProjeGetir(ctx context.Context) (string, error) {
	args := m.Called()
	return args.String(0), args.Error(1)
}

func (m *MockVeriYoneticiAI) SemaSurumu(ctx context.Context) (string, error) {
	args := m.Called()
	return args.String(0), args.Error(1)
}

func (m *MockVeriYoneticiAI) TransaksiyonBaslat(ctx context.Context) (VeriYoneticiInterface, func() error, func() error, error) {
	return m, func() error { return nil }, func() error { return nil }, nil
}

func (m *MockVeriYoneticiAI) AktifProjeKaldir(ctx context.Context) error {
	args := m.Called()
	return args.Error(0)
}

func (m *MockVeriYoneticiAI) BaglantiEkle(ctx context.Context, baglanti *Baglanti) error {
	args := m.Called(baglanti)
	return args.Error(0)
}

func (m *MockVeriYoneticiAI) BaglantiEkleYoksa(ctx context.Context, baglanti *Baglanti) error {
	args := m.Called(baglanti)
	return args.Error(0)
}

func (m *MockVeriYoneticiAI) BaglantiSil(ctx context.Context, kaynakID, hedefID string) error {
	args := m.Called(kaynakID, hedefID)
	return args.Error(0)
}

func (m *MockVeriYoneticiAI) BaglantilariGetir(ctx context.Context, gorevID string) ([]*Baglanti, error) {
	args := m.Called(gorevID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*Baglanti), args.Error(1)
}

func (m *MockVeriYoneticiAI) BaglantilariGorevlerleGetir(ctx context.Context, gorevID string) ([]*BaglantiDetay, error) {
	args := m.Called(gorevID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*BaglantiDetay), args.Error(1)
}

func (m *MockVeriYoneticiAI) EngelleyenBaglantilar(ctx context.Context) ([]*Baglanti, error) {
	args := m.Called()
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*Baglanti), args.Error(1)
}

func (m *MockVeriYoneticiAI) EtiketleriGetir(ctx context.Context) ([]*Etiket, error) {
	args := m.Called()
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*Etiket), args.Error(1)
}

func (m *MockVeriYoneticiAI) EtiketOlustur(ctx context.Context, isim string) (*Etiket, error) {
	args := m.Called(isim)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Etiket), args.Error(1)
}

func (m *MockVeriYoneticiAI) EtiketleriGetirVeyaOlustur(ctx context.Context, isimler []string) ([]*Etiket, error) {
	args := m.Called(isimler)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*Etiket), args.Error(1)
}

func (m *MockVeriYoneticiAI) GorevEtiketleriniAyarla(ctx context.Context, gorevID string, etiketler []*Etiket) error {
	args := m.Called(gorevID, etiketler)
	return args.Error(0)
}

func (m *MockVeriYoneticiAI) GorevEtiketleriniGetir(ctx context.Context, gorevID string) ([]*Etiket, error) {
	args := m.Called(gorevID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*Etiket), args.Error(1)
}

func (m *MockVeriYoneticiAI) TemplateListele(ctx context.Context, kategori string) ([]*GorevTemplate, error) {
	args := m.Called(kategori)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*GorevTemplate), args.Error(1)
}

func (m *MockVeriYoneticiAI) TemplatedenGorevOlustur(ctx context.Context, templateID string, degerler map[string]string) (*Gorev, error) {
	args := m.Called(templateID, degerler)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Gorev), args.Error(1)
}

func (m *MockVeriYoneticiAI) AltGorevleriGetir(ctx context.Context, parentID string) ([]*Gorev, error) {
	args := m.Called(parentID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*Gorev), args.Error(1)
}
func (m *MockVeriYoneticiAI) UstGorevleriGetir(ctx context.Context, gorevID string) ([]*Gorev, error) {
	args := m.Called(gorevID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*Gorev), args.Error(1)
}

func (m *MockVeriYoneticiAI) GorevHiyerarsiGetir(ctx context.Context, gorevID string) (*GorevHiyerarsi, error) {
	args := m.Called(gorevID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*GorevHiyerarsi), args.Error(1)
}

func (m *MockVeriYoneticiAI) ParentIDGuncelle(ctx context.Context, gorevID, yeniParentID string) error {
	args := m.Called(gorevID, yeniParentID)
	return args.Error(0)
}

func (m *MockVeriYoneticiAI) TemplateOlustur(ctx context.Context, template *GorevTemplate) error {
	args := m.Called(template)
	return args.Error(0)
}

func (m *MockVeriYoneticiAI) TemplateGuncelle(ctx context.Context, template *GorevTemplate) error {
	args := m.Called(template)
	return args.Error(0)
}

func (m *MockVeriYoneticiAI) TemplateGetir(ctx context.Context, templateID string) (*GorevTemplate, error) {
	args := m.Called(templateID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*GorevTemplate), args.Error(1)
}

func (m *MockVeriYoneticiAI) TemplateAliasVeDilIleGetir(ctx context.Context, alias, languageCode string) (*GorevTemplate, error) {
	args := m.Called(alias, languageCode)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*GorevTemplate), args.Error(1)
}

func (m *MockVeriYoneticiAI) TemplateAliasIleGetir(ctx context.Context, alias string) (*GorevTemplate, error) {
	args := m.Called(alias)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*GorevTemplate), args.Error(1)
}

func (m *MockVeriYoneticiAI) TemplateIDVeyaAliasIleGetir(ctx context.Context, idOrAlias string) (*GorevTemplate, error) {
	args := m.Called(idOrAlias)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*GorevTemplate), args.Error(1)
}

func (m *MockVeriYoneticiAI) VarsayilanTemplateleriOlustur(ctx context.Context) error {
	args := m.Called()
	return args.Error(0)
}

func (m *MockVeriYoneticiAI) BulkBagimlilikSayilariGetir(gorevIDs []string) (map[string]int, error) {
	args := m.Called(gorevIDs)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]int), args.Error(1)
}

func (m *MockVeriYoneticiAI) BulkTamamlanmamiaBagimlilikSayilariGetir(gorevIDs []string) (map[string]int, error) {
	args := m.Called(gorevIDs)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]int), args.Error(1)
}

func (m *MockVeriYoneticiAI) BulkBuGoreveBagimliSayilariGetir(gorevIDs []string) (map[string]int, error) {
	args := m.Called(gorevIDs)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]int), args.Error(1)
}

// AI Context Management methods
func (m *MockVeriYoneticiAI) AIContextGetir(ctx context.Context) (*AIContext, error) {
	args := m.Called()
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*AIContext), args.Error(1)
}

func (m *MockVeriYoneticiAI) AIContextKaydet(ctx context.Context, context *AIContext) error {
	args := m.Called(context)
	return args.Error(0)
}

func (m *MockVeriYoneticiAI) AIInteractionKaydet(ctx context.Context, interaction *AIInteraction) error {
	args := m.Called(interaction)
	return args.Error(0)
}

func (m *MockVeriYoneticiAI) GorevAIInteraksiyonlariGetir(ctx context.Context, gorevIDleri []string) ([]*AIInteraction, error) {
	args := m.Called(gorevIDleri)
	return args.Get(0).([]*AIInteraction), args.Error(1)
}

func (m *MockVeriYoneticiAI) AIInteraksiyonlariEkle(ctx context.Context, interactions []*AIInteraction) error {
	args := m.Called(interactions)
	return args.Error(0)
}

func (m *MockVeriYoneticiAI) AIInteractionlariGetir(ctx context.Context, limit int) ([]*AIInteraction, error) {
	args := m.Called(limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*AIInteraction), args.Error(1)
}

func (m *MockVeriYoneticiAI) AITodayInteractionlariGetir(ctx context.Context) ([]*AIInteraction, error) {
	args := m.Called()
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*AIInteraction), args.Error(1)
}

func (m *MockVeriYoneticiAI) AILastInteractionGuncelle(ctx context.Context, taskID string, timestamp time.Time) error {
	args := m.Called(taskID, timestamp)
	return args.Error(0)
}

func (m *MockVeriYoneticiAI) Kapat() error {
	args := m.Called()
	return args.Error(0)
}

// Missing interface methods
func (m *MockVeriYoneticiAI) AltGorevOlustur(ctx context.Context, parentID, baslik, aciklama, oncelik, sonTarihStr string, etiketIsimleri []string) (*Gorev, error) {
	args := m.Called(parentID, baslik, aciklama, oncelik, sonTarihStr, etiketIsimleri)
	return args.Get(0).(*Gorev), args.Error(1)
}

func (m *MockVeriYoneticiAI) GorevDosyaYoluEkle(ctx context.Context, taskID string, path string) error {
	args := m.Called(taskID, path)
	return args.Error(0)
}

func (m *MockVeriYoneticiAI) GorevDosyaYoluSil(ctx context.Context, taskID string, path string) error {
	args := m.Called(taskID, path)
	return args.Error(0)
}

func (m *MockVeriYoneticiAI) GorevDosyaYollariGetir(taskID string) ([]string, error) {
	args := m.Called(taskID)
	return args.Get(0).([]string), args.Error(1)
}

func (m *MockVeriYoneticiAI) DosyaYoluGorevleriGetir(path string) ([]string, error) {
	args := m.Called(path)
	return args.Get(0).([]string), args.Error(1)
}

func (m *MockVeriYoneticiAI) AIEtkilemasimKaydet(ctx context.Context, taskID string, interactionType, data, sessionID string) error {
	args := m.Called(taskID, interactionType, data, sessionID)
	return args.Error(0)
}

func (m *MockVeriYoneticiAI) GorevSonAIEtkilesiminiGuncelle(ctx context.Context, taskID string, timestamp time.Time) error {
	args := m.Called(taskID, timestamp)
	return args.Error(0)
}

func (m *MockVeriYoneticiAI) GorevDetay(ctx context.Context, taskID string) (*Gorev, error) {
	args := m.Called(taskID)
	return args.Get(0).(*Gorev), args.Error(1)
}

func (m *MockVeriYoneticiAI) GorevListele(ctx context.Context, filters map[string]interface{}) ([]*Gorev, error) {
	args := m.Called(filters)
	return args.Get(0).([]*Gorev), args.Error(1)
}

func (m *MockVeriYoneticiAI) GorevBagimlilikGetir(ctx context.Context, taskID string) ([]*Gorev, error) {
	args := m.Called(taskID)
	return args.Get(0).([]*Gorev), args.Error(1)
}

// AI Configuration methods

func (m *MockVeriYoneticiAI) AISAProviderKaydet(ctx context.Context, projectID, provider, apiKey, model string, temperature float64, maxTokens int) error {
	args := m.Called(projectID, provider, apiKey, model, temperature, maxTokens)
	return args.Error(0)
}

func (m *MockVeriYoneticiAI) AISAProviderGetir(ctx context.Context, projectID string) (*AIProviderYap, error) {
	args := m.Called(projectID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*AIProviderYap), args.Error(1)
}

func (m *MockVeriYoneticiAI) AISAConfigureKontrol(ctx context.Context, projectID string) bool {
	args := m.Called(projectID)
	return args.Bool(0)
}

func (m *MockVeriYoneticiAI) GetDB() (*sql.DB, error) {
	args := m.Called()
	return args.Get(0).(*sql.DB), args.Error(1)
}

func (m *MockVeriYoneticiAI) FilterProfileKaydet(ctx context.Context, workspaceID, name, description string, filters map[string]interface{}) (*FilterProfile, error) {
	args := m.Called(workspaceID, name, description, filters)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*FilterProfile), args.Error(1)
}

func (m *MockVeriYoneticiAI) FilterProfileIDileGetir(ctx context.Context, workspaceID string, id int) (*FilterProfile, error) {
	args := m.Called(workspaceID, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*FilterProfile), args.Error(1)
}

func (m *MockVeriYoneticiAI) FilterProfileIsimIleGetir(ctx context.Context, workspaceID, name string) (*FilterProfile, error) {
	args := m.Called(workspaceID, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*FilterProfile), args.Error(1)
}

func (m *MockVeriYoneticiAI) FilterProfileleriGetir(ctx context.Context, workspaceID string) ([]*FilterProfile, error) {
	args := m.Called(workspaceID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*FilterProfile), args.Error(1)
}

func (m *MockVeriYoneticiAI) FilterProfileSil(ctx context.Context, workspaceID string, id int) error {
	args := m.Called(workspaceID, id)
	return args.Error(0)
}

func (m *MockVeriYoneticiAI) FilterProfileKullanildi(ctx context.Context, workspaceID string, id int) error {
	args := m.Called(workspaceID, id)
	return args.Error(0)
}

// TestMockVeriYoneticiAI_AISAProvider verifies the argument contract of the AI
// configuration mock methods, so test expectations can be written against them.
func TestMockVeriYoneticiAI_AISAProvider(t *testing.T) {
	ctx := context.Background()

	t.Run("not configured", func(t *testing.T) {
		mockVY := &MockVeriYoneticiAI{}
		mockVY.On("AISAProviderGetir", "proje-1").Return(nil, nil).Once()
		mockVY.On("AISAConfigureKontrol", "proje-1").Return(false).Once()

		config, err := mockVY.AISAProviderGetir(ctx, "proje-1")
		assert.NoError(t, err)
		assert.Nil(t, config)
		assert.False(t, mockVY.AISAConfigureKontrol(ctx, "proje-1"))
		mockVY.AssertExpectations(t)
	})

	t.Run("configured", func(t *testing.T) {
		expected := &AIProviderYap{ProjectID: "proje-1", Provider: "openrouter", Model: "model-x"}
		mockVY := &MockVeriYoneticiAI{}
		mockVY.On("AISAProviderKaydet", "proje-1", "openrouter", "anahtar", "model-x", 0.5, 1024).Return(nil).Once()
		mockVY.On("AISAProviderGetir", "proje-1").Return(expected, nil).Once()
		mockVY.On("AISAConfigureKontrol", "proje-1").Return(true).Once()

		assert.NoError(t, mockVY.AISAProviderKaydet(ctx, "proje-1", "openrouter", "anahtar", "model-x", 0.5, 1024))
		config, err := mockVY.AISAProviderGetir(ctx, "proje-1")
		assert.NoError(t, err)
		assert.Same(t, expected, config)
		assert.True(t, mockVY.AISAConfigureKontrol(ctx, "proje-1"))
		mockVY.AssertExpectations(t)
	})

	t.Run("error", func(t *testing.T) {
		expectedErr := assert.AnError
		mockVY := &MockVeriYoneticiAI{}
		mockVY.On("AISAProviderGetir", "proje-1").Return(nil, expectedErr).Once()

		config, err := mockVY.AISAProviderGetir(ctx, "proje-1")
		assert.Nil(t, config)
		assert.ErrorIs(t, err, expectedErr)
		mockVY.AssertExpectations(t)
	})
}

// TestSetActiveTask tests the SetActiveTask functionality
func TestSetActiveTask(t *testing.T) {
	tests := []struct {
		name          string
		taskID        string
		mockTask      *Gorev
		expectError   bool
		expectedState string
		bekleyenler   []*Gorev
	}{
		{
			name:   "Set active task - task in beklemede",
			taskID: "task-1",
			mockTask: &Gorev{
				ID:     "task-1",
				Title:  "Test Task",
				Status: "beklemede",
			},
			expectError:   false,
			expectedState: "devam_ediyor",
		},
		{
			// A task which waits for one that is not completed is not started by becoming
			// the active one
			name:   "Set active task - task in beklemede which waits for a task",
			taskID: "task-4",
			mockTask: &Gorev{
				ID:     "task-4",
				Title:  "Test Task 4",
				Status: "beklemede",
			},
			expectError:   false,
			expectedState: "beklemede",
			bekleyenler:   []*Gorev{{ID: "task-5", Title: "The task it waits for", Status: "beklemede"}},
		},
		{
			name:   "Set active task - task already in progress",
			taskID: "task-2",
			mockTask: &Gorev{
				ID:     "task-2",
				Title:  "Test Task 2",
				Status: "devam_ediyor",
			},
			expectError:   false,
			expectedState: "devam_ediyor",
		},
		{
			name:        "Set active task - task not found",
			taskID:      "task-3",
			mockTask:    nil,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockVeriYonetici := new(MockVeriYoneticiAI)
			acy := YeniAIContextYonetici(mockVeriYonetici)

			// Setup basic AI context mock expectations
			setupBasicAIContextMocks(mockVeriYonetici)

			// Setup mock expectations: the task is read, or no task has the ID
			if tt.mockTask != nil {
				beklenenGorev(mockVeriYonetici, tt.mockTask)
			} else {
				beklenenYokGorev(mockVeriYonetici, tt.taskID)
			}

			if tt.mockTask != nil && tt.mockTask.Status == "beklemede" {
				beklenenBekleyenler(mockVeriYonetici, tt.taskID, tt.bekleyenler...)
				if tt.expectedState == "devam_ediyor" {
					// The task will be updated with new status
					mockVeriYonetici.On("GorevGuncelle", tt.taskID, map[string]interface{}{"status": "devam_ediyor"}).Return(nil)
				}
			}

			// Execute
			err := acy.SetActiveTask(context.Background(), tt.taskID)

			// Assert
			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedState, tt.mockTask.Status)
			}

			mockVeriYonetici.AssertExpectations(t)
			if tt.expectedState == "beklemede" {
				mockVeriYonetici.AssertNotCalled(t, "GorevGuncelle", mock.Anything, mock.Anything)
			}
		})
	}
}

// TestGetActiveTask tests the GetActiveTask functionality
func TestGetActiveTask(t *testing.T) {
	mockVeriYonetici := new(MockVeriYoneticiAI)
	acy := YeniAIContextYonetici(mockVeriYonetici)

	// Setup basic AI context mock expectations
	setupBasicAIContextMocks(mockVeriYonetici)

	// Since GetContext returns a mock implementation, we test the basic flow
	task, err := acy.GetActiveTask(context.Background())
	assert.NoError(t, err)
	assert.Nil(t, task) // Context returns empty ActiveTaskID
}

// TestGetRecentTasks tests the GetRecentTasks functionality
func TestGetRecentTasks(t *testing.T) {
	mockVeriYonetici := new(MockVeriYoneticiAI)
	acy := YeniAIContextYonetici(mockVeriYonetici)

	// Setup basic AI context mock expectations
	setupBasicAIContextMocks(mockVeriYonetici)

	// Test with empty recent tasks
	tasks, err := acy.GetRecentTasks(context.Background(), 5)
	assert.NoError(t, err)
	assert.Empty(t, tasks)
}

// TestRecordTaskView tests the RecordTaskView functionality
func TestRecordTaskView(t *testing.T) {
	tests := []struct {
		name         string
		taskID       string
		mockTask     *Gorev
		expectError  bool
		shouldUpdate bool
		bekleyenler  []*Gorev
	}{
		{
			name:   "Record view - task in beklemede",
			taskID: "task-1",
			mockTask: &Gorev{
				ID:     "task-1",
				Title:  "Test Task",
				Status: "beklemede",
			},
			expectError:  false,
			shouldUpdate: true,
		},
		{
			// A task which waits for one that is not completed is not started by a view
			name:   "Record view - task in beklemede which waits for a task",
			taskID: "task-4",
			mockTask: &Gorev{
				ID:     "task-4",
				Title:  "Test Task 4",
				Status: "beklemede",
			},
			expectError:  false,
			shouldUpdate: false,
			bekleyenler:  []*Gorev{{ID: "task-5", Title: "The task it waits for", Status: "beklemede"}},
		},
		{
			name:   "Record view - task in devam_ediyor",
			taskID: "task-2",
			mockTask: &Gorev{
				ID:     "task-2",
				Title:  "Test Task 2",
				Status: "devam_ediyor",
			},
			expectError:  false,
			shouldUpdate: false,
		},
		{
			name:        "Record view - task not found",
			taskID:      "task-3",
			mockTask:    nil,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockVeriYonetici := new(MockVeriYoneticiAI)
			acy := YeniAIContextYonetici(mockVeriYonetici)

			// Setup basic AI context mock expectations
			setupBasicAIContextMocks(mockVeriYonetici)

			// Setup mock expectations: the task is read, or no task has the ID
			if tt.mockTask != nil {
				beklenenGorev(mockVeriYonetici, tt.mockTask)
			} else {
				beklenenYokGorev(mockVeriYonetici, tt.taskID)
			}

			if tt.mockTask != nil && tt.mockTask.Status == "beklemede" {
				beklenenBekleyenler(mockVeriYonetici, tt.taskID, tt.bekleyenler...)
				if tt.shouldUpdate {
					mockVeriYonetici.On("GorevGuncelle", tt.taskID, map[string]interface{}{"status": "devam_ediyor"}).Return(nil)
				}
			}

			// Execute
			err := acy.RecordTaskView(context.Background(), tt.taskID)

			// Assert
			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				// A pending task which waits for one that is not completed stays pending
				if tt.mockTask != nil && tt.mockTask.Status == "beklemede" && !tt.shouldUpdate {
					assert.Equal(t, "beklemede", tt.mockTask.Status)
					mockVeriYonetici.AssertNotCalled(t, "GorevGuncelle", mock.Anything, mock.Anything)
				}
			}

			mockVeriYonetici.AssertExpectations(t)
		})
	}
}

// TestBatchUpdate tests the BatchUpdate functionality
func TestBatchUpdate(t *testing.T) {
	mockVeriYonetici := new(MockVeriYoneticiAI)
	acy := YeniAIContextYonetici(mockVeriYonetici)

	// Setup basic AI context mock expectations
	setupBasicAIContextMocks(mockVeriYonetici)

	updates := []BatchUpdate{
		{
			ID: "task-1",
			Updates: map[string]interface{}{
				"status": "devam_ediyor",
			},
		},
		{
			ID: "task-2",
			Updates: map[string]interface{}{
				"status": "tamamlandi",
			},
		},
		{
			ID: "task-not-found",
			Updates: map[string]interface{}{
				"status": "devam_ediyor",
			},
		},
	}

	// Setup mock expectations
	beklenenGorev(mockVeriYonetici, &Gorev{ID: "task-1", Status: "beklemede"})
	beklenenBekleyenler(mockVeriYonetici, "task-1")
	mockVeriYonetici.On("GorevGuncelle", "task-1", map[string]interface{}{"status": "devam_ediyor"}).Return(nil)

	beklenenGorev(mockVeriYonetici, &Gorev{ID: "task-2", Status: "beklemede"})
	beklenenAltGorevler(mockVeriYonetici, "task-2")
	mockVeriYonetici.On("GorevGuncelle", "task-2", map[string]interface{}{"status": "tamamlandi"}).Return(nil)

	beklenenYokGorev(mockVeriYonetici, "task-not-found")

	// Execute
	result, err := acy.BatchUpdate(context.Background(), updates)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 3, result.TotalProcessed)
	assert.Len(t, result.Successful, 2)
	assert.Len(t, result.Failed, 1)
	assert.Contains(t, result.Successful, "task-1")
	assert.Contains(t, result.Successful, "task-2")
	assert.Equal(t, "task-not-found", result.Failed[0].TaskID)

	mockVeriYonetici.AssertExpectations(t)
}

// TestBatchUpdateTakesTheRulesOfAChangeOfStatus checks that the update of many tasks
// writes a status through the rules of a change of status, as the update of one task does:
// a task which waits for a task that is not completed does not start, and a task with a
// subtask that is not completed does not complete. Such a task is among the failed ones
// with the reason, and nothing is written for it
func TestBatchUpdateTakesTheRulesOfAChangeOfStatus(t *testing.T) {
	require.NoError(t, i18n.Initialize())
	ctx := i18n.WithLanguage(context.Background(), "en")
	okunamadi := errors.New("database is locked")

	tests := []struct {
		name        string
		gorev       *Gorev
		hazirla     func(mockVY *MockVeriYoneticiAI)
		durum       string
		wantWritten bool
		wantError   string
	}{
		{
			name:  "a task which waits for a task that is not completed does not start",
			gorev: &Gorev{ID: "task", Status: constants.TaskStatusPending},
			hazirla: func(mockVY *MockVeriYoneticiAI) {
				beklenenBekleyenler(mockVY, "task", &Gorev{ID: "first", Title: "The first task"})
			},
			durum: constants.TaskStatusInProgress,
			wantError: i18n.TWithLang("en", "error.taskCannotStartDependencies", map[string]interface{}{
				"Dependencies": []string{"The first task"},
			}),
		},
		{
			name:  "a task whose subtasks are completed completes",
			gorev: &Gorev{ID: "task", Status: constants.TaskStatusInProgress},
			hazirla: func(mockVY *MockVeriYoneticiAI) {
				beklenenAltGorevler(mockVY, "task", &Gorev{ID: "sub", Status: constants.TaskStatusCompleted})
			},
			durum:       constants.TaskStatusCompleted,
			wantWritten: true,
		},
		{
			name:  "a task with a subtask that is not completed does not complete",
			gorev: &Gorev{ID: "task", Status: constants.TaskStatusInProgress},
			hazirla: func(mockVY *MockVeriYoneticiAI) {
				beklenenAltGorevler(mockVY, "task", &Gorev{ID: "sub", Status: constants.TaskStatusPending})
			},
			durum:     constants.TaskStatusCompleted,
			wantError: i18n.TWithLang("en", "error.taskCannotCompleteSubtasks", nil),
		},
		{
			name:  "the subtasks could not be read",
			gorev: &Gorev{ID: "task", Status: constants.TaskStatusInProgress},
			hazirla: func(mockVY *MockVeriYoneticiAI) {
				mockVY.On("AltGorevleriGetir", "task").Return(nil, okunamadi)
			},
			durum: constants.TaskStatusCompleted,
			wantError: i18n.TWithLang("en", "error.subtasksCheckFailed", map[string]interface{}{
				"Error": okunamadi,
			}),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockVeriYonetici := new(MockVeriYoneticiAI)
			acy := YeniAIContextYonetici(mockVeriYonetici)
			setupBasicAIContextMocks(mockVeriYonetici)
			beklenenGorev(mockVeriYonetici, tt.gorev)
			tt.hazirla(mockVeriYonetici)
			if tt.wantWritten {
				mockVeriYonetici.On("GorevGuncelle", "task", map[string]interface{}{"status": tt.durum}).Return(nil)
			}

			result, err := acy.BatchUpdate(ctx, []BatchUpdate{{ID: "task", Updates: map[string]interface{}{"status": tt.durum}}})

			require.NoError(t, err)
			if tt.wantError == "" {
				assert.Equal(t, []string{"task"}, result.Successful)
				assert.Empty(t, result.Failed)
			} else {
				assert.Empty(t, result.Successful)
				require.Len(t, result.Failed, 1)
				assert.Equal(t, "task", result.Failed[0].TaskID)
				assert.Equal(t, tt.wantError, result.Failed[0].Error)
			}
			// A task the rule holds back is not written
			mockVeriYonetici.AssertExpectations(t)
		})
	}
}

// TestNLPQuery tests the NLPQuery functionality
func TestNLPQuery(t *testing.T) {
	tests := []struct {
		name         string
		query        string
		mockTasks    []*Gorev
		expectedLen  int
		expectFilter string
	}{
		{
			name:  "Query for high priority tasks",
			query: "yüksek öncelikli görevler",
			mockTasks: []*Gorev{
				{ID: "1", Title: "Task 1", Priority: "yuksek"},
				{ID: "2", Title: "Task 2", Priority: "yuksek"},
			},
			expectedLen: 2,
		},
		{
			name:  "Query for incomplete tasks",
			query: "tamamlanmamış görevler",
			mockTasks: []*Gorev{
				{ID: "1", Title: "Task 1", Status: "beklemede"},
				{ID: "2", Title: "Task 2", Status: "devam_ediyor"},
				{ID: "3", Title: "Task 3", Status: "tamamlandi"},
			},
			expectedLen: 2,
		},
		{
			name:  "Query for urgent tasks",
			query: "acil görevler",
			mockTasks: []*Gorev{
				{ID: "1", Title: "Urgent Task", DueDate: &time.Time{}},
			},
			expectedLen:  1,
			expectFilter: "acil",
		},
		{
			name:  "Query with tag filter",
			query: "etiket:bug",
			mockTasks: []*Gorev{
				{ID: "1", Title: "Bug Fix", Tags: []*Etiket{{Name: "bug"}}},
			},
			expectedLen: 1,
		},
		{
			name:  "General text search",
			query: "test",
			mockTasks: []*Gorev{
				{ID: "1", Title: "Test görevi için", Description: "Test açıklaması"},
				{ID: "2", Title: "Başka görev", Description: "Test içerik"},
				{ID: "3", Title: "Unrelated", Description: "Unrelated"},
			},
			expectedLen: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockVeriYonetici := new(MockVeriYoneticiAI)
			acy := YeniAIContextYonetici(mockVeriYonetici)

			// Setup basic AI context mock expectations
			setupBasicAIContextMocks(mockVeriYonetici)

			// Setup mock based on query type
			if strings.Contains(tt.query, "yüksek öncelik") {
				// Every task is read and the ones of high priority are kept
				mockVeriYonetici.On("GorevleriGetir", "", "", "").Return(tt.mockTasks, nil)
			} else if strings.Contains(tt.query, "tamamlanmamış") {
				// Each status which is not completed is read on its own
				mockVeriYonetici.On("GorevleriGetir", "beklemede", "", "").Return(tt.mockTasks[:1], nil)
				mockVeriYonetici.On("GorevleriGetir", "devam_ediyor", "", "").Return(tt.mockTasks[1:2], nil)
			} else if strings.Contains(tt.query, "acil") {
				mockVeriYonetici.On("GorevleriGetir", "", "", "acil").Return(tt.mockTasks, nil)
			} else if strings.Contains(tt.query, "etiket:") {
				// For tag queries, we fetch all tasks and filter manually
				mockVeriYonetici.On("GorevleriGetir", "", "", "").Return(tt.mockTasks, nil)
			} else {
				// General text search
				mockVeriYonetici.On("GorevleriGetir", "", "", "").Return(tt.mockTasks, nil)
			}

			// Execute
			tasks, err := acy.NLPQuery(context.Background(), tt.query)

			// Assert
			assert.NoError(t, err)
			assert.Len(t, tasks, tt.expectedLen)

			mockVeriYonetici.AssertExpectations(t)
		})
	}
}

// TestGetContextSummary tests the GetContextSummary functionality
func TestGetContextSummary(t *testing.T) {
	mockVeriYonetici := new(MockVeriYoneticiAI)
	acy := YeniAIContextYonetici(mockVeriYonetici)

	// Setup basic AI context mock expectations
	setupBasicAIContextMocks(mockVeriYonetici)

	// Setup mock data
	allTasks := []*Gorev{
		{ID: "1", Title: "High Priority", Priority: "yuksek", Status: "beklemede"},
		{ID: "2", Title: "Blocked Task", Status: "beklemede"},
		{ID: "3", Title: "Normal Task", Priority: "orta", Status: "beklemede"},
	}

	mockVeriYonetici.On("GorevleriGetir", "beklemede", "", "").Return(allTasks, nil)
	// The counts of the links of the three tasks: the second waits for two tasks that
	// are not completed
	ids := []string{"1", "2", "3"}
	mockVeriYonetici.On("BulkBagimlilikSayilariGetir", ids).Return(map[string]int{"2": 2}, nil)
	mockVeriYonetici.On("BulkTamamlanmamiaBagimlilikSayilariGetir", ids).Return(map[string]int{"2": 2}, nil)
	mockVeriYonetici.On("BulkBuGoreveBagimliSayilariGetir", ids).Return(map[string]int{}, nil)

	// Execute
	summary, err := acy.GetContextSummary(context.Background())

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, summary)
	assert.Len(t, summary.NextPriorities, 1)
	assert.Equal(t, "High Priority", summary.NextPriorities[0].Title)
	assert.Len(t, summary.Blockers, 1)
	assert.Equal(t, "Blocked Task", summary.Blockers[0].Title)

	mockVeriYonetici.AssertExpectations(t)
}

// TestBatchUpdateEnhanced tests the enhanced BatchUpdate functionality
func TestBatchUpdateEnhanced(t *testing.T) {
	tests := []struct {
		name            string
		updates         []BatchUpdate
		expectError     bool
		expectedSuccess int
		expectedFailed  int
	}{
		{
			name: "valid status update",
			updates: []BatchUpdate{
				{
					ID: "task1",
					Updates: map[string]interface{}{
						"status": "devam_ediyor",
					},
				},
			},
			expectError:     false,
			expectedSuccess: 1,
			expectedFailed:  0,
		},
		{
			name: "valid priority update",
			updates: []BatchUpdate{
				{
					ID: "task1",
					Updates: map[string]interface{}{
						"priority": "yuksek",
					},
				},
			},
			expectError:     false,
			expectedSuccess: 1,
			expectedFailed:  0,
		},
		{
			name: "valid multiple field update",
			updates: []BatchUpdate{
				{
					ID: "task1",
					Updates: map[string]interface{}{
						"status":      "devam_ediyor",
						"priority":    "yuksek",
						"title":       "Updated Title",
						"description": "Updated description",
						"due_date":    "2024-12-31",
					},
				},
			},
			expectError:     false,
			expectedSuccess: 1,
			expectedFailed:  0,
		},
		{
			name: "invalid status",
			updates: []BatchUpdate{
				{
					ID: "task1",
					Updates: map[string]interface{}{
						"status": "invalid_status",
					},
				},
			},
			expectError:     false,
			expectedSuccess: 0,
			expectedFailed:  1,
		},
		{
			name: "invalid priority",
			updates: []BatchUpdate{
				{
					ID: "task1",
					Updates: map[string]interface{}{
						"priority": "invalid_priority",
					},
				},
			},
			expectError:     false,
			expectedSuccess: 0,
			expectedFailed:  1,
		},
		{
			name: "empty title",
			updates: []BatchUpdate{
				{
					ID: "task1",
					Updates: map[string]interface{}{
						"title": "",
					},
				},
			},
			expectError:     false,
			expectedSuccess: 0,
			expectedFailed:  1,
		},
		{
			name: "invalid date format",
			updates: []BatchUpdate{
				{
					ID: "task1",
					Updates: map[string]interface{}{
						"due_date": "invalid-date",
					},
				},
			},
			expectError:     false,
			expectedSuccess: 0,
			expectedFailed:  1,
		},
		{
			name: "task not found",
			updates: []BatchUpdate{
				{
					ID: "nonexistent",
					Updates: map[string]interface{}{
						"status": "devam_ediyor",
					},
				},
			},
			expectError:     false,
			expectedSuccess: 0,
			expectedFailed:  1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockVeriYonetici := new(MockVeriYoneticiAI)
			acy := YeniAIContextYonetici(mockVeriYonetici)

			// Setup basic AI context mock expectations
			setupBasicAIContextMocks(mockVeriYonetici)

			// Setup task existence mocks
			for _, update := range tt.updates {
				if update.ID == "nonexistent" {
					beklenenYokGorev(mockVeriYonetici, update.ID)
				} else {
					testTask := &Gorev{ID: update.ID, Title: "Test Task"}
					beklenenGorev(mockVeriYonetici, testTask)

					// Only expect GorevGuncelle if we expect success
					if tt.expectedSuccess > 0 {
						mockVeriYonetici.On("GorevGuncelle", update.ID, mock.AnythingOfType("map[string]interface {}")).Return(nil)
					}
				}
			}

			// Execute
			result, err := acy.BatchUpdate(context.Background(), tt.updates)

			// Assert
			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Len(t, result.Successful, tt.expectedSuccess)
				assert.Len(t, result.Failed, tt.expectedFailed)
				assert.Equal(t, len(tt.updates), result.TotalProcessed)
			}

			mockVeriYonetici.AssertExpectations(t)
		})
	}
}

// TestBulkBuGoreveBagimliSayilariGetir tests the new bulk dependency count method
func TestBulkBuGoreveBagimliSayilariGetir(t *testing.T) {
	mockVeriYonetici := new(MockVeriYoneticiAI)

	// Setup mock
	expectedCounts := map[string]int{
		"task1": 2,
		"task2": 0,
		"task3": 1,
	}

	mockVeriYonetici.On("BulkBuGoreveBagimliSayilariGetir", []string{"task1", "task2", "task3"}).Return(expectedCounts, nil)

	// Execute
	result, err := mockVeriYonetici.BulkBuGoreveBagimliSayilariGetir([]string{"task1", "task2", "task3"})

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, expectedCounts, result)

	mockVeriYonetici.AssertExpectations(t)
}

// TestHelperFunctions tests helper functions
func TestHelperFunctions(t *testing.T) {
	// Test contains function
	assert.True(t, contains([]string{"a", "b", "c"}, "b"))
	assert.False(t, contains([]string{"a", "b", "c"}, "d"))
	assert.False(t, contains([]string{}, "a"))
}

// TestAIContextRaceCondition tests concurrent access to AI context manager
func TestAIContextRaceCondition(t *testing.T) {
	mockVeriYonetici := new(MockVeriYoneticiAI)
	setupBasicAIContextMocks(mockVeriYonetici)

	// Mock a valid task
	mockGorev := &Gorev{
		ID:      "test-task-id",
		Title:   "Test Task",
		Status:  "beklemede",
		ProjeID: "test-project-id",
	}
	beklenenGorev(mockVeriYonetici, mockGorev)
	// Nothing holds the task back from starting when it becomes the active one
	beklenenBekleyenler(mockVeriYonetici, "test-task-id")
	mockVeriYonetici.On("GorevGuncelle", "test-task-id", mock.AnythingOfType("map[string]interface {}")).Return(nil)

	// Create AI context manager
	acy := YeniAIContextYonetici(mockVeriYonetici)

	// Track errors from concurrent operations
	errors := make(chan error, 100)
	const numGoroutines = constants.TestConcurrencyLarge
	const operationsPerGoroutine = 10

	// Function to perform concurrent operations
	performOperations := func() {
		for i := 0; i < operationsPerGoroutine; i++ {
			// Mix of read and write operations
			switch i % 4 {
			case 0:
				// SetActiveTask (write operation)
				err := acy.SetActiveTask(context.Background(), "test-task-id")
				if err != nil {
					errors <- fmt.Errorf("SetActiveTask failed: %w", err)
					return
				}
			case 1:
				// GetActiveTask (read operation)
				_, err := acy.GetActiveTask(context.Background())
				if err != nil {
					errors <- fmt.Errorf("GetActiveTask failed: %w", err)
					return
				}
			case 2:
				// GetContext (read operation)
				_, err := acy.GetContext(context.Background())
				if err != nil {
					errors <- fmt.Errorf("GetContext failed: %w", err)
					return
				}
			case 3:
				// GetRecentTasks (read operation)
				_, err := acy.GetRecentTasks(context.Background(), 5)
				if err != nil {
					errors <- fmt.Errorf("GetRecentTasks failed: %w", err)
					return
				}
			}
		}
	}

	// Launch concurrent goroutines
	for i := 0; i < numGoroutines; i++ {
		go performOperations()
	}

	// Wait a bit for operations to complete
	time.Sleep(100 * time.Millisecond)

	// Check if any errors occurred
	close(errors)
	var collectedErrors []error
	for err := range errors {
		collectedErrors = append(collectedErrors, err)
	}

	// Assert no race conditions or errors occurred
	if len(collectedErrors) > 0 {
		var errorMessages []string
		for _, err := range collectedErrors {
			errorMessages = append(errorMessages, err.Error())
		}
		t.Fatalf("Race condition detected - %d errors occurred:\n%s",
			len(collectedErrors),
			strings.Join(errorMessages, "\n"))
	}

	// Verify final state is consistent
	aiContext, err := acy.GetContext(context.Background())
	assert.NoError(t, err)
	assert.NotNil(t, aiContext)

	activeTask, err := acy.GetActiveTask(context.Background())
	assert.NoError(t, err)
	if activeTask != nil {
		assert.Equal(t, "test-task-id", activeTask.ID)
	}

	t.Logf("Successfully completed %d concurrent operations across %d goroutines without race conditions",
		numGoroutines*operationsPerGoroutine, numGoroutines)
}

func (m *MockVeriYoneticiAI) AramaGecmisiKaydet(ctx context.Context, workspaceID, query string, filters map[string]interface{}, resultCount int, executionTime time.Duration) error {
	args := m.Called(workspaceID, query, filters, resultCount, executionTime)
	return args.Error(0)
}

func (m *MockVeriYoneticiAI) AramaGecmisiGetir(ctx context.Context, workspaceID string, limit int) ([]*SearchHistoryEntry, error) {
	args := m.Called(workspaceID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*SearchHistoryEntry), args.Error(1)
}

// TestAnInteractionCountsInTheSummaryOfTheSession checks which counter of the summary of
// a session an interaction counts in: the actions of one call on a task, and the ones
// the batch processor records
func TestAnInteractionCountsInTheSummaryOfTheSession(t *testing.T) {
	tests := []struct {
		name    string
		action  string
		context string
		want    oturumEylemi
	}{
		{name: "a view", action: constants.InteractionViewed, want: oturumDegisikligiYok},
		{name: "the active task set", action: constants.InteractionSetActive, want: oturumDegisikligiYok},
		{name: "a task created", action: constants.InteractionCreated, want: oturumOlusturdu},
		{name: "a task edited", action: constants.InteractionUpdated, context: "{}", want: oturumGuncelledi},
		{name: "a task completed", action: constants.InteractionCompleted, want: oturumTamamladi},
		{name: "a batch update", action: topluGuncelleme, context: "{}", want: oturumGuncelledi},
		{name: "a batch update which completes the tasks", action: topluGuncelleme, context: `{"status":"tamamlandi","priority":"yuksek"}`, want: oturumTamamladi},
		{name: "a batch update whose record cannot be read", action: topluGuncelleme, context: "not json", want: oturumGuncelledi},
		{name: "a tag operation in bulk", action: topluEtiketIslemi, context: "{}", want: oturumGuncelledi},
		{name: "a deletion in bulk", action: topluSilme, context: "{}", want: oturumDegisikligiYok},
		{name: "a move back to pending in bulk", action: topluDurumDegisimi, context: `{"new_status":"beklemede","old_status":"devam_ediyor"}`, want: oturumGuncelledi},
		{name: "a completion in bulk", action: topluDurumDegisimi, context: `{"new_status":"tamamlandi","old_status":"devam_ediyor"}`, want: oturumTamamladi},
		{name: "a status change in bulk whose record cannot be read", action: topluDurumDegisimi, context: "not json", want: oturumGuncelledi},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			interaction := &AIInteraction{ActionType: tt.action, Context: tt.context}
			assert.Equal(t, tt.want, interaction.oturumEylemi())
		})
	}
}
