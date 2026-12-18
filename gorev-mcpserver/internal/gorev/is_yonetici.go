package gorev

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"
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

// bagimlilikSayilariniIsaretle fills the three counts of links of every task with three
// queries: the tasks it waits for, how many of them are not completed, and the tasks
// waiting for it. Only the links that hold a task back are counted. A count that fails
// leaves zeros.
func bagimlilikSayilariniIsaretle(vy VeriYoneticiInterface, gorevler []*Gorev) {
	if len(gorevler) == 0 {
		return
	}

	gorevIDs := make([]string, len(gorevler))
	for i, gorev := range gorevler {
		gorevIDs[i] = gorev.ID
	}
	bagimliSayilari, _ := vy.BulkBagimlilikSayilariGetir(gorevIDs)
	tamamlanmamisSayilari, _ := vy.BulkTamamlanmamiaBagimlilikSayilariGetir(gorevIDs)
	buGoreveBagimliSayilari, _ := vy.BulkBuGoreveBagimliSayilariGetir(gorevIDs)

	for _, gorev := range gorevler {
		gorev.DependencyCount = bagimliSayilari[gorev.ID]
		gorev.UncompletedDependencyCount = tamamlanmamisSayilari[gorev.ID]
		gorev.DependentOnThisCount = buGoreveBagimliSayilari[gorev.ID]
	}
}

func (iy *IsYonetici) GorevListele(ctx context.Context, filters map[string]interface{}) ([]*Gorev, error) {
	// Add workspace filter for centralized mode
	filters = iy.addWorkspaceFilter(filters)

	gorevler, err := iy.veriYonetici.GorevListele(ctx, filters)
	if err != nil {
		return nil, err
	}

	if len(gorevler) == 0 {
		return gorevler, nil
	}

	bagimlilikSayilariniIsaretle(iy.veriYonetici, gorevler)

	for _, gorev := range gorevler {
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

	gorev, err := gorevGetir(iy.veriYonetici, ctx, id)
	if err != nil {
		return gorevBulunamadi(ctx, err)
	}

	// Eğer görev "devam_ediyor" durumuna geçiyorsa, bağımlılıkları kontrol et
	if durum == constants.TaskStatusInProgress && gorev.Status == constants.TaskStatusPending {
		bagimli, tamamlanmamislar, err := iy.GorevBagimliMi(ctx, gorev.ID)
		if err != nil {
			return errors.New(i18n.TCheckFailed(i18n.FromContext(ctx), "dependency", err))
		}

		if !bagimli {
			return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.taskCannotStartDependencies", map[string]interface{}{"Dependencies": tamamlanmamislar}))
		}
	}

	// Eğer görev "tamamlandi" durumuna geçiyorsa, tüm alt görevlerin tamamlandığını kontrol et
	if durum == constants.TaskStatusCompleted && gorev.Status != constants.TaskStatusCompleted {
		altGorevler, err := iy.veriYonetici.AltGorevleriGetir(ctx, gorev.ID)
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

// gorevGetir returns the task that id names through the data manager: by its full ID,
// or by a short one, the first constants.ShortIDLength or more characters of its ID
// when exactly one task has them (see VeriYonetici.GorevTamIDGetir). A task that is not
// there is sql.ErrNoRows and a short ID that names more than one task is a
// *InvalidInputError: the caller words it
func gorevGetir(vy VeriYoneticiInterface, ctx context.Context, id string) (*Gorev, error) {
	tamID, err := vy.GorevTamIDGetir(ctx, id)
	if err != nil {
		return nil, err
	}
	return vy.GorevGetir(ctx, tamID)
}

// gorevBulunamadi words the error of a task lookup for the caller: a short ID that
// names more than one task is the mistake of the caller and is answered as it is, so
// that the REST API gives it a 400 and a tool its message; anything else is a task
// that is not there
func gorevBulunamadi(ctx context.Context, err error) error {
	if IsInvalidInput(err) {
		return err
	}
	return &NotFoundError{Message: i18n.TEntityNotFound(i18n.FromContext(ctx), "task", err)}
}

// cagiranHatasiVeya answers err when it is the mistake of the caller, which is already
// its message, and yok otherwise: a method words the lookup of a task that failed for
// any other reason as it always did
func cagiranHatasiVeya(err, yok error) error {
	if IsInvalidInput(err) {
		return err
	}
	return yok
}

// aramaHatasi is the message of a task lookup that failed, as gorevBulunamadi words it
func aramaHatasi(ctx context.Context, err error) string {
	return gorevBulunamadi(ctx, err).Error()
}

// GorevGetir returns the task that id names: by its full ID, or by a short one, the
// first constants.ShortIDLength or more characters of its ID when exactly one task has
// them. A short ID that names more than one task is the mistake of the caller
func (iy *IsYonetici) GorevGetir(ctx context.Context, id string) (*Gorev, error) {
	gorev, err := gorevGetir(iy.veriYonetici, ctx, id)
	if err != nil {
		return nil, gorevBulunamadi(ctx, err)
	}
	return gorev, nil
}

// GorevTamID answers the full ID of the task that id names, as GorevGetir names one. A
// task that is not there answers id as it was given: the callers word that case
// themselves. A short ID that names more than one task is the mistake of the caller
func (iy *IsYonetici) GorevTamID(ctx context.Context, id string) (string, error) {
	tamID, err := iy.veriYonetici.GorevTamIDGetir(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return id, nil
	}
	return tamID, err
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
	gorev, err := gorevGetir(iy.veriYonetici, ctx, id)
	if err != nil {
		return gorevBulunamadi(ctx, err)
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

	return iy.veriYonetici.GorevGuncelle(ctx, gorev.ID, updateParams)
}

func (iy *IsYonetici) GorevSil(ctx context.Context, id string) error {
	// Önce görevin var olduğunu kontrol et
	gorev, err := gorevGetir(iy.veriYonetici, ctx, id)
	if err != nil {
		return gorevBulunamadi(ctx, err)
	}

	// Alt görevleri kontrol et
	altGorevler, err := iy.veriYonetici.AltGorevleriGetir(ctx, gorev.ID)
	if err != nil {
		return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.subtasksCheckFailed", map[string]interface{}{"Error": err}))
	}

	if len(altGorevler) > 0 {
		return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.taskHasSubtasksCannotDelete", map[string]interface{}{"Count": len(altGorevler)}))
	}

	return iy.veriYonetici.GorevSil(ctx, gorev.ID)
}

func (iy *IsYonetici) ProjeListele(ctx context.Context) ([]*Proje, error) {
	return iy.veriYonetici.ProjeleriGetir(ctx)
}

func (iy *IsYonetici) ProjeGorevleri(ctx context.Context, projeID string) ([]*Gorev, error) {
	gorevler, err := iy.veriYonetici.ProjeGorevleriGetir(ctx, projeID)
	if err != nil {
		return nil, err
	}

	// The same three counts of links as in every other list of tasks
	bagimlilikSayilariniIsaretle(iy.veriYonetici, gorevler)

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

// GorevBagimlilikEkle links two tasks: the source task (kaynakID) is done first and the
// target task (hedefID) waits for it when the type of the link holds it back. A link
// the workspace holds already is left as it is. The type of the link has to be one the
// server knows, a task cannot wait for itself, nor for a task that waits for it: such a
// link would close a circle in which no task could be started. A link refused for one
// of these reasons is the mistake of the caller, and nothing is stored.
func (iy *IsYonetici) GorevBagimlilikEkle(ctx context.Context, kaynakID, hedefID, baglantiTipi string) (*Baglanti, error) {
	kaynakGorev, err := gorevGetir(iy.veriYonetici, ctx, kaynakID)
	if err != nil {
		return nil, cagiranHatasiVeya(err, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.sourceTaskNotFound", map[string]interface{}{"Error": err})))
	}
	hedefGorev, err := gorevGetir(iy.veriYonetici, ctx, hedefID)
	if err != nil {
		return nil, cagiranHatasiVeya(err, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.targetTaskNotFound", map[string]interface{}{"Error": err})))
	}

	baglanti := &Baglanti{
		ID:             uuid.New().String(),
		SourceID:       kaynakGorev.ID,
		TargetID:       hedefGorev.ID,
		ConnectionType: baglantiTipi,
	}

	reddedilen, err := iy.baglantilariEkle(ctx, []*Baglanti{baglanti})
	if err != nil {
		return nil, err
	}
	if len(reddedilen) > 0 {
		return nil, reddedilen[0].hata
	}

	return baglanti, nil
}

// baglantiGrafigi holds every link of the workspace that holds its target back, by the
// task that is done first: the values of a key are the tasks that wait for it
type baglantiGrafigi map[string][]string

// beklerMi says whether the target task waits for the source task, directly or through
// other tasks
func (grafik baglantiGrafigi) beklerMi(hedefID, kaynakID string) bool {
	gorulen := map[string]bool{hedefID: true}
	sira := []string{hedefID}
	for len(sira) > 0 {
		id := sira[0]
		sira = sira[1:]
		for _, bekleyen := range grafik[id] {
			if gorulen[bekleyen] {
				continue
			}
			if bekleyen == kaynakID {
				return true
			}
			gorulen[bekleyen] = true
			sira = append(sira, bekleyen)
		}
	}

	return false
}

// baglantiReddi is a link that was not written, and the mistake of the caller it refuses
type baglantiReddi struct {
	baglanti *Baglanti
	hata     error
}

// baglantilariEkle writes links in the order given, each with the checks a link has to
// pass: its type is one the server knows (constants.KnownDependencyTypes), a task
// cannot wait for itself, nor for a task that waits for it. A link the workspace holds
// already is left as it is, whatever its type. The first value holds the links that
// were refused, so that the others are written all the same. A link that fails to be
// written ends the step with its error
func (iy *IsYonetici) baglantilariEkle(ctx context.Context, baglantilar []*Baglanti) ([]baglantiReddi, error) {
	// The links that hold their target back are read once, when the first such link needs them
	var grafik baglantiGrafigi

	var reddedilen []baglantiReddi
	for _, baglanti := range baglantilar {
		if !constants.IsKnownDependencyType(baglanti.ConnectionType) {
			reddedilen = append(reddedilen, baglantiReddi{baglanti, invalidInput(ctx, "error.invalidDependencyType", map[string]interface{}{
				"Type":       baglanti.ConnectionType,
				"ValidTypes": strings.Join(constants.KnownDependencyTypes(), ", "),
			})})
			continue
		}
		if baglanti.SourceID == baglanti.TargetID {
			reddedilen = append(reddedilen, baglantiReddi{baglanti, invalidInput(ctx, "error.taskCannotDependOnItself", nil)})
			continue
		}

		engelliyor := baglanti.BekletirMi()
		if engelliyor {
			if grafik == nil {
				var err error
				if grafik, err = iy.baglantiGrafigiYukle(ctx); err != nil {
					return nil, err
				}
			}
			if grafik.beklerMi(baglanti.TargetID, baglanti.SourceID) {
				reddedilen = append(reddedilen, baglantiReddi{baglanti, invalidInput(ctx, "error.circularDependency", nil)})
				continue
			}
		}

		if err := iy.veriYonetici.BaglantiEkleYoksa(ctx, baglanti); err != nil {
			return nil, err
		}
		if engelliyor {
			grafik[baglanti.SourceID] = append(grafik[baglanti.SourceID], baglanti.TargetID)
		}
	}

	return reddedilen, nil
}

func (iy *IsYonetici) baglantiGrafigiYukle(ctx context.Context) (baglantiGrafigi, error) {
	baglantilar, err := iy.veriYonetici.EngelleyenBaglantilar(ctx)
	if err != nil {
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.dependencyFetchFailed", map[string]interface{}{"Error": err}))
	}

	grafik := make(baglantiGrafigi, len(baglantilar))
	for _, baglanti := range baglantilar {
		grafik[baglanti.SourceID] = append(grafik[baglanti.SourceID], baglanti.TargetID)
	}

	return grafik, nil
}

// GorevBagimliMi says whether a task can be started: every task it waits for is completed.
// The second value lists the ones that are not. A link whose source task is gone is not
// waited for.
func (iy *IsYonetici) GorevBagimliMi(ctx context.Context, gorevID string) (bool, []string, error) {
	bagimlilar, err := iy.veriYonetici.GorevBagimlilikGetir(ctx, gorevID)
	if err != nil {
		return false, nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.dependencyFetchFailed", map[string]interface{}{"Error": err}))
	}

	var tamamlanmamisBagimliliklar []string
	for _, bagimli := range bagimlilar {
		if bagimli.Status != constants.TaskStatusCompleted {
			tamamlanmamisBagimliliklar = append(tamamlanmamisBagimliliklar, bagimli.Title)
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
	parent, err := gorevGetir(iy.veriYonetici, ctx, parentID)
	if err != nil {
		return nil, cagiranHatasiVeya(err, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.parentTaskNotFound")))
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
		ParentID:    parent.ID,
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
	gorev, err := gorevGetir(iy.veriYonetici, ctx, gorevID)
	if err != nil {
		return gorevBulunamadi(ctx, err)
	}

	// Yeni parent varsa kontrol et
	if yeniParentID != "" {
		parent, err := gorevGetir(iy.veriYonetici, ctx, yeniParentID)
		if err != nil {
			return cagiranHatasiVeya(err, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.parentTaskNotFound")))
		}

		// Alt görev ve üst görev aynı projede olmalı
		if gorev.ProjeID != parent.ProjeID {
			return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.subtaskProjectMismatch"))
		}
		yeniParentID = parent.ID
	}

	// ParentIDGuncelle refuses a parent under which the task would close a circle
	return iy.veriYonetici.ParentIDGuncelle(ctx, gorev.ID, yeniParentID)
}

// GorevHiyerarsiGetir bir görevin tam hiyerarşi bilgilerini getirir. The task is named
// as every method names one, by a full or a short ID; an error of the lookup is the
// error of the data manager, which the caller words
func (iy *IsYonetici) GorevHiyerarsiGetir(ctx context.Context, gorevID string) (*GorevHiyerarsi, error) {
	gorev, err := gorevGetir(iy.veriYonetici, ctx, gorevID)
	if err != nil {
		return nil, err
	}
	return iy.veriYonetici.GorevHiyerarsiGetir(ctx, gorev.ID)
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
