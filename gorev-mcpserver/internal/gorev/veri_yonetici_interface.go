package gorev

import (
	"context"
	"database/sql"
	"time"
)

// VeriYoneticiInterface defines the data access interface
type VeriYoneticiInterface interface {
	GorevKaydet(ctx context.Context, gorev *Gorev) error
	// GorevGetir answers the task that id names, by its full ID or by the start of its
	// ID, with a *NotFoundError when there is none and a *InvalidInputError when the
	// start names more than one
	GorevGetir(ctx context.Context, id string) (*Gorev, error)
	// GorevGetirWithWorkspace answers the task that id names among the tasks of the
	// workspace it is given, as GorevGetir does; an empty workspace looks among every task
	GorevGetirWithWorkspace(ctx context.Context, id, workspaceID string) (*Gorev, error)
	// GorevTamIDGetir answers the full ID of that task, with the same errors
	GorevTamIDGetir(ctx context.Context, id string) (string, error)
	// GorevTamIDGetirWithWorkspace answers the full ID of that task among the tasks
	// of the workspace it is given, as GorevTamIDGetir does
	GorevTamIDGetirWithWorkspace(ctx context.Context, id, workspaceID string) (string, error)
	GorevleriGetir(ctx context.Context, durum, sirala, filtre string) ([]*Gorev, error)
	// GorevleriGetirWithWorkspace retrieves tasks with the filter of a workspace
	GorevleriGetirWithWorkspace(ctx context.Context, durum, sirala, filtre, workspaceID string) ([]*Gorev, error)
	GorevGuncelle(ctx context.Context, taskID string, params interface{}) error
	GorevSil(ctx context.Context, id string) error
	ProjeKaydet(ctx context.Context, proje *Proje) error
	ProjeGuncelle(ctx context.Context, proje *Proje) error
	ProjeGetir(ctx context.Context, id string) (*Proje, error)
	ProjeleriGetir(ctx context.Context) ([]*Proje, error)
	ProjeGorevleriGetir(ctx context.Context, projeID string) ([]*Gorev, error)
	AktifProjeAyarla(ctx context.Context, projeID string) error
	AktifProjeGetir(ctx context.Context) (string, error)
	AktifProjeKaldir(ctx context.Context) error
	// SemaSurumu answers the version of the schema of the database: the
	// highest migration applied to it, as its text
	SemaSurumu(ctx context.Context) (string, error)
	// TransaksiyonBaslat begins a transaction and answers a copy of this
	// manager which reads and writes in it, with the functions which commit
	// and roll it back: an import runs on the copy, so a step which fails
	// leaves nothing behind
	TransaksiyonBaslat(ctx context.Context) (VeriYoneticiInterface, func() error, func() error, error)
	BaglantiEkle(ctx context.Context, baglanti *Baglanti) error
	BaglantiEkleYoksa(ctx context.Context, baglanti *Baglanti) error
	BaglantiSil(ctx context.Context, kaynakID, hedefID string) error
	BaglantilariGetir(ctx context.Context, gorevID string) ([]*Baglanti, error)
	BaglantilariGorevlerleGetir(ctx context.Context, gorevID string) ([]*BaglantiDetay, error)
	EngelleyenBaglantilar(ctx context.Context) ([]*Baglanti, error)
	BulkBagimlilikSayilariGetir(gorevIDs []string) (map[string]int, error)
	BulkTamamlanmamiaBagimlilikSayilariGetir(gorevIDs []string) (map[string]int, error)
	BulkBuGoreveBagimliSayilariGetir(gorevIDs []string) (map[string]int, error)
	EtiketleriGetirVeyaOlustur(ctx context.Context, isimler []string) ([]*Etiket, error)
	GorevEtiketleriniAyarla(ctx context.Context, gorevID string, etiketler []*Etiket) error
	TemplateOlustur(ctx context.Context, template *GorevTemplate) error
	TemplateGuncelle(ctx context.Context, template *GorevTemplate) error
	TemplateListele(ctx context.Context, kategori string) ([]*GorevTemplate, error)
	TemplateGetir(ctx context.Context, templateID string) (*GorevTemplate, error)
	TemplateAliasVeDilIleGetir(ctx context.Context, alias, languageCode string) (*GorevTemplate, error)
	TemplateAliasIleGetir(ctx context.Context, alias string) (*GorevTemplate, error)
	TemplateIDVeyaAliasIleGetir(ctx context.Context, idOrAlias string) (*GorevTemplate, error)
	TemplatedenGorevOlustur(ctx context.Context, templateID string, degerler map[string]string) (*Gorev, error)
	VarsayilanTemplateleriOlustur(ctx context.Context) error
	AltGorevleriGetir(ctx context.Context, parentID string) ([]*Gorev, error)
	UstGorevleriGetir(ctx context.Context, gorevID string) ([]*Gorev, error)
	GorevHiyerarsiGetir(ctx context.Context, gorevID string) (*GorevHiyerarsi, error)
	ParentIDGuncelle(ctx context.Context, gorevID, yeniParentID string) error
	AltGorevOlustur(ctx context.Context, parentID, baslik, aciklama, oncelik, sonTarihStr string, etiketIsimleri []string) (*Gorev, error)

	// AI Context Management methods
	AIContextGetir(ctx context.Context) (*AIContext, error)
	AIContextKaydet(ctx context.Context, context *AIContext) error
	AIInteractionKaydet(ctx context.Context, interaction *AIInteraction) error
	AIInteractionlariGetir(ctx context.Context, limit int) ([]*AIInteraction, error)
	AITodayInteractionlariGetir(ctx context.Context) ([]*AIInteraction, error)
	GorevAIInteraksiyonlariGetir(ctx context.Context, gorevIDleri []string) ([]*AIInteraction, error)
	AIInteraksiyonlariEkle(ctx context.Context, interactions []*AIInteraction) error
	AILastInteractionGuncelle(ctx context.Context, taskID string, timestamp time.Time) error

	// File Watcher Integration methods (using string IDs to match existing interface)
	GorevDosyaYoluEkle(ctx context.Context, taskID string, path string) error
	GorevDosyaYoluSil(ctx context.Context, taskID string, path string) error
	GorevDosyaYollariGetir(taskID string) ([]string, error)
	DosyaYoluGorevleriGetir(path string) ([]string, error)
	AIEtkilemasimKaydet(ctx context.Context, taskID string, interactionType, data, sessionID string) error
	GorevSonAIEtkilesiminiGuncelle(ctx context.Context, taskID string, timestamp time.Time) error

	// A task in detail, a listing with filters, the tasks a task waits for, and the
	// database itself
	GorevDetay(ctx context.Context, taskID string) (*Gorev, error)
	GorevListele(ctx context.Context, filters map[string]interface{}) ([]*Gorev, error)
	GorevBagimlilikGetir(ctx context.Context, taskID string) ([]*Gorev, error)
	GetDB() (*sql.DB, error)

	// Filter profiles of a workspace, stored under the workspace of the manager as
	// the tasks are
	FilterProfileKaydet(ctx context.Context, workspaceID, name, description string, filters map[string]interface{}) (*FilterProfile, error)
	FilterProfileIDileGetir(ctx context.Context, workspaceID string, id int) (*FilterProfile, error)
	FilterProfileIsimIleGetir(ctx context.Context, workspaceID, name string) (*FilterProfile, error)
	FilterProfileleriGetir(ctx context.Context, workspaceID string) ([]*FilterProfile, error)
	FilterProfileSil(ctx context.Context, workspaceID string, id int) error
	FilterProfileKullanildi(ctx context.Context, workspaceID string, id int) error

	// The searches made in a workspace
	AramaGecmisiKaydet(ctx context.Context, workspaceID, query string, filters map[string]interface{}, resultCount int, executionTime time.Duration) error
	AramaGecmisiGetir(ctx context.Context, workspaceID string, limit int) ([]*SearchHistoryEntry, error)

	// AI Configuration methods
	AISAProviderKaydet(ctx context.Context, projectID, provider, apiKey, model string, temperature float64, maxTokens int) error
	AISAProviderGetir(ctx context.Context, projectID string) (*AIProviderYap, error)
	AISAConfigureKontrol(ctx context.Context, projectID string) bool

	Kapat() error
}
