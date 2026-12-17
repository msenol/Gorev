package gorev

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/i18n"
)

type IsYonetici struct {
	veriYonetici VeriYoneticiInterface
	workspaceID  string // Workspace ID for centralized mode filtering
}

func YeniIsYonetici(veriYonetici VeriYoneticiInterface) *IsYonetici {
	return &IsYonetici{
		veriYonetici: veriYonetici,
		workspaceID:  "", // Empty means no workspace filtering (local mode)
	}
}

// YeniIsYoneticiWithWorkspaceID creates a new IsYonetici with workspace ID filtering
// Used in centralized mode where all data is in a single database
func YeniIsYoneticiWithWorkspaceID(veriYonetici VeriYoneticiInterface, workspaceID string) *IsYonetici {
	return &IsYonetici{
		veriYonetici: veriYonetici,
		workspaceID:  workspaceID,
	}
}

// GetWorkspaceID returns the workspace ID for this manager
func (iy *IsYonetici) GetWorkspaceID() string {
	return iy.workspaceID
}

// addWorkspaceFilter adds workspace_id to filters if in centralized mode
func (iy *IsYonetici) addWorkspaceFilter(filters map[string]interface{}) map[string]interface{} {
	if iy.workspaceID == "" {
		return filters
	}
	if filters == nil {
		filters = make(map[string]interface{})
	}
	filters["workspace_id"] = iy.workspaceID
	return filters
}

// VeriYonetici returns the data manager interface
func (iy *IsYonetici) VeriYonetici() VeriYoneticiInterface {
	return iy.veriYonetici
}

func (iy *IsYonetici) GorevOlustur(ctx context.Context, baslik, aciklama, oncelik, projeID, sonTarihStr string, etiketIsimleri []string) (*Gorev, error) {
	var sonTarih *time.Time
	if sonTarihStr != "" {
		t, err := time.Parse("2006-01-02", sonTarihStr)
		if err != nil {
			return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.invalidDateFormat", map[string]interface{}{"Error": err}))
		}
		sonTarih = &t
	}

	gorev := &Gorev{
		ID:          uuid.New().String(),
		Title:       baslik,
		Description: aciklama,
		Priority:    oncelik,
		Status:      constants.TaskStatusPending,
		ProjeID:     projeID,
		WorkspaceID: iy.workspaceID, // Set workspace ID for centralized mode
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		DueDate:     sonTarih,
	}

	if err := iy.veriYonetici.GorevKaydet(ctx, gorev); err != nil {
		return nil, errors.New(i18n.TSaveFailed(i18n.FromContext(ctx), "task", err))
	}

	if len(etiketIsimleri) > 0 {
		etiketler, err := iy.veriYonetici.EtiketleriGetirVeyaOlustur(ctx, etiketIsimleri)
		if err != nil {
			return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.tagsProcessFailed", map[string]interface{}{"Error": err}))
		}
		if err := iy.veriYonetici.GorevEtiketleriniAyarla(ctx, gorev.ID, etiketler); err != nil {
			return nil, errors.New(i18n.TSetFailed(i18n.FromContext(ctx), "task_tags", err))
		}
		gorev.Tags = etiketler
	}

	return gorev, nil
}

func (iy *IsYonetici) GorevListele(ctx context.Context, filters map[string]interface{}) ([]*Gorev, error) {
	// Add workspace filter for centralized mode
	filters = iy.addWorkspaceFilter(filters)

	gorevler, err := iy.veriYonetici.GorevListele(ctx, filters)
	if err != nil {
		return nil, err
	}

	// Performans optimizasyonu: Tüm görevlerin ID'lerini topla
	if len(gorevler) == 0 {
		return gorevler, nil
	}

	gorevIDs := make([]string, len(gorevler))
	for i, gorev := range gorevler {
		gorevIDs[i] = gorev.ID
	}

	// Tek sorguda tüm görevlerin bağımlılık sayılarını hesapla (N+1 sorgu problemi çözüldü)
	bagimliSayilari, err := iy.veriYonetici.BulkBagimlilikSayilariGetir(gorevIDs)
	if err != nil {
		// Hata durumunda bile devam et, sadece bağımlılık sayıları 0 olarak kalır
		bagimliSayilari = make(map[string]int)
	}

	// Tek sorguda tüm görevlerin tamamlanmamış bağımlılık sayılarını hesapla
	tamamlanmamisSayilari, err := iy.veriYonetici.BulkTamamlanmamiaBagimlilikSayilariGetir(gorevIDs)
	if err != nil {
		// Hata durumunda bile devam et, sadece tamamlanmamış bağımlılık sayıları 0 olarak kalır
		tamamlanmamisSayilari = make(map[string]int)
	}

	// Bu göreve bağımlı olanları hesaplamak için bulk query kullan
	buGoreveBagimliSayilari, err := iy.veriYonetici.BulkBuGoreveBagimliSayilariGetir(gorevIDs)
	if err != nil {
		// Hata durumunda bile devam et, sadece bağımlı sayıları 0 olarak kalır
		buGoreveBagimliSayilari = make(map[string]int)
	}

	// Her görev için hesaplanan değerleri ata
	for _, gorev := range gorevler {
		if count, exists := bagimliSayilari[gorev.ID]; exists {
			gorev.DependencyCount = count
		}

		if count, exists := tamamlanmamisSayilari[gorev.ID]; exists {
			gorev.UncompletedDependencyCount = count
		}

		if count, exists := buGoreveBagimliSayilari[gorev.ID]; exists {
			gorev.DependentOnThisCount = count
		}

		// Alt görevleri getir (parent_id null olan görevler için)
		if gorev.ParentID == "" {
			altGorevler, err := iy.veriYonetici.AltGorevleriGetir(ctx, gorev.ID)
			if err == nil && len(altGorevler) > 0 {
				gorev.Subtasks = altGorevler
			}
		}
	}

	return gorevler, nil
}

func (iy *IsYonetici) GorevDurumGuncelle(ctx context.Context, id, durum string) error {
	// Validate status values
	validStatuses := constants.GetValidTaskStatuses()
	isValidStatus := false
	for _, validStatus := range validStatuses {
		if durum == validStatus {
			isValidStatus = true
			break
		}
	}
	if !isValidStatus {
		return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.invalidStatus", map[string]interface{}{"Status": durum, "ValidStatuses": validStatuses}))
	}

	gorev, err := iy.veriYonetici.GorevGetir(ctx, id)
	if err != nil {
		return errors.New(i18n.TEntityNotFound(i18n.FromContext(ctx), "task", err))
	}

	// Eğer görev "devam_ediyor" durumuna geçiyorsa, bağımlılıkları kontrol et
	if durum == constants.TaskStatusInProgress && gorev.Status == constants.TaskStatusPending {
		bagimli, tamamlanmamislar, err := iy.GorevBagimliMi(ctx, id)
		if err != nil {
			return errors.New(i18n.TCheckFailed(i18n.FromContext(ctx), "dependency", err))
		}

		if !bagimli {
			return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.taskCannotStartDependencies", map[string]interface{}{"Dependencies": tamamlanmamislar}))
		}
	}

	// Eğer görev "tamamlandi" durumuna geçiyorsa, tüm alt görevlerin tamamlandığını kontrol et
	if durum == constants.TaskStatusCompleted && gorev.Status != constants.TaskStatusCompleted {
		altGorevler, err := iy.veriYonetici.AltGorevleriGetir(ctx, id)
		if err != nil {
			return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.subtasksCheckFailed", map[string]interface{}{"Error": err}))
		}

		for _, altGorev := range altGorevler {
			if altGorev.Status != constants.TaskStatusCompleted {
				return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.taskCannotCompleteSubtasks"))
			}
		}
	}

	gorev.Status = durum
	gorev.UpdatedAt = time.Now()

	return iy.veriYonetici.GorevGuncelle(ctx, gorev.ID, map[string]interface{}{
		"status":     durum,
		"updated_at": time.Now(),
	})
}

func (iy *IsYonetici) ProjeOlustur(ctx context.Context, isim, tanim string) (*Proje, error) {
	proje := &Proje{
		ID:          uuid.New().String(),
		Name:        isim,
		Definition:  tanim,
		WorkspaceID: iy.workspaceID, // Set workspace ID for centralized mode
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := iy.veriYonetici.ProjeKaydet(ctx, proje); err != nil {
		return nil, errors.New(i18n.TSaveFailed(i18n.FromContext(ctx), "project", err))
	}

	return proje, nil
}

func (iy *IsYonetici) GorevGetir(ctx context.Context, id string) (*Gorev, error) {
	gorev, err := iy.veriYonetici.GorevGetir(ctx, id)
	if err != nil {
		return nil, errors.New(i18n.TEntityNotFound(i18n.FromContext(ctx), "task", err))
	}
	return gorev, nil
}

func (iy *IsYonetici) ProjeGetir(ctx context.Context, id string) (*Proje, error) {
	proje, err := iy.veriYonetici.ProjeGetir(ctx, id)
	if err != nil {
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.projectNotFound", map[string]interface{}{"Error": err}))
	}
	return proje, nil
}

// GorevDuzenle updates the fields that were given. When the project is one of them, the
// tasks below this one move to that project with it (see VeriYonetici.GorevGuncelle).
func (iy *IsYonetici) GorevDuzenle(ctx context.Context, id, baslik, aciklama, oncelik, projeID, sonTarihStr string, baslikVar, aciklamaVar, oncelikVar, projeVar, sonTarihVar bool) error {
	// Önce görevin var olduğunu kontrol et
	if _, err := iy.veriYonetici.GorevGetir(ctx, id); err != nil {
		return errors.New(i18n.TEntityNotFound(i18n.FromContext(ctx), "task", err))
	}

	// Sadece belirtilen alanları güncelle
	updateParams := map[string]interface{}{
		"updated_at": time.Now(),
	}

	if baslikVar && baslik != "" {
		updateParams["title"] = baslik
	}
	if aciklamaVar {
		updateParams["description"] = aciklama
	}
	if oncelikVar && oncelik != "" {
		updateParams["priority"] = oncelik
	}
	if projeVar {
		updateParams["project_id"] = projeID
	}
	if sonTarihVar {
		if sonTarihStr == "" {
			updateParams["due_date"] = nil
		} else {
			tarih, err := time.Parse(constants.DateFormatISO, sonTarihStr)
			if err != nil {
				return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.invalidDateFormat", map[string]interface{}{"Error": err}))
			}
			updateParams["due_date"] = tarih
		}
	}

	return iy.veriYonetici.GorevGuncelle(ctx, id, updateParams)
}

func (iy *IsYonetici) GorevSil(ctx context.Context, id string) error {
	// Önce görevin var olduğunu kontrol et
	_, err := iy.veriYonetici.GorevGetir(ctx, id)
	if err != nil {
		return errors.New(i18n.TEntityNotFound(i18n.FromContext(ctx), "task", err))
	}

	// Alt görevleri kontrol et
	altGorevler, err := iy.veriYonetici.AltGorevleriGetir(ctx, id)
	if err != nil {
		return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.subtasksCheckFailed", map[string]interface{}{"Error": err}))
	}

	if len(altGorevler) > 0 {
		return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.taskHasSubtasksCannotDelete", map[string]interface{}{"Count": len(altGorevler)}))
	}

	return iy.veriYonetici.GorevSil(ctx, id)
}

func (iy *IsYonetici) ProjeListele(ctx context.Context) ([]*Proje, error) {
	return iy.veriYonetici.ProjeleriGetir(ctx)
}

func (iy *IsYonetici) ProjeGorevleri(ctx context.Context, projeID string) ([]*Gorev, error) {
	gorevler, err := iy.veriYonetici.ProjeGorevleriGetir(ctx, projeID)
	if err != nil {
		return nil, err
	}

	// Her görev için bağımlılık sayılarını hesapla
	for _, gorev := range gorevler {
		// Bu görevin bağımlılıklarını al (bu görev başka görevlere bağımlı)
		baglantilar, err := iy.veriYonetici.BaglantilariGetir(ctx, gorev.ID)
		if err == nil && len(baglantilar) > 0 {
			gorev.DependencyCount = len(baglantilar)

			// Tamamlanmamış bağımlılıkları say
			tamamlanmamisSayisi := 0
			for _, baglanti := range baglantilar {
				hedefGorev, err := iy.veriYonetici.GorevGetir(ctx, baglanti.TargetID)
				if err == nil && hedefGorev.Status != constants.TaskStatusCompleted {
					tamamlanmamisSayisi++
				}
			}
			gorev.UncompletedDependencyCount = tamamlanmamisSayisi
		}

		// Bu göreve bağımlı olan görevleri bul
		buGoreveBagimliSayisi := 0
		tumGorevler, _ := iy.veriYonetici.GorevleriGetir(ctx, "", "", "")
		for _, digerGorev := range tumGorevler {
			digerBaglantilar, err := iy.veriYonetici.BaglantilariGetir(ctx, digerGorev.ID)
			if err == nil {
				for _, baglanti := range digerBaglantilar {
					if baglanti.TargetID == gorev.ID {
						buGoreveBagimliSayisi++
						break
					}
				}
			}
		}
		gorev.DependentOnThisCount = buGoreveBagimliSayisi
	}

	return gorevler, nil
}

func (iy *IsYonetici) ProjeGorevSayisi(ctx context.Context, projeID string) (int, error) {
	gorevler, err := iy.veriYonetici.ProjeGorevleriGetir(ctx, projeID)
	if err != nil {
		return 0, err
	}
	return len(gorevler), nil
}

func (iy *IsYonetici) AktifProjeAyarla(ctx context.Context, projeID string) error {
	return iy.veriYonetici.AktifProjeAyarla(ctx, projeID)
}

func (iy *IsYonetici) AktifProjeGetir(ctx context.Context) (*Proje, error) {
	projeID, err := iy.veriYonetici.AktifProjeGetir(ctx)
	if err != nil {
		return nil, err
	}
	if projeID == "" {
		return nil, nil // Aktif proje yok
	}
	return iy.veriYonetici.ProjeGetir(ctx, projeID)
}

func (iy *IsYonetici) AktifProjeKaldir(ctx context.Context) error {
	return iy.veriYonetici.AktifProjeKaldir(ctx)
}

func (iy *IsYonetici) OzetAl(ctx context.Context) (*Ozet, error) {
	gorevler, err := iy.veriYonetici.GorevleriGetir(ctx, "", "", "")
	if err != nil {
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.tasksFetchFailed", map[string]interface{}{"Error": err}))
	}

	projeler, err := iy.veriYonetici.ProjeleriGetir(ctx)
	if err != nil {
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.projectListFailed", map[string]interface{}{"Error": err}))
	}

	ozet := &Ozet{
		TotalProjects: len(projeler),
		TotalTasks:    len(gorevler),
	}

	for _, gorev := range gorevler {
		switch gorev.Status {
		case constants.TaskStatusPending:
			ozet.PendingTasks++
		case constants.TaskStatusInProgress:
			ozet.InProgressTasks++
		case constants.TaskStatusCompleted:
			ozet.CompletedTasks++
		}

		switch gorev.Priority {
		case constants.PriorityHigh:
			ozet.HighPriorityTasks++
		case constants.PriorityMedium:
			ozet.MediumPriorityTasks++
		case constants.PriorityLow:
			ozet.LowPriorityTasks++
		}
	}

	return ozet, nil
}

func (iy *IsYonetici) GorevBagimlilikEkle(ctx context.Context, kaynakID, hedefID, baglantiTipi string) (*Baglanti, error) {
	// Görevlerin var olup olmadığını kontrol et
	_, err := iy.veriYonetici.GorevGetir(ctx, kaynakID)
	if err != nil {
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.sourceTaskNotFound", map[string]interface{}{"Error": err}))
	}
	_, err = iy.veriYonetici.GorevGetir(ctx, hedefID)
	if err != nil {
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.targetTaskNotFound", map[string]interface{}{"Error": err}))
	}

	baglanti := &Baglanti{
		ID:             uuid.New().String(),
		SourceID:       kaynakID,
		TargetID:       hedefID,
		ConnectionType: baglantiTipi,
	}

	if err := iy.veriYonetici.BaglantiEkle(ctx, baglanti); err != nil {
		return nil, errors.New(i18n.TAddFailed(i18n.FromContext(ctx), "link", err))
	}

	return baglanti, nil
}

func (iy *IsYonetici) GorevBaglantilariGetir(ctx context.Context, gorevID string) ([]*Baglanti, error) {
	return iy.veriYonetici.BaglantilariGetir(ctx, gorevID)
}

// GorevBagimliMi görevi başlatmak için tüm bağımlılıkların tamamlanıp tamamlanmadığını kontrol eder
func (iy *IsYonetici) GorevBagimliMi(ctx context.Context, gorevID string) (bool, []string, error) {
	baglantilar, err := iy.veriYonetici.BaglantilariGetir(ctx, gorevID)
	if err != nil {
		return false, nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.dependencyFetchFailed", map[string]interface{}{"Error": err}))
	}

	var tamamlanmamisBagimliliklar []string

	for _, baglanti := range baglantilar {
		// Bu görev hedef konumundaysa ve bağlantı tipi "onceki" ise
		if baglanti.TargetID == gorevID && baglanti.ConnectionType == "onceki" {
			// Kaynak görevin durumunu kontrol et
			kaynakGorev, err := iy.veriYonetici.GorevGetir(ctx, baglanti.SourceID)
			if err != nil {
				return false, nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.dependentTaskNotFound", map[string]interface{}{"Error": err}))
			}

			// Eğer bağımlı görev tamamlanmamışsa
			if kaynakGorev.Status != constants.TaskStatusCompleted {
				tamamlanmamisBagimliliklar = append(tamamlanmamisBagimliliklar, kaynakGorev.Title)
			}
		}
	}

	return len(tamamlanmamisBagimliliklar) == 0, tamamlanmamisBagimliliklar, nil
}

// TemplateListele kullanılabilir template'leri listeler
func (iy *IsYonetici) TemplateListele(ctx context.Context, kategori string) ([]*GorevTemplate, error) {
	return iy.veriYonetici.TemplateListele(ctx, kategori)
}

// TemplatedenGorevOlustur template kullanarak görev oluşturur
func (iy *IsYonetici) TemplatedenGorevOlustur(ctx context.Context, templateID string, degerler map[string]string) (*Gorev, error) {
	// Inject workspace_id for centralized mode
	if iy.workspaceID != "" {
		if degerler == nil {
			degerler = make(map[string]string)
		}
		degerler["_workspace_id"] = iy.workspaceID
	}
	return iy.veriYonetici.TemplatedenGorevOlustur(ctx, templateID, degerler)
}

// AltGorevOlustur mevcut bir görevin altına yeni görev oluşturur
func (iy *IsYonetici) AltGorevOlustur(ctx context.Context, parentID, baslik, aciklama, oncelik, sonTarihStr string, etiketIsimleri []string) (*Gorev, error) {
	// Parent görevi kontrol et
	parent, err := iy.veriYonetici.GorevGetir(ctx, parentID)
	if err != nil {
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.parentTaskNotFound"))
	}

	var sonTarih *time.Time
	if sonTarihStr != "" {
		t, err := time.Parse("2006-01-02", sonTarihStr)
		if err != nil {
			return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.invalidDateFormat", map[string]interface{}{"Error": err}))
		}
		sonTarih = &t
	}

	gorev := &Gorev{
		ID:          uuid.New().String(),
		Title:       baslik,
		Description: aciklama,
		Priority:    oncelik,
		Status:      constants.TaskStatusPending,
		ProjeID:     parent.ProjeID, // Alt görev aynı projede olmalı
		ParentID:    parentID,
		WorkspaceID: iy.workspaceID, // Set workspace ID for centralized mode
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		DueDate:     sonTarih,
	}

	if err := iy.veriYonetici.GorevKaydet(ctx, gorev); err != nil {
		return nil, errors.New(i18n.TSaveFailed(i18n.FromContext(ctx), "subtask", err))
	}

	if len(etiketIsimleri) > 0 {
		etiketler, err := iy.veriYonetici.EtiketleriGetirVeyaOlustur(ctx, etiketIsimleri)
		if err != nil {
			return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.tagsProcessFailed", map[string]interface{}{"Error": err}))
		}
		if err := iy.veriYonetici.GorevEtiketleriniAyarla(ctx, gorev.ID, etiketler); err != nil {
			return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.tagsSetFailed", map[string]interface{}{"Error": err}))
		}
		gorev.Tags = etiketler
	}

	return gorev, nil
}

// GorevUstDegistir bir görevin üst görevini değiştirir
func (iy *IsYonetici) GorevUstDegistir(ctx context.Context, gorevID, yeniParentID string) error {
	// Görevi kontrol et
	gorev, err := iy.veriYonetici.GorevGetir(ctx, gorevID)
	if err != nil {
		return errors.New(i18n.TEntityNotFound(i18n.FromContext(ctx), "task", err))
	}

	// Yeni parent varsa kontrol et
	if yeniParentID != "" {
		parent, err := iy.veriYonetici.GorevGetir(ctx, yeniParentID)
		if err != nil {
			return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.parentTaskNotFound"))
		}

		// Circular dependency kontrolü
		circular, err := iy.veriYonetici.DaireBagimliligiKontrolEt(ctx, gorevID, yeniParentID)
		if err != nil {
			return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.circularDependencyCheckFailed", map[string]interface{}{"Error": err}))
		}
		if circular {
			return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.circularDependency"))
		}

		// Alt görev ve üst görev aynı projede olmalı
		if gorev.ProjeID != parent.ProjeID {
			return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.subtaskProjectMismatch"))
		}
	}

	return iy.veriYonetici.ParentIDGuncelle(ctx, gorevID, yeniParentID)
}

// GorevHiyerarsiGetir bir görevin tam hiyerarşi bilgilerini getirir
func (iy *IsYonetici) GorevHiyerarsiGetir(ctx context.Context, gorevID string) (*GorevHiyerarsi, error) {
	return iy.veriYonetici.GorevHiyerarsiGetir(ctx, gorevID)
}

// AltGorevleriGetir bir görevin doğrudan alt görevlerini getirir
func (iy *IsYonetici) AltGorevleriGetir(ctx context.Context, parentID string) ([]*Gorev, error) {
	return iy.veriYonetici.AltGorevleriGetir(ctx, parentID)
}

// FilterProfileKaydet stores the filters under the name in the workspace of the
// manager, as a new profile or in place of the one of that name
func (iy *IsYonetici) FilterProfileKaydet(ctx context.Context, name, description string, filters map[string]interface{}) (*FilterProfile, error) {
	return iy.veriYonetici.FilterProfileKaydet(ctx, iy.workspaceID, name, description, filters)
}

// FilterProfileYukle returns the profile with the ID, when idOrName is a number,
// else the profile of that name, and counts the use of it
func (iy *IsYonetici) FilterProfileYukle(ctx context.Context, idOrName string) (*FilterProfile, error) {
	profile, err := iy.filterProfileGetir(ctx, idOrName)
	if err != nil {
		return nil, err
	}
	if err := iy.veriYonetici.FilterProfileKullanildi(ctx, iy.workspaceID, profile.ID); err != nil {
		return nil, err
	}
	return iy.veriYonetici.FilterProfileIDileGetir(ctx, iy.workspaceID, profile.ID)
}

// FilterProfileleriGetir returns the profiles of the workspace of the manager
func (iy *IsYonetici) FilterProfileleriGetir(ctx context.Context) ([]*FilterProfile, error) {
	return iy.veriYonetici.FilterProfileleriGetir(ctx, iy.workspaceID)
}

// FilterProfileSil deletes the profile with the ID or the name and answers with
// the profile as it was
func (iy *IsYonetici) FilterProfileSil(ctx context.Context, idOrName string) (*FilterProfile, error) {
	profile, err := iy.filterProfileGetir(ctx, idOrName)
	if err != nil {
		return nil, err
	}
	if err := iy.veriYonetici.FilterProfileSil(ctx, iy.workspaceID, profile.ID); err != nil {
		return nil, err
	}
	return profile, nil
}

// filterProfileGetir returns the profile of the workspace with the ID, when
// idOrName is a number, else the one of that name. What the workspace does not
// have is not found.
func (iy *IsYonetici) filterProfileGetir(ctx context.Context, idOrName string) (*FilterProfile, error) {
	if id, err := strconv.Atoi(idOrName); err == nil {
		return iy.veriYonetici.FilterProfileIDileGetir(ctx, iy.workspaceID, id)
	}
	return iy.veriYonetici.FilterProfileIsimIleGetir(ctx, iy.workspaceID, idOrName)
}

// AramaGecmisiKaydet records a search made in the workspace of the manager
func (iy *IsYonetici) AramaGecmisiKaydet(ctx context.Context, query string, filters map[string]interface{}, resultCount int, executionTime time.Duration) error {
	return iy.veriYonetici.AramaGecmisiKaydet(ctx, iy.workspaceID, query, filters, resultCount, executionTime)
}

// AramaGecmisiGetir returns the searches made in the workspace of the manager,
// the most recent first, at most limit of them
func (iy *IsYonetici) AramaGecmisiGetir(ctx context.Context, limit int) ([]*SearchHistoryEntry, error) {
	return iy.veriYonetici.AramaGecmisiGetir(ctx, iy.workspaceID, limit)
}
