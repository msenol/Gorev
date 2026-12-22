# Gorev - AI Asistanları için Görev Yönetimi

<div align="center">
  <img src="media/icon.png" alt="Gorev Logosu" width="128" height="128">

[🇺🇸 English](README.md) | [🇹🇷 Türkçe](README.tr.md)

[![Version](https://img.shields.io/badge/Version-0.18.0-blue?style=for-the-badge)](https://marketplace.visualstudio.com/items?itemName=mehmetsenol.gorev-vscode)
[![Downloads](https://img.shields.io/visual-studio-marketplace/d/mehmetsenol.gorev-vscode?style=for-the-badge)](https://marketplace.visualstudio.com/items?itemName=mehmetsenol.gorev-vscode)
[![Rating](https://img.shields.io/visual-studio-marketplace/r/mehmetsenol.gorev-vscode?style=for-the-badge)](https://marketplace.visualstudio.com/items?itemName=mehmetsenol.gorev-vscode)
[![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)](https://github.com/msenol/Gorev/blob/main/gorev-vscode/LICENSE)

**[Gorev](https://github.com/msenol/Gorev) görev sunucusu için ağaç görünümleri, şablonlar ve bir AI paneli**

> 🎉 **0.18.0 ile yeni**: bir AI paneli (OpenRouter, Anannas), Türkçe ve İngilizce dokuz şablon ve her durum
> değişikliği için tek kural. Arkasındaki sunucu 27 MCP aracı getirir; VS Code, Claude, Cursor, Windsurf ve Copilot
> aynı görevlerde çalışır.

</div>

## 🌟 Neden Gorev

- **Tek sunucu, tüm asistanlar** - Extension ile MCP araçları aynı görev veritabanını paylaşır: Claude'ın
  değiştirdiğini ağaç görünümünün bir sonraki yenilenmesi gösterir; ağaç görünümünde taşıdığınız görev Cursor için de
  taşınmıştır
- **Sınırsız hiyerarşi** - Sınırsız derinlikte alt görevler; her ana görevin satırında ilerlemesi
- **Görevi bekleten bağlantılar** - Tamamlanmamış bir görevi bekleyen görev başlamaz
- **İki dilde dokuz şablon** - `bug`, `bug2`, `debt`, `feature`, `performance`, `refactor`, `research`, `security`
  ve `spike`; Türkçe ve İngilizce
- **Yardımcı olduğu yerde AI** - Projenin görevleri hakkında sohbet, proje analizi ve süre tahmini
- **Türkçe ve İngilizce** - Komut başlıkları, ayarlar, mesajlar ve paneller VS Code'un dilini izler
- **Ayar gerektirmez** - Varsayılan bağlantı kipi sunucuyu npm paketinden başlatır

## 🚀 Başlangıç

### Kurulum

1. Extensions'i (Ctrl+Shift+X) açın, "Gorev" arayın ve kurun. Ya da terminalden:

   ```bash
   code --install-extension mehmetsenol.gorev-vscode
   ```

2. Activity Bar'daki Gorev simgesini açın. Boşken **Görevler** görünümü **Proje Oluştur** ve **Görev Oluştur**
   sunar.
3. Bir proje, ardından şablondan bir görev oluşturun.

Extension'ın başlattığı sunucu Web UI'ı da http://localhost:5082 adresinde sunar.

### Bağlantı Kipleri

`gorev.connectionMode` ayarı, extension'ın sunucuya nasıl bağlandığını belirler:

| Kip | Extension ne yapar | Gereken |
|-----|--------------------|---------|
| `auto` (varsayılan) | Sunucuyu `npx @mehmetsenol/gorev-mcp-server serve --debug` ile başlatır | Node.js ve npm |
| `local` | `gorev.serverPath` adresindeki binary'yi (ya da PATH üzerindeki `gorev`'i) `serve --debug` ile başlatır | Bir Gorev binary'si |
| `docker` | `gorev.dockerComposeFile` dosyasıyla `docker-compose` çalıştırır | Docker |
| `remote` | Çalışmakta olan bir sunucuya bağlanır | `gorev.serverUrl` ya da ana makine ve port |

REST API, `gorev.apiHost` ve `gorev.apiPort` üzerinde yanıt verir (varsayılan port 5082). Extension, başlattığı bir
sunucuyu durdurmadan önce başka istemci bağlı mi diye bakar.

### Üç Görünüm

- **Görevler** - Workspace'in tüm görevleri, seçtiğiniz gruplama ve sıralamayla
- **Projeler** - Projeler ve hangisinin aktif olduğu
- **Şablonlar** - Workspace'in şablonları; birinden görev oluşturmak için

## 🤖 AI

### AI Paneli

Panel, isteklerini sunucunun `gorev_ai` aracı üzerinden bir AI sağlayıcısına gönderir.

| Komut | Ne yapar |
|-------|----------|
| `Gorev AI: AI Yapılandır` | Aktif proje için bir sağlayıcı (OpenRouter ya da Anannas), anahtarı ve bir model saklar |
| `Gorev AI: AI Sohbeti` | Projenin görevleri hakkında bir sohbet |
| `Gorev AI: Projeyi AI ile Analiz Et` | Projenin riskleri, kritik yolu ve darboğazları |
| `Gorev AI: Görev Süresini Tahmin Et` | Bir görevin kaç saat süreceğine dair tahmin |
| `Gorev AI: AI Panelini Göster`, `Gorev AI: AI Panelini Aç / Kapat` | Paneli açar ve kapatır |

Anahtarı sunucu projeyle birlikte saklar; extension'ın hiçbir komutu onu göstermez. Status bar paneli açar ve aktif
projede bir yapılandırma olup olmadığını söyler.

### Asistanınız ve 27 Araç

Sunucu, AI asistanları için 27 araç kaydeder; MCP uyumlu her asistan aynı görevlerde çalışabilir:

| Kategori | Araçlar | Sayı |
|----------|---------|------|
| Çekirdek | Görevler, şablonlar, projeler ve görevler arası bağlantılar | 11 |
| Birleşik | Aktif proje, toplu işlemler, hiyerarşi, filtre profilleri, IDE, AI bağlamı, arama | 7 |
| Dosya izleme | Bir görev için izlenen yollar | 4 |
| Özel | Özet, öneriler, dışa aktarma, içe aktarma, AI | 5 |

```text
"Oturum formundaki doğrulama hatası için bir bug raporu görevi oluştur"
"Gecikmiş, yüksek öncelikli tüm görevleri göster"
"'Oturum formunu taşı' görevini alt görevlere ayır"
"Bu sprintin tamamlanan görevlerini CSV olarak dışa aktar"
```

Her parametre
[MCP Araçları Referansı](https://github.com/msenol/Gorev/blob/main/docs/api/MCP_TOOLS_REFERENCE.md)'nda belgelenmiştir.
`Gorev: Sunucunun Bir Aracını Çağır` sunucuya tek bir çağrı gönderir ve yanıtını gösterir.

## 🌳 Görevler

### Ağaç Görünümü

- **Gruplama** - Durum, öncelik, proje, etiket ya da son tarihe göre; ya da gruplama yok
- **Sıralama** - Başlık, öncelik, son tarih, oluşturma tarihi ya da duruma göre
- **Görünenler** - Tamamlanan görevler, boş gruplar, tüm projeler ya da yalnızca aktif proje
- **Görseller** - Ana görevler için ilerleme çubuğu, öncelik rozetleri, son tarihler, bağlantı rozetleri ve etiketler

### Sürükle ve Bırak

Bir görevi başka bir projeye ya da başka bir ana göreve taşıyın, durumunu ya da önceliğini değiştirin, ya da bağlantı
kurmak için başka bir görevin üzerine bırakın. Her bırakma türü ayarlardan kapatılabilir.

### Klavye ve Bağlam Menüsü

| Tuşlar | Nerede | Komut |
|--------|--------|-------|
| `Ctrl+Shift+G` (`Cmd+Shift+G`) | Her yerde | Hızlı Görev Oluştur |
| `Ctrl+R` (`Cmd+R`) | Görevler görünümü | Görevleri Yenile |
| `F2` | Bir görevde | Görev Başlığını Düzenle |
| `Ctrl+Alt+R` (`Cmd+Alt+R`) | Görevler görünümü | Tüm Filtreleri Temizle |
| `Ctrl+Alt+P` (`Cmd+Alt+P`) | Görevler görünümü | Tüm Projeler / Aktif Proje Arasında Geçiş |

Bir görevin bağlam menüsü ayrıntılarını, başlığını, durumunu, önceliğini ve son tarihini, bir alt görevi, yeni bir
ana görevi, bir bağlantıyı ve silinmesini sunar. Birkaç görevi seçip durumlarını birlikte değiştirebilir ya da
hepsini silebilirsiniz.

### Ağaç Görünümünün Uyduğu Kurallar

- Tamamlanmamış bir görevi bekleyen görev başlamaz
- Açık alt görevi olan görev tamamlanmaz
- Bir bağlantının kaynak görevi önce yapılır; hedef görev onu bekler

## 🔍 Arama ve Filtreler

- **Görev Ara** - Sunucunun tam metin araması: başlıklarda, açıklamalarda ve etiketlerde
- **Hızlı filtreler** - Gecikmiş, bugün biten, bu hafta biten, yüksek öncelikli, aktif proje, bir etiket
- **Filtre profilleri** - Workspace'te bir ad altında kaydedilmiş filtre takımı; `Gorev: Filtre Profillerini Göster`
  bunları listeler

## 📋 Şablonlar

Dokuz dahili şablon Türkçe ve İngilizce vardır; sunucu onları kendi dilinde listeler (`GOREV_LANG`). **Şablon
Sihirbazını Aç**, şablonun alanlarını tek tek doldurtur ve değerleri denetler; **Şablondan Hızlı Oluştur** kısa
yoludur. Her şablon ayrıntılı gösterilebilir ve dışa aktarılabilir.

## 📊 Özet, Dışa ve İçe Aktarma

- **Özet Göster** - Projelerin ilerlemesini ve son tarihlerini veren bir panel
- **Veri Dışa Aktar**, **Mevcut Görünümü Dışa Aktar**, **Hızlı Dışa Aktar** - Görevler bir JSON ya da CSV dosyasında
- **Veri İçe Aktar** - Bir JSON dışa aktarma dosyasını workspace'e okur; sihirbaz bir şey değişmeden dosyanın ne
  tuttuğunu gösterir

## 🛠️ Komutlar

Command Palette komutları `Gorev`, `Gorev AI`, `Gorev Filter` ve `Gorev Debug` altında toplar.

- **Görevler**: `Gorev: Görev Oluştur`, `Gorev: Hızlı Görev Oluştur`, `Gorev: Görev Detayını Göster`,
  `Gorev: Detaylı Düzenle`, `Gorev: Görev Başlığını Düzenle`, `Gorev: Görev Durumunu Güncelle`,
  `Gorev: Hızlı Durum Değiştir`, `Gorev: Hızlı Öncelik Değiştir`, `Gorev: Hızlı Tarih Değiştir`, `Gorev: Görev Sil`,
  `Gorev: Alt Görev Oluştur`, `Gorev: Üst Görev Değiştir`, `Gorev: Üst Görev Kaldır (Kök Görev Yap)`,
  `Gorev: Bağımlılık Ekle`, `Gorev: Görev Seç`, `Gorev: Tüm Görevleri Seç`, `Gorev: Tüm Seçimleri Kaldır`,
  `Gorev: Toplu Durum Güncelle`, `Gorev: Toplu Sil`
- **Projeler**: `Gorev: Proje Oluştur`, `Gorev: Aktif Proje Yap`, `Gorev: Projeleri Yenile`
- **Görünümler ve filtreler**: `Gorev: Görevleri Yenile`, `Gorev: Gruplama Değiştir`, `Gorev: Sıralama Değiştir`,
  `Gorev: Görevleri Filtrele`, `Gorev: Filtreyi Temizle`, `Gorev: Tüm Filtreleri Temizle`,
  `Gorev: Tamamlananları Göster/Gizle`, `Gorev: Tüm Projeler / Aktif Proje Arasında Geçiş`, `Gorev: Görev Ara`,
  `Gorev: Filtre Menüsünü Göster`, `Gorev: Filtre Profillerini Göster`, `Gorev Filter: Gecikmiş Görevleri Göster`,
  `Gorev Filter: Bugün Bitenler`, `Gorev Filter: Bu Hafta Bitenler`, `Gorev Filter: Yüksek Öncelikli Görevler`,
  `Gorev Filter: Aktif Proje Görevleri`, `Gorev Filter: Etikete Göre Filtrele`
- **Şablonlar**: `Gorev: Şablon Sihirbazını Aç`, `Gorev: Şablondan Görev Oluştur`, `Gorev: Şablondan Hızlı Oluştur`,
  `Gorev: Şablonları Yenile`, `Gorev: Varsayılan Şablonları Başlat`, `Gorev: Şablon Detayını Göster`,
  `Gorev: Şablon Dışa Aktar`
- **Özet ve veri**: `Gorev: Özet Göster`, `Gorev: Veri Dışa Aktar`, `Gorev: Mevcut Görünümü Dışa Aktar`,
  `Gorev: Hızlı Dışa Aktar`, `Gorev: Veri İçe Aktar`
- **AI**: `Gorev AI: AI Panelini Göster`, `Gorev AI: AI Panelini Aç / Kapat`, `Gorev AI: AI Yapılandır`,
  `Gorev AI: AI Sohbeti`, `Gorev AI: Projeyi AI ile Analiz Et`, `Gorev AI: Görev Süresini Tahmin Et`
- **Bağlantı ve hata ayıklama**: `Gorev: Sunucuya Bağlan`, `Gorev: Sunucudan Bağlantıyı Kes`,
  `Gorev Debug: MCP Bağlantısını Test Et`, `Gorev: Sunucunun Bir Aracını Çağır`, `Gorev Debug: Debug Modunu Aç/Kapat`,
  `Gorev Debug: Debug Loglarını Göster`, `Gorev Debug: Debug Loglarını Temizle`, `Gorev Debug: Örnek Test Verisi Yükle`,
  `Gorev Debug: Test Verisini Temizle`

## ⚙️ Ayarlar

- **Sunucu**
  `gorev.connectionMode` (`"auto"`) - Eklentinin sunucuya nasıl bağlandığı
  `gorev.serverPath` (`""`) - gorev binary'sinin yolu (local modu için)
  `gorev.dockerComposeFile` (`"./docker-compose.yml"`) - docker-compose dosyasının yolu (docker modu için)
  `gorev.serverUrl` (`""`) - Sunucunun tam adresi (ör. http://localhost:5082). Ayarlandığında apiHost ve apiPort yerine
    geçer.
  `gorev.apiHost` (`"localhost"`) - API sunucusunun ana makine adı
  `gorev.apiPort` (`5082`) - API sunucusunun portu
  `gorev.workspaceId` (`""`) - Görevleri ayıran workspace ID'si. İlk bağlantıda üretilir ve buraya kaydedilir. Yalnızca
    görevleri makineler arasında paylaşmak için elle ayarlayın.
- **Genel**
  `gorev.showStatusBar` (açık) - Durum çubuğunda Gorev durumunu göster
  `gorev.refreshInterval` (`0`) - Yenileme aralığı saniye cinsinden (otomatik yenilemeyi kapatmak için 0)
  `gorev.pagination.pageSize` (`100`) - Sayfa başına yüklenecek görev sayısı (token limit hatalarını önlemek için)
  `gorev.filterProfiles` (`{}`) - Kaydedilmiş filtre profilleri
- **Ağaç görünümü**
  `gorev.treeView.grouping` (`"status"`) - Ağaç görünümünde görevlerin nasıl gruplanacağı
  `gorev.treeView.sorting` (`"priority"`) - Gruplar içinde görevlerin nasıl sıralanacağı
  `gorev.treeView.sortAscending` (kapalı) - Görevleri artan sırada sırala
  `gorev.treeView.showCompleted` (açık) - Ağaç görünümünde tamamlanan görevleri göster
  `gorev.treeView.showEmptyGroups` (kapalı) - Ağaç görünümünde boş grupları göster
  `gorev.treeView.showAllProjects` (açık) - Varsayılan olarak tüm projelerden görevleri göster (true) veya sadece aktif
    projeden (false)
- **Bir satırın görselleri**
  `gorev.treeView.visuals.showProgressBars` (açık) - Alt görevli üst görevler için ilerleme çubukları göster
  `gorev.treeView.visuals.showPriorityBadges` (açık) - Görevlerde öncelik rozetleri göster (🔥⚡ℹ️)
  `gorev.treeView.visuals.showDueDateIndicators` (açık) - Akıllı biçimlendirme ile son tarih göstergelerini göster
  `gorev.treeView.visuals.showDependencyBadges` (açık) - Görevlerde bağımlılık rozetleri göster (🔒🔓🔗)
  `gorev.treeView.visuals.showTagPills` (açık) - Etiketleri renkli rozet olarak göster
  `gorev.treeView.visuals.progressBarStyle` (`"blocks"`) - İlerleme göstergeleri için stil
  `gorev.treeView.visuals.dueDateFormat` (`"smart"`) - Görev açıklamalarında son tarihlerin nasıl biçimlendirileceği
  `gorev.treeView.visuals.maxTagsToShow` (`3`) - Görev açıklamasında gösterilecek maksimum etiket sayısı (0 = etiketleri
    gizle)
- **Sürükle ve bırak**
  `gorev.dragDrop.allowTaskMove` (açık) - Sürükle bırak ile görev taşımaya izin ver
  `gorev.dragDrop.allowStatusChange` (açık) - Sürükle bırak ile görev durumu değiştirmeye izin ver
  `gorev.dragDrop.allowPriorityChange` (açık) - Sürükle bırak ile görev önceliği değiştirmeye izin ver
  `gorev.dragDrop.allowProjectMove` (açık) - Sürükle bırak ile görevleri projeler arası taşımaya izin ver
  `gorev.dragDrop.allowDependencyCreate` (açık) - Sürükle bırak ile görev bağımlılığı oluşturmaya izin ver
  `gorev.dragDrop.allowParentChange` (açık) - Sürükle bırak ile görev üst öğesini değiştirmeye izin ver
  `gorev.dragDrop.showDropIndicator` (açık) - Bırakma bölgeleri üzerinde sürüklerken görsel göstergeler göster
  `gorev.dragDrop.animateOnDrop` (açık) - Bıraktıktan sonra başarı animasyonu göster
- **Yenileme ve performans**
  `gorev.refreshManager.debounceDelayLow` (`2000`) - Düşük öncelikli yenilemeler için bekleme süresi (ms)
  `gorev.refreshManager.debounceDelayNormal` (`500`) - Normal öncelikli yenilemeler için bekleme süresi (ms)
  `gorev.refreshManager.debounceDelayHigh` (`100`) - Yüksek öncelikli yenilemeler için bekleme süresi (ms)
  `gorev.refreshManager.maxBatchSize` (`10`) - Tek toplu işte işlenen en çok yenileme isteği
  `gorev.refreshManager.enableBatching` (açık) - Daha iyi performans için yenileme isteklerini toplu işle
  `gorev.refreshManager.enableDeduplication` (açık) - Benzer yenileme isteklerinin tekrarını önle
  `gorev.performance.enableMonitoring` (açık) - Eklentinin işlemlerini günlükte süresiyle yazar ve bir saniyeden uzun
    sürenleri uyarır
- **Hata ayıklama**
  `gorev.debug.useWrapper` (kapalı) - MCP iletişimini loglamak için debug wrapper kullan
  `gorev.debug.logPath` (`"/tmp/gorev-debug"`) - Debug log dizini yolu
  `gorev.debug.serverTimeout` (`30000`) - Sunucu yanıt zaman aşımı milisaniye cinsinden

## 🔧 Sorun Giderme

**Sunucu başlamıyorsa** (`auto` kipi Node.js ister):

```bash
node --version
npx @mehmetsenol/gorev-mcp-server@latest --version
```

- `Gorev Debug: MCP Bağlantısını Test Et` komutunu çalıştırın ve Output panelindeki **Gorev** kanalını okuyun
- `gorev.debug.logPath`, `gorev.debug.serverTimeout` ve `gorev.debug.useWrapper`, extension'ın günlüğünü biçimlendirir;
  `Gorev Debug: Debug Modunu Aç/Kapat`, `Gorev Debug: Debug Loglarını Göster` ve
  `Gorev Debug: Debug Loglarını Temizle` üzerinde çalışır
- `remote` kipinde sunucu çoktan çalışıyor olmalıdır; `local` kipinde `gorev.serverPath` bir binary adı

## 📚 Kaynaklar

- [Ana depo](https://github.com/msenol/Gorev) - Sunucu, belgeleri ve changelog
- [MCP Araçları Referansı](https://github.com/msenol/Gorev/blob/main/docs/api/MCP_TOOLS_REFERENCE.md) - 27 araç
- [REST API Referansı](https://github.com/msenol/Gorev/blob/main/docs/api/rest-api-reference.md) - 37 endpoint
- [Kurulum kılavuzu](https://github.com/msenol/Gorev#-installation) - Extension olmadan sunucu
- [Sorun izleyici](https://github.com/msenol/Gorev/issues) - Hata raporları ve istekler

## 📄 Lisans

MIT - [LICENSE](https://github.com/msenol/Gorev/blob/main/gorev-vscode/LICENSE).

## 🙏 Teşekkürler

- **MCP Protokolü** - Asistanların ortak dili için
- **SQLite FTS5** - Tam metin arama için
- **VS Code API** - Editör entegrasyonu için

---

<div align="center">

**Hemen deneyin:** [VS Code Marketplace'den kurun](https://marketplace.visualstudio.com/items?itemName=mehmetsenol.gorev-vscode)

</div>
