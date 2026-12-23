# Kullanım Kılavuzu

> **Sürüm**: v0.18.0
> **Son Güncelleme**: 23 Aralık 2026

Bu kılavuz Gorev v0.18.0'ın günlük kullanımını anlatır; kurulum
[Kurulum Kılavuzu](../getting-started/installation.md), Docker [Docker](../../docker/README.md). Çıktılar boş bir
çalışma alanında alınmış, yanıtlar kısaltılmıştır; komutları `gorev init` çalıştırılmış proje dizininde kullanın.

## 🎯 Temel Kavramlar

**Görev** işin temel birimidir: UUID ID, başlık, açıklama, durum, öncelik, isteğe bağlı son tarih, etiketler,
proje ve üst görev. ID alan araçlar tam ID'yi ya da ilk 8 ve daha fazla karakterini kabul eder; kısa başlangıç
tek bir görevi adlandırıyorsa çalışır. **Proje** görevleri gruplar; aktif proje ayarlıyken araçlar yalnızca onun
görevleriyle çalışır ve şablondan görev için aktif proje gerekir.

| Durum | Anlamı |
|-------|--------|
| `beklemede` | Henüz başlanmamış görev |
| `devam_ediyor` | Üzerinde çalışılan görev |
| `tamamlandi` | Bitmiş görev |
| `iptal` | İptal edilmiş görev |

Tamamlanmamış görevi bekleyen görev `devam_ediyor` olamaz; açık alt görevi olan görev `tamamlandi` yapılamaz
ve istek reddedilir. `gorev_detay` `beklemede` görevi, önü açıksa `devam_ediyor` yapar ve görüntülendiğini AI
bağlamına kaydeder.

**Öncelik** `dusuk`, `orta`, `yuksek` olur; listelerde `(D)`, `(O)`, `(Y)` ile kısaltılır. **Etiket** (`tags`)
virgülle ayrılmış tek metindir; `gorev_listele` `tag=...` süzer, `gorev_search` etiketlerde de arar.
**Üst ve alt görev** bir ağaç kurar; alt görev üst görevin projesinde `beklemede` doğar, `gorev_hierarchy`
aracıyla oluşturulur, taşınır ya da gösterilir.

**Bağımlılık** iki görevi bağlar: `source_id` önce tamamlanır, `target_id` onu bekler. Varsayılan tür
`depends_on` olup `blocker`, `onceki`, `bagimli`, `blocks` da hedefi bekletir; `related` ve `iliskili` yalnızca
ilişkiyi söyler, hiçbir şeyi bekletmez. Kendine bağımlılık ve döngü reddedilir.

**Şablon** görevi doldurulmuş alanlarla oluşturur; v0.10.0'dan beri her görev şablondan doğar. Dokuz dahili
şablon Türkçe ve İngilizce çift gelir, alan adları iki dilde aynıdır: `bug`, `bug2`, `debt`, `feature`,
`performance`, `refactor`, `research`, `security`, `spike`. Zorunlu alan varsayılanı olsa bile verilir; seçim
alanı seçeneğinden birini, tarih alanı `YYYY-MM-DD` biçimini alır: [Template Sistemi](../features/template-system.md).

**Çalışma alanı** proje dizinindeki `.gorev/gorev.db` SQLite dosyasıdır; `gorev init` şemayı ve dokuz şablonu
oluşturur, tekrarı reddedilir. `GOREV_DB_PATH` başka dosya seçer: [Çoklu Çalışma Alanı](../features/multi-workspace.md).

## 💻 Komut Satırı

### Yardım ve Komut Listesi

`gorev --help` çıktısındaki komutlardan bir bölüm (`--lang` ve `GOREV_LANG` dili seçer; sürüm `gorev version`
ile okunur):

```text
Available Commands:
  init           Veritabanını başlat
  mcp            MCP araçlarını test et
  serve          MCP sunucusunu başlat
  template       Görev template'leri yönetimi
  version        Versiyon bilgisini göster
```

### Veritabanını Başlatma

```text
$ gorev init
Veritabanı başarıyla başlatıldı: /tmp/usage-agent-a83b/ws/demo/.gorev/gorev.db
```

`gorev init` tekrarı `Error: veritabanı zaten mevcut: .../.gorev/gorev.db` der. v0.18.0 derlemesi migration
`DEBUG` satırlarını standart hataya (stderr) yazar; yukarıdaki satır standart çıktıdır.

### Sunucuyu Başlatma

`gorev serve` MCP sunucusunu, REST API'yi ve Web UI'yi açar. Bayrakları: `--debug` (ayrıntılı günlük),
`--api-port` (API ve Web UI portu, varsayılan `5082`), `--no-api` (API'siz, yalnızca MCP), `--mode` (`local`
ya da `centralized`), `--db-path` (centralized modu için veritabanı yolu), global `--lang` (`tr`, `en`).

```text
$ gorev serve --no-api
🚀 Starting Gorev Server (mode: local)...
Using database: /tmp/usage-agent-a83b/ws/rehber/.gorev/gorev.db
🔗 Gorev MCP Server started (API disabled)
```

Satırlar standart hataya zaman damgasıyla yazılır. API ve Web UI aynı port üzerinden servis edilir ve API'de
oturum açma yoktur; portu güvenilmeyen ağlara güvenlik duvarıyla kapalı tutun. Veritabanı `GOREV_DB_PATH` ya
da çalışma alanı çözümlemesiyle bulunur: [Çoklu Çalışma Alanı](../features/multi-workspace.md).

### Sürüm

```text
$ gorev version
Gorev v0.18.0
Derleme Zamanı: unknown
Git Commit: unknown
```

### Template Komutları

`gorev template` dört alt komut sunar: `aliases`, `init`, `list`, `show`.

```text
$ gorev template aliases
🏷️  bug
   → Bug Raporu (Teknik)
$ gorev template list
=== Teknik ===

Bug Raporu [alias: bug]
  Başlık: 🐛 [{{module}}] {{title}}
```

`gorev template show bug` ID, takma ad, kategori, başlık şablonu, tüm alanlar (zorunlu işareti, varsayılan ve
seçenekleriyle) ve örnek açıklamayı basar; `gorev template init` eksik varsayılan şablonları oluşturur ve
`✓ Varsayılan template'ler başarıyla oluşturuldu.` yazar. `show` çıktısının başı:

```text
=== Bug Raporu ===
ID: 313d1a8b-2f80-46ed-82e4-e3378d710f62
Başlık Şablonu: 🐛 [{{module}}] {{title}}
```

### MCP Komutları

| Alt komut | Ne yapar |
|-----------|----------|
| `gorev mcp list` | Kayıtlı 27 MCP aracını açıklamalarıyla listeler |
| `gorev mcp call` | Bir aracı `key=value` çiftleriyle çağırır; `--json` ham JSON verir |
| `gorev mcp create-task` | `templateden_gorev_olustur` aracını çağırır; `--template`, `--title`, `--description`, `--priority`, `--value` |
| `gorev mcp list-tasks` | `gorev_listele` aracını çağırır; `--status`, `--all-projects`, `--limit`, `--offset` |
| `gorev mcp projects` | `proje_listele` aracını çağırır |
| `gorev mcp task-detail` | `gorev_detay` aracını çağırır; tam ID ya da kısa ID alır |

```text
$ gorev mcp list
Kullanılabilir MCP Araçları:
gorev_listele
$ gorev mcp projects
### Sprint 1
- **ID:** 32c64432-0089-42dc-a500-a7dfecf0a961
$ gorev mcp create-task --template=bug --title="Giriş düğmesi çalışmıyor"
Error: ❌ Zorunlu alanlar eksik!
Eksik alanlar: description, module, environment, steps, expected, actual
$ gorev mcp list-tasks --status beklemede
Toplam 2 görev
$ gorev mcp task-detail 65cf0574
- **ID:** 65cf0574-c525-468e-adde-d71f9f4b5862
$ gorev mcp call proje_olustur name="Sprint 1" definition="Rehber uygulaması"
✓ proje oluşturuldu: Sprint 1 (ID: 32c64432-0089-42dc-a500-a7dfecf0a961)
```

Çıktılar kısaltılmıştır. `gorev mcp create-task` dolu çağrıyla görev oluşturur (bkz. [Bug Takibi](#bug-takibi));
`gorev mcp call` parametreleri `ad=değer` alır, nesne ve dizi değerleri JSON tırnak içindedir.

## 🤖 Asistanla Çalışmak

MCP sunucusu 27 araç kaydeder: 11 temel, 7 birleşik, 4 dosya izleme ve 5 özel araç. Bir asistana doğal dille
istek verirsiniz; asistan uygun aracı kendisi çağırır. Araçların adları, parametreleri ve değerleri için
[MCP Araçları Referansı](../../api/MCP_TOOLS_REFERENCE.md) ile Türkçe karşılığı
[MCP Araçları Referansı (Türkçe)](../../../gorev-mcpserver/docs/mcp-araclari.md) sayfalarına bakın; bu kılavuz
listeyi kopyalamaz. Bir çağrıyı terminalden denemek için `gorev mcp call <araç> key=value` kullanılır.

- **Şablondan görev:** "auth modülünde, production ortamında arama kutusunun yavaşlaması için bug raporu
  oluştur." Asistan `templateden_gorev_olustur` aracını `template_id=bug` ve alan değerleriyle çağırır:

  ```text
  $ gorev mcp call templateden_gorev_olustur template_id=bug \
    values="{\"title\":\"Arama kutusu yavaş\", \"description\":\"Arama kutusu yazarken gecikiyor\", \
    \"module\":\"search\", \"environment\":\"staging\", \"steps\":\"1. Aramaya yaz\", \
    \"expected\":\"Sonuçlar hemen gelir\", \"actual\":\"2 saniye gecikiyor\", \"priority\":\"orta\"}"
  ✓ Template kullanılarak görev oluşturuldu!
  - **Başlık:** 🐛 [search] Arama kutusu yavaş
  - **ID:** 2ed4329a-7fbb-4c43-9657-2b8aa1e2d4c8
  - **Öncelik:** orta
  ```

- **Listeleme:** "Devam eden görevleri göster." `gorev_listele` aracı `status=devam_ediyor` ile çağrılır:
  `Toplam 2 görev` ve iki `[🔄]` görev, "Arama kutusu yavaş (O)" ile "Giriş düğmesi çalışmıyor (Y)".
- **Durum değişikliği:** "Arama kutusu görevini devam ediyor yap." `gorev_guncelle` aracı
  `✅ Görev güncellendi (ID: 2ed4329a-7fbb-4c43-9657-2b8aa1e2d4c8)`, `Durum: devam_ediyor` yanıtını verir;
  tamamlanmamış görevi bekleyen görevde çağrı `bu görev başlatılamaz, önce şu görevler tamamlanmalı: [...]` hatası alır.
- **Alt görev:** "Profil sayfası görevinin altına profil resmi yükleme ekle." `gorev_hierarchy` aracı
  `action=create_subtask` ile `✓ Alt görev oluşturuldu: Profil resmi yükleme (ID: 0e1b5b4b-6a9a-46e9-a841-548a1a9b457b)`
  yanıtını verir.
- **Bağımlılık:** `gorev_bagimlilik_ekle` aracı şu çağrıyla çalışır:
  `gorev mcp call gorev_bagimlilik_ekle source_id=0e1b5b4b target_id=c92065f8 connection_type=depends_on`
  Yanıt `✓ c92065f8-c36e-4c71-a75f-e4c3257b6ab4 artık 0e1b5b4b-6a9a-46e9-a841-548a1a9b457b için bekliyor
  (depends_on)` olur; hedefi başlatmak `bu görev başlatılamaz, önce şu görevler tamamlanmalı: [Profil resmi
  yükleme]` hatası alır.
- **Arama:** "Giriş kelimesini geçen görevleri ara." `gorev_search` aracı `mode=advanced` ile çağrılır; yanıt
  `Sorgu: 'giriş'`, `1 sonuç 11 ms'de bulundu`, `Bulanık arama: true` ve `- 🐛 [auth] Giriş düğmesi çalışmıyor
  (Puan: 0.91)` satırlarını yazar. `mode=nlp` doğal dil sorgusunu, `mode=history` aramaları getirir.
- **Özet ve öneriler:** "Genel durumu özetle." `ozet_goster` aracı `**Toplam Proje:** 1`, `**Toplam Görev:** 5`,
  `Beklemede: 2`, `Devam Ediyor: 3` yazar. "Sırada ne var?" isteği `gorev_suggestions` aracını çağırır; son
  tarih risklerini, sonraki aksiyonları, benzer görevleri ve şablon önerilerini listeler (`**Toplam:** 8 öneri`).
- **AI durumu:** `gorev mcp call gorev_ai action=status` yanıtı yapılandırılmamış projede
  `Project: 32c64432-0089-42dc-a500-a7dfecf0a961` ve `Configured: no` satırlarıdır.

## 🖥️ Web UI ve VS Code Extension

**Web UI**, sunucu çalışırken aynı port üzerinden (`gorev serve`, varsayılan 5082) sunulan React + TypeScript
arayüzüdür ve `/api/v1` REST API'sini kullanır. Kenar çubuğunda "Tüm Projeler", projeler, Şablonlar ve yeni görev
düğmesi vardır; modal şablon seçtirip metin, seçim ve tarih alanlarını zorunlu işaretleriyle doldurup görevi
seçili projeye ekler. Üst çubukta arama, durum ve öncelik süzgeçleri, çalışma alanı değiştirici ve
Türkçe/İngilizce dil seçici bulunur. Görev kartı başlık, açıklama, tarih, proje, etiket, bağımlılıklar ve alt
görevleri gösterir; karttan durum değişir, başlık ve durum düzenlenir ya da onayla silinir. Kayıtlı çalışma
alanı yoksa "No workspaces registered..." görünür: [Web UI Kılavuzu](../features/web-ui.md).

**VS Code extension** (sürüm 0.18.0) Activity Bar'daki Gorev bölümünde üç görünüm sunar: Görevler, Projeler,
Şablonlar. `package.json` 66 komut katkı eder: görev, proje, şablon, filtre, dışa ve içe aktarma, AI paneli
(`Gorev AI: ...`) ve hata ayıklama komutları. `gorev.connectionMode` (`auto`, `local`, `docker`, `remote`;
varsayılan `auto`), `gorev.apiHost` (`localhost`), `gorev.apiPort` (`5082`), `gorev.serverUrl`,
`gorev.serverPath` ve `gorev.workspaceId` bağlantıyı ve çalışma alanını seçer; ağaç görünümü, gruplama, sıralama
ve sürükle-bırak izinleri ayarlardan yönetilir. Ayrıntılar: [VS Code README](../../../gorev-vscode/README.tr.md).

## 🧭 Tipik Kullanım

### Sprint Planlama: Epik ve Alt Görevler

```text
$ gorev mcp call proje_olustur name="Mobil Uygulama" definition="Sprint 1 çalışmaları"
✓ proje oluşturuldu: Mobil Uygulama (ID: 438b7e3e-faf7-4f96-a241-41c6d93d8ded)
$ gorev mcp call aktif_proje action=set project_id=438b7e3e-faf7-4f96-a241-41c6d93d8ded
✓ Aktif proje ayarlandı: Mobil Uygulama
```

Epiği `feature` şablonundan, alt görevleri `gorev_hierarchy` aracıyla oluşturun:

```text
$ gorev mcp create-task --template=feature --title="Profil sayfası" --priority=orta \
    --description="Kullanıcı profil sayfası" \
    --value purpose="Profil bilgilerini güncellemek" --value users="Kayıtlı kullanıcılar" \
    --value criteria="Profil resmi değiştirilebilir"
✓ Template kullanılarak görev oluşturuldu!
- **Başlık:** ✨ Profil sayfası
- **ID:** cab644da-e4a3-4ef1-ab5c-116ea060335d
- **Öncelik:** orta
$ gorev mcp call gorev_hierarchy action=create_subtask parent_id=cab644da-e4a3-4ef1-ab5c-116ea060335d \
    title="Profil resmi yükleme" description="Profil resmi yükleme alanı" \
    priority=orta tags="frontend,ui" due_date=2026-12-30
✓ Alt görev oluşturuldu: Profil resmi yükleme (ID: 280112a5-3a5b-470f-930b-fcf894c1f65e)
$ gorev mcp call gorev_hierarchy action=create_subtask parent_id=cab644da-e4a3-4ef1-ab5c-116ea060335d \
    title="Sürüm notlarını yaz" description="Yeni sürümün notları" priority=dusuk tags="docs"
✓ Alt görev oluşturuldu: Sürüm notlarını yaz (ID: 22c269c1-e507-4aed-b0f8-5f81dbbd59aa)
```

Açık alt görev varken epiği tamamlamak reddedilir; "Sürüm notlarını yaz" görevini "Profil resmi yükleme"
görevine bağımlı yapınca sürüm notları başlayamaz, resim yükleme başlayabilir:

```text
$ gorev mcp call gorev_guncelle id=cab644da-e4a3-4ef1-ab5c-116ea060335d status=tamamlandi
Error: bu görev tamamlanamaz, önce tüm alt görevler tamamlanmalı
$ gorev mcp call gorev_bagimlilik_ekle \
    source_id=280112a5-3a5b-470f-930b-fcf894c1f65e \
    target_id=22c269c1-e507-4aed-b0f8-5f81dbbd59aa connection_type=depends_on
✓ 22c269c1-e507-4aed-b0f8-5f81dbbd59aa artık 280112a5-3a5b-470f-930b-fcf894c1f65e için bekliyor (depends_on)
$ gorev mcp call gorev_guncelle id=22c269c1-e507-4aed-b0f8-5f81dbbd59aa status=devam_ediyor
Error: bu görev başlatılamaz, önce şu görevler tamamlanmalı: [Profil resmi yükleme]
$ gorev mcp call gorev_guncelle id=280112a5-3a5b-470f-930b-fcf894c1f65e status=devam_ediyor
✅ Görev güncellendi (ID: 280112a5-3a5b-470f-930b-fcf894c1f65e)
Durum: devam_ediyor
```

### Bug Takibi

```text
$ gorev mcp create-task --template=bug --title="Giriş düğmesi çalışmıyor" \
    --description="Giriş düğmesine basınca hiçbir şey olmuyor" --priority=yuksek \
    --value module=auth --value environment=production \
    --value steps="1. Giriş sayfasını aç 2. Düğmeye bas" \
    --value expected="Ana sayfaya yönlendir" --value actual="Hiçbir şey olmuyor" \
    --value tags="bug,auth"
✓ Template kullanılarak görev oluşturuldu!
- **Başlık:** 🐛 [auth] Giriş düğmesi çalışmıyor
- **ID:** 65cf0574-c525-468e-adde-d71f9f4b5862
- **Öncelik:** yuksek
```

`gorev mcp task-detail 65cf0574` görevi görüntüler; `gorev_detay` `beklemede` görevi `devam_ediyor` yapar.

### Günlük Bakış: Bugün ve Bu Hafta Ne Bitiyor

`filter=urgent` 7 gün içinde bitenleri, `filter=overdue` vadesi geçenleri süzer; `sort=due_date_asc` en erken
tarihi önce getirir:

```text
$ gorev mcp call gorev_duzenle id=65cf0574-c525-468e-adde-d71f9f4b5862 due_date=2026-12-25
✓ görev düzenlendi: 🐛 [auth] Giriş düğmesi çalışmıyor
$ gorev mcp call gorev_listele filter=urgent sort=due_date_asc
Toplam 1 görev
=== Mobil Uygulama ===

[🔄] 🐛 [auth] Giriş düğmesi çalışmıyor (Y)
```

## 💾 Yedekleme ve Geri Yükleme

Çalışma alanını JSON dosyasına yazın; varsayılan olarak görevler, projeler, etiketler ve bağımlılıklar girer:

```text
$ gorev mcp call gorev_export output_path=/tmp/usage-agent-a83b/demo-yedek.json
✅ Dışa aktarma başarılı!
📄 **json formatında**: /tmp/usage-agent-a83b/demo-yedek.json
📊 **İstatistikler**:
- Görevler: 4
- Projeler: 1
- Etiketler: 6
- Template'ler: 0
```

Dosya yalnızca sahibince okunabilir (`-rw-------`); hedefin yanındaki geçici adla yazılıp yerine taşınır ve
başarısız dışa aktarma var olanı bozmaz. `format=csv` satır başına bir görev yazar; geri yüklemeyi yalnızca JSON
yapar. `include_templates`, `include_ai_context`, `project_filter` gibi seçenekler:
[MCP Araçları Referansı](../../api/MCP_TOOLS_REFERENCE.md).

Geri yüklemek için önce hedefte `gorev init` çalıştırın, `dry_run=true` ile inceleyip içe aktarın:

```text
$ gorev mcp call gorev_import file_path=/tmp/usage-agent-a83b/demo-yedek.json dry_run=true
🔍 **Deneme modunda analiz sonuçları**
- Dosyadaki görevler: 4
- Dosyadaki projeler: 1
$ gorev mcp call gorev_import file_path=/tmp/usage-agent-a83b/demo-yedek.json
✅ **İçe aktarma başarıyla tamamlandı**
- İçe aktarılan görevler: 4
- İçe aktarılan projeler: 1
- İçe aktarılan etiketler: 6
- İçe aktarılan template'ler: 0
```

İçe aktarma yalnızca `merge` kipini kabul eder ve verileri değiştirmez; varsayılan olarak kayıtlara yeni ID'ler
verilir ve aynı dosyanın ikinci aktarımı görevleri kopyalar. ID'leri korumak için `preserve_ids=true` verilir;
çakışan kayıtlar `conflict_resolution=skip` (varsayılan), `overwrite` ya da `prompt` ile çözülür. Eski
`~/.gorev/gorev.db` dosyasından taşıma: [Çoklu Çalışma Alanı](../features/multi-workspace.md).

## ❓ Sorun Giderme

**Görev bulunamadı.** Her çalışma alanının kendi veritabanı vardır; başka projedeki görevi istemek
`Error: görev bulunamadı: <ID>` verir. Komutu görevin dizininde çalıştırın ya da `GOREV_DB_PATH` gösterin.

**Liste kısa görünüyor.** `gorev mcp --debug list-tasks` açılan dosyayı standart hataya yazar:
`Debug: Using database: /tmp/usage-agent-a83b/ws/rehber/.gorev/gorev.db`. `gorev_listele` aktif proje
ayarlıyken yalnızca aktif projenin görevlerini listeler; tüm projeler için `all_projects=true` verin.
`gorev mcp list-tasks` ise `--all-projects` varsayılanı `true` olduğundan bütün projeleri gösterir.
Veritabanı bulunamazsa komut `~/.gorev/gorev.db` dosyasına düşebilir; çözümleme sırası ve daha fazlası
[Sorun Giderme](../getting-started/troubleshooting.md) ile
[Çoklu Çalışma Alanı](../features/multi-workspace.md) sayfalarındadır. Web UI "No workspaces registered..."
diyorsa çalışma alanını bir istemci (VS Code extension ya da `gorev mcp-proxy`) kaydetmemiştir.

Ortam değişkenlerinin tam listesi [API Referansı](../../api/api-referans.md) sayfasındadır; günlük kullanımda
`GOREV_LANG` (çıktı dili) ve `GOREV_DB_PATH` (veritabanı yolu) yeterlidir.
