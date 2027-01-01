package gorev

import (
	"context"
	"errors"
	"fmt"
	"slices"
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

// belongsToWorkspace says whether the task is stored under this manager's workspace.
// A manager without a workspace (local mode) owns every task of its database.
func (iy *IsYonetici) belongsToWorkspace(gorev *Gorev) bool {
	return iy.workspaceID == "" || gorev.WorkspaceID == iy.workspaceID
}

// gorevGetir reads the task the ID names as GorevGetir does, and in the centralized
// mode answers only the tasks of this manager's workspace: a task of another
// workspace is reported as one that is not there, by its full ID or by its start.
func (iy *IsYonetici) gorevGetir(ctx context.Context, id string) (*Gorev, error) {
	gorev, err := iy.veriYonetici.GorevGetir(ctx, id)
	if err != nil {
		return nil, err
	}
	if !iy.belongsToWorkspace(gorev) {
		return nil, gorevYok(ctx, id)
	}
	return gorev, nil
}

// VeriYonetici returns the data manager interface
func (iy *IsYonetici) VeriYonetici() VeriYoneticiInterface {
	return iy.veriYonetici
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
			if err == nil {
				altGorevler = slices.DeleteFunc(altGorevler, func(alt *Gorev) bool {
					return !iy.belongsToWorkspace(alt)
				})
				if len(altGorevler) > 0 {
					gorev.Subtasks = altGorevler
				}
			}
		}
	}

	return gorevler, nil
}

// GorevleriAtalariylaTamamla gives the tasks with the ancestors a subtask among them
// needs to be shown where it is in the tree: its parent, and the parent of its
// parent, up to a task without a parent. A filter keeps a subtask and not its
// parent, as the quick filter urgent does under a parent without a due date. The
// ancestors come after the tasks which were given, read as those are: with their
// tags and with the counts of their links. A parent which is gone is looked for once:
// the task is shown as it was
func (iy *IsYonetici) GorevleriAtalariylaTamamla(ctx context.Context, kept []*Gorev) ([]*Gorev, error) {
	met := make(map[string]bool, len(kept))
	for _, g := range kept {
		met[g.ID] = true
	}

	all := slices.Clone(kept)
	for _, g := range kept {
		for g.ParentID != "" && !met[g.ParentID] {
			parent, err := iy.gorevGetir(ctx, g.ParentID)
			// The parent was looked for, found or gone
			met[g.ParentID] = true
			var gone *NotFoundError
			if err != nil && !errors.As(err, &gone) {
				return nil, err
			}
			if parent != nil {
				all = append(all, parent)
				g = parent
			}
		}
	}
	bagimlilikSayilariniIsaretle(iy.veriYonetici, all[len(kept):])
	return all, nil
}

// GorevGuncelle writes the fields of a change in one update, for a task the caller has
// read. A status among the fields takes the task through the rules of a change of status,
// whichever way the change comes in, from a tool of the MCP server or from a route of the
// REST API
func (iy *IsYonetici) GorevGuncelle(ctx context.Context, gorev *Gorev, params map[string]interface{}) error {
	if len(params) == 0 {
		return nil // Nothing to change
	}
	if !iy.belongsToWorkspace(gorev) {
		return gorevYok(ctx, gorev.ID)
	}

	if durum, verilmis := params["status"]; verilmis {
		durumStr := fmt.Sprint(durum)
		if err := durumHatasi(ctx, durumStr); err != nil {
			return err
		}
		if err := durumGecisiniKontrolEt(ctx, iy.veriYonetici, gorev, durumStr); err != nil {
			return err
		}
	}

	params["updated_at"] = time.Now()
	return iy.veriYonetici.GorevGuncelle(ctx, gorev.ID, params)
}

// GorevDurumGuncelle moves a task to a status through GorevGuncelle. The task is named
// as every method names one, by a full or a short ID
func (iy *IsYonetici) GorevDurumGuncelle(ctx context.Context, id, durum string) error {
	gorev, err := iy.gorevGetir(ctx, id)
	if err != nil {
		return err
	}
	return iy.GorevGuncelle(ctx, gorev, map[string]interface{}{"status": durum})
}

// durumGecisiniKontrolEt reports the mistake of the caller when a task cannot move to the
// status: a task which waits for a task that is not completed does not start, and a task
// with a subtask that is not completed does not complete. It is the rule of a change of a
// status which a tool of the MCP server writes, a route of the REST API, an operation on
// many tasks, a query of natural language or an automatic start. Two writers stand apart
// by design: the transition of many tasks checks the links only when it is asked to, and
// an import restores the statuses of its file
func durumGecisiniKontrolEt(ctx context.Context, vy VeriYoneticiInterface, gorev *Gorev, durum string) error {
	// Eğer görev "devam_ediyor" durumuna geçiyorsa, bağımlılıkları kontrol et
	if durum == constants.TaskStatusInProgress && gorev.Status == constants.TaskStatusPending {
		bekleyenler, err := tamamlanmamisBekleyenler(ctx, vy, gorev.ID)
		if err != nil {
			return errors.New(i18n.TCheckFailed(i18n.FromContext(ctx), "dependency", err))
		}
		if len(bekleyenler) > 0 {
			return invalidInput(ctx, "error.taskCannotStartDependencies", map[string]interface{}{"Dependencies": basliklar(bekleyenler)})
		}
	}

	// Eğer görev "tamamlandi" durumuna geçiyorsa, tüm alt görevlerin tamamlandığını kontrol et
	if durum == constants.TaskStatusCompleted && gorev.Status != constants.TaskStatusCompleted {
		altGorevler, err := vy.AltGorevleriGetir(ctx, gorev.ID)
		if err != nil {
			return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.subtasksCheckFailed", map[string]interface{}{"Error": err}))
		}

		for _, altGorev := range altGorevler {
			if altGorev.Status != constants.TaskStatusCompleted {
				return invalidInput(ctx, "error.taskCannotCompleteSubtasks", nil)
			}
		}
	}

	return nil
}

// otomatikBaslat moves a task which is pending to in progress, unless the rule of a change
// of status holds it back. Nothing answers an automatic start, so a task which waits for a
// task that is not completed is left as it is. The second value says whether the task
// started; an error says that its links could not be read, or that it could not be written
func otomatikBaslat(ctx context.Context, vy VeriYoneticiInterface, gorev *Gorev) (bool, error) {
	if gorev.Status != constants.TaskStatusPending {
		return false, nil
	}
	if err := durumGecisiniKontrolEt(ctx, vy, gorev, constants.TaskStatusInProgress); err != nil {
		if IsInvalidInput(err) {
			return false, nil
		}
		return false, err
	}
	if err := vy.GorevGuncelle(ctx, gorev.ID, map[string]interface{}{"status": constants.TaskStatusInProgress}); err != nil {
		return false, err
	}
	gorev.Status = constants.TaskStatusInProgress
	return true, nil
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

// GorevGetir returns the task that id names: by its full ID, or by a short one, the
// first constants.ShortIDLength or more characters of its ID when exactly one task has
// them. A short ID that names more than one task is the mistake of the caller
func (iy *IsYonetici) GorevGetir(ctx context.Context, id string) (*Gorev, error) {
	return iy.gorevGetir(ctx, id)
}

// projectBelongsToWorkspace says whether the project is stored under this manager's
// workspace. A manager without a workspace (local mode) owns every project of its
// database.
func (iy *IsYonetici) projectBelongsToWorkspace(proje *Proje) bool {
	return iy.workspaceID == "" || proje.WorkspaceID == iy.workspaceID
}

// projeGetir reads the project the ID names, and in the centralized mode answers
// only the projects of this manager's workspace: a project of another workspace is
// reported as one that is not there.
func (iy *IsYonetici) projeGetir(ctx context.Context, id string) (*Proje, error) {
	proje, err := iy.veriYonetici.ProjeGetir(ctx, id)
	if err != nil {
		return nil, err
	}
	if !iy.projectBelongsToWorkspace(proje) {
		return nil, &NotFoundError{Message: i18n.TWithLang(i18n.FromContext(ctx), "error.projectNotFoundId", map[string]interface{}{"Id": id})}
	}
	return proje, nil
}

// digerWorkspaceProjesiHatasi answers the error of a project which is stored under
// another workspace, and nil for a project of this workspace. A project that is not
// there is not another workspace's: the callers that only refuse the projects of
// another workspace keep their earlier answer for a project that is not there.
func (iy *IsYonetici) digerWorkspaceProjesiHatasi(ctx context.Context, id string) error {
	proje, err := iy.veriYonetici.ProjeGetir(ctx, id)
	if err != nil {
		return nil
	}
	if !iy.projectBelongsToWorkspace(proje) {
		return &NotFoundError{Message: i18n.TWithLang(i18n.FromContext(ctx), "error.projectNotFoundId", map[string]interface{}{"Id": id})}
	}
	return nil
}

func (iy *IsYonetici) ProjeGetir(ctx context.Context, id string) (*Proje, error) {
	proje, err := iy.projeGetir(ctx, id)
	if err != nil {
		var gone *NotFoundError
		if errors.As(err, &gone) {
			return nil, err
		}
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.projectNotFound", map[string]interface{}{"Error": err}))
	}
	return proje, nil
}

// GorevDuzenle updates the fields that were given. When the project is one of them, the
// tasks below this one move to that project with it (see VeriYonetici.GorevGuncelle). It
// answers the task, with the title the edit gives it when it gives one, and reports the
// mistake of the caller for a priority or a date it cannot use
func (iy *IsYonetici) GorevDuzenle(ctx context.Context, id, baslik, aciklama, oncelik, projeID, sonTarihStr string, baslikVar, aciklamaVar, oncelikVar, projeVar, sonTarihVar bool) (*Gorev, error) {
	// Önce görevin var olduğunu kontrol et
	gorev, err := iy.gorevGetir(ctx, id)
	if err != nil {
		return nil, err
	}

	// Sadece belirtilen alanları güncelle
	if projeVar && projeID != "" {
		if err := iy.digerWorkspaceProjesiHatasi(ctx, projeID); err != nil {
			return nil, err
		}
	}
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
		tarih, err := tarihOku(ctx, sonTarihStr)
		if err != nil {
			return nil, err
		}
		// An empty text clears the due date
		if tarih == nil {
			updateParams["due_date"] = nil
		} else {
			updateParams["due_date"] = *tarih
		}
	}

	if err := iy.veriYonetici.GorevGuncelle(ctx, gorev.ID, updateParams); err != nil {
		return nil, err
	}
	if baslik, verilmis := updateParams["title"].(string); verilmis {
		gorev.Title = baslik
	}
	return gorev, nil
}

func (iy *IsYonetici) GorevSil(ctx context.Context, id string) error {
	// Önce görevin var olduğunu kontrol et
	gorev, err := iy.gorevGetir(ctx, id)
	if err != nil {
		return err
	}

	// Alt görevleri kontrol et
	altGorevler, err := iy.veriYonetici.AltGorevleriGetir(ctx, gorev.ID)
	if err != nil {
		return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.subtasksCheckFailed", map[string]interface{}{"Error": err}))
	}

	if len(altGorevler) > 0 {
		return invalidInput(ctx, "error.taskHasSubtasksCannotDelete", map[string]interface{}{"Count": len(altGorevler)})
	}

	return iy.veriYonetici.GorevSil(ctx, gorev.ID)
}

func (iy *IsYonetici) ProjeListele(ctx context.Context) ([]*Proje, error) {
	projeler, err := iy.veriYonetici.ProjeleriGetir(ctx)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(projeler, func(proje *Proje) bool {
		return !iy.projectBelongsToWorkspace(proje)
	}), nil
}

func (iy *IsYonetici) ProjeGorevleri(ctx context.Context, projeID string) ([]*Gorev, error) {
	if projeID != "" {
		if err := iy.digerWorkspaceProjesiHatasi(ctx, projeID); err != nil {
			return nil, err
		}
	}
	gorevler, err := iy.veriYonetici.ProjeGorevleriGetir(ctx, projeID)
	if err != nil {
		return nil, err
	}
	gorevler = slices.DeleteFunc(gorevler, func(gorev *Gorev) bool {
		return !iy.belongsToWorkspace(gorev)
	})

	// The same three counts of links as in every other list of tasks
	bagimlilikSayilariniIsaretle(iy.veriYonetici, gorevler)

	return gorevler, nil
}

func (iy *IsYonetici) ProjeGorevSayisi(ctx context.Context, projeID string) (int, error) {
	gorevler, err := iy.ProjeGorevleri(ctx, projeID)
	if err != nil {
		return 0, err
	}
	return len(gorevler), nil
}

func (iy *IsYonetici) AktifProjeAyarla(ctx context.Context, projeID string) error {
	if err := iy.digerWorkspaceProjesiHatasi(ctx, projeID); err != nil {
		return err
	}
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
	proje, err := iy.veriYonetici.ProjeGetir(ctx, projeID)
	if err != nil {
		return nil, err
	}
	if !iy.projectBelongsToWorkspace(proje) {
		return nil, nil // The active project is the one of another workspace
	}
	return proje, nil
}

func (iy *IsYonetici) AktifProjeKaldir(ctx context.Context) error {
	// The active project stands in one row for every workspace in the centralized
	// mode: clearing it takes only the project of this workspace.
	if aktifID, err := iy.veriYonetici.AktifProjeGetir(ctx); err == nil && aktifID != "" {
		if proje, err := iy.veriYonetici.ProjeGetir(ctx, aktifID); err == nil && !iy.projectBelongsToWorkspace(proje) {
			return nil
		}
	}
	return iy.veriYonetici.AktifProjeKaldir(ctx)
}

func (iy *IsYonetici) OzetAl(ctx context.Context) (*Ozet, error) {
	gorevler, err := iy.veriYonetici.GorevleriGetir(ctx, "", "", "")
	if err != nil {
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.tasksFetchFailed", map[string]interface{}{"Error": err}))
	}
	gorevler = slices.DeleteFunc(gorevler, func(gorev *Gorev) bool {
		return !iy.belongsToWorkspace(gorev)
	})

	projeler, err := iy.ProjeListele(ctx)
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
	kaynakGorev, err := iy.gorevGetir(ctx, kaynakID)
	if err != nil {
		return nil, err
	}
	hedefGorev, err := iy.gorevGetir(ctx, hedefID)
	if err != nil {
		return nil, err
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
	if _, err := iy.gorevGetir(ctx, gorevID); err != nil {
		return false, nil, err
	}
	bekleyenler, err := tamamlanmamisBekleyenler(ctx, iy.veriYonetici, gorevID)
	if err != nil {
		return false, nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.dependencyFetchFailed", map[string]interface{}{"Error": err}))
	}

	tamamlanmamisBagimliliklar := basliklar(bekleyenler)
	return len(tamamlanmamisBagimliliklar) == 0, tamamlanmamisBagimliliklar, nil
}

// basliklar lists the titles of tasks, for the message which names the tasks a task
// waits for
func basliklar(gorevler []*Gorev) []string {
	var liste []string
	for _, gorev := range gorevler {
		liste = append(liste, gorev.Title)
	}
	return liste
}

// tamamlanmamisBekleyenler lists the tasks a task waits for which are not completed. An
// empty list means that nothing holds the task back from starting. durumGecisiniKontrolEt
// reads it for every start; the change of many tasks reads it when it is asked to check
// the links
func tamamlanmamisBekleyenler(ctx context.Context, vy VeriYoneticiInterface, taskID string) ([]*Gorev, error) {
	baglilar, err := vy.GorevBagimlilikGetir(ctx, taskID)
	if err != nil {
		return nil, err
	}

	var bekleyenler []*Gorev
	for _, bagli := range baglilar {
		if bagli.Status != constants.TaskStatusCompleted {
			bekleyenler = append(bekleyenler, bagli)
		}
	}
	return bekleyenler, nil
}

// templateBelongsToWorkspace says whether a workspace may use the template: its own
// templates, and the shared ones stored under the default workspace (the built-in
// templates). A manager without a workspace (local mode) uses every template of its
// database.
func (iy *IsYonetici) templateBelongsToWorkspace(sablon *GorevTemplate) bool {
	return iy.workspaceID == "" || sablon.WorkspaceID == "" ||
		sablon.WorkspaceID == "default" || sablon.WorkspaceID == iy.workspaceID
}

// TemplateListele kullanılabilir template'leri listeler
func (iy *IsYonetici) TemplateListele(ctx context.Context, kategori string) ([]*GorevTemplate, error) {
	templates, err := iy.veriYonetici.TemplateListele(ctx, kategori)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(templates, func(sablon *GorevTemplate) bool {
		return !iy.templateBelongsToWorkspace(sablon)
	}), nil
}

// TemplatedenGorevOlustur template kullanarak görev oluşturur
func (iy *IsYonetici) TemplatedenGorevOlustur(ctx context.Context, templateID string, degerler map[string]string) (*Gorev, error) {
	// A template of another workspace is not there for this manager. A template that
	// cannot be read keeps the error of the read below.
	if sablon, err := iy.veriYonetici.TemplateIDVeyaAliasIleGetir(ctx, templateID); err == nil && !iy.templateBelongsToWorkspace(sablon) {
		return nil, &NotFoundError{Message: i18n.TWithLang(i18n.FromContext(ctx), "error.templateNotFoundId", map[string]interface{}{"Id": templateID})}
	}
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
	parent, err := iy.gorevGetir(ctx, parentID)
	if err != nil {
		return nil, err
	}

	if oncelik == "" {
		oncelik = constants.PriorityMedium
	}
	if err := oncelikHatasi(ctx, oncelik); err != nil {
		return nil, err
	}

	sonTarih, err := tarihOku(ctx, sonTarihStr)
	if err != nil {
		return nil, err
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
	gorev, err := iy.gorevGetir(ctx, gorevID)
	if err != nil {
		return err
	}

	// Yeni parent varsa kontrol et
	if yeniParentID != "" {
		parent, err := iy.gorevGetir(ctx, yeniParentID)
		if err != nil {
			return err
		}

		// Alt görev ve üst görev aynı projede olmalı
		if gorev.ProjeID != parent.ProjeID {
			return invalidInput(ctx, "error.subtaskProjectMismatch", nil)
		}
		yeniParentID = parent.ID
	}

	// ParentIDGuncelle refuses a parent under which the task would close a circle
	return iy.veriYonetici.ParentIDGuncelle(ctx, gorev.ID, yeniParentID)
}

// GorevHiyerarsiGetir bir görevin tam hiyerarşi bilgilerini getirir. The task is named
// as every method names one, by a full or a short ID
func (iy *IsYonetici) GorevHiyerarsiGetir(ctx context.Context, gorevID string) (*GorevHiyerarsi, error) {
	gorev, err := iy.gorevGetir(ctx, gorevID)
	if err != nil {
		return nil, err
	}
	return iy.veriYonetici.GorevHiyerarsiGetir(ctx, gorev.ID)
}

// AltGorevleriGetir bir görevin doğrudan alt görevlerini getirir
func (iy *IsYonetici) AltGorevleriGetir(ctx context.Context, parentID string) ([]*Gorev, error) {
	if _, err := iy.gorevGetir(ctx, parentID); err != nil {
		return nil, err
	}
	altGorevler, err := iy.veriYonetici.AltGorevleriGetir(ctx, parentID)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(altGorevler, func(alt *Gorev) bool {
		return !iy.belongsToWorkspace(alt)
	}), nil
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
