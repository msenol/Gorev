package mcp

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/msenol/gorev/internal/ai"
	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/msenol/gorev/internal/i18n"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"slices"
)

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

type Handlers struct {
	isYonetici        *gorev.IsYonetici
	aiContextYonetici *gorev.AIContextYonetici
	aiService         *ai.AIService
	fileWatcher       *gorev.FileWatcher
	toolHelpers       *ToolHelpers
	// ideTools is what the IDE tools work with; nil means the IDEs of this machine
	ideTools ideTools
	debug    bool
}

// initializeHandlerComponents initializes common handler components
func initializeHandlerComponents(isYonetici *gorev.IsYonetici, debug bool) (*gorev.AIContextYonetici, *gorev.FileWatcher, *ToolHelpers) {
	var aiContextYonetici *gorev.AIContextYonetici
	var fileWatcher *gorev.FileWatcher

	// Create AI context manager using the same data manager if isYonetici is not nil
	if isYonetici != nil {
		aiContextYonetici = gorev.YeniAIContextYonetici(isYonetici.VeriYonetici())

		// Initialize file watcher with default configuration
		if fw, err := gorev.NewFileWatcher(isYonetici.VeriYonetici(), gorev.DefaultFileWatcherConfig()); err == nil {
			fileWatcher = fw
		} else {
			// Handle file watcher initialization error with proper logging
			if debug {
				slog.Debug("Failed to initialize file watcher", "error", err)
			} else {
				slog.Warn("File watcher initialization failed", "error", err)
			}
		}
	}

	// Initialize tool helpers with shared utilities
	toolHelpers := NewToolHelpers()

	return aiContextYonetici, fileWatcher, toolHelpers
}

func YeniHandlers(isYonetici *gorev.IsYonetici) *Handlers {
	aiContextYonetici, fileWatcher, toolHelpers := initializeHandlerComponents(isYonetici, false)

	return &Handlers{
		isYonetici:        isYonetici,
		aiContextYonetici: aiContextYonetici,
		aiService:         ai.NewAIService(slog.Default()),
		fileWatcher:       fileWatcher,
		toolHelpers:       toolHelpers,
		debug:             false,
	}
}

// YeniHandlersWithDebug creates handlers with debug support
func YeniHandlersWithDebug(isYonetici *gorev.IsYonetici, debug bool) *Handlers {
	aiContextYonetici, fileWatcher, toolHelpers := initializeHandlerComponents(isYonetici, debug)

	return &Handlers{
		isYonetici:        isYonetici,
		aiContextYonetici: aiContextYonetici,
		aiService:         ai.NewAIService(slog.Default()),
		fileWatcher:       fileWatcher,
		toolHelpers:       toolHelpers,
		debug:             debug,
	}
}

// Close cleans up resources used by handlers
func (h *Handlers) Close() error {
	if h.fileWatcher != nil {
		return h.fileWatcher.Close()
	}
	return nil
}

// extractLanguage returns the language of a call of a tool, read once at the start
// of the call: the whole answer is built in it, although the process changes its
// language meanwhile. The handler of a tool takes no context, so it is the language
// of the process, the one rule of i18n.FromContext.
func (h *Handlers) extractLanguage() string {
	return i18n.FromContext(context.Background())
}

// toolAction returns the value of the parameter that routes a unified tool, an
// action, a mode or an operation, in the language the handler took at the start of
// the call. The second value is the answer of the tool when the parameter is missing
// or names none of the valid ones.
func (h *Handlers) toolAction(lang string, params map[string]interface{}, param string, valid []string) (string, *mcp.CallToolResult) {
	value, _ := params[param].(string)
	if value == "" {
		return "", mcp.NewToolResultError(i18n.TValidation(lang, "param_required_with_values", param, map[string]interface{}{
			"Values": strings.Join(valid, ", "),
		}))
	}
	if !slices.Contains(valid, value) {
		return "", mcp.NewToolResultError(i18n.TInvalidValue(lang, param, value, valid))
	}
	return value, nil
}

// gorevResponseSizeEstimate bir görev için tahmini response boyutunu hesaplar
func (h *Handlers) gorevResponseSizeEstimate(gorev *gorev.Gorev) int {
	// Tahmini karakter sayıları
	size := constants.BaseResponseSize // Temel formatlar için
	size += len(gorev.Title) + len(gorev.Description)
	size += len(gorev.ID) + len(gorev.ProjeID)

	if gorev.DueDate != nil {
		size += constants.DateFormatSize // Tarih formatı için
	}

	for _, etiket := range gorev.Tags {
		size += len(etiket.Name) + constants.TagSizeConstant
	}

	// Bağımlılık bilgileri
	if gorev.DependencyCount > 0 || gorev.DependentOnThisCount > 0 {
		size += constants.DependencyInfoSize
	}

	return size
}

// gorevOzetYazdir bir görevi özet formatta yazar: başlığı, önceliği ve tek satırda
// ne taşıdığı. Tamamlanmış ya da iptal edilmiş bir görev üstü çizili olarak yalnız
// başlığı ve ID'si ile yazılır
func (h *Handlers) gorevOzetYazdir(lang string, g *gorev.Gorev) string {
	if g.Status == constants.TaskStatusCompleted || g.Status == constants.TaskStatusCancelled {
		return fmt.Sprintf("- ~~%s~~ | %s\n", g.Title, TaskIDFormat.FormatShortID(g.ID))
	}

	// Öncelik kısaltması
	oncelik := PriorityFormat.GetPriorityShort(g.Priority)

	metin := fmt.Sprintf("- **%s** (%s)", g.Title, oncelik)

	// Inline detaylar
	details := []string{}
	if g.Description != "" && len(g.Description) <= constants.MaxInlineDescriptionLength {
		details = append(details, g.Description)
	} else if g.Description != "" {
		details = append(details, g.Description[:constants.TruncatedDescriptionLength]+"...")
	}

	if g.DueDate != nil {
		details = append(details, g.DueDate.Format(constants.DateFormatShort))
	}

	if len(g.Tags) > 0 && len(g.Tags) <= 2 {
		etiketler := make([]string, len(g.Tags))
		for i, e := range g.Tags {
			etiketler[i] = e.Name
		}
		details = append(details, strings.Join(etiketler, ","))
	} else if len(g.Tags) > 2 {
		details = append(details, i18n.TWithLang(lang, "messages.tagCount", map[string]interface{}{"Count": len(g.Tags)}))
	}

	if g.UncompletedDependencyCount > 0 {
		details = append(details, fmt.Sprintf("🔒%d", g.UncompletedDependencyCount))
	}

	details = append(details, TaskIDFormat.FormatShortID(g.ID))

	if len(details) > 0 {
		metin += " - " + strings.Join(details, " | ")
	}
	metin += "\n"

	return metin
}

// gorevHiyerarsiYazdir bir görevi ve alt görevlerini hiyerarşik olarak yazdırır
func (h *Handlers) gorevHiyerarsiYazdir(ctx context.Context, lang string, gorev *gorev.Gorev, gorevMap map[string]*gorev.Gorev, seviye int, projeGoster bool) string {
	indent := strings.Repeat("  ", seviye)
	prefix := ""
	if seviye > 0 {
		prefix = "└─ "
	}

	durum := StatusFormat.GetStatusSymbol(gorev.Status)

	// Öncelik kısaltması
	oncelikKisa := PriorityFormat.GetPriorityShort(gorev.Priority)

	// Temel satır - öncelik parantez içinde kısaltılmış
	metin := fmt.Sprintf("%s%s[%s] %s (%s)\n", indent, prefix, durum, gorev.Title, oncelikKisa)

	// Sadece dolu alanları göster, boş satırlar ekleme
	details := []string{}

	if gorev.Description != "" {
		// Template sistemi için açıklama limiti büyük ölçüde artırıldı
		// Sadece gerçekten çok uzun açıklamaları kısalt
		aciklama := gorev.Description
		if len(aciklama) > constants.MaxDescriptionLength {
			// İlk karakterleri al ve ... ekle
			aciklama = aciklama[:constants.MaxDescriptionTruncateLength] + "..."
		}
		details = append(details, aciklama)
	}

	if projeGoster && gorev.ProjeID != "" {
		proje, _ := h.isYonetici.ProjeGetir(ctx, gorev.ProjeID)
		if proje != nil {
			details = append(details, i18n.TWithLang(lang, "messages.projectLabel", map[string]interface{}{"Name": proje.Name}))
		}
	}

	if gorev.DueDate != nil {
		details = append(details, i18n.TWithLang(lang, "messages.dateLabel", map[string]interface{}{"Date": gorev.DueDate.Format(constants.DateFormatShort)}))
	}

	if len(gorev.Tags) > 0 && len(gorev.Tags) <= constants.MaxTagsToDisplay {
		etiketIsimleri := make([]string, len(gorev.Tags))
		for i, etiket := range gorev.Tags {
			etiketIsimleri[i] = etiket.Name
		}
		details = append(details, i18n.TWithLang(lang, "messages.tagLabel", map[string]interface{}{"Tags": strings.Join(etiketIsimleri, ",")}))
	} else if len(gorev.Tags) > constants.MaxTagsToDisplay {
		details = append(details, i18n.TWithLang(lang, "messages.tagCountLabel", map[string]interface{}{"Count": len(gorev.Tags)}))
	}

	// Bağımlılık bilgileri - sadece varsa ve sıfırdan büyükse
	if gorev.UncompletedDependencyCount > 0 {
		details = append(details, i18n.TMarkdownLabel(lang, "bekleyen", gorev.UncompletedDependencyCount))
	}

	// ID'yi en sona ekle
	details = append(details, fmt.Sprintf("ID:%s", gorev.ID))

	// Detayları tek satırda göster
	if len(details) > 0 {
		metin += fmt.Sprintf("%s  %s\n", indent, strings.Join(details, " | "))
	}

	// Alt görevleri bul ve yazdır
	for _, g := range gorevMap {
		if g.ParentID == gorev.ID {
			metin += h.gorevHiyerarsiYazdir(ctx, lang, g, gorevMap, seviye+1, projeGoster)
		}
	}

	if seviye == 0 {
		metin += "\n"
	}

	return metin
}

// gorevHiyerarsiYazdirVeIsaretle görevleri yazdırırken hangi görevlerin gösterildiğini işaretler
func (h *Handlers) gorevHiyerarsiYazdirVeIsaretle(ctx context.Context, lang string, gorev *gorev.Gorev, gorevMap map[string]*gorev.Gorev, seviye int, projeGoster bool, shownGorevIDs map[string]bool) string {
	// Bu görevi gösterildi olarak işaretle
	shownGorevIDs[gorev.ID] = true

	// Normal hiyerarşik yazdırma işlemi
	metin := h.gorevHiyerarsiYazdirInternal(ctx, lang, gorev, gorevMap, seviye, projeGoster, shownGorevIDs)

	return metin
}

// gorevHiyerarsiYazdirInternal görev hiyerarşisini yazdırır ve gösterilenleri işaretler
func (h *Handlers) gorevHiyerarsiYazdirInternal(ctx context.Context, lang string, gorev *gorev.Gorev, gorevMap map[string]*gorev.Gorev, seviye int, projeGoster bool, shownGorevIDs map[string]bool) string {
	indent := strings.Repeat("  ", seviye)
	prefix := ""
	if seviye > 0 {
		prefix = "└─ "
	}

	durum := StatusFormat.GetStatusSymbol(gorev.Status)

	// Öncelik kısaltması
	oncelikKisa := PriorityFormat.GetPriorityShort(gorev.Priority)

	// Temel satır - öncelik parantez içinde kısaltılmış
	metin := fmt.Sprintf("%s%s[%s] %s (%s)\n", indent, prefix, durum, gorev.Title, oncelikKisa)

	// Sadece dolu alanları göster, boş satırlar ekleme
	details := []string{}

	if gorev.Description != "" {
		// Template sistemi için açıklama limiti büyük ölçüde artırıldı
		// Sadece gerçekten çok uzun açıklamaları kısalt
		aciklama := gorev.Description
		if len(aciklama) > constants.MaxDescriptionLength {
			// İlk karakterleri al ve ... ekle
			aciklama = aciklama[:constants.MaxDescriptionTruncateLength] + "..."
		}
		details = append(details, aciklama)
	}

	if projeGoster && gorev.ProjeID != "" {
		proje, _ := h.isYonetici.ProjeGetir(ctx, gorev.ProjeID)
		if proje != nil {
			details = append(details, i18n.TWithLang(lang, "messages.projectLabel", map[string]interface{}{"Name": proje.Name}))
		}
	}

	if gorev.DueDate != nil {
		details = append(details, i18n.TWithLang(lang, "messages.dateLabel", map[string]interface{}{"Date": gorev.DueDate.Format(constants.DateFormatShort)}))
	}

	if len(gorev.Tags) > 0 && len(gorev.Tags) <= constants.MaxTagsToDisplay {
		etiketIsimleri := make([]string, len(gorev.Tags))
		for i, etiket := range gorev.Tags {
			etiketIsimleri[i] = etiket.Name
		}
		details = append(details, i18n.TMarkdownLabel(lang, "etiket", strings.Join(etiketIsimleri, ", ")))
	} else if len(gorev.Tags) > constants.MaxTagsToDisplay {
		details = append(details, i18n.TWithLang(lang, "messages.tagCountLabel", map[string]interface{}{"Count": len(gorev.Tags)}))
	}

	// Bağımlılık bilgileri - sadece varsa ve sıfırdan büyükse
	if gorev.UncompletedDependencyCount > 0 {
		details = append(details, i18n.TMarkdownLabel(lang, "bekleyen", gorev.UncompletedDependencyCount))
	}

	// ID'yi en sona ekle
	details = append(details, fmt.Sprintf("ID:%s", gorev.ID))

	// Detayları tek satırda göster
	if len(details) > 0 {
		metin += fmt.Sprintf("%s  %s\n", indent, strings.Join(details, " | "))
	}

	// Bağımlılık bilgilerini ekle (MarkdownParser için)
	bagimlilikBilgisi := h.gorevBagimlilikBilgisi(lang, gorev, indent+"  ")
	if bagimlilikBilgisi != "" {
		metin += bagimlilikBilgisi
	}

	// Alt görevleri bul ve yazdır - TÜM alt görevler gösterilir
	for _, g := range gorevMap {
		if g.ParentID == gorev.ID {
			shownGorevIDs[g.ID] = true
			metin += h.gorevHiyerarsiYazdirInternal(ctx, lang, g, gorevMap, seviye+1, projeGoster, shownGorevIDs)
		}
	}

	if seviye == 0 {
		metin += "\n"
	}

	return metin
}

// templateZorunluAlanlariListele template'in zorunlu alanlarını listeler
func (h *Handlers) templateZorunluAlanlariListele(lang string, template *gorev.GorevTemplate) string {
	var alanlar []string
	for _, alan := range template.Fields {
		if alan.Required {
			tip := alan.Type
			if alan.Type == "select" && len(alan.Options) > 0 {
				tip = i18n.TWithLang(lang, "messages.fieldSelect", map[string]interface{}{"Options": strings.Join(alan.Options, ", ")})
			}
			alanlar = append(alanlar, fmt.Sprintf("- %s (%s)", alan.Name, tip))
		}
	}
	return strings.Join(alanlar, "\n")
}

// templateOrnekDegerler template için örnek değerler oluşturur
func (h *Handlers) templateOrnekDegerler(lang string, template *gorev.GorevTemplate) string {
	var ornekler []string
	for _, alan := range template.Fields {
		if alan.Required {
			ornek := ""
			switch alan.Type {
			case "select":
				if len(alan.Options) > 0 {
					ornek = alan.Options[0]
				}
			case "date":
				ornek = time.Now().AddDate(0, 0, 7).Format(constants.DateFormatISO) // One week from now
			case "text":
				ornek = i18n.TWithLang(lang, "messages.exampleLabel", map[string]interface{}{"Field": alan.Name})
			}
			ornekler = append(ornekler, fmt.Sprintf("'%s': '%s'", alan.Name, ornek))
		}
	}
	return strings.Join(ornekler, ", ")
}

// GorevListele görevleri listeler
func (h *Handlers) GorevListele(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)

	// The schema offers a status, sort orders and quick filters of its own; the data
	// layer reads the sort and the filter under the names of the REST route, so each is
	// mapped, and a value the schema does not offer is refused
	status, result := h.toolHelpers.Validator.ValidateTaskStatus(params, false)
	if result != nil {
		return result, nil
	}
	sort, result := h.toolHelpers.Validator.ValidateEnum(params, constants.ParamSort, constants.TaskListSortOrders(), false)
	if result != nil {
		return result, nil
	}
	filter, result := h.toolHelpers.Validator.ValidateEnum(params, constants.ParamFilter, constants.TaskListFilters(), false)
	if result != nil {
		return result, nil
	}
	tag, _ := params[constants.ParamTag].(string)
	allProjects, _ := params[constants.ParamAllProjects].(bool)

	// Pagination parameters
	limit, offset := h.toolHelpers.Validator.ValidatePagination(params)

	// Create filters map
	filters := make(map[string]interface{})
	if status != "" {
		filters[constants.ParamStatus] = status
	}
	if sirala := constants.TaskListSortOrder(sort); sirala != "" {
		filters["sirala"] = sirala
	}
	if filtre := constants.TaskListFilter(filter); filtre != "" {
		filters["filtre"] = filtre
	}

	gorevler, err := h.isYonetici.GorevListele(ctx, filters)
	if err != nil {
		return mcp.NewToolResultError(i18n.TListFailed(lang, "task", err)), nil
	}

	// DEBUG: Log görev sayısı
	// fmt.Fprintf(os.Stderr, "[GorevListele] Fetched %d tasks total\n", len(gorevler))

	// Filter by tag
	if tag != "" {
		var filteredTasks []*gorev.Gorev
		for _, g := range gorevler {
			for _, e := range g.Tags {
				if e.Name == tag {
					filteredTasks = append(filteredTasks, g)
					break
				}
			}
		}
		gorevler = filteredTasks
	}

	// If active project exists and all_projects is false, show only active project's tasks
	var aktifProje *gorev.Proje
	if !allProjects {
		aktifProje, _ = h.isYonetici.AktifProjeGetir(ctx)
		if aktifProje != nil {
			// Görevleri filtrele
			var filtreliGorevler []*gorev.Gorev
			for _, g := range gorevler {
				if g.ProjeID == aktifProje.ID {
					filtreliGorevler = append(filtreliGorevler, g)
				}
			}
			gorevler = filtreliGorevler
		}
	}

	// A subtask which is left needs its parent in the tree
	gorevler, err = h.isYonetici.GorevleriAtalariylaTamamla(ctx, gorevler)
	if err != nil {
		return mcp.NewToolResultError(i18n.TListFailed(lang, "task", err)), nil
	}

	// Toplam görev sayısı
	toplamGorevSayisi := len(gorevler)

	if toplamGorevSayisi == 0 {
		mesaj := i18n.TWithLang(lang, "messages.noTasks")
		if aktifProje != nil {
			// Debug logging for OpenCode.ai issue
			if h.debug {
				slog.Debug("GorevListele: Empty project case",
					"project_id", aktifProje.ID,
					"project_name", aktifProje.Name,
					"project_id_type", fmt.Sprintf("%T", aktifProje.ID))
			}
			mesaj = i18n.TWithLang(lang, "messages.noTasksInProject", map[string]interface{}{"Project": aktifProje.Name})
		}
		return mcp.NewToolResultText(mesaj), nil
	}

	// Görevleri hiyerarşik olarak organize et
	gorevMap := make(map[string]*gorev.Gorev)
	kokGorevler := []*gorev.Gorev{}

	for _, g := range gorevler {
		gorevMap[g.ID] = g
		if g.ParentID == "" {
			kokGorevler = append(kokGorevler, g)
		}
	}

	metin := ""

	// Kompakt başlık ve pagination bilgisi
	// FIX: Tüm görev sayısını göster (root + subtasks)
	toplamRootGorevSayisi := len(kokGorevler)
	if toplamRootGorevSayisi > limit || offset > 0 {
		// Check if offset is beyond available data
		if offset >= toplamRootGorevSayisi {
			// No data available at this offset - return empty result
			return mcp.NewToolResultText(i18n.TWithLang(lang, "messages.noMoreTasks")), nil
		}

		// FIX: Pagination end calculation düzeltildi - root görev sayısına göre hesaplama
		actualEnd := offset + limit
		if actualEnd > toplamRootGorevSayisi {
			actualEnd = toplamRootGorevSayisi
		}
		metin = i18n.TWithLang(lang, "messages.taskCount", map[string]interface{}{
			"Start": offset + 1,
			"End":   actualEnd,
			"Total": toplamRootGorevSayisi,
		}) + "\n"
	} else {
		metin = i18n.TWithLang(lang, "messages.taskListCount", map[string]interface{}{"Count": toplamRootGorevSayisi}) + "\n"
	}

	if aktifProje != nil && !allProjects {
		metin += i18n.TWithLang(lang, "messages.projectHeader", map[string]interface{}{"Name": aktifProje.Name}) + "\n"
	}
	metin += "\n"

	// Pagination uygula - SADECE ROOT görevlere
	// Subtask'lar parent'larıyla birlikte gösterilecek
	var paginatedKokGorevler []*gorev.Gorev
	if offset < len(kokGorevler) {
		end := offset + limit
		if end > len(kokGorevler) {
			end = len(kokGorevler)
		}
		paginatedKokGorevler = kokGorevler[offset:end]
	} else {
		paginatedKokGorevler = []*gorev.Gorev{}
	}

	// Response boyutunu tahmin et ve gerekirse daha az görev göster
	estimatedSize := 0
	maxResponseSize := constants.MaxResponseSize // ~20K karakter güvenli limit

	gorevlerToShow := []*gorev.Gorev{}
	for _, kokGorev := range paginatedKokGorevler {
		gorevSize := h.gorevResponseSizeEstimate(kokGorev)
		// Alt görevler için ek boyut tahmin et
		for _, g := range gorevMap {
			if g.ParentID == kokGorev.ID {
				gorevSize += h.gorevResponseSizeEstimate(g)
			}
		}

		if estimatedSize+gorevSize > maxResponseSize && len(gorevlerToShow) > 0 {
			// Boyut aşılacak, daha fazla görev ekleme
			remainingCount := len(paginatedKokGorevler) - len(gorevlerToShow)
			metin += "\n" + i18n.TWithLang(lang, "messages.sizeWarning", map[string]interface{}{"Count": remainingCount}) + "\n"
			break
		}
		estimatedSize += gorevSize
		gorevlerToShow = append(gorevlerToShow, kokGorev)
	}

	// Hangi görevlerin gösterildiğini takip et
	shownGorevIDs := make(map[string]bool)

	// Kök görevlerden başlayarak hiyerarşiyi oluştur
	// NOT: gorevMap tüm görevleri içerir, böylece paginated bir görevin TÜM alt görevleri gösterilir
	for _, kokGorev := range gorevlerToShow {
		metin += h.gorevHiyerarsiYazdirVeIsaretle(ctx, lang, kokGorev, gorevMap, 0, allProjects || aktifProje == nil, shownGorevIDs)
	}

	// REMOVED: Orphan checking logic
	// Artık sadece root görevleri paginate ediyoruz
	// Alt görevler her zaman parent'larıyla birlikte gösterilecek

	return mcp.NewToolResultText(metin), nil
}

// AktifProjeAyarla bir projeyi aktif proje olarak ayarlar
func (h *Handlers) AktifProjeAyarla(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)

	// Support both English and Turkish parameter names for backward compatibility
	projeID, result := h.toolHelpers.Validator.ValidateRequiredString(params, "project_id")
	if result != nil {
		// Fallback to Turkish parameter name
		projeID, result = h.toolHelpers.Validator.ValidateRequiredString(params, "proje_id")
		if result != nil {
			return result, nil
		}
	}

	if err := h.isYonetici.AktifProjeAyarla(ctx, projeID); err != nil {
		return mcp.NewToolResultError(i18n.TSetFailed(lang, "active_project", err)), nil
	}

	proje, _ := h.isYonetici.ProjeGetir(ctx, projeID)
	if proje != nil {
		return mcp.NewToolResultText(
			i18n.TWithLang(lang, "success.activeProjectSet", map[string]interface{}{"Project": proje.Name}),
		), nil
	}
	return mcp.NewToolResultText(
		i18n.TWithLang(lang, "success.activeProjectSet", map[string]interface{}{"Project": projeID}),
	), nil
}

// AktifProjeGoster mevcut aktif projeyi gösterir
func (h *Handlers) AktifProjeGoster(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)

	proje, err := h.isYonetici.AktifProjeGetir(ctx)
	if err != nil {
		return mcp.NewToolResultError(i18n.TWithLang(lang, "error.activeProjectRetrieve", map[string]interface{}{"Error": err.Error()})), nil
	}

	if proje == nil {
		return mcp.NewToolResultText(i18n.TWithLang(lang, "messages.noActiveProject")), nil
	}

	// Görev sayısını al
	gorevSayisi, _ := h.isYonetici.ProjeGorevSayisi(ctx, proje.ID)

	metin := i18n.TWithLang(lang, "headers.activeProject") + "\n\n"
	metin += i18n.TListItem(lang, "proje", proje.Name) + "\n"
	metin += i18n.TListItem(lang, "id_field", proje.ID) + "\n"
	metin += i18n.TListItem(lang, "aciklama", proje.Definition) + "\n"
	metin += i18n.TListItem(lang, "gorev_sayisi", fmt.Sprintf("%d", gorevSayisi))

	return mcp.NewToolResultText(metin), nil
}

// AktifProjeKaldir aktif proje ayarını kaldırır
func (h *Handlers) AktifProjeKaldir(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)

	if err := h.isYonetici.AktifProjeKaldir(ctx); err != nil {
		return mcp.NewToolResultError(i18n.TRemoveFailed(lang, "active_project", err)), nil
	}

	return mcp.NewToolResultText(i18n.TRemoved(lang, "active_project")), nil
}

// GorevGuncelle görev durumunu günceller
func (h *Handlers) GorevGuncelle(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)

	id, result := h.toolHelpers.Validator.ValidateTaskID(params)
	if result != nil {
		return result, nil
	}

	// A status that is given has to be one of the values of the schema, an empty text
	// included, and the call gives at least one of the two
	status, result := h.toolHelpers.Validator.ValidateEnumWhenGiven(params, constants.ParamStatus, constants.GetValidTaskStatuses())
	if result != nil {
		return result, nil
	}
	priority, result := h.toolHelpers.Validator.ValidateTaskPriority(params, false)
	if result != nil {
		return result, nil
	}
	if status == "" && priority == "" {
		return mcp.NewToolResultError(i18n.TWithLang(lang, "common.validation.one_of_required",
			map[string]interface{}{"Params": "status, priority"})), nil
	}

	// The task is named as every tool names one, by a full or a short ID. It is read
	// once, for its full ID and for the rules of a change of status
	task, err := h.isYonetici.GorevGetir(ctx, id)
	if err != nil {
		return islemHatasi(lang, "fetch", "task", err), nil
	}

	// The status and the priority in one update, through the rules of a change of status
	degisiklik := map[string]interface{}{}
	if status != "" {
		degisiklik["status"] = status
	}
	if priority != "" {
		degisiklik["priority"] = priority
	}
	if err := h.isYonetici.GorevGuncelle(ctx, task, degisiklik); err != nil {
		return islemHatasi(lang, "update", "task", err), nil
	}

	eylem := constants.InteractionUpdated
	if status == constants.TaskStatusCompleted {
		eylem = constants.InteractionCompleted
	}
	h.etkilesimKaydet(ctx, task.ID, eylem)

	// Build success message
	var updates []string
	if status != "" {
		updates = append(updates, i18n.TLabel(lang, "durum")+": "+status)
	}
	if priority != "" {
		updates = append(updates, i18n.TLabel(lang, "oncelik")+": "+priority)
	}

	return mcp.NewToolResultText(
		i18n.TWithLang(lang, "success.taskUpdatedWithChanges", map[string]interface{}{
			"ID":      task.ID,
			"Changes": strings.Join(updates, ", "),
		}),
	), nil
}

// ProjeOlustur yeni bir proje oluşturur
func (h *Handlers) ProjeOlustur(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)

	// Support both English and Turkish parameter names for backward compatibility
	name, result := h.toolHelpers.Validator.ValidateRequiredString(params, constants.ParamName)
	if result != nil {
		// Fallback to Turkish parameter name
		name, result = h.toolHelpers.Validator.ValidateRequiredString(params, "isim")
		if result != nil {
			return result, nil
		}
	}

	// Support both English and Turkish parameter names
	definition := h.toolHelpers.Validator.ValidateOptionalString(params, constants.ParamDefinition)
	if definition == "" {
		definition = h.toolHelpers.Validator.ValidateOptionalString(params, "tanim")
	}

	proje, err := h.isYonetici.ProjeOlustur(ctx, name, definition)
	if err != nil {
		return mcp.NewToolResultError(i18n.TCreateFailed(lang, "project", err)), nil
	}

	return mcp.NewToolResultText(i18n.TCreated(lang, "project", proje.Name, proje.ID)), nil
}

// GorevDetay tek bir görevin detaylı bilgisini markdown formatında döner
func (h *Handlers) GorevDetay(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)

	id, result := h.toolHelpers.Validator.ValidateTaskID(params)
	if result != nil {
		return result, nil
	}

	gorev, err := h.isYonetici.GorevGetir(ctx, id)
	if err != nil {
		return islemHatasi(lang, "fetch", "task", err), nil
	}

	// The links of the task, with the tasks at their ends, give the counts of its
	// general information and the lists at the end (the VS Code extension reads them).
	// From here on the task goes by its full ID, whichever way the caller named it
	baglantilar, baglantiHatasi := h.isYonetici.VeriYonetici().BaglantilariGorevlerleGetir(ctx, gorev.ID)
	tamamlanmamislar := baglantilariSay(gorev, baglantilar)

	// The view is recorded for the AI context, and starts a task which is pending
	h.recordTaskView(ctx, gorev.ID)

	// Markdown formatında detaylı görev bilgisi
	metin := fmt.Sprintf("# %s\n\n", gorev.Title)
	metin += i18n.TWithLang(lang, "headers.generalInfo") + "\n"
	metin += i18n.TListItem(lang, "id_field", gorev.ID) + "\n"
	metin += i18n.TListItem(lang, "durum", gorev.Status) + "\n"
	metin += i18n.TListItem(lang, "oncelik", gorev.Priority) + "\n"
	metin += i18n.TListItem(lang, "olusturulma_tarihi", gorev.CreatedAt.Format(constants.DateTimeFormatFull)) + "\n"
	metin += i18n.TListItem(lang, "guncelleme_tarihi", gorev.UpdatedAt.Format(constants.DateTimeFormatFull))

	if gorev.ProjeID != "" {
		proje, err := h.isYonetici.ProjeGetir(ctx, gorev.ProjeID)
		if err == nil {
			metin += "\n" + i18n.TListItem(lang, "proje", proje.Name)
		}
	}
	if gorev.ParentID != "" {
		parent, err := h.isYonetici.GorevGetir(ctx, gorev.ParentID)
		if err == nil {
			metin += "\n" + i18n.TListItem(lang, "ust_gorev", parent.Title)
		}
	}
	if gorev.DueDate != nil {
		metin += "\n" + i18n.TListItem(lang, "son_tarih", gorev.DueDate.Format(constants.DateFormatISO))
	}
	if len(gorev.Tags) > 0 {
		var etiketIsimleri []string
		for _, e := range gorev.Tags {
			etiketIsimleri = append(etiketIsimleri, e.Name)
		}
		metin += "\n" + i18n.TListItem(lang, "etiketler", strings.Join(etiketIsimleri, ", "))
	}

	// Bağımlılık sayı bilgilerini ekle (MarkdownParser için gerekli)
	bagimlilikBilgisi := h.gorevBagimlilikBilgisi(lang, gorev, "")
	if bagimlilikBilgisi != "" {
		metin += "\n" + bagimlilikBilgisi
	}

	metin += "\n\n" + i18n.TWithLang(lang, "headers.taskDescription") + "\n"
	if gorev.Description != "" {
		// Açıklama zaten markdown formatında olabilir, direkt ekle
		metin += gorev.Description
	} else {
		metin += i18n.TWithLang(lang, "messages.noDescription")
	}

	// Bağımlılıkları ekle - Her zaman göster
	metin += "\n\n" + i18n.TWithLang(lang, "headers.dependencies") + "\n"

	if baglantiHatasi != nil {
		metin += i18n.TWithLang(lang, "messages.dependenciesNotAvailable") + "\n"
	} else if len(baglantilar) == 0 {
		metin += i18n.TWithLang(lang, "messages.noDependencies") + "\n"
	} else {
		// A link has the task that is done first as its source and the task that waits
		// for it as its target. A link of a relation type only names a task that has to
		// do with this one. A task that is gone is not listed
		var oncekiler, sonrakiler, iliskililer []string

		for _, b := range baglantilar {
			diger := b.DigerTarafi(gorev.ID)
			if diger == nil {
				continue
			}
			ad := fmt.Sprintf("%s (`%s`)", diger.Title, diger.Status)
			switch {
			case !b.BekletirMi():
				iliskililer = append(iliskililer, "- "+ad)
			case b.TargetID == gorev.ID:
				// A task waited for is shown with a mark that says whether it is
				// completed, in place of the bullet of the line
				durum := constants.EmojiStatusCompleted
				if diger.Status != constants.TaskStatusCompleted {
					durum = constants.EmojiStatusPending
				}
				oncekiler = append(oncekiler, durum+" "+ad)
			default:
				sonrakiler = append(sonrakiler, "- "+ad)
			}
		}

		if len(oncekiler) > 0 {
			metin += "\n" + i18n.TWithLang(lang, "headers.waitingTasks") + "\n"
			for _, onceki := range oncekiler {
				metin += fmt.Sprintf("- %s\n", onceki)
			}
		} else {
			metin += "\n" + i18n.TWithLang(lang, "headers.waitingTasks") + "\n" + i18n.TWithLang(lang, "messages.notDependentOnAny") + "\n"
		}

		if len(sonrakiler) > 0 {
			metin += "\n" + i18n.TWithLang(lang, "headers.dependentTasks") + "\n"
			for _, sonraki := range sonrakiler {
				metin += sonraki + "\n"
			}
		} else {
			metin += "\n" + i18n.TWithLang(lang, "headers.dependentTasks") + "\n" + i18n.TWithLang(lang, "messages.noDependentTasks") + "\n"
		}

		if len(iliskililer) > 0 {
			metin += "\n" + i18n.TWithLang(lang, "headers.relatedTasks") + "\n"
			for _, ilgili := range iliskililer {
				metin += ilgili + "\n"
			}
		}

		// A pending task that waits for a task that is not completed says so
		if len(tamamlanmamislar) > 0 && gorev.Status == constants.TaskStatusPending {
			metin += "\n" + i18n.TWithLang(lang, "messages.dependencyWarning", map[string]interface{}{
				"Dependencies": tamamlanmamislar,
			}) + "\n"
		}
	}

	metin += "\n\n---\n"
	metin += "\n*" + i18n.TWithLang(lang, "messages.lastUpdate", map[string]interface{}{
		"Date": gorev.UpdatedAt.Format(constants.DateFormatDisplay),
	}) + "*"

	return mcp.NewToolResultText(metin), nil
}

// GorevDuzenle görevi düzenler
func (h *Handlers) GorevDuzenle(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)

	id, result := h.toolHelpers.Validator.ValidateTaskID(params)
	if result != nil {
		return result, nil
	}

	// The priority has to be one the schema offers, as with gorev_guncelle
	oncelik, result := h.toolHelpers.Validator.ValidateTaskPriority(params, false)
	if result != nil {
		return result, nil
	}
	oncelikVar := oncelik != ""

	// En az bir düzenleme alanı olmalı
	baslik, baslikVar := params[constants.ParamTitle].(string)
	aciklama, aciklamaVar := params[constants.ParamDescription].(string)
	projeID, projeVar := params["project_id"].(string)
	sonTarih, sonTarihVar := params["due_date"].(string)

	if !baslikVar && !aciklamaVar && !oncelikVar && !projeVar && !sonTarihVar {
		return mcp.NewToolResultError(i18n.TWithLang(lang, "common.validation.at_least_one_field",
			map[string]interface{}{
				"Fields": "title, description, priority, project_id, due_date",
			})), nil
	}

	gorev, err := h.isYonetici.GorevDuzenle(ctx, id, baslik, aciklama, oncelik, projeID, sonTarih, baslikVar, aciklamaVar, oncelikVar, projeVar, sonTarihVar)
	if err != nil {
		return islemHatasi(lang, "edit", "task", err), nil
	}
	h.etkilesimKaydet(ctx, gorev.ID, constants.InteractionUpdated)

	return mcp.NewToolResultText(i18n.TEdited(lang, "task", gorev.Title)), nil
}

// GorevSil görevi siler
func (h *Handlers) GorevSil(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)

	id, result := h.toolHelpers.Validator.ValidateTaskID(params)
	if result != nil {
		return result, nil
	}

	// Confirmation check
	confirm := h.toolHelpers.Validator.ValidateBool(params, constants.ParamConfirm)
	if !confirm {
		return mcp.NewToolResultError(i18n.TWithLang(lang, "error.confirmationRequired")), nil
	}

	// The task is named as every tool names one, by a full or a short ID, and goes by
	// its full ID from here on
	gorev, err := h.isYonetici.GorevGetir(ctx, id)
	if err != nil {
		return islemHatasi(lang, "fetch", "task", err), nil
	}

	gorevBaslik := gorev.Title

	err = h.isYonetici.GorevSil(ctx, gorev.ID)
	if err != nil {
		return mcp.NewToolResultError(i18n.TDeleteFailed(lang, "task", err)), nil
	}

	return mcp.NewToolResultText(i18n.TDeleted(lang, "task", gorevBaslik, gorev.ID)), nil
}

// GorevBulkTransition changes status for multiple tasks
func (h *Handlers) GorevBulkTransition(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)

	// Validate task IDs
	taskIDsRaw, ok := params["task_ids"]
	if !ok {
		return mcp.NewToolResultError(i18n.TRequiredParam(lang, "task_ids")), nil
	}

	taskIDsInterface, ok := taskIDsRaw.([]interface{})
	if !ok {
		return mcp.NewToolResultError(i18n.TRequiredArray(lang, "task_ids")), nil
	}

	taskIDs := make([]string, len(taskIDsInterface))
	for i, idInterface := range taskIDsInterface {
		if id, ok := idInterface.(string); ok && id != "" {
			taskIDs[i] = id
		} else {
			return mcp.NewToolResultError(i18n.TWithLang(lang, "error.invalidTaskIdIndex",
				map[string]interface{}{"Index": i})), nil
		}
	}

	// Validate new status
	newStatus, result := h.toolHelpers.Validator.ValidateTaskStatus(params, true)
	if result != nil {
		return result, nil
	}

	// Optional parameters
	force := h.toolHelpers.Validator.ValidateBool(params, "force")
	checkDependencies := h.toolHelpers.Validator.ValidateBool(params, "check_dependencies")
	dryRun := h.toolHelpers.Validator.ValidateBool(params, "dry_run")

	// Create batch processor
	batchProcessor := gorev.NewBatchProcessor(h.isYonetici.VeriYonetici())
	if h.aiContextYonetici != nil {
		batchProcessor.SetAIContextManager(h.aiContextYonetici)
	}

	// Execute bulk transition
	request := gorev.BulkStatusTransitionRequest{
		TaskIDs:           taskIDs,
		NewStatus:         newStatus,
		Force:             force,
		CheckDependencies: checkDependencies,
		DryRun:            dryRun,
	}

	result_batch, err := batchProcessor.BulkStatusTransition(ctx, request)
	if err != nil {
		return mcp.NewToolResultError(i18n.TProcessFailed(lang, "bulk_status_transition", err)), nil
	}

	// Format response
	var response strings.Builder

	if dryRun {
		response.WriteString(i18n.TWithLang(lang, "messages.dryRunResult") + "\n\n")
	} else {
		response.WriteString(i18n.TWithLang(lang, "messages.bulkStatusComplete") + "\n\n")
	}

	response.WriteString(i18n.TMarkdownLabel(lang, "hedef_durum", newStatus) + "\n")
	response.WriteString(i18n.TWithLang(lang, "messages.processedTasks", map[string]interface{}{"Count": result_batch.TotalProcessed}) + "\n")
	response.WriteString(i18n.TWithLang(lang, "messages.successfulTasks", map[string]interface{}{"Count": len(result_batch.Successful)}) + "\n")
	response.WriteString(i18n.TWithLang(lang, "messages.failedTasks", map[string]interface{}{"Count": len(result_batch.Failed)}) + "\n")
	response.WriteString(i18n.TWithLang(lang, "messages.warningTasks", map[string]interface{}{"Count": len(result_batch.Warnings)}) + "\n")
	response.WriteString(i18n.TDuration(lang, "sure", result_batch.ExecutionTime) + "\n\n")

	if len(result_batch.Successful) > 0 {
		response.WriteString(i18n.TWithLang(lang, "messages.successfulTasksHeader") + "\n")
		for _, taskID := range result_batch.Successful {
			fmt.Fprintf(&response, "- %s\n", TaskIDFormat.FormatShortID(taskID))
		}
		response.WriteString("\n")
	}

	if len(result_batch.Failed) > 0 {
		response.WriteString(i18n.TWithLang(lang, "messages.failedTasksHeader") + "\n")
		for _, failure := range result_batch.Failed {
			fmt.Fprintf(&response, "- %s: %s\n", TaskIDFormat.FormatShortID(failure.TaskID), failure.Error)
		}
		response.WriteString("\n")
	}

	if len(result_batch.Warnings) > 0 {
		response.WriteString(i18n.TWithLang(lang, "messages.warningsHeader") + "\n")
	}

	return mcp.NewToolResultText(response.String()), nil
}

// GorevBulkTag adds, removes, or replaces tags for multiple tasks
func (h *Handlers) GorevBulkTag(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)
	// Validate task IDs
	taskIDsRaw, ok := params["task_ids"]
	if !ok {
		return mcp.NewToolResultError(i18n.TRequiredParam(lang, "task_ids")), nil
	}

	taskIDsInterface, ok := taskIDsRaw.([]interface{})
	if !ok {
		return mcp.NewToolResultError(i18n.TRequiredArray(lang, "task_ids")), nil
	}

	taskIDs := make([]string, len(taskIDsInterface))
	for i, idInterface := range taskIDsInterface {
		if id, ok := idInterface.(string); ok && id != "" {
			taskIDs[i] = id
		} else {
			return mcp.NewToolResultError(i18n.TWithLang(lang, "error.invalidTaskIdIndex",
				map[string]interface{}{"Index": i})), nil
		}
	}

	// Validate tags
	tagsRaw, ok := params["tags"]
	if !ok {
		return mcp.NewToolResultError(i18n.TRequiredParam(lang, "tags")), nil
	}

	tagsInterface, ok := tagsRaw.([]interface{})
	if !ok {
		return mcp.NewToolResultError(i18n.TRequiredArray(lang, "tags")), nil
	}

	tags := make([]string, len(tagsInterface))
	for i, tagInterface := range tagsInterface {
		if tag, ok := tagInterface.(string); ok && tag != "" {
			tags[i] = strings.TrimSpace(tag)
		} else {
			return mcp.NewToolResultError(i18n.TWithLang(lang, "error.invalidTagIndex",
				map[string]interface{}{"Index": i})), nil
		}
	}

	// Validate operation
	operation, result := h.toolHelpers.Validator.ValidateEnum(params, "operation", []string{"add", "remove", "replace"}, true)
	if result != nil {
		return result, nil
	}

	// Optional parameters
	dryRun := h.toolHelpers.Validator.ValidateBool(params, "dry_run")

	// Create batch processor
	batchProcessor := gorev.NewBatchProcessor(h.isYonetici.VeriYonetici())
	if h.aiContextYonetici != nil {
		batchProcessor.SetAIContextManager(h.aiContextYonetici)
	}

	// Execute bulk tag operation
	request := gorev.BulkTagOperationRequest{
		TaskIDs:   taskIDs,
		Tags:      tags,
		Operation: operation,
		DryRun:    dryRun,
	}

	result_batch, err := batchProcessor.BulkTagOperation(ctx, request)
	if err != nil {
		return mcp.NewToolResultError(i18n.TProcessFailed(lang, "bulk_tag_operation", err)), nil
	}

	// Format response
	var response strings.Builder

	if dryRun {
		response.WriteString(i18n.TWithLang(lang, "messages.dryRunResult") + "\n\n")
	} else {
		response.WriteString(i18n.TWithLang(lang, "messages.bulkTagComplete") + "\n\n")
	}

	response.WriteString(i18n.TMarkdownLabel(lang, "islem", operation) + "\n")
	response.WriteString(i18n.TMarkdownLabel(lang, "etiketler", strings.Join(tags, ", ")) + "\n")
	response.WriteString(i18n.TWithLang(lang, "messages.processedTasks", map[string]interface{}{"Count": result_batch.TotalProcessed}) + "\n")
	response.WriteString(i18n.TWithLang(lang, "messages.successfulTasks", map[string]interface{}{"Count": len(result_batch.Successful)}) + "\n")
	response.WriteString(i18n.TWithLang(lang, "messages.failedTasks", map[string]interface{}{"Count": len(result_batch.Failed)}) + "\n")
	response.WriteString(i18n.TWithLang(lang, "messages.warningTasks", map[string]interface{}{"Count": len(result_batch.Warnings)}) + "\n")
	response.WriteString(i18n.TDuration(lang, "sure", result_batch.ExecutionTime) + "\n\n")

	if len(result_batch.Successful) > 0 {
		response.WriteString(i18n.TWithLang(lang, "messages.successfulTasksHeader") + "\n")
		for _, taskID := range result_batch.Successful {
			fmt.Fprintf(&response, "- %s\n", TaskIDFormat.FormatShortID(taskID))
		}
		response.WriteString("\n")
	}

	if len(result_batch.Failed) > 0 {
		response.WriteString(i18n.TWithLang(lang, "messages.failedTasksHeader") + "\n")
		for _, failure := range result_batch.Failed {
			fmt.Fprintf(&response, "- %s: %s\n", TaskIDFormat.FormatShortID(failure.TaskID), failure.Error)
		}
		response.WriteString("\n")
	}

	if len(result_batch.Warnings) > 0 {
		response.WriteString(i18n.TWithLang(lang, "messages.warningsHeader") + "\n")
		for _, warning := range result_batch.Warnings {
			fmt.Fprintf(&response, "- %s: %s\n", TaskIDFormat.FormatShortID(warning.TaskID), warning.Message)
		}
	}

	return mcp.NewToolResultText(response.String()), nil
}

// GorevSuggestions provides intelligent suggestions for task management
func (h *Handlers) GorevSuggestions(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)
	// Get session ID from AI context if available
	sessionID := ""
	activeTaskID := ""

	if h.aiContextYonetici != nil {
		if activeTask, err := h.aiContextYonetici.GetActiveTask(ctx); err == nil && activeTask != nil {
			activeTaskID = activeTask.ID
		}
	}

	// Get optional parameters
	limit := h.toolHelpers.Validator.ValidateNumber(params, "limit", constants.DefaultSuggestionLimit)

	// Get suggestion types filter
	var types []string
	if typesRaw, ok := params["types"].([]interface{}); ok {
		for _, typeInterface := range typesRaw {
			if typeStr, ok := typeInterface.(string); ok {
				types = append(types, typeStr)
			}
		}
	}

	// Create suggestion engine
	suggestionEngine := gorev.NewSuggestionEngine(h.isYonetici.VeriYonetici())
	if h.aiContextYonetici != nil {
		suggestionEngine.SetAIContextManager(h.aiContextYonetici)
	}

	// Generate suggestions
	request := gorev.SuggestionRequest{
		SessionID:    sessionID,
		ActiveTaskID: activeTaskID,
		Limit:        limit,
		Types:        types,
	}

	response, err := suggestionEngine.GetSuggestions(ctx, request)
	if err != nil {
		return mcp.NewToolResultError(i18n.TProcessFailed(lang, "suggestion", err)), nil
	}

	// Format response
	var output strings.Builder

	output.WriteString(i18n.TWithLang(lang, "messages.smartSuggestions") + "\n\n")
	output.WriteString(i18n.TWithLang(lang, "messages.totalSuggestions", map[string]interface{}{"Count": response.TotalCount}) + "\n")
	output.WriteString(i18n.TWithLang(lang, "messages.performanceExecutionTime", map[string]interface{}{"Duration": response.ExecutionTime}) + "\n\n")

	if len(response.Suggestions) == 0 {
		output.WriteString(i18n.TWithLang(lang, "messages.noSuggestionsNow") + "\n")
		return mcp.NewToolResultText(output.String()), nil
	}

	// Group suggestions by type
	suggestionGroups := make(map[string][]gorev.Suggestion)
	for _, suggestion := range response.Suggestions {
		suggestionGroups[suggestion.Type] = append(suggestionGroups[suggestion.Type], suggestion)
	}

	// Display suggestions by type
	typeNames := map[string]string{
		"next_action":   i18n.TWithLang(lang, "messages.suggestionTypeNextAction"),
		"similar_task":  i18n.TWithLang(lang, "messages.suggestionTypeSimilarTask"),
		"template":      i18n.TWithLang(lang, "messages.suggestionTypeTemplate"),
		"deadline_risk": i18n.TWithLang(lang, "messages.suggestionTypeDeadlineRisk"),
	}

	typeOrder := []string{"deadline_risk", "next_action", "similar_task", "template"}

	for _, suggestionType := range typeOrder {
		suggestions, exists := suggestionGroups[suggestionType]
		if !exists || len(suggestions) == 0 {
			continue
		}

		fmt.Fprintf(&output, "## %s\n\n", typeNames[suggestionType])

		for i, suggestion := range suggestions {
			// Priority emoji using constant helper
			priorityEmoji := constants.GetSuggestionPriorityEmoji(suggestion.Priority)

			fmt.Fprintf(&output, "### %d. %s %s\n", i+1, priorityEmoji, suggestion.Title)
			output.WriteString(i18n.TWithLang(lang, "messages.suggestionDescription", map[string]interface{}{"Description": suggestion.Description}) + "\n")
			output.WriteString(i18n.TWithLang(lang, "messages.suggestionAction", map[string]interface{}{"Action": suggestion.Action}) + "\n")
			output.WriteString(i18n.TWithLang(lang, "messages.suggestionConfidence", map[string]interface{}{"Confidence": suggestion.Confidence * 100}) + "\n")

			if suggestion.TaskID != "" {
				output.WriteString(i18n.TWithLang(lang, "messages.suggestionRelatedTask", map[string]interface{}{"TaskID": TaskIDFormat.FormatShortID(suggestion.TaskID)}) + "\n")
			}

			output.WriteString("\n")
		}
	}

	output.WriteString("---\n")
	output.WriteString(i18n.TWithLang(lang, "messages.suggestionActionTip") + "\n")

	return mcp.NewToolResultText(output.String()), nil
}

// ProjeListele tüm projeleri listeler
func (h *Handlers) ProjeListele(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)
	projeler, err := h.isYonetici.ProjeListele(ctx)
	if err != nil {
		return mcp.NewToolResultError(i18n.TListFailed(lang, "project", err)), nil
	}

	if len(projeler) == 0 {
		return mcp.NewToolResultText(i18n.TWithLang(lang, "messages.noProjects")), nil
	}

	metin := i18n.TWithLang(lang, "headers.projectList") + "\n\n"
	for _, proje := range projeler {
		metin += fmt.Sprintf("### %s\n", proje.Name)
		metin += i18n.TListItem(lang, "id_field", proje.ID) + "\n"
		if proje.Definition != "" {
			metin += i18n.TListItem(lang, "tanim", proje.Definition) + "\n"
		}
		metin += i18n.TListItem(lang, "olusturma", proje.CreatedAt.Format(constants.DateFormatDisplay)) + "\n"

		// Her proje için görev sayısını göster
		gorevSayisi, err := h.isYonetici.ProjeGorevSayisi(ctx, proje.ID)
		if err == nil {
			metin += i18n.TListItem(lang, "gorev_sayisi", gorevSayisi) + "\n"
		}
	}

	return mcp.NewToolResultText(metin), nil
}

// baglantilariSay counts what the links of a task say, with the tasks at their ends:
// how many tasks it waits for and how many of them are not completed, and how many
// tasks wait for it. It answers the titles of the tasks it waits for that are not
// completed. A relation holds nothing back, and a task that is gone is not counted
// among the ones that are not completed
func baglantilariSay(g *gorev.Gorev, baglantilar []*gorev.BaglantiDetay) []string {
	var tamamlanmamislar []string
	for _, b := range baglantilar {
		if !b.BekletirMi() {
			continue
		}
		switch {
		case b.TargetID == g.ID:
			g.DependencyCount++
			if kaynak := b.Kaynak; kaynak != nil && kaynak.Status != constants.TaskStatusCompleted {
				g.UncompletedDependencyCount++
				tamamlanmamislar = append(tamamlanmamislar, kaynak.Title)
			}
		case b.SourceID == g.ID:
			g.DependentOnThisCount++
		}
	}
	return tamamlanmamislar
}

// gorevBagimlilikBilgisi görev için bağımlılık bilgilerini formatlar
func (h *Handlers) gorevBagimlilikBilgisi(lang string, g *gorev.Gorev, indent string) string {
	bilgi := ""
	if g.DependencyCount > 0 {
		bilgi += indent + i18n.TWithLang(lang, "messages.dependentTaskCount", map[string]interface{}{
			"Count": g.DependencyCount,
		}) + "\n"
		if g.UncompletedDependencyCount > 0 {
			bilgi += indent + i18n.TWithLang(lang, "messages.incompleteDependencyCount", map[string]interface{}{
				"Count": g.UncompletedDependencyCount,
			}) + "\n"
		}
	}
	if g.DependentOnThisCount > 0 {
		bilgi += indent + i18n.TWithLang(lang, "messages.dependentOnThisCount", map[string]interface{}{
			"Count": g.DependentOnThisCount,
		}) + "\n"
	}
	return bilgi
}

// gorevGrubu is a group of a list of tasks: the status of its tasks and the symbol
// of its header
type gorevGrubu struct {
	durum, simge string
}

// gorevGruplari lists the groups of a list of tasks in their order: the tasks in
// progress, the pending, the completed and the cancelled ones
func (h *Handlers) gorevGruplari() []gorevGrubu {
	return []gorevGrubu{
		{constants.TaskStatusInProgress, "🔵"},
		{constants.TaskStatusPending, "⚪"},
		{constants.TaskStatusCompleted, constants.EmojiStatusCompleted},
		{constants.TaskStatusCancelled, constants.EmojiStatusCancelled},
	}
}

// gorevDurumununDerecesi gives the place of a status among the groups of a list of
// tasks: after every group when the server does not know the status
func gorevDurumununDerecesi(gruplar []gorevGrubu, durum string) int {
	for i, grup := range gruplar {
		if grup.durum == durum {
			return i
		}
	}
	return len(gruplar)
}

// gorevleriGrupla orders the tasks as the groups go, so that the tasks of a status
// come one after the other; the statuses the server does not know come last, by name
func (h *Handlers) gorevleriGrupla(gorevler []*gorev.Gorev, gruplar []gorevGrubu) {
	slices.SortStableFunc(gorevler, func(a, b *gorev.Gorev) int {
		if derece := gorevDurumununDerecesi(gruplar, a.Status) - gorevDurumununDerecesi(gruplar, b.Status); derece != 0 {
			return derece
		}
		return strings.Compare(a.Status, b.Status)
	})
}

// gorevGrubuBul gives the group of the tasks of a status: the one of the list, or a
// group of its own with the symbol of a status the server does not know
func (h *Handlers) gorevGrubuBul(gruplar []gorevGrubu, durum string) gorevGrubu {
	for _, grup := range gruplar {
		if grup.durum == durum {
			return grup
		}
	}
	return gorevGrubu{durum: durum, simge: "?"}
}

// gorevSayfasiniYaz writes the tasks of a page of a list, group by group. The page
// is a part of the tasks gorevleriGrupla ordered. The answer stays under its size:
// what does not fit is counted at its end
func (h *Handlers) gorevSayfasiniYaz(metin *strings.Builder, sayfa []*gorev.Gorev, gruplar []gorevGrubu, lang string) {
	boyut, yazilan := metin.Len(), 0
	for i, gorev := range sayfa {
		grup := h.gorevGrubuBul(gruplar, gorev.Status)
		if i == 0 || gorev.Status != sayfa[i-1].Status {
			metin.WriteString("\n" + grup.simge + " " + i18n.TStatus(lang, grup.durum) + "\n")
		}
		boyut += h.gorevResponseSizeEstimate(gorev)
		if boyut > constants.MaxResponseSize && yazilan > 0 {
			metin.WriteString(i18n.TWithLang(lang, "messages.moreTasksLimit", map[string]interface{}{
				"Count": len(sayfa) - yazilan,
			}) + "\n")
			return
		}
		metin.WriteString(h.gorevOzetYazdir(lang, gorev))
		yazilan++
	}
}

// ProjeGorevleri bir projenin görevlerini listeler
func (h *Handlers) ProjeGorevleri(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)

	// Support both English and Turkish parameter names for backward compatibility
	projeID, result := h.toolHelpers.Validator.ValidateRequiredString(params, "project_id")
	if result != nil {
		// Fallback to Turkish parameter name
		projeID, result = h.toolHelpers.Validator.ValidateRequiredString(params, "proje_id")
		if result != nil {
			return result, nil
		}
	}

	// Pagination parametreleri
	limit := constants.DefaultTaskLimit // Varsayılan limit
	if l, ok := params["limit"].(float64); ok && l > 0 {
		limit = int(l)
	}
	offset := 0
	if o, ok := params["offset"].(float64); ok && o >= 0 {
		offset = int(o)
	}

	// Önce projenin var olduğunu kontrol et
	proje, err := h.isYonetici.ProjeGetir(ctx, projeID)
	if err != nil {
		return mcp.NewToolResultError(i18n.TEntityNotFound(lang, "project", err)), nil
	}

	gorevler, err := h.isYonetici.ProjeGorevleri(ctx, projeID)
	if err != nil {
		return mcp.NewToolResultError(i18n.TFetchFailed(lang, "task", err)), nil
	}

	// The tasks in the order of the groups of their status
	gruplar := h.gorevGruplari()
	h.gorevleriGrupla(gorevler, gruplar)
	if len(gorevler) == 0 {
		return mcp.NewToolResultText(i18n.TWithLang(lang, "messages.noTasksInThisProject", map[string]interface{}{
			"Name": proje.Name,
		})), nil
	}

	// A page beyond the last task says so, as gorev_listele does
	if offset >= len(gorevler) {
		return mcp.NewToolResultText(i18n.TWithLang(lang, "messages.noMoreTasks")), nil
	}

	var metin strings.Builder
	// Kompakt başlık
	if len(gorevler) > limit || offset > 0 {
		metin.WriteString(i18n.TWithLang(lang, "messages.projectTasksPage", map[string]interface{}{
			"Name":  proje.Name,
			"Start": offset + 1,
			"End":   min(offset+limit, len(gorevler)),
			"Total": len(gorevler),
		}) + "\n")
	} else {
		metin.WriteString(i18n.TWithLang(lang, "messages.taskRangeCount", map[string]interface{}{
			"Name":  proje.Name,
			"Count": len(gorevler),
		}) + "\n")
	}

	// The tasks of the page, group by group
	h.gorevSayfasiniYaz(&metin, gorevler[offset:min(offset+limit, len(gorevler))], gruplar, lang)

	return mcp.NewToolResultText(metin.String()), nil
}

// OzetGoster sistem özetini gösterir
func (h *Handlers) OzetGoster(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)
	ozet, err := h.isYonetici.OzetAl(ctx)
	if err != nil {
		return mcp.NewToolResultError(i18n.TFetchFailed(lang, "summary", err)), nil
	}

	var metin strings.Builder
	metin.WriteString(i18n.TWithLang(lang, "headers.summaryReport") + "\n\n")
	metin.WriteString(i18n.TMarkdownLabel(lang, "toplam_proje", ozet.TotalProjects) + "\n")
	metin.WriteString(i18n.TMarkdownLabel(lang, "toplam_gorev", ozet.TotalTasks) + "\n\n")

	metin.WriteString(i18n.TWithLang(lang, "headers.statusDistribution") + "\n")
	fmt.Fprintf(&metin, "- %s: %d\n", i18n.TStatus(lang, constants.TaskStatusPending), ozet.PendingTasks)
	fmt.Fprintf(&metin, "- %s: %d\n", i18n.TStatus(lang, constants.TaskStatusInProgress), ozet.InProgressTasks)
	fmt.Fprintf(&metin, "- %s: %d\n\n", i18n.TStatus(lang, constants.TaskStatusCompleted), ozet.CompletedTasks)

	metin.WriteString(i18n.TWithLang(lang, "headers.priorityDistribution") + "\n")
	fmt.Fprintf(&metin, "- %s: %d\n", i18n.TPriority(lang, constants.PriorityHigh), ozet.HighPriorityTasks)
	fmt.Fprintf(&metin, "- %s: %d\n", i18n.TPriority(lang, constants.PriorityMedium), ozet.MediumPriorityTasks)
	fmt.Fprintf(&metin, "- %s: %d\n", i18n.TPriority(lang, constants.PriorityLow), ozet.LowPriorityTasks)

	return mcp.NewToolResultText(metin.String()), nil
}

// GorevBagimlilikEkle links two tasks: the task of source_id, bagli_gorev_id in the
// reference, is done first and the task of target_id, gorev_id there, waits for it. A
// link that is refused, because its type is unknown to the server, because a task would
// wait for itself or for a task that waits for it, is answered as a tool result that
// carries the message of the server
func (h *Handlers) GorevBagimlilikEkle(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)

	// The names of the schema and the ones of the reference
	kaynakID := FirstStringParam(params, "source_id", "bagli_gorev_id")
	if kaynakID == "" {
		return mcp.NewToolResultError(i18n.TRequiredParam(lang, "source_id")), nil
	}
	hedefID := FirstStringParam(params, "target_id", "gorev_id")
	if hedefID == "" {
		return mcp.NewToolResultError(i18n.TRequiredParam(lang, "target_id")), nil
	}
	baglantiTipi := FirstStringParam(params, "connection_type", "baglanti_tipi")
	if baglantiTipi == "" {
		baglantiTipi = constants.DependencyTypeDependsOn
	}

	baglanti, err := h.isYonetici.GorevBagimlilikEkle(ctx, kaynakID, hedefID, baglantiTipi)
	if err != nil {
		return islemHatasi(lang, "add", "dependency", err), nil
	}

	// What the link says: a relation makes nothing wait
	cevap := "success.dependencyAdded"
	if constants.IsRelationDependency(baglanti.ConnectionType) {
		cevap = "success.relationAdded"
	}
	return mcp.NewToolResultText(i18n.TWithLang(lang, cevap, map[string]interface{}{
		"Source": baglanti.SourceID,
		"Target": baglanti.TargetID,
		"Type":   baglanti.ConnectionType,
	})), nil
}

// TemplateListele lists available templates
func (h *Handlers) TemplateListele(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)
	category, _ := params[constants.ParamCategory].(string)

	templates, err := h.isYonetici.TemplateListele(ctx, category)
	if err != nil {
		return mcp.NewToolResultError(i18n.TListFailed(lang, "template", err)), nil
	}

	if len(templates) == 0 {
		return mcp.NewToolResultText(i18n.TWithLang(lang, "messages.noTemplates")), nil
	}

	metin := i18n.TWithLang(lang, "messages.templateListHeader") + "\n\n"

	// Kategorilere göre grupla
	kategoriMap := make(map[string][]*gorev.GorevTemplate)
	for _, tmpl := range templates {
		kategoriMap[tmpl.Category] = append(kategoriMap[tmpl.Category], tmpl)
	}

	// Her kategoriyi göster
	for kat, tmpls := range kategoriMap {
		metin += fmt.Sprintf("### %s\n\n", kat)

		for _, tmpl := range tmpls {
			metin += fmt.Sprintf("#### %s\n", tmpl.Name)
			metin += i18n.TListItem(lang, "id_field", fmt.Sprintf("`%s`", tmpl.ID)) + "\n"
			metin += i18n.TListItem(lang, "aciklama", tmpl.Definition) + "\n"
			metin += i18n.TListItem(lang, "baslik_sablonu", fmt.Sprintf("`%s`", tmpl.DefaultTitle)) + "\n"

			// Alanları göster
			if len(tmpl.Fields) > 0 {
				metin += i18n.TListItem(lang, "alanlar", "") + "\n"
				for _, alan := range tmpl.Fields {
					zorunlu := ""
					if alan.Required {
						zorunlu = fmt.Sprintf(" *(%s)*", i18n.TLabel(lang, "zorunlu"))
					}
					metin += fmt.Sprintf("  - `%s` (%s)%s", alan.Name, alan.Type, zorunlu)
					if alan.Default != "" {
						metin += fmt.Sprintf(" - %s: %s", i18n.TLabel(lang, "varsayilan"), alan.Default)
					}
					if len(alan.Options) > 0 {
						metin += fmt.Sprintf(" - %s: %s", i18n.TLabel(lang, "secenekler"), strings.Join(alan.Options, ", "))
					}
					metin += "\n"
				}
			}
			metin += "\n"
		}
	}

	metin += "\n" + i18n.TWithLang(lang, "messages.templateUsageTip")

	return mcp.NewToolResultText(metin), nil
}

// TemplatedenGorevOlustur template kullanarak görev oluşturur
func (h *Handlers) TemplatedenGorevOlustur(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)
	templateID, ok := params[constants.ParamTemplateID].(string)
	if !ok || templateID == "" {
		return mcp.NewToolResultError(i18n.TRequiredParam(lang, "template_id")), nil
	}

	// Support both English and Turkish parameter names for backward compatibility
	degerlerRaw, ok := params[constants.ParamValues].(map[string]interface{})
	if !ok {
		// Fallback to Turkish parameter name
		degerlerRaw, ok = params["degerler"].(map[string]interface{})
		if !ok {
			return mcp.NewToolResultError(i18n.TWithLang(lang, "common.validation.required_object", map[string]interface{}{
				"Param": "values",
			})), nil
		}
	}

	// Önce template'i ID veya alias ile kontrol et
	template, err := h.isYonetici.VeriYonetici().TemplateIDVeyaAliasIleGetir(ctx, templateID)
	if err != nil {
		return mcp.NewToolResultError(i18n.TEntityNotFound(lang, "template", err)), nil
	}

	// The values go to the business layer as they came, each as a text. The rules of the
	// fields of the template hold in the data layer, the same for a route of the REST API
	degerler := make(map[string]string, len(degerlerRaw))
	for alan, deger := range degerlerRaw {
		degerler[alan] = fmt.Sprintf("%v", deger)
	}

	gorev, err := h.isYonetici.TemplatedenGorevOlustur(ctx, templateID, degerler)
	if err != nil {
		return h.sablonDegerHatasi(lang, templateID, template, err), nil
	}
	h.etkilesimKaydet(ctx, gorev.ID, constants.InteractionCreated)

	successMsg := i18n.TWithLang(lang, "messages.templateTaskCreated") + "\n\n"
	successMsg += i18n.TWithLang(lang, "messages.templateLabel", map[string]interface{}{"Template": template.Name}) + "\n"
	successMsg += i18n.TListItem(lang, "baslik", gorev.Title) + "\n"
	successMsg += i18n.TListItem(lang, "id_field", gorev.ID) + "\n"
	successMsg += i18n.TListItem(lang, "oncelik", gorev.Priority) + "\n\n"
	successMsg += i18n.TWithLang(lang, "messages.detailsCommand", map[string]interface{}{"ID": gorev.ID})

	return mcp.NewToolResultText(successMsg), nil
}

// sablonDegerHatasi is the answer when a task cannot be made from a template. When the
// values leave out required fields, the answer lists them with every field the template
// needs and an example; another mistake of the caller is answered with its message, and
// a failure of the creation with its cause
func (h *Handlers) sablonDegerHatasi(lang, templateID string, template *gorev.GorevTemplate, err error) *mcp.CallToolResult {
	var eksik *gorev.TemplateValuesError
	if errors.As(err, &eksik) && len(eksik.MissingFields) > 0 {
		metin := i18n.TWithLang(lang, "messages.requiredFieldsMissing") + "\n\n"
		metin += i18n.TWithLang(lang, "messages.templateLabel", map[string]interface{}{"Template": template.Name}) + "\n"
		metin += i18n.TWithLang(lang, "messages.missingFieldsLabel", map[string]interface{}{"Fields": strings.Join(eksik.MissingFields, ", ")}) + "\n\n"
		metin += i18n.TWithLang(lang, "messages.requiredFieldsForTemplate") + "\n"
		metin += h.templateZorunluAlanlariListele(lang, template) + "\n\n"
		metin += i18n.TWithLang(lang, "messages.exampleUsage") + "\n"
		metin += i18n.TWithLang(lang, "messages.templateUsageCommand", map[string]interface{}{
			"TemplateID": templateID,
			"Values":     "{" + h.templateOrnekDegerler(lang, template) + "}",
		})
		return mcp.NewToolResultError(metin)
	}
	return islemHatasi(lang, "create", "task", err)
}

// RegisterTools tüm araçları MCP sunucusuna kaydeder
// GorevAltGorevOlustur mevcut bir görevin altına yeni görev oluşturur
func (h *Handlers) GorevAltGorevOlustur(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)
	parentID, ok := params["parent_id"].(string)
	if !ok || parentID == "" {
		return mcp.NewToolResultError(i18n.TRequiredParam(lang, "parent_id")), nil
	}

	baslik, ok := params[constants.ParamTitle].(string)
	if !ok || baslik == "" {
		return mcp.NewToolResultError(i18n.TRequiredParam(lang, "title")), nil
	}

	aciklama, _ := params[constants.ParamDescription].(string)
	// The priority has to be one the schema offers, as with gorev_guncelle
	oncelik, result := h.toolHelpers.Validator.ValidateTaskPriority(params, false)
	if result != nil {
		return result, nil
	}
	if oncelik == "" {
		oncelik = constants.PriorityMedium
	}

	sonTarih, _ := params["due_date"].(string)
	etiketlerStr, _ := params["tags"].(string)
	var etiketler []string
	if etiketlerStr != "" {
		etiketler = strings.Split(etiketlerStr, ",")
		for i := range etiketler {
			etiketler[i] = strings.TrimSpace(etiketler[i])
		}
	}

	gorev, err := h.isYonetici.AltGorevOlustur(ctx, parentID, baslik, aciklama, oncelik, sonTarih, etiketler)
	if err != nil {
		return islemHatasi(lang, "create", "subtask", err), nil
	}
	h.etkilesimKaydet(ctx, gorev.ID, constants.InteractionCreated)

	return mcp.NewToolResultText(i18n.TWithLang(lang, "success.subtaskCreated", map[string]interface{}{
		"Title": gorev.Title,
		"Id":    gorev.ID,
	})), nil
}

// GorevUstDegistir bir görevin üst görevini değiştirir
func (h *Handlers) GorevUstDegistir(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)
	taskID, ok := params[constants.ParamTaskID].(string)
	if !ok || taskID == "" {
		return mcp.NewToolResultError(i18n.TRequiredParam(lang, constants.ParamTaskID)), nil
	}

	newParentID, _ := params[constants.ParamNewParentID].(string)

	// The task is named as every tool names one, by a full or a short ID, and the record
	// of the move holds its full ID
	tamID, err := h.isYonetici.VeriYonetici().GorevTamIDGetir(ctx, taskID)
	if err != nil {
		return islemHatasi(lang, "fetch", "task", err), nil
	}

	if err := h.isYonetici.GorevUstDegistir(ctx, taskID, newParentID); err != nil {
		return islemHatasi(lang, "update", "task", err), nil
	}
	h.etkilesimKaydet(ctx, tamID, constants.InteractionUpdated)

	if newParentID == "" {
		return mcp.NewToolResultText(i18n.TWithLang(lang, "success.taskMovedToRoot")), nil
	}
	return mcp.NewToolResultText(i18n.TWithLang(lang, "success.taskMovedToParent")), nil
}

// GorevHiyerarsiGoster bir görevin tam hiyerarşisini gösterir
func (h *Handlers) GorevHiyerarsiGoster(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)
	taskID, ok := params[constants.ParamTaskID].(string)
	if !ok || taskID == "" {
		return mcp.NewToolResultError(i18n.TRequiredParam(lang, constants.ParamTaskID)), nil
	}

	// The task is named as every tool names one, by a full or a short ID
	hiyerarsi, err := h.isYonetici.GorevHiyerarsiGetir(ctx, taskID)
	if err != nil {
		return islemHatasi(lang, "fetch", "hierarchy", err), nil
	}

	var sb strings.Builder
	sb.WriteString(i18n.TWithLang(lang, "messages.hierarchyTitle", map[string]interface{}{
		"Title": hiyerarsi.Gorev.Title,
	}) + "\n\n")

	// Üst görevler
	if len(hiyerarsi.ParentTasks) > 0 {
		sb.WriteString(i18n.TWithLang(lang, "messages.upperTaskHeader") + "\n")
		for i := len(hiyerarsi.ParentTasks) - 1; i >= 0; i-- {
			ust := hiyerarsi.ParentTasks[i]
			fmt.Fprintf(&sb, "%s└─ %s (%s)\n", strings.Repeat("  ", len(hiyerarsi.ParentTasks)-i-1), ust.Title, ust.Status)
		}
		sb.WriteString(strings.Repeat("  ", len(hiyerarsi.ParentTasks)))
		sb.WriteString(i18n.TWithLang(lang, "messages.currentTaskMarker", map[string]interface{}{
			"Title": hiyerarsi.Gorev.Title,
		}) + "\n\n")
	}

	// Alt görev istatistikleri
	sb.WriteString(i18n.TWithLang(lang, "messages.subtaskStats") + "\n")
	sb.WriteString(i18n.TWithLang(lang, "messages.totalSubtasks", map[string]interface{}{"Count": hiyerarsi.TotalSubtasks}) + "\n")
	sb.WriteString(i18n.TWithLang(lang, "messages.completedSubtasks", map[string]interface{}{"Count": hiyerarsi.CompletedSubtasks}) + "\n")
	sb.WriteString(i18n.TWithLang(lang, "messages.inProgressSubtasks", map[string]interface{}{"Count": hiyerarsi.InProgressSubtasks}) + "\n")
	sb.WriteString(i18n.TWithLang(lang, "messages.pendingSubtasks", map[string]interface{}{
		"Count": hiyerarsi.PendingSubtasks,
		"Emoji": constants.EmojiStatusPending,
	}) + "\n")
	sb.WriteString(i18n.TWithLang(lang, "messages.progressPercent", map[string]interface{}{
		"Percent": fmt.Sprintf("%.1f", hiyerarsi.ProgressPercentage),
	}) + "\n\n")

	// Doğrudan alt görevler
	altGorevler, err := h.isYonetici.AltGorevleriGetir(ctx, hiyerarsi.Gorev.ID)
	if err == nil && len(altGorevler) > 0 {
		sb.WriteString(i18n.TWithLang(lang, "messages.directSubtasks") + "\n")
		for _, alt := range altGorevler {
			durum := h.toolHelpers.Formatter.GetStatusEmoji(alt.Status)
			fmt.Fprintf(&sb, "- %s %s (ID: %s)\n", durum, alt.Title, alt.ID)
		}
	}

	return mcp.NewToolResultText(sb.String()), nil
}

// CallTool çağrı yapmak için yardımcı metod
func (h *Handlers) CallTool(toolName string, params map[string]interface{}) (*mcp.CallToolResult, error) {
	switch toolName {
	// gorev_olustur was removed in v0.11.1, use templateden_gorev_olustur instead
	case "gorev_listele":
		return h.GorevListele(params)
	case "gorev_detay":
		return h.GorevDetay(params)
	case "gorev_guncelle":
		return h.GorevGuncelle(params)
	case "gorev_duzenle":
		return h.GorevDuzenle(params)
	case "gorev_sil":
		return h.GorevSil(params)
	case "gorev_bagimlilik_ekle":
		return h.GorevBagimlilikEkle(params)
	case "proje_olustur":
		return h.ProjeOlustur(params)
	case "proje_listele":
		return h.ProjeListele(params)
	case "proje_gorevleri":
		return h.ProjeGorevleri(params)
	case "ozet_goster":
		return h.OzetGoster(params)
	case "template_listele":
		return h.TemplateListele(params)
	case "templateden_gorev_olustur":
		return h.TemplatedenGorevOlustur(params)
	case "gorev_suggestions":
		return h.GorevSuggestions(params)
	case "gorev_file_watch_add":
		return h.GorevFileWatchAdd(params)
	case "gorev_file_watch_remove":
		return h.GorevFileWatchRemove(params)
	case "gorev_file_watch_list":
		return h.GorevFileWatchList(params)
	case "gorev_file_watch_stats":
		return h.GorevFileWatchStats(params)
	case "gorev_export":
		return h.GorevExport(params)
	case "gorev_import":
		return h.GorevImport(params)

	// Unified tools - 8 tools replacing 27 individual tools (37% reduction)
	case "aktif_proje": // replaces aktif_proje_ayarla, aktif_proje_goster, aktif_proje_kaldir
		return h.AktifProje(params)
	case "gorev_hierarchy": // replaces gorev_altgorev_olustur, gorev_ust_degistir, gorev_hiyerarsi_goster
		return h.GorevHierarchy(params)
	case "gorev_context": // replaces gorev_set_active, gorev_get_active, gorev_recent, gorev_context_summary
		return h.GorevContext(params)
	case "gorev_bulk": // replaces gorev_batch_update, gorev_bulk_transition, gorev_bulk_tag
		return h.GorevBulk(params)
	case "gorev_search": // replaces gorev_search_advanced, gorev_nlp_query, gorev_search_history
		return h.GorevSearch(params)
	case "gorev_filter_profile": // replaces gorev_filter_profile_save, gorev_filter_profile_load, gorev_filter_profile_list, gorev_filter_profile_delete
		return h.GorevFilterProfile(params)
	case "gorev_ide": // replaces gorev_ide_detect, gorev_ide_install, gorev_ide_uninstall, gorev_ide_status, gorev_ide_update
		return h.IDEManage(params)
	case "gorev_ai": // Unified AI tool with 8 actions (configure|chat|suggest|analyze|decompose|search|estimate|status)
		return h.GorevAI(params)

	default:
		return mcp.NewToolResultError(i18n.TWithLang(h.extractLanguage(), "error.unknownTool", map[string]interface{}{"Tool": toolName})), nil
	}
}

func (h *Handlers) RegisterTools(s *server.MCPServer) {
	// Delegate tool registration to the dedicated ToolRegistry
	registry := NewToolRegistry(h)
	registry.RegisterAllTools(s)
}

// AI Context Management Handlers

// GorevSetActive sets the active task of the AI session
func (h *Handlers) GorevSetActive(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)
	taskID, result := h.toolHelpers.Validator.ValidateTaskIDField(params, "task_id")
	if result != nil {
		return result, nil
	}

	// The task is named as every tool names one, by a full or a short ID; the context
	// of the session holds its full ID
	if err := h.aiContextYonetici.SetActiveTask(ctx, taskID); err != nil {
		return islemHatasi(lang, "set", "active_task", err), nil
	}

	// The view is recorded for the AI context, and starts a task which is pending
	h.recordTaskView(ctx, taskID)

	return mcp.NewToolResultText(i18n.TSet(lang, "active_task", taskID)), nil
}

// gorevOzetGosterir writes a task with its ID, its status, its priority and its project
func (h *Handlers) gorevOzetGosterir(lang string, task *gorev.Gorev) string {
	var metin strings.Builder
	metin.WriteString(i18n.TListItem(lang, "id_field", task.ID) + "\n")
	if task.Status != "" {
		metin.WriteString(i18n.TListItem(lang, "durum", i18n.TStatus(lang, task.Status)) + "\n")
	}
	if task.Priority != "" {
		metin.WriteString(i18n.TListItem(lang, "oncelik", i18n.TPriority(lang, task.Priority)) + "\n")
	}
	if task.ProjeID != "" {
		metin.WriteString(i18n.TListItem(lang, "proje", task.ProjeID) + "\n")
	}
	return metin.String()
}

// GorevGetActive answers with the active task of the AI session
func (h *Handlers) GorevGetActive(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)
	activeTask, err := h.aiContextYonetici.GetActiveTask(ctx)
	if err != nil {
		return mcp.NewToolResultError(i18n.TFetchFailed(lang, "active_task", err)), nil
	}
	if activeTask == nil {
		return mcp.NewToolResultText(i18n.TWithLang(lang, "messages.noActiveTask", nil)), nil
	}

	metin := i18n.TWithLang(lang, "messages.activeTaskHeader", map[string]interface{}{"Title": activeTask.Title}) + "\n\n"
	metin += h.gorevOzetGosterir(lang, activeTask)
	if activeTask.Description != "" {
		metin += "\n" + i18n.TWithLang(lang, "messages.activeTaskDescription", map[string]interface{}{"Description": activeTask.Description})
	}
	return mcp.NewToolResultText(metin), nil
}

// GorevRecent answers with the tasks the AI interacted with most recently
func (h *Handlers) GorevRecent(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)
	limit := h.toolHelpers.Validator.ValidateNumber(params, "limit", constants.DefaultRecentTaskLimit)

	tasks, err := h.aiContextYonetici.GetRecentTasks(ctx, limit)
	if err != nil {
		return mcp.NewToolResultError(i18n.TQueryFailed(lang, "recent_tasks", err)), nil
	}
	if len(tasks) == 0 {
		return mcp.NewToolResultText(i18n.TWithLang(lang, "messages.noRecentTasks", nil)), nil
	}

	var result strings.Builder
	result.WriteString(i18n.TWithLang(lang, "messages.recentTasksHeader", nil) + "\n\n")
	for i, task := range tasks {
		fmt.Fprintf(&result, "%s\n", i18n.TWithLang(lang, "messages.recentTaskEntry", map[string]interface{}{
			"Index": i + 1,
			"Title": task.Title,
			"Id":    task.ID,
		}))
		result.WriteString(h.gorevOzetGosterir(lang, task))
		result.WriteString("\n")
	}
	return mcp.NewToolResultText(result.String()), nil
}

// GorevContextSummary answers with a summary of the AI session: the active task,
// the working project, what the session did and what comes next
func (h *Handlers) GorevContextSummary(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)
	summary, err := h.aiContextYonetici.GetContextSummary(ctx)
	if err != nil {
		return mcp.NewToolResultError(i18n.TFetchFailed(lang, "context_summary", err)), nil
	}

	var result strings.Builder
	result.WriteString(i18n.TWithLang(lang, "messages.contextSummaryHeader", nil) + "\n\n")

	// Active task
	if summary.ActiveTask != nil {
		fmt.Fprintf(&result, "%s\n", i18n.TWithLang(lang, "messages.contextActiveTask", map[string]interface{}{
			"Title": summary.ActiveTask.Title,
			"Id":    summary.ActiveTask.ID,
		}))
		fmt.Fprintf(&result, "- %s | %s\n\n",
			i18n.TMarkdownLabel(lang, "durum", i18n.TStatus(lang, summary.ActiveTask.Status)),
			i18n.TMarkdownLabel(lang, "oncelik", i18n.TPriority(lang, summary.ActiveTask.Priority)))
	} else {
		result.WriteString(i18n.TWithLang(lang, "messages.contextNoActiveTask", nil) + "\n\n")
	}

	// Working project
	if summary.WorkingProject != nil {
		fmt.Fprintf(&result, "%s\n\n", i18n.TWithLang(lang, "messages.contextWorkingProject", map[string]interface{}{
			"Name": summary.WorkingProject.Name,
		}))
	}

	// Session summary
	result.WriteString(i18n.TWithLang(lang, "messages.contextSessionStats", nil) + "\n")
	fmt.Fprintf(&result, "%s\n", i18n.TMarkdownLabel(lang, "session_created", summary.SessionSummary.Created))
	fmt.Fprintf(&result, "%s\n", i18n.TMarkdownLabel(lang, "session_updated", summary.SessionSummary.Updated))
	fmt.Fprintf(&result, "%s\n\n", i18n.TMarkdownLabel(lang, "session_completed", summary.SessionSummary.Completed))

	// Next priorities
	if len(summary.NextPriorities) > 0 {
		result.WriteString(i18n.TWithLang(lang, "messages.contextPriorities", nil) + "\n")
		for _, task := range summary.NextPriorities {
			fmt.Fprintf(&result, "%s\n", i18n.TWithLang(lang, "messages.contextPriorityEntry", map[string]interface{}{
				"Title": task.Title,
				"Id":    task.ID,
			}))
		}
		result.WriteString("\n")
	}

	// Blockers
	if len(summary.Blockers) > 0 {
		result.WriteString(i18n.TWithLang(lang, "messages.contextBlockers", nil) + "\n")
		for _, task := range summary.Blockers {
			fmt.Fprintf(&result, "%s\n", i18n.TWithLang(lang, "messages.contextBlockerEntry", map[string]interface{}{
				"Title": task.Title,
				"Id":    task.ID,
				"Count": task.UncompletedDependencyCount,
			}))
		}
		result.WriteString("\n")
	}

	return mcp.NewToolResultText(result.String()), nil
}

// GorevBatchUpdate performs batch updates on multiple tasks
func (h *Handlers) GorevBatchUpdate(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)
	updatesRaw, ok := params["updates"].([]interface{})
	if !ok {
		return mcp.NewToolResultError(i18n.TRequiredArray(lang, "updates")), nil
	}

	var updates []gorev.BatchUpdate
	for _, u := range updatesRaw {
		updateMap, ok := u.(map[string]interface{})
		if !ok {
			continue
		}

		id, ok := updateMap["id"].(string)
		if !ok || id == "" {
			continue
		}

		// Build updates data from all fields except "id"
		updatesData := make(map[string]interface{})
		for key, value := range updateMap {
			if key != "id" {
				updatesData[key] = value
			}
		}

		// Skip if no actual updates provided
		if len(updatesData) == 0 {
			continue
		}

		updates = append(updates, gorev.BatchUpdate{
			ID:      id,
			Updates: updatesData,
		})
	}

	if len(updates) == 0 {
		return mcp.NewToolResultError(i18n.TWithLang(lang, "messages.noValidUpdates", nil)), nil
	}

	result, err := h.aiContextYonetici.BatchUpdate(ctx, updates)
	if err != nil {
		return mcp.NewToolResultError(i18n.TUpdateFailed(lang, "bulk_update", err)), nil
	}

	var response strings.Builder
	response.WriteString(i18n.TWithLang(lang, "messages.bulkUpdateHeader", nil) + "\n\n")
	fmt.Fprintf(&response, "%s\n", i18n.TMarkdownLabel(lang, "islenen_gorev", result.TotalProcessed))
	fmt.Fprintf(&response, "%s\n", i18n.TMarkdownLabel(lang, "basarili", len(result.Successful)))
	fmt.Fprintf(&response, "%s\n\n", i18n.TMarkdownLabel(lang, "basarisiz", len(result.Failed)))

	if len(result.Successful) > 0 {
		response.WriteString("### " + constants.EmojiStatusCompleted + " " + i18n.TWithLang(lang, "messages.successfulUpdates", nil) + "\n")
		for _, id := range result.Successful {
			fmt.Fprintf(&response, "- %s\n", id)
		}
		response.WriteString("\n")
	}

	if len(result.Failed) > 0 {
		response.WriteString("### ❌ " + i18n.TWithLang(lang, "messages.failedUpdates", nil) + "\n")
		for _, fail := range result.Failed {
			fmt.Fprintf(&response, "- %s: %s\n", fail.TaskID, fail.Error)
		}
	}

	return mcp.NewToolResultText(response.String()), nil
}

// GorevNLPQuery performs natural language query on tasks
func (h *Handlers) GorevNLPQuery(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)
	query, result := h.toolHelpers.Validator.ValidateRequiredString(params, "query")
	if result != nil {
		return result, nil
	}

	started := time.Now()
	tasks, err := h.aiContextYonetici.NLPQuery(ctx, query)
	if err != nil {
		return mcp.NewToolResultError(i18n.TQueryFailed(lang, "nlp_query", err)), nil
	}
	h.aramaKaydet(ctx, query, nil, len(tasks), time.Since(started))

	if len(tasks) == 0 {
		return mcp.NewToolResultText(i18n.TWithLang(lang, "error.noQueryResults", map[string]interface{}{"Query": query})), nil
	}

	var metin strings.Builder
	fmt.Fprintf(&metin, "%s\n\n", i18n.TWithLang(lang, "messages.queryResultsHeader", map[string]interface{}{"Query": query}))
	fmt.Fprintf(&metin, "%s\n\n", i18n.TWithLang(lang, "messages.queryResultsCount", map[string]interface{}{"Count": len(tasks)}))

	// Use compact format for results
	for _, task := range tasks {
		statusEmoji := h.toolHelpers.Formatter.GetStatusEmoji(task.Status)
		priorityEmoji := h.toolHelpers.Formatter.GetPriorityEmoji(task.Priority)

		fmt.Fprintf(&metin, "%s %s **%s** (ID: %s)\n", statusEmoji, priorityEmoji, task.Title, TaskIDFormat.FormatShortID(task.ID))

		if task.Description != "" {
			desc := task.Description
			if len(desc) > constants.MaxDescriptionDisplayLength {
				desc = desc[:constants.MaxDescriptionDisplayLength] + "..."
			}
			fmt.Fprintf(&metin, "   %s\n", desc)
		}

		details := []string{}
		if task.ProjeID != "" {
			details = append(details, i18n.TMarkdownLabel(lang, "proje", task.ProjeID))
		}
		if len(task.Tags) > 0 {
			var tagNames []string
			for _, tag := range task.Tags {
				tagNames = append(tagNames, tag.Name)
			}
			details = append(details, i18n.TMarkdownLabel(lang, "etiketler", strings.Join(tagNames, ", ")))
		}
		if task.DueDate != nil {
			details = append(details, i18n.TMarkdownLabel(lang, "son_tarih", task.DueDate.Format(constants.DateFormatISO)))
		}

		if len(details) > 0 {
			fmt.Fprintf(&metin, "   %s\n", strings.Join(details, " | "))
		}

		metin.WriteString("\n")
	}

	return mcp.NewToolResultText(metin.String()), nil
}

// File Watcher Handlers

// fileWatchParams returns the task ID and the file path that add and remove name; the second value is the answer when one is missing
func (h *Handlers) fileWatchParams(lang string, params map[string]interface{}) (taskID, filePath string, result *mcp.CallToolResult) {
	taskID, result = h.toolHelpers.Validator.ValidateRequiredString(params, "task_id")
	if result != nil {
		return "", "", result
	}
	filePath, result = h.toolHelpers.Validator.ValidateRequiredString(params, "file_path")
	return taskID, filePath, result
}

// fileWatchUnavailable is the answer when the file watcher could not be started
func fileWatchUnavailable(lang string) *mcp.CallToolResult {
	return mcp.NewToolResultError(i18n.TWithLang(lang, "error.fileWatcherUnavailable", nil))
}

// gorevAdiYazar answers the task with its title when the workspace has it, else with its ID only
func (h *Handlers) gorevAdiYazar(ctx context.Context, lang, taskID string) string {
	if task, err := h.isYonetici.VeriYonetici().GorevGetir(ctx, taskID); err == nil {
		return i18n.TWithLang(lang, "messages.fileWatchTaskEntry", map[string]interface{}{"Title": task.Title, "Id": taskID})
	}
	return i18n.TWithLang(lang, "messages.taskId", map[string]interface{}{"Id": taskID})
}

// GorevFileWatchAdd adds a file path to be watched for a specific task
func (h *Handlers) GorevFileWatchAdd(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)
	if h.fileWatcher == nil {
		return fileWatchUnavailable(lang), nil
	}
	taskID, filePath, result := h.fileWatchParams(lang, params)
	if result != nil {
		return result, nil
	}

	// Verify task exists, named as every tool names one, by a full or a short ID; the
	// path is watched for its full ID
	task, err := h.isYonetici.GorevGetir(ctx, taskID)
	if err != nil {
		return islemHatasi(lang, "fetch", "task", err), nil
	}

	if err := h.fileWatcher.AddTaskPath(ctx, task.ID, filePath); err != nil {
		return mcp.NewToolResultError(i18n.TAddFailed(lang, "file_watch", err)), nil
	}

	return mcp.NewToolResultText(i18n.TWithLang(lang, "messages.fileWatchAdded", map[string]interface{}{
		"Task": task.Title,
		"Path": filePath,
	})), nil
}

// GorevFileWatchRemove removes a file path from being watched for a specific task
func (h *Handlers) GorevFileWatchRemove(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)
	if h.fileWatcher == nil {
		return fileWatchUnavailable(lang), nil
	}
	taskID, filePath, result := h.fileWatchParams(lang, params)
	if result != nil {
		return result, nil
	}

	// The task is named as every tool names one, by a full or a short ID; the path is
	// removed from the paths watched for its full ID
	task, err := h.isYonetici.GorevGetir(ctx, taskID)
	if err != nil {
		return islemHatasi(lang, "fetch", "task", err), nil
	}

	if err := h.fileWatcher.RemoveTaskPath(ctx, task.ID, filePath); err != nil {
		return mcp.NewToolResultError(i18n.TRemoveFailed(lang, "file_watch", err)), nil
	}

	return mcp.NewToolResultText(i18n.TWithLang(lang, "messages.fileWatchRemoved", map[string]interface{}{
		"Id":   task.ID,
		"Path": filePath,
	})), nil
}

// GorevFileWatchList lists all watched file paths and their associated tasks
func (h *Handlers) GorevFileWatchList(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)
	if h.fileWatcher == nil {
		return fileWatchUnavailable(lang), nil
	}

	var result strings.Builder
	result.WriteString(i18n.TWithLang(lang, "messages.fileWatchListHeader", nil) + "\n\n")

	// Check if filtering by specific task, named as every tool names one, by a full or
	// a short ID
	if taskID, exists := params["task_id"].(string); exists && taskID != "" {
		task, err := h.isYonetici.GorevGetir(ctx, taskID)
		if err != nil {
			return islemHatasi(lang, "fetch", "task", err), nil
		}
		paths := h.fileWatcher.GetTaskPaths(task.ID)
		if len(paths) == 0 {
			fmt.Fprintf(&result, "%s\n", i18n.TWithLang(lang, "messages.fileWatchNoTaskPaths", map[string]interface{}{"Id": task.ID}))
			return mcp.NewToolResultText(result.String()), nil
		}
		fmt.Fprintf(&result, "%s\n\n", i18n.TWithLang(lang, "messages.fileWatchTaskHeader", map[string]interface{}{"Title": task.Title, "Id": task.ID}))
		result.WriteString(i18n.TWithLang(lang, "messages.fileWatchPathsLabel", nil) + "\n")
		for _, path := range paths {
			fmt.Fprintf(&result, "- `%s`\n", path)
		}
		return mcp.NewToolResultText(result.String()), nil
	}

	// List all watched paths
	watchedPaths := h.fileWatcher.GetWatchedPaths()
	if len(watchedPaths) == 0 {
		result.WriteString(i18n.TWithLang(lang, "messages.fileWatchNone", nil) + "\n")
		return mcp.NewToolResultText(result.String()), nil
	}
	fmt.Fprintf(&result, "%s\n\n", i18n.TWithLang(lang, "messages.fileWatchCount", map[string]interface{}{"Count": len(watchedPaths)}))
	for path, taskIDs := range watchedPaths {
		fmt.Fprintf(&result, "📁 `%s`\n", path)
		result.WriteString(i18n.TWithLang(lang, "messages.fileWatchRelatedTasks", nil))
		taskNames := make([]string, 0, len(taskIDs))
		for _, taskID := range taskIDs {
			taskNames = append(taskNames, h.gorevAdiYazar(ctx, lang, taskID))
		}
		result.WriteString(strings.Join(taskNames, ", ") + "\n\n")
	}
	return mcp.NewToolResultText(result.String()), nil
}

// GorevFileWatchStats shows file watcher system statistics
func (h *Handlers) GorevFileWatchStats(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	if h.fileWatcher == nil {
		return fileWatchUnavailable(lang), nil
	}

	stats := h.fileWatcher.GetStats()
	var result strings.Builder
	result.WriteString(i18n.TWithLang(lang, "messages.fileWatchStatsHeader", nil) + "\n\n")
	fmt.Fprintf(&result, "%s\n", i18n.TMarkdownLabel(lang, "watched_paths_count", stats["watched_paths_count"]))
	fmt.Fprintf(&result, "%s\n", i18n.TMarkdownLabel(lang, "watched_tasks_count", stats["watched_tasks_count"]))

	if config, exists := stats["config"].(gorev.FileWatcherConfig); exists {
		fmt.Fprintf(&result, "\n%s\n\n", i18n.TMarkdownHeader(lang, 3, "file_watch_config"))
		fmt.Fprintf(&result, "%s\n", i18n.TMarkdownLabel(lang, "auto_status_update", config.AutoUpdateStatus))
		fmt.Fprintf(&result, "%s\n", i18n.TMarkdownLabel(lang, "debounce", config.DebounceDuration))
		fmt.Fprintf(&result, "%s\n", i18n.TMarkdownLabel(lang, "max_file_size", fmt.Sprintf("%d bytes", config.MaxFileSize)))
		result.WriteString("\n" + i18n.TMarkdownBold(lang, "watched_extensions") + ":\n")
		for _, ext := range config.WatchedExtensions {
			fmt.Fprintf(&result, "- %s\n", ext)
		}
		result.WriteString("\n" + i18n.TMarkdownBold(lang, "ignore_patterns") + ":\n")
		for _, pattern := range config.IgnorePatterns {
			fmt.Fprintf(&result, "- %s\n", pattern)
		}
	}
	result.WriteString("\n" + i18n.TWithLang(lang, "messages.fileWatchTip", nil))
	return mcp.NewToolResultText(result.String()), nil
}

// GorevExport exports task data to a file
func (h *Handlers) GorevExport(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)
	if h.debug {
		slog.Debug("GorevExport called", "params", params)
	}

	// Parse parameters
	if params == nil {
		noArgsMsg := i18n.TWithLang(lang, "error.noArguments", nil)
		if noArgsMsg == "error.noArguments" {
			noArgsMsg = "No arguments provided"
		}
		return mcp.NewToolResultError(noArgsMsg), nil
	}

	// The options start from the defaults; every flag that was given replaces its
	// default. The export says what it cannot work with.
	outputPath, _ := params["output_path"].(string)
	options := gorev.DefaultExportOptions(outputPath)
	if val, _ := params["format"].(string); val != "" {
		options.Format = val
	}
	if val, ok := params["include_completed"].(bool); ok {
		options.IncludeCompleted = val
	}
	if val, ok := params["include_dependencies"].(bool); ok {
		options.IncludeDependencies = val
	}
	if val, ok := params["include_templates"].(bool); ok {
		options.IncludeTemplates = val
	}
	if val, ok := params["include_ai_context"].(bool); ok {
		options.IncludeAIContext = val
	}

	// Parse project filter
	var projectFilter []string
	if val, ok := params["project_filter"]; ok {
		if filterInterface, ok := val.([]interface{}); ok {
			for _, pid := range filterInterface {
				if pidStr, ok := pid.(string); ok {
					projectFilter = append(projectFilter, pidStr)
				}
			}
		}
	}

	// Parse date range
	var dateRange *gorev.DateRange
	if val, ok := params["date_range"]; ok {
		if rangeMap, ok := val.(map[string]interface{}); ok {
			dateRange = &gorev.DateRange{}
			if from, ok := rangeMap["from"].(string); ok && from != "" {
				if parsedFrom, err := time.Parse(time.RFC3339, from); err == nil {
					dateRange.From = &parsedFrom
				}
			}
			if to, ok := rangeMap["to"].(string); ok && to != "" {
				if parsedTo, err := time.Parse(time.RFC3339, to); err == nil {
					dateRange.To = &parsedTo
				}
			}
		}
	}

	options.ProjectFilter = projectFilter
	options.DateRange = dateRange

	// Export data
	exportData, err := h.isYonetici.ExportData(ctx, options)
	if err != nil {
		return mcp.NewToolResultError(i18n.TWithLang(lang, "error.exportFailed", map[string]interface{}{"Error": err})), nil
	}

	// Save to file
	if err := h.isYonetici.SaveExportToFile(ctx, exportData, options); err != nil {
		return mcp.NewToolResultError(i18n.TWithLang(lang, "error.exportSaveFailed", map[string]interface{}{"Error": err})), nil
	}

	// Create summary
	summary := i18n.TWithLang(lang, "export.success", map[string]interface{}{
		"Format":    options.Format,
		"Path":      outputPath,
		"Tasks":     exportData.Metadata.TotalTasks,
		"Projects":  exportData.Metadata.TotalProjects,
		"Tags":      len(exportData.Tags),
		"Templates": len(exportData.Templates),
	})

	return mcp.NewToolResultText(summary), nil
}

// GorevImport imports task data from a file
func (h *Handlers) GorevImport(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)
	if h.debug {
		slog.Debug("GorevImport called", "params", params)
	}

	// Parse parameters
	if params == nil {
		noArgsMsg := i18n.TWithLang(lang, "error.noArguments", nil)
		if noArgsMsg == "error.noArguments" {
			noArgsMsg = "No arguments provided"
		}
		return mcp.NewToolResultError(noArgsMsg), nil
	}

	// The options start from the defaults; every field that was given replaces its
	// default. The import says what it cannot work with.
	filePath, _ := params["file_path"].(string)
	options := gorev.DefaultImportOptions(filePath)
	if val, _ := params["import_mode"].(string); val != "" {
		options.ImportMode = val
	}
	if val, _ := params["conflict_resolution"].(string); val != "" {
		options.ConflictResolution = val
	}
	if val, ok := params["preserve_ids"].(bool); ok {
		options.PreserveIDs = val
	}
	if val, ok := params["dry_run"].(bool); ok {
		options.DryRun = val
	}

	// Parse project mapping
	if val, ok := params["project_mapping"]; ok {
		if mappingInterface, ok := val.(map[string]interface{}); ok {
			options.ProjectMapping = make(map[string]string)
			for k, v := range mappingInterface {
				if vStr, ok := v.(string); ok {
					options.ProjectMapping[k] = vStr
				}
			}
		}
	}

	// Import data
	result, err := h.isYonetici.ImportData(ctx, options)
	if err != nil {
		return mcp.NewToolResultError(i18n.TWithLang(lang, "error.importFailed", map[string]interface{}{"Error": err})), nil
	}

	// Create summary
	var summary strings.Builder
	if options.DryRun {
		fmt.Fprintf(&summary, "🔍 **%s**\n\n", i18n.TWithLang(lang, "import.dryRunResults", nil))
	} else {
		fmt.Fprintf(&summary, "✅ **%s**\n\n", i18n.TWithLang(lang, "import.success", nil))
	}

	fmt.Fprintf(&summary, "📊 **%s**\n", i18n.TWithLang(lang, "import.statistics", nil))
	if options.DryRun {
		// A dry run imports nothing: it reports what the file holds
		fmt.Fprintf(&summary, "- %s: %d\n", i18n.TWithLang(lang, "import.tasksInFile", nil), result.TotalTasks)
		fmt.Fprintf(&summary, "- %s: %d\n", i18n.TWithLang(lang, "import.projectsInFile", nil), result.TotalProjects)
	} else {
		fmt.Fprintf(&summary, "- %s: %d\n", i18n.TWithLang(lang, "import.importedTasks", nil), result.ImportedTasks)
		fmt.Fprintf(&summary, "- %s: %d\n", i18n.TWithLang(lang, "import.importedProjects", nil), result.ImportedProjects)
		fmt.Fprintf(&summary, "- %s: %d\n", i18n.TWithLang(lang, "import.importedTags", nil), result.ImportedTags)
		fmt.Fprintf(&summary, "- %s: %d\n", i18n.TWithLang(lang, "import.importedTemplates", nil), result.ImportedTemplates)
	}

	writeImportFindings(&summary, result, lang)

	return mcp.NewToolResultText(summary.String()), nil
}

// writeImportFindings adds the conflicts, the errors and the warnings of an import
// to its summary
func writeImportFindings(summary *strings.Builder, result *gorev.ImportResult, lang string) {
	if len(result.Conflicts) > 0 {
		fmt.Fprintf(summary, "\n⚠️ **%s (%d)**\n", i18n.TWithLang(lang, "import.conflicts", nil), len(result.Conflicts))
		for i, conflict := range result.Conflicts {
			if i < 5 { // Show max 5 conflicts
				fmt.Fprintf(summary, "- %s %s: %s\n",
					cases.Title(language.Und).String(conflict.Type),
					i18n.TWithLang(lang, "import.conflictResolution", nil),
					conflict.Resolution)
			}
		}
		if len(result.Conflicts) > 5 {
			fmt.Fprintf(summary, "... %s %d %s\n",
				i18n.TWithLang(lang, "import.and", nil),
				len(result.Conflicts)-5,
				i18n.TWithLang(lang, "import.moreConflicts", nil))
		}
	}

	if len(result.Errors) > 0 {
		fmt.Fprintf(summary, "\n❌ **%s**\n", i18n.TWithLang(lang, "import.errors", nil))
		for _, errMsg := range result.Errors {
			fmt.Fprintf(summary, "- %s\n", errMsg)
		}
	}

	if len(result.Warnings) > 0 {
		fmt.Fprintf(summary, "\n⚠️ **%s**\n", i18n.TWithLang(lang, "import.warnings", nil))
		for _, warning := range result.Warnings {
			fmt.Fprintf(summary, "- %s\n", warning)
		}
	}
}

// ================================
// IDE Management Tools
// ================================

// ideTools is what the IDE tools need from the detector of the IDEs and from the
// installer of the extension. The handlers work on the IDEs of this machine; a test
// answers with its own.
type ideTools interface {
	DetectAllIDEs(ctx context.Context) (map[gorev.IDEType]*gorev.IDEInfo, error)
	GetExtensionVersion(ctx context.Context, ideType gorev.IDEType, extensionID string) (string, error)
	LatestExtensionInfo(ctx context.Context) (*gorev.ExtensionInfo, error)
	InstallExtension(ctx context.Context, ideType gorev.IDEType, extensionInfo *gorev.ExtensionInfo) (*gorev.InstallResult, error)
	InstallToAllIDEs(ctx context.Context, extensionInfo *gorev.ExtensionInfo) ([]gorev.InstallResult, error)
	UninstallExtension(ctx context.Context, ideType gorev.IDEType, extensionID string) (*gorev.InstallResult, error)
	Cleanup() error
}

// machineIDETools detects the IDEs of this machine and installs the extension into them
type machineIDETools struct {
	detector  *gorev.IDEDetector
	installer *gorev.ExtensionInstaller
}

// newMachineIDETools creates the tools: the installer downloads to a directory of its own
func newMachineIDETools() *machineIDETools {
	detector := gorev.NewIDEDetector()
	return &machineIDETools{detector: detector, installer: gorev.NewExtensionInstaller(detector)}
}

func (t *machineIDETools) DetectAllIDEs(ctx context.Context) (map[gorev.IDEType]*gorev.IDEInfo, error) {
	return t.detector.DetectAllIDEs(ctx)
}

func (t *machineIDETools) GetExtensionVersion(ctx context.Context, ideType gorev.IDEType, extensionID string) (string, error) {
	return t.detector.GetExtensionVersion(ctx, ideType, extensionID)
}

func (t *machineIDETools) LatestExtensionInfo(ctx context.Context) (*gorev.ExtensionInfo, error) {
	return t.installer.LatestExtensionInfo(ctx)
}

func (t *machineIDETools) InstallExtension(ctx context.Context, ideType gorev.IDEType, extensionInfo *gorev.ExtensionInfo) (*gorev.InstallResult, error) {
	return t.installer.InstallExtension(ctx, ideType, extensionInfo)
}

func (t *machineIDETools) InstallToAllIDEs(ctx context.Context, extensionInfo *gorev.ExtensionInfo) ([]gorev.InstallResult, error) {
	return t.installer.InstallToAllIDEs(ctx, extensionInfo)
}

func (t *machineIDETools) UninstallExtension(ctx context.Context, ideType gorev.IDEType, extensionID string) (*gorev.InstallResult, error) {
	return t.installer.UninstallExtension(ctx, ideType, extensionID)
}

func (t *machineIDETools) Cleanup() error {
	return t.installer.Cleanup()
}

// ideToolsOf answers with the IDE tools of the handlers: the ones a test gave, else
// ones that work on the IDEs of this machine
func (h *Handlers) ideToolsOf() ideTools {
	if h.ideTools != nil {
		return h.ideTools
	}
	return newMachineIDETools()
}

// ideContext is the context of the IDE tools: the language of the request, the one
// the detector and the installer answer in
func ideContext(lang string) context.Context {
	return i18n.WithLanguage(context.Background(), lang)
}

// ideDetectionFailed answers with the failure of the detection of the IDEs
func ideDetectionFailed(lang string, err error) *mcp.CallToolResult {
	return mcp.NewToolResultError(fmt.Errorf("%s: %w", i18n.TWithLang(lang, "error.ide.detectionFailed"), err).Error())
}

// IDEDetect answers with the IDEs installed on this machine
func (h *Handlers) IDEDetect(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()

	detected, err := h.ideToolsOf().DetectAllIDEs(ideContext(lang))
	if err != nil {
		return ideDetectionFailed(lang, err), nil
	}
	if len(detected) == 0 {
		return mcp.NewToolResultText(i18n.TWithLang(lang, "display.noIDEsDetected")), nil
	}

	var result strings.Builder
	fmt.Fprintf(&result, "%s\n\n", i18n.TWithLang(lang, "messages.ide.detectedHeader"))
	for ideType, ide := range detected {
		fmt.Fprintf(&result, "## %s %s\n", getIDEIcon(ideType), ide.Name)
		fmt.Fprintf(&result, "%s\n", i18n.TListItem(lang, "ide_type", ideType))
		fmt.Fprintf(&result, "%s\n", i18n.TListItem(lang, "executable", ide.ExecutablePath))
		if ide.ConfigPath != "" {
			fmt.Fprintf(&result, "%s\n", i18n.TListItem(lang, "config_path", ide.ConfigPath))
		}
		if ide.ExtensionsPath != "" {
			fmt.Fprintf(&result, "%s\n", i18n.TListItem(lang, "extensions_path", ide.ExtensionsPath))
		}
		result.WriteString("\n")
	}

	return mcp.NewToolResultText(result.String()), nil
}

// IDEInstallExtension installs the latest release of the extension into the IDE, or
// into every detected IDE
func (h *Handlers) IDEInstallExtension(params map[string]interface{}) (*mcp.CallToolResult, error) {
	return h.installLatestExtension(params, "messages.ide.installHeader", "messages.ide.installSummary")
}

// IDEUpdateExtension updates the extension in the IDE, or in every detected IDE, to
// the latest release: the installation of a release over the version the IDE has
func (h *Handlers) IDEUpdateExtension(params map[string]interface{}) (*mcp.CallToolResult, error) {
	return h.installLatestExtension(params, "messages.ide.updateHeader", "messages.ide.updateSummary")
}

// installLatestExtension asks GitHub for the latest release of the extension and
// installs it into the IDE the ide_type names, "all" for every detected IDE. The
// results are written under the header and followed by the summary.
func (h *Handlers) installLatestExtension(params map[string]interface{}, header, summary string) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := ideContext(lang)
	ideType, result := h.toolAction(lang, params, "ide_type", constants.IDETypesWithAll)
	if result != nil {
		return result, nil
	}

	tools := h.ideToolsOf()
	detected, err := tools.DetectAllIDEs(ctx)
	if err != nil {
		return ideDetectionFailed(lang, err), nil
	}
	if len(detected) == 0 {
		return mcp.NewToolResultText(i18n.TWithLang(lang, "display.noIDEsDetected")), nil
	}
	defer func() {
		if cerr := tools.Cleanup(); cerr != nil {
			slog.Warn("Installer cleanup failed", "error", cerr)
		}
	}()

	extensionInfo, err := tools.LatestExtensionInfo(ctx)
	if err != nil {
		return mcp.NewToolResultError(fmt.Errorf("%s: %w", i18n.TWithLang(lang, "error.ide.latestInfoFailed"), err).Error()), nil
	}

	var results []gorev.InstallResult
	if ideType == "all" {
		results, err = tools.InstallToAllIDEs(ctx, extensionInfo)
	} else {
		installed, installErr := tools.InstallExtension(ctx, gorev.IDEType(ideType), extensionInfo)
		if installed != nil {
			results = append(results, *installed)
		}
		err = installErr
	}
	if err != nil && len(results) == 0 {
		return mcp.NewToolResultError(err.Error()), nil
	}

	return mcp.NewToolResultText(ideResults(lang, header, extensionInfo.Version, results, summary)), nil
}

// IDEUninstallExtension removes the extension from the IDE: the one of Gorev, unless
// the caller names another by its extension_id
func (h *Handlers) IDEUninstallExtension(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := ideContext(lang)
	ideType, result := h.toolAction(lang, params, "ide_type", constants.IDETypes)
	if result != nil {
		return result, nil
	}
	extensionID, _ := params["extension_id"].(string)
	if extensionID == "" {
		extensionID = gorev.ExtensionID
	}

	tools := h.ideToolsOf()
	if _, err := tools.DetectAllIDEs(ctx); err != nil {
		return ideDetectionFailed(lang, err), nil
	}

	uninstalled, err := tools.UninstallExtension(ctx, gorev.IDEType(ideType), extensionID)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	var output strings.Builder
	fmt.Fprintf(&output, "%s\n\n", i18n.TWithLang(lang, "messages.ide.uninstallHeader"))
	output.WriteString(ideResultEntry(lang, "✅", uninstalled))

	return mcp.NewToolResultText(output.String()), nil
}

// IDEExtensionStatus reports, for every detected IDE, whether it has the extension
// and at which version, and whether the latest release is newer. The latest release
// is asked of GitHub; without the network the report goes on without it.
func (h *Handlers) IDEExtensionStatus(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := ideContext(lang)

	tools := h.ideToolsOf()
	detected, err := tools.DetectAllIDEs(ctx)
	if err != nil {
		return ideDetectionFailed(lang, err), nil
	}
	if len(detected) == 0 {
		return mcp.NewToolResultText(i18n.TWithLang(lang, "display.noIDEsDetected")), nil
	}

	latest, _ := tools.LatestExtensionInfo(ctx)

	var output strings.Builder
	fmt.Fprintf(&output, "%s\n\n", i18n.TWithLang(lang, "messages.ide.statusHeader"))
	if latest != nil {
		fmt.Fprintf(&output, "%s\n\n", i18n.TWithLang(lang, "messages.ide.latestVersion", map[string]interface{}{"Version": latest.Version}))
	}

	for ideType, ide := range detected {
		fmt.Fprintf(&output, "## %s %s\n", getIDEIcon(ideType), ide.Name)
		// The version the IDE has says whether the extension is there; the error of
		// the lookup says why it is not
		installed, err := tools.GetExtensionVersion(ctx, ideType, gorev.ExtensionID)
		var status string
		switch {
		case err != nil:
			status = "❌ " + err.Error()
		case latest != nil && installed != latest.Version:
			status = i18n.TWithLang(lang, "messages.ide.outdated", map[string]interface{}{"Installed": installed, "Latest": latest.Version})
		default:
			status = i18n.TWithLang(lang, "messages.ide.installed", map[string]interface{}{"Version": installed})
		}
		fmt.Fprintf(&output, "%s\n", i18n.TListItem(lang, "durum", status))
		output.WriteString("\n")
	}

	return mcp.NewToolResultText(output.String()), nil
}

// ideResults writes the results of an installation or of an update: the header, each
// IDE with the extension, its version and what happened, then the summary
func ideResults(lang, header, version string, results []gorev.InstallResult, summary string) string {
	var output strings.Builder
	fmt.Fprintf(&output, "%s\n\n", i18n.TWithLang(lang, header, map[string]interface{}{"Version": version}))

	successCount := 0
	for _, result := range results {
		icon := "❌"
		if result.Success {
			icon = "✅"
			successCount++
		}
		output.WriteString(ideResultEntry(lang, icon, &result))
	}
	if len(results) > 0 {
		fmt.Fprintf(&output, "%s\n", i18n.TWithLang(lang, summary, map[string]interface{}{
			"Success": successCount,
			"Total":   len(results),
		}))
	}

	return output.String()
}

// ideResultEntry writes one result: the IDE under an icon that says whether it
// succeeded, the extension, its version and what happened
func ideResultEntry(lang, icon string, result *gorev.InstallResult) string {
	var entry strings.Builder
	fmt.Fprintf(&entry, "## %s %s\n", icon, result.IDE)
	fmt.Fprintf(&entry, "%s\n", i18n.TListItem(lang, "extension", result.Extension))
	if result.Version != "" {
		fmt.Fprintf(&entry, "%s\n", i18n.TListItem(lang, "version", "v"+result.Version))
	}
	fmt.Fprintf(&entry, "%s\n\n", i18n.TListItem(lang, "durum", result.Message))

	return entry.String()
}

// getIDEIcon returns an appropriate emoji icon for the IDE type
func getIDEIcon(ideType gorev.IDEType) string {
	switch ideType {
	case gorev.IDETypeVSCode:
		return "🔵"
	case gorev.IDETypeCursor:
		return "🖱️"
	case gorev.IDETypeWindsurf:
		return "🌊"
	default:
		return "💻"
	}
}

// ================================
// Advanced Search Tools
// ================================

// GorevSearchAdvanced performs advanced search with FTS5 and fuzzy matching
func (h *Handlers) GorevSearchAdvanced(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)
	// Extract parameters
	query := h.toolHelpers.Validator.ValidateOptionalString(params, "query")

	// The sort is one the schema offers; anything else is refused
	sortBy, result := h.toolHelpers.Validator.ValidateEnum(params, constants.ParamSortBy, constants.ValidSearchSortBy, false)
	if result != nil {
		return result, nil
	}
	if sortBy == "" {
		sortBy = constants.SearchSortRelevance
	}
	sortDirection, result := h.toolHelpers.Validator.ValidateEnum(params, constants.ParamSortDirection, constants.ValidSearchSortDirections, false)
	if result != nil {
		return result, nil
	}
	if sortDirection == "" {
		sortDirection = constants.SearchSortDescending
	}

	// Extract search options with defaults
	useFuzzySearch := true
	if val, ok := params["use_fuzzy_search"].(bool); ok {
		useFuzzySearch = val
	}

	fuzzyThreshold := 0.6
	if val, ok := params["fuzzy_threshold"].(float64); ok {
		fuzzyThreshold = val
	}

	maxResults := h.toolHelpers.Validator.ValidateNumber(params, "max_results", 50)

	// Parse search options
	options := gorev.SearchOptions{
		Query:          query,
		Filters:        make(map[string]interface{}),
		UseFuzzySearch: useFuzzySearch,
		FuzzyThreshold: fuzzyThreshold,
		MaxResults:     maxResults,
		SortBy:         sortBy,
		SortDirection:  sortDirection,
	}

	// Extract filters if provided
	if filtersParam, ok := params["filters"]; ok {
		if filters, ok := filtersParam.(map[string]interface{}); ok {
			options.Filters = filters
		}
	}

	// Parse query string for "key:value" patterns and add to filters
	// Supports queries like "durum:devam_ediyor oncelik:yuksek"
	if query != "" && len(options.Filters) == 0 {
		parsedFilters := parseQueryFilters(query)
		if len(parsedFilters) > 0 {
			options.Filters = parsedFilters
			// Clear query if it was fully parsed into filters
			options.Query = ""
		}
	}

	// Create search engine and perform search
	db, err := h.isYonetici.VeriYonetici().GetDB()
	if err != nil {
		return mcp.NewToolResultError(i18n.TWithLang(lang, "error.databaseGetFailed", map[string]interface{}{"Error": err})), nil
	}
	searchEngine := gorev.NewSearchEngine(h.isYonetici.VeriYonetici(), db)
	response, err := searchEngine.Search(ctx, options)
	if err != nil {
		return mcp.NewToolResultError(i18n.TWithLang(lang, "error.queryFailed", map[string]interface{}{"Error": err})), nil
	}
	h.aramaKaydet(ctx, query, options.Filters, response.TotalCount, response.QueryTime)

	// The answer shows the five best results
	responseText := i18n.TWithLang(lang, "messages.advancedSearchHeader", nil) + "\n"
	responseText += i18n.TWithLang(lang, "messages.advancedSearchQuery", map[string]interface{}{"Query": query}) + "\n"
	responseText += i18n.TWithLang(lang, "messages.advancedSearchCount", map[string]interface{}{
		"Count": response.TotalCount,
		"Time":  response.QueryTime.Milliseconds(),
	}) + "\n"
	responseText += i18n.TWithLang(lang, "messages.advancedSearchFuzzy", map[string]interface{}{"Used": response.UsedFuzzy}) + "\n"

	if len(response.Results) > 0 {
		responseText += "\n" + i18n.TWithLang(lang, "messages.advancedSearchTop", nil) + "\n"
		for i, result := range response.Results {
			if i >= 5 { // Limit to top 5 for display
				break
			}
			responseText += i18n.TWithLang(lang, "messages.advancedSearchEntry", map[string]interface{}{
				"Title": result.Task.Title,
				"Score": fmt.Sprintf("%.2f", result.RelevanceScore),
			}) + "\n"
		}
	}

	return mcp.NewToolResultText(responseText), nil
}

// filterProfileKaydet saves the filters under the name, or in place of the profile
// of that name, and answers with the profile as stored
func (h *Handlers) filterProfileKaydet(lang string, params map[string]interface{}) (*mcp.CallToolResult, error) {
	ctx := i18n.WithLanguage(context.Background(), lang)
	name, result := h.toolHelpers.Validator.ValidateRequiredString(params, "name")
	if result != nil {
		return result, nil
	}
	filters, ok := params["filters"].(map[string]interface{})
	if !ok {
		return mcp.NewToolResultError(i18n.TRequiredObject(lang, "filters")), nil
	}

	profile, err := h.isYonetici.FilterProfileKaydet(ctx, name, h.toolHelpers.Validator.ValidateOptionalString(params, "description"), filters)
	if err != nil {
		return islemHatasi(lang, "save", "filter_profile", err), nil
	}

	return mcp.NewToolResultText(i18n.TWithLang(lang, "messages.filterProfileSaved", map[string]interface{}{
		"Name": profile.Name,
		"ID":   profile.ID,
	}) + "\n\n" + filterProfileDetay(lang, profile)), nil
}

// filterProfileYukle answers with the profile named by its ID or its name, and
// counts the use of it
func (h *Handlers) filterProfileYukle(lang string, params map[string]interface{}) (*mcp.CallToolResult, error) {
	ctx := i18n.WithLanguage(context.Background(), lang)
	idOrName, result := filterProfileIDVeyaAdi(lang, params)
	if result != nil {
		return result, nil
	}

	profile, err := h.isYonetici.FilterProfileYukle(ctx, idOrName)
	if err != nil {
		return islemHatasi(lang, "load", "filter_profile", err), nil
	}

	return mcp.NewToolResultText(i18n.TWithLang(lang, "messages.filterProfileLoaded", map[string]interface{}{
		"Name": profile.Name,
		"ID":   profile.ID,
	}) + "\n\n" + filterProfileDetay(lang, profile)), nil
}

// filterProfileleriListele answers with the profiles of the workspace
func (h *Handlers) filterProfileleriListele(lang string) (*mcp.CallToolResult, error) {
	ctx := i18n.WithLanguage(context.Background(), lang)

	profiles, err := h.isYonetici.FilterProfileleriGetir(ctx)
	if err != nil {
		return islemHatasi(lang, "list", "filter_profile", err), nil
	}
	if len(profiles) == 0 {
		return mcp.NewToolResultText(i18n.TWithLang(lang, "messages.noFilterProfiles", nil)), nil
	}

	var response strings.Builder
	fmt.Fprintf(&response, "%s\n\n", i18n.TWithLang(lang, "messages.filterProfileListHeader", map[string]interface{}{"Count": len(profiles)}))
	for i, profile := range profiles {
		fmt.Fprintf(&response, "%d. ", i+1)
		response.WriteString(filterProfileDetay(lang, profile))
		response.WriteString("\n")
	}
	return mcp.NewToolResultText(response.String()), nil
}

// filterProfileSil deletes the profile named by its ID or its name
func (h *Handlers) filterProfileSil(lang string, params map[string]interface{}) (*mcp.CallToolResult, error) {
	ctx := i18n.WithLanguage(context.Background(), lang)
	idOrName, result := filterProfileIDVeyaAdi(lang, params)
	if result != nil {
		return result, nil
	}

	profile, err := h.isYonetici.FilterProfileSil(ctx, idOrName)
	if err != nil {
		return islemHatasi(lang, "delete", "filter_profile", err), nil
	}

	return mcp.NewToolResultText(i18n.TWithLang(lang, "messages.filterProfileDeleted", map[string]interface{}{
		"Name": profile.Name,
		"ID":   profile.ID,
	})), nil
}

// filterProfileIDVeyaAdi returns what names a profile in load and delete: the
// profile_id, else the profile_name. A call that names none is the caller's mistake.
func filterProfileIDVeyaAdi(lang string, params map[string]interface{}) (string, *mcp.CallToolResult) {
	for _, param := range []string{"profile_id", "profile_name"} {
		if value, _ := params[param].(string); value != "" {
			return value, nil
		}
	}
	return "", mcp.NewToolResultError(i18n.TValidation(lang, "one_of_required", "", map[string]interface{}{
		"Params": "profile_id, profile_name",
	}))
}

// callerHatasi says whether an error is the mistake of the caller and already carries
// its message: an invalid input, or a record the workspace does not have
func callerHatasi(err error) bool {
	return gorev.IsInvalidInput(err) || errors.Is(err, sql.ErrNoRows)
}

// islemHatasi is the answer of a tool whose lookup or operation failed: the message of
// the caller's mistake when it is one (see callerHatasi), which for a task is the ID
// the caller gave, or the failure of the operation on the entity with its cause
func islemHatasi(lang, operation, entity string, err error) *mcp.CallToolResult {
	if callerHatasi(err) {
		return mcp.NewToolResultError(err.Error())
	}
	return mcp.NewToolResultError(i18n.TOperationFailed(lang, operation, entity, err))
}

// filterProfileDetay writes a profile: its ID, its name, its description when it
// has one, its filters as gorev_search takes them, and how often it was used
func filterProfileDetay(lang string, profile *gorev.FilterProfile) string {
	filters, _ := json.Marshal(profile.Filters)

	var detail strings.Builder
	fmt.Fprintf(&detail, "%s\n", i18n.TMarkdownLabel(lang, "id_field", profile.ID))
	fmt.Fprintf(&detail, "%s\n", i18n.TMarkdownLabel(lang, "name", profile.Name))
	if profile.Description != "" {
		fmt.Fprintf(&detail, "%s\n", i18n.TMarkdownLabel(lang, "aciklama", profile.Description))
	}
	fmt.Fprintf(&detail, "%s\n", i18n.TMarkdownLabel(lang, "filters", string(filters)))
	fmt.Fprintf(&detail, "%s\n", i18n.TMarkdownLabel(lang, "use_count", profile.UseCount))
	fmt.Fprintf(&detail, "%s\n", i18n.TWithLang(lang, "messages.filterProfileUsage", map[string]interface{}{"Filters": string(filters)}))
	return detail.String()
}

// GorevSearchHistory answers with the searches made in the workspace, the most
// recent first, as many as the limit names
func (h *Handlers) GorevSearchHistory(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := i18n.WithLanguage(context.Background(), lang)

	history, err := h.isYonetici.AramaGecmisiGetir(ctx, h.toolHelpers.Validator.ValidateNumber(params, "limit", 0))
	if err != nil {
		return mcp.NewToolResultError(i18n.TFetchFailed(lang, "search_history", err)), nil
	}
	if len(history) == 0 {
		return mcp.NewToolResultText(i18n.TWithLang(lang, "messages.noSearchHistory", nil)), nil
	}

	var response strings.Builder
	fmt.Fprintf(&response, "%s\n\n", i18n.TWithLang(lang, "messages.searchHistoryHeader", map[string]interface{}{
		"Count": len(history),
	}))
	for i, entry := range history {
		fmt.Fprintf(&response, "%d. %s", i+1, i18n.TWithLang(lang, "messages.searchHistoryEntry", map[string]interface{}{
			"Query": entry.Query,
			"Count": entry.ResultCount,
			"Time":  entry.ExecutionTimeMs,
			"Date":  entry.CreatedAt.Format(constants.DateTimeFormatMinute),
		}))
		if len(entry.Filters) > 0 {
			filters, _ := json.Marshal(entry.Filters)
			fmt.Fprintf(&response, "%s", i18n.TWithLang(lang, "messages.searchHistoryFilters", map[string]interface{}{
				"Filters": string(filters),
			}))
		}
		response.WriteString("\n")
	}
	return mcp.NewToolResultText(response.String()), nil
}

// aramaKaydet records a search in the history of the workspace. It is best effort:
// a failure is logged and must not fail the search.
func (h *Handlers) aramaKaydet(ctx context.Context, query string, filters map[string]interface{}, resultCount int, executionTime time.Duration) {
	if err := h.isYonetici.AramaGecmisiKaydet(ctx, query, filters, resultCount, executionTime); err != nil {
		slog.Warn("Failed to record the search in the history", "query", query, "error", err)
	}
}

// ============================================================================
// UNIFIED HANDLERS - Optimized Tool Set
// ============================================================================

// AktifProje - Unified handler for active project operations
// Replaces: AktifProjeAyarla, AktifProjeGoster, AktifProjeKaldir
func (h *Handlers) AktifProje(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	action, result := h.toolAction(lang, params, "action", constants.ValidActiveProjectActions)
	if result != nil {
		return result, nil
	}

	switch action {
	case constants.ActionSet:
		return h.AktifProjeAyarla(params)
	case constants.ActionGet:
		return h.AktifProjeGoster(params)
	case constants.ActionClear:
		return h.AktifProjeKaldir(params)
	default:
		// toolAction lets only the actions above through
		return nil, fmt.Errorf("AktifProje: no handler for the action %q", action)
	}
}

// GorevBulk - Unified handler for bulk operations
// Replaces: GorevBulkTransition, GorevBulkTag, GorevBatchUpdate
func (h *Handlers) GorevBulk(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	operation, result := h.toolAction(lang, params, "operation", constants.ValidBulkOperationActions)
	if result != nil {
		return result, nil
	}

	// Get ids array (required for all operations)
	idsRaw, ok := params["ids"]
	if !ok {
		return mcp.NewToolResultError(i18n.TRequiredArray(lang, "ids")), nil
	}

	// Transform unified parameters to operation-specific format
	transformedParams := make(map[string]interface{})

	// Extract data object
	data, hasData := params["data"].(map[string]interface{})

	switch operation {
	case "transition":
		// Transform: ids → task_ids
		transformedParams["task_ids"] = idsRaw

		if hasData {
			// Accept "status" as the primary parameter name (v0.17.0 English migration)
			if status, ok := data[constants.ParamStatus].(string); ok {
				transformedParams[constants.ParamStatus] = status
			} else if newStatus, ok := data["new_status"].(string); ok {
				transformedParams[constants.ParamStatus] = newStatus
			}

			// Optional parameters
			if force, ok := data["force"].(bool); ok {
				transformedParams["force"] = force
			}
			if checkDeps, ok := data["check_dependencies"].(bool); ok {
				transformedParams["check_dependencies"] = checkDeps
			}
			if dryRun, ok := data["dry_run"].(bool); ok {
				transformedParams["dry_run"] = dryRun
			}
		}

		return h.GorevBulkTransition(transformedParams)

	case "tag":
		// Transform: ids → task_ids
		transformedParams["task_ids"] = idsRaw

		// Default operation is "add" if not specified
		transformedParams["operation"] = "add"

		if hasData {
			// data.tags → tags
			if tags, ok := data["tags"]; ok {
				transformedParams["tags"] = tags
			}

			// Accept both "operation" and "tag_operation"
			if op, ok := data["operation"].(string); ok {
				transformedParams["operation"] = op
			} else if tagOp, ok := data["tag_operation"].(string); ok {
				transformedParams["operation"] = tagOp
			}

			// Optional parameters
			if dryRun, ok := data["dry_run"].(bool); ok {
				transformedParams["dry_run"] = dryRun
			}
		}

		return h.GorevBulkTag(transformedParams)

	case "update":
		// Transform: ids + data → updates array
		// GorevBatchUpdate expects: {"updates": [{"id": "...", "field1": "...", ...}]}
		idsArray, ok := idsRaw.([]interface{})
		if !ok {
			return mcp.NewToolResultError(i18n.TRequiredArray(lang, "ids")), nil
		}

		if !hasData || len(data) == 0 {
			return mcp.NewToolResultError(i18n.TRequiredObject(lang, "data")), nil
		}

		// Create updates array: each id gets the same data fields
		updates := make([]interface{}, len(idsArray))
		for i, idRaw := range idsArray {
			id, ok := idRaw.(string)
			if !ok {
				return mcp.NewToolResultError(i18n.TWithLang(lang, "messages.invalidIDAtIndex", map[string]interface{}{"Index": i})), nil
			}

			updateObj := map[string]interface{}{"id": id}
			// Copy all data fields to this update object
			for key, value := range data {
				updateObj[key] = value
			}
			updates[i] = updateObj
		}

		transformedParams["updates"] = updates
		return h.GorevBatchUpdate(transformedParams)
	default:
		// toolAction lets only the actions above through
		return nil, fmt.Errorf("GorevBulk: no handler for the operation %q", operation)
	}
}

// GorevHierarchy - Unified handler for hierarchy operations
// Replaces: GorevAltGorevOlustur, GorevUstDegistir, GorevHiyerarsiGoster
func (h *Handlers) GorevHierarchy(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	action, result := h.toolAction(lang, params, "action", constants.ValidHierarchyActions)
	if result != nil {
		return result, nil
	}

	switch action {
	case constants.ActionCreateSubtask:
		return h.GorevAltGorevOlustur(params)
	case constants.ActionChangeParent:
		// The schema names the task to move task_id and the new parent parent_id, empty
		// for the root level. The handler read gorev_id and new_parent_id, which stay as
		// aliases: a declared name is read when it has a value, else its alias
		return h.GorevUstDegistir(map[string]interface{}{
			constants.ParamTaskID:      FirstStringParam(params, constants.ParamTaskID, constants.ParamGorevID),
			constants.ParamNewParentID: FirstStringParam(params, constants.ParamParentID, constants.ParamNewParentID),
		})
	case constants.ActionShow:
		// Transform parameter: parent_id → task_id (unified schema uses parent_id for task ID)
		if parentID, ok := params["parent_id"].(string); ok && parentID != "" {
			if _, hasTaskID := params[constants.ParamTaskID]; !hasTaskID {
				params[constants.ParamTaskID] = parentID
			}
		}
		return h.GorevHiyerarsiGoster(params)
	default:
		// toolAction lets only the actions above through
		return nil, fmt.Errorf("GorevHierarchy: no handler for the action %q", action)
	}
}

// GorevFilterProfile saves, loads, lists or deletes the filter profiles of the
// workspace
func (h *Handlers) GorevFilterProfile(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	action, result := h.toolAction(lang, params, "action", constants.ValidFilterProfileActions)
	if result != nil {
		return result, nil
	}

	switch action {
	case constants.ActionSave:
		return h.filterProfileKaydet(lang, params)
	case constants.ActionLoad:
		return h.filterProfileYukle(lang, params)
	case constants.ActionList:
		return h.filterProfileleriListele(lang)
	case constants.ActionDelete:
		return h.filterProfileSil(lang, params)
	default:
		// toolAction lets only the actions above through
		return nil, fmt.Errorf("GorevFilterProfile: no handler for the action %q", action)
	}
}

// IDEManage - Unified handler for IDE extension management
// Replaces: IDEDetect, IDEInstallExtension, IDEUninstallExtension, IDEExtensionStatus, IDEUpdateExtension
func (h *Handlers) IDEManage(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	action, result := h.toolAction(lang, params, "action", constants.ValidIDEActions)
	if result != nil {
		return result, nil
	}

	switch action {
	case constants.ActionDetect:
		return h.IDEDetect(params)
	case constants.ActionInstall:
		return h.IDEInstallExtension(params)
	case constants.ActionUninstall:
		return h.IDEUninstallExtension(params)
	case constants.ActionStatus:
		return h.IDEExtensionStatus(params)
	case constants.ActionUpdate:
		return h.IDEUpdateExtension(params)
	default:
		// toolAction lets only the actions above through
		return nil, fmt.Errorf("IDEManage: no handler for the action %q", action)
	}
}

// GorevContext - Unified handler for AI context operations
// Replaces: GorevSetActive, GorevGetActive, GorevRecent, GorevContextSummary
func (h *Handlers) GorevContext(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	action, result := h.toolAction(lang, params, "action", constants.ValidContextActions)
	if result != nil {
		return result, nil
	}

	switch action {
	case constants.ActionSetActive:
		// The unified schema names the task: task_id
		return h.GorevSetActive(params)
	case constants.ActionGetActive:
		return h.GorevGetActive(params)
	case constants.ActionRecent:
		return h.GorevRecent(params)
	case constants.ActionSummary:
		return h.GorevContextSummary(params)
	default:
		// toolAction lets only the actions above through
		return nil, fmt.Errorf("GorevContext: no handler for the action %q", action)
	}
}

// GorevSearch - Unified handler for search operations
// Replaces: GorevNLPQuery, GorevSearchAdvanced, GorevSearchHistory
func (h *Handlers) GorevSearch(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	mode, result := h.toolAction(lang, params, "mode", constants.ValidSearchModes)
	if result != nil {
		return result, nil
	}

	// The Turkish name of the query is accepted next to the English one
	if aramaMetni, ok := params["arama_metni"].(string); ok && aramaMetni != "" {
		params["query"] = aramaMetni
	}

	switch mode {
	case constants.ModeNLP:
		return h.GorevNLPQuery(params)
	case constants.ModeAdvanced:
		return h.GorevSearchAdvanced(params)
	case constants.ModeHistory:
		return h.GorevSearchHistory(params)
	default:
		// toolAction lets only the actions above through
		return nil, fmt.Errorf("GorevSearch: no handler for the mode %q", mode)
	}
}

// GorevAI - Unified handler for AI-powered operations
// Actions: configure, chat, suggest, analyze, decompose, search, estimate, status
// Requires AI provider configuration to function properly; status reports whether
// the project has one
func (h *Handlers) GorevAI(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	action, result := h.toolAction(lang, params, "action", constants.ValidAIActions)
	if result != nil {
		return result, nil
	}

	switch action {
	case constants.ActionConfigure:
		return h.GorevAIConfigure(params)
	case constants.ActionChat:
		return h.GorevAIChat(params)
	case constants.ActionSuggest:
		return h.GorevAISuggest(params)
	case constants.ActionAnalyze:
		return h.GorevAIAnalyze(params)
	case constants.ActionDecompose:
		return h.GorevAIDecompose(params)
	case constants.ActionSearchAI:
		return h.GorevAISearch(params)
	case constants.ActionEstimate:
		return h.GorevAIEstimate(params)
	case constants.ActionStatus:
		return h.GorevAIStatus(params)
	default:
		// toolAction lets only the actions above through
		return nil, fmt.Errorf("GorevAI: no handler for the action %q", action)
	}
}

// aiProjectID names the project an AI action works on: the one its parameters
// give, else the active project. The second value is the answer of the tool when
// there is neither
func (h *Handlers) aiProjectID(ctx context.Context, params map[string]interface{}) (string, *mcp.CallToolResult) {
	if projectID, ok := params["project_id"].(string); ok && projectID != "" {
		return projectID, nil
	}
	activeProje, err := h.isYonetici.AktifProjeGetir(ctx)
	if err != nil || activeProje == nil {
		return "", mcp.NewToolResultError(i18n.TWithLang(i18n.FromContext(ctx), "error.noActiveProject", nil))
	}
	return activeProje.ID, nil
}

// aiConfiguration reports whether the project has an AI configuration. The service
// holds the configurations of a process only, so the one of the database is loaded
// first. The error says why the project has none: the load failed, or nothing
// configures it
func (h *Handlers) aiConfiguration(ctx context.Context, projectID string) (bool, error) {
	if err := h.loadAIConfigIfNeeded(ctx, projectID); err != nil {
		return false, err
	}
	if !h.aiService.IsConfiguredForProject(projectID) {
		return false, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.aiNotConfigured", nil))
	}
	return true, nil
}

// loadAIConfigIfNeeded loads AI configuration from the database if not already in memory
// This is needed because MCP commands create new service instances each time
func (h *Handlers) loadAIConfigIfNeeded(ctx context.Context, projectID string) error {
	lang := i18n.FromContext(ctx)
	// Check if already configured in memory
	if h.aiService.IsConfiguredForProject(projectID) {
		return nil
	}

	// Load from database
	config, err := h.isYonetici.VeriYonetici().AISAProviderGetir(ctx, projectID)
	if err != nil {
		return fmt.Errorf("%s: %w", i18n.TWithLang(lang, "error.aiConfigLoadFailed"), err)
	}
	if config == nil {
		// Not configured in database either
		return nil
	}

	// The key comes back from the database with the key file of the user
	apiKey, err := config.OpenedAPIKey()
	if err != nil {
		return fmt.Errorf("%s: %w", i18n.TWithLang(lang, "error.aiKeyOpenFailed", nil), err)
	}

	// Register in memory
	if err := h.aiService.LoadConfigFromDB(projectID, config.Provider, apiKey); err != nil {
		return aiRegisterFailure(lang, err)
	}

	return nil
}

// aiFailure answers the error of an AI action with the cause of the provider
func aiFailure(lang string, key string, err error) *mcp.CallToolResult {
	return mcp.NewToolResultError(i18n.TWithLang(lang, key, map[string]interface{}{"Error": err}))
}

// aiRegisterFailure is the error of a provider the process could not register, with
// the cause of the provider, in the language of the request
func aiRegisterFailure(lang string, err error) error {
	return fmt.Errorf("%s: %w", i18n.TWithLang(lang, "error.aiProviderRegisterFailed"), err)
}

// aiContext is the context of an AI action in the language of the request
func aiContext(lang string) context.Context {
	return i18n.WithLanguage(context.Background(), lang)
}

// aiMessage is the line of a gorev_ai answer in the language of the request
func aiMessage(lang string, key string, data map[string]interface{}) string {
	return i18n.TWithLang(lang, "messages."+key, data)
}

// aiNumber reads a number parameter with the value it takes when the parameter is
// absent
func aiNumber(params map[string]interface{}, name string, fallback float64) float64 {
	if value, ok := params[name].(float64); ok {
		return value
	}
	return fallback
}

// GorevAIConfigure - Configure AI provider for a project
func (h *Handlers) GorevAIConfigure(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := aiContext(lang)
	projectID, result := h.aiProjectID(ctx, params)
	if result != nil {
		return result, nil
	}

	// Get required parameters
	provider, result := h.toolHelpers.Validator.ValidateRequiredString(params, "provider")
	if result != nil {
		return mcp.NewToolResultError(i18n.TWithLang(lang, "error.aiProviderRequired", nil)), nil
	}
	apiKey, result := h.toolHelpers.Validator.ValidateRequiredString(params, "api_key")
	if result != nil {
		return mcp.NewToolResultError(i18n.TWithLang(lang, "error.aiAPIKeyRequired", nil)), nil
	}

	// Optional parameters
	model := h.toolHelpers.Validator.ValidateOptionalString(params, "model")
	if model == "" {
		model = "openai/gpt-4o-mini" // Default model
	}
	temperature := aiNumber(params, "temperature", 0.7)
	maxTokens := int(aiNumber(params, "max_tokens", 2000))

	// Create AI configuration
	config := &ai.ProjectAIConfig{
		ProjectID:   projectID,
		Provider:    provider,
		APIKey:      apiKey,
		Model:       model,
		Temperature: temperature,
		MaxTokens:   maxTokens,
	}

	// The provider is registered in the running process first: that checks the
	// provider, the key and the network. A configuration the process cannot use is
	// reported with the cause of the provider and is not stored
	if err := h.aiService.SaveConfig(ctx, config); err != nil {
		return mcp.NewToolResultError(aiRegisterFailure(lang, err).Error()), nil
	}

	// The next process reads the configuration from the database
	if err := h.isYonetici.VeriYonetici().AISAProviderKaydet(ctx, projectID, provider, apiKey, model, temperature, maxTokens); err != nil {
		return aiFailure(lang, "error.aiConfigSaveFailed", err), nil
	}

	return mcp.NewToolResultText(i18n.TWithLang(lang, "messages.aiConfigured", map[string]interface{}{
		"Project":  projectID,
		"Provider": provider,
		"Model":    model,
	})), nil
}

// GorevAIStatus reports whether the project has an AI configuration, and the
// provider and the model it names. The configuration is read from the database
// the way the next process reads it: the key is not shown, no provider is called,
// and a project without a configuration is not an error. The lines of the answer
// carry the same labels in every language, so that the VS Code extension reads them.
// A key which cannot be opened, without the key file of the user, adds a line which
// says so
func (h *Handlers) GorevAIStatus(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := aiContext(lang)
	projectID, result := h.aiProjectID(ctx, params)
	if result != nil {
		return result, nil
	}

	config, err := h.isYonetici.VeriYonetici().AISAProviderGetir(ctx, projectID)
	if err != nil {
		return aiFailure(lang, "error.aiStatusFailed", err), nil
	}

	var response strings.Builder
	fmt.Fprint(&response, aiMessage(lang, "aiStatusProject", map[string]interface{}{"Project": projectID}))
	if config == nil {
		fmt.Fprint(&response, aiMessage(lang, "aiStatusNotConfigured", nil))
		return mcp.NewToolResultText(response.String()), nil
	}
	fmt.Fprint(&response, aiMessage(lang, "aiStatusConfigured", nil))
	fmt.Fprint(&response, aiMessage(lang, "aiStatusProvider", map[string]interface{}{"Provider": config.Provider}))
	fmt.Fprint(&response, aiMessage(lang, "aiStatusModel", map[string]interface{}{"Model": config.Model}))
	if _, err := config.OpenedAPIKey(); err != nil {
		fmt.Fprint(&response, aiMessage(lang, "aiStatusKeyUnopenable", nil))
	}
	return mcp.NewToolResultText(response.String()), nil
}

// GorevAIChat - Interactive AI chat
func (h *Handlers) GorevAIChat(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := aiContext(lang)
	projectID, result := h.aiProjectID(ctx, params)
	if result != nil {
		return result, nil
	}

	// Get message
	message, result := h.toolHelpers.Validator.ValidateRequiredString(params, "message")
	if result != nil {
		return result, nil
	}

	// Check if AI is configured
	if _, err := h.aiConfiguration(ctx, projectID); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	// Call AI
	response, err := h.aiService.Chat(ctx, projectID, message)
	if err != nil {
		return aiFailure(lang, "error.aiChatFailed", err), nil
	}

	return mcp.NewToolResultText(response), nil
}

// GorevAISuggest - Get AI-powered task suggestions
func (h *Handlers) GorevAISuggest(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := aiContext(lang)
	projectID, result := h.aiProjectID(ctx, params)
	if result != nil {
		return result, nil
	}

	maxResults := int(aiNumber(params, "max_results", 10))
	contextStr := h.toolHelpers.Validator.ValidateOptionalString(params, "context")

	// Check if AI is configured
	if _, err := h.aiConfiguration(ctx, projectID); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	// Get suggestions
	suggestions, err := h.aiService.GetSuggestions(ctx, projectID, maxResults, contextStr)
	if err != nil {
		return aiFailure(lang, "error.aiSuggestFailed", err), nil
	}

	// Format response
	if len(suggestions) == 0 {
		return mcp.NewToolResultText(i18n.TWithLang(lang, "messages.aiNoSuggestions", nil)), nil
	}

	var response strings.Builder
	fmt.Fprint(&response, i18n.TWithLang(lang, "messages.aiSuggestionsHeader", map[string]interface{}{"Count": len(suggestions)}))
	for i, suggestion := range suggestions {
		fmt.Fprintf(&response, "%d. %s\n", i+1, suggestion.Title)
		if suggestion.Description != "" {
			fmt.Fprintf(&response, "   %s\n", suggestion.Description)
		}
	}

	return mcp.NewToolResultText(response.String()), nil
}

// GorevAIAnalyze - Analyze tasks/projects (critical path, risk)
func (h *Handlers) GorevAIAnalyze(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := aiContext(lang)
	projectID, result := h.aiProjectID(ctx, params)
	if result != nil {
		return result, nil
	}

	// Get project details
	proje, err := h.isYonetici.VeriYonetici().ProjeGetir(ctx, projectID)
	if err != nil {
		return aiFailure(lang, "error.projectNotFound", err), nil
	}

	// Get task statistics
	gorevler, err := h.isYonetici.ProjeGorevleri(ctx, projectID)
	if err != nil {
		return aiFailure(lang, "error.tasksRetrieveFailed", err), nil
	}

	completedCount := 0
	pendingCount := 0
	for _, g := range gorevler {
		if g.Status == constants.TaskStatusCompleted {
			completedCount++
		} else {
			pendingCount++
		}
	}

	// Check if AI is configured
	if _, err := h.aiConfiguration(ctx, projectID); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	// Analyze project
	analysis, err := h.aiService.AnalyzeProject(ctx, projectID, proje.Name, len(gorevler), completedCount, pendingCount)
	if err != nil {
		return aiFailure(lang, "error.aiAnalyzeFailed", err), nil
	}

	// Format response
	var response strings.Builder
	fmt.Fprint(&response, aiMessage(lang, "aiAnalysisHeader", map[string]interface{}{"Name": proje.Name}))
	fmt.Fprint(&response, aiMessage(lang, "aiAnalysisTotal", map[string]interface{}{"Count": len(gorevler)}))
	fmt.Fprint(&response, aiMessage(lang, "aiAnalysisCompleted", map[string]interface{}{"Count": completedCount}))
	fmt.Fprint(&response, aiMessage(lang, "aiAnalysisPending", map[string]interface{}{"Count": pendingCount})+"\n")

	fmt.Fprint(&response, aiMessage(lang, "aiRiskLevel", map[string]interface{}{"Level": analysis.RiskLevel}))
	if len(analysis.CriticalPath) > 0 {
		fmt.Fprint(&response, aiMessage(lang, "aiCriticalPath", map[string]interface{}{"Path": strings.Join(analysis.CriticalPath, " → ")}))
	}
	list := func(key string, items []string) {
		if len(items) == 0 {
			return
		}
		fmt.Fprint(&response, "\n"+aiMessage(lang, key, nil))
		for _, item := range items {
			fmt.Fprint(&response, aiMessage(lang, "aiBullet", map[string]interface{}{"Item": item}))
		}
	}
	list("aiRiskFactors", analysis.RiskFactors)
	list("aiBottlenecks", analysis.Bottlenecks)
	list("aiRecommendations", analysis.Recommendations)

	return mcp.NewToolResultText(response.String()), nil
}

// GorevAIDecompose - Break complex tasks into subtasks
func (h *Handlers) GorevAIDecompose(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := aiContext(lang)
	projectID, result := h.aiProjectID(ctx, params)
	if result != nil {
		return result, nil
	}

	// Get required parameters
	taskID, result := h.toolHelpers.Validator.ValidateRequiredString(params, "task_id")
	if result != nil {
		return result, nil
	}

	// Get task details, named as every tool names one, by a full or a short ID; the
	// subtasks are proposed for its full ID
	gorev, err := h.isYonetici.GorevGetir(ctx, taskID)
	if err != nil {
		return islemHatasi(lang, "fetch", "task", err), nil
	}

	// Get optional max_depth
	maxDepth := int(aiNumber(params, "max_depth", 3))

	// Check if AI is configured
	if _, err := h.aiConfiguration(ctx, projectID); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	// Decompose task
	subtasks, err := h.aiService.DecomposeTask(ctx, projectID, gorev.ID, gorev.Title, gorev.Description, maxDepth)
	if err != nil {
		return aiFailure(lang, "error.aiDecomposeFailed", err), nil
	}

	// Format response
	if len(subtasks) == 0 {
		return mcp.NewToolResultText(i18n.TWithLang(lang, "messages.aiDecomposeEmpty", nil)), nil
	}

	var response strings.Builder
	fmt.Fprint(&response, aiMessage(lang, "aiDecomposeHeader", map[string]interface{}{"Title": gorev.Title}))
	for i, subtask := range subtasks {
		fmt.Fprintf(&response, "%d. %s\n", i+1, subtask.Title)
		if subtask.Description != "" {
			fmt.Fprint(&response, aiMessage(lang, "aiSubtaskDescription", map[string]interface{}{"Description": subtask.Description}))
		}
		if subtask.EstimatedHours > 0 {
			fmt.Fprint(&response, "   "+aiMessage(lang, "aiEstimatedHours", map[string]interface{}{"Hours": fmt.Sprintf("%.1f", subtask.EstimatedHours)}))
		}
		if len(subtask.Dependencies) > 0 {
			fmt.Fprint(&response, aiMessage(lang, "aiSubtaskDependencies", map[string]interface{}{"Dependencies": strings.Join(subtask.Dependencies, ", ")}))
		}
		response.WriteString("\n")
	}

	return mcp.NewToolResultText(response.String()), nil
}

// aiSearchOptions are the options of the task search behind the search action
func aiSearchOptions(query string, limit int) gorev.SearchOptions {
	return gorev.SearchOptions{
		Query:          query,
		UseFuzzySearch: true,
		FuzzyThreshold: 0.6,
		MaxResults:     limit,
		SortBy:         constants.SearchSortRelevance,
		SortDirection:  constants.SearchSortDescending,
	}
}

// aiSearchTasks runs the full-text search of the tasks and lists its results under
// the header of the key, with the description of a task when withDescription is set
func (h *Handlers) aiSearchTasks(ctx context.Context, lang, query string, limit int, header string, withDescription bool) (*mcp.CallToolResult, error) {
	db, err := h.isYonetici.VeriYonetici().GetDB()
	if err != nil {
		return aiFailure(lang, "error.databaseGetFailed", err), nil
	}
	response, err := gorev.NewSearchEngine(h.isYonetici.VeriYonetici(), db).Search(ctx, aiSearchOptions(query, limit))
	if err != nil {
		return aiFailure(lang, "error.searchFailed", err), nil
	}
	h.aramaKaydet(ctx, query, nil, response.TotalCount, response.QueryTime)

	var text strings.Builder
	fmt.Fprint(&text, i18n.TWithLang(lang, "messages."+header, map[string]interface{}{"Count": response.TotalCount}))
	for i, result := range response.Results {
		if i >= limit {
			break
		}
		fmt.Fprint(&text, aiMessage(lang, "aiSearchEntry", map[string]interface{}{"Index": i + 1, "Title": result.Task.Title}))
		fmt.Fprint(&text, aiMessage(lang, "aiSearchEntryStatus", map[string]interface{}{
			"Status":   i18n.TStatus(lang, result.Task.Status),
			"Priority": i18n.TPriority(lang, result.Task.Priority),
		}))
		if result.Task.DueDate != nil {
			fmt.Fprint(&text, aiMessage(lang, "aiSearchEntryDue", map[string]interface{}{"Date": result.Task.DueDate.Format("2006-01-02")}))
		}
		if withDescription && result.Task.Description != "" {
			// Truncate description for display
			desc := result.Task.Description
			if len(desc) > 100 {
				desc = desc[:100] + "..."
			}
			fmt.Fprint(&text, aiMessage(lang, "aiSubtaskDescription", map[string]interface{}{"Description": desc}))
		}
		fmt.Fprint(&text, aiMessage(lang, "aiSearchEntryID", map[string]interface{}{"Id": result.Task.ID})+"\n")
	}

	return mcp.NewToolResultText(text.String()), nil
}

// GorevAISearch runs the full-text search of gorev_search on the query. A project with an AI
// configuration gets every result with its description; without one the answer says so in its
// header. The model is not called
func (h *Handlers) GorevAISearch(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := aiContext(lang)
	projectID, result := h.aiProjectID(ctx, params)
	if result != nil {
		return result, nil
	}

	// Get query
	query, result := h.toolHelpers.Validator.ValidateRequiredString(params, "query")
	if result != nil {
		return result, nil
	}

	// Get limit
	limit := int(aiNumber(params, "limit", 10))

	// A project with an AI configuration gets the results with their descriptions
	header := "aiSearchFallbackHeader"
	configured, err := h.aiConfiguration(ctx, projectID)
	if err != nil {
		slog.Debug("The search falls back to the full-text search", "project_id", projectID, "error", err)
	}
	if configured {
		header = "aiSearchHeader"
	}

	return h.aiSearchTasks(ctx, lang, query, limit, header, header == "aiSearchHeader")
}

// GorevAIEstimate - Time estimation for tasks
func (h *Handlers) GorevAIEstimate(params map[string]interface{}) (*mcp.CallToolResult, error) {
	lang := h.extractLanguage()
	ctx := aiContext(lang)
	projectID, result := h.aiProjectID(ctx, params)
	if result != nil {
		return result, nil
	}

	// Get task parameters
	title, result := h.toolHelpers.Validator.ValidateRequiredString(params, "title")
	if result != nil {
		return result, nil
	}

	description := h.toolHelpers.Validator.ValidateOptionalString(params, "description")

	// Get tags
	var tags []string
	if tagsRaw, ok := params["tags"].([]interface{}); ok {
		for _, tag := range tagsRaw {
			if tagStr, ok := tag.(string); ok {
				tags = append(tags, tagStr)
			}
		}
	}

	// Check if AI is configured
	if _, err := h.aiConfiguration(ctx, projectID); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	// Estimate time
	estimation, err := h.aiService.EstimateTime(ctx, projectID, "", title, description, tags)
	if err != nil {
		return aiFailure(lang, "error.aiEstimateFailed", err), nil
	}

	// Format response
	var response strings.Builder
	fmt.Fprint(&response, aiMessage(lang, "aiEstimateHeader", map[string]interface{}{"Title": title}))
	fmt.Fprint(&response, aiMessage(lang, "aiEstimatedHours", map[string]interface{}{"Hours": fmt.Sprintf("%.1f", estimation.EstimatedHours)}))
	fmt.Fprint(&response, aiMessage(lang, "aiEstimateConfidence", map[string]interface{}{"Percent": fmt.Sprintf("%.0f", estimation.Confidence*100)}))
	if estimation.Reasoning != "" {
		fmt.Fprint(&response, aiMessage(lang, "aiEstimateReasoning", map[string]interface{}{"Reasoning": estimation.Reasoning}))
	}

	return mcp.NewToolResultText(response.String()), nil
}

// ============================================================================
// HELPER FUNCTIONS
// ============================================================================

// parseQueryFilters parses query strings like "durum:devam_ediyor oncelik:yuksek"
// into a filters map for advanced search
func parseQueryFilters(query string) map[string]interface{} {
	filters := make(map[string]interface{})

	// Split by spaces, but preserve quoted strings
	parts := strings.Fields(query)

	for _, part := range parts {
		// Look for "key:value" pattern
		if strings.Contains(part, ":") {
			kv := strings.SplitN(part, ":", 2)
			if len(kv) == 2 {
				key := strings.TrimSpace(kv[0])
				value := strings.TrimSpace(kv[1])

				if key != "" && value != "" {
					filters[key] = value
				}
			}
		}
	}

	return filters
}

// etkilesimKaydet records what a tool did to a task for the summary of the session
// (gorev_context). A record which cannot be written is not the failure of the tool
func (h *Handlers) etkilesimKaydet(ctx context.Context, taskID, action string) {
	if h.aiContextYonetici == nil {
		return
	}
	if err := h.aiContextYonetici.RecordInteraction(ctx, taskID, action, nil); err != nil {
		slog.Warn("Failed to record what a tool did to a task", "taskID", taskID, "action", action, "error", err)
	}
}

// recordTaskView records that a task was viewed, for the AI context (gorev_context): a
// task which is pending and held back by nothing starts. It is best effort: a failure is
// logged and must not fail the request.
func (h *Handlers) recordTaskView(ctx context.Context, taskID string) {
	if err := h.aiContextYonetici.RecordTaskView(ctx, taskID); err != nil {
		slog.Warn("Failed to record the view of a task", "taskID", taskID, "error", err)
	}
}
