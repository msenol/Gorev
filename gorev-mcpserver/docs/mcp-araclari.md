# MCP Araçları Referansı - v0.19.0

Kayıt defterinin (registry) kaydettiği **27 MCP aracı** için eksiksiz referans: 11 temel, 7 birleşik, 4 dosya izleme
ve 5 özel araç.

**Son Güncelleme:** 29 Aralık 2026 | **Sürüm:** v0.19.0

Kayıt defteri (`internal/mcp/tool_registry.go`) her aracın şemasını tanımlar. Bu referans, İngilizce referansın
([`docs/api/MCP_TOOLS_REFERENCE.md`](../../docs/api/MCP_TOOLS_REFERENCE.md)) Türkçe karşılığıdır: parametreleri
şemanın adlarıyla ve enum'larının değerleriyle anlatır; her bilgi İngilizce referansla aynıdır. `internal/mcp`
paketteki bir test (`TestToolDocumentsAgreeWithTheRegistry`) bu belgeyi, İngilizce referansı ve kullanıcı
kılavuzunu kayıt defteriyle karşılaştırır.

Bir işleyicinin (handler) okuduğu ama şemanın bildirmediği bir parametre varsa, araçta **Şemanın bildirmediği
parametreler** başlığıyla ayrıca yazılıdır: sunucu bir çağrıyı şemaya göre denetlemez, bu yüzden istemci parametreyi
gönderirse çalışır.

---

## 📋 Araç Kategorileri

### TEMEL ARAÇLAR (11)

1. `gorev_listele` - Görevleri listele ve filtrele
2. `gorev_detay` - Detaylı görev bilgisi göster
3. `gorev_guncelle` - Görevin durumunu ve önceliğini güncelle
4. `gorev_duzenle` - Görev içeriğini düzenle
5. `gorev_sil` - Güvenlik kontrolleriyle görev sil
6. `template_listele` - Kullanılabilir şablonları listele
7. `templateden_gorev_olustur` - Şablondan görev oluştur
8. `proje_olustur` - Yeni proje oluştur
9. `proje_listele` - Projeleri görev sayılarıyla listele
10. `proje_gorevleri` - Bir projenin görevlerini göster
11. `gorev_bagimlilik_ekle` - Görevler arası bağlantı kur

### BİRLEŞİK ARAÇLAR (7)

Birden fazla özel aracın yerini `action` ya da `operation` parametresiyle alan tek işleyiciler.

1. `aktif_proje` - Aktif proje yönetimi (set|get|clear)
2. `gorev_bulk` - Toplu işlemler (transition|tag|update)
3. `gorev_hierarchy` - Görev hiyerarşisi işlemleri (create_subtask|change_parent|show)
4. `gorev_filter_profile` - Filtre profili yönetimi (save|load|list|delete)
5. `gorev_ide` - IDE uzantısı yönetimi (detect|install|uninstall|status|update)
6. `gorev_context` - AI bağlamı yönetimi (set_active|get_active|recent|summary)
7. `gorev_search` - Görev arama (nlp|advanced|history)

### Dosya İzleme Araçları (4)

1. `gorev_file_watch_add` - İzlenecek dosya ekle
2. `gorev_file_watch_remove` - İzleme listesinden dosya kaldır
3. `gorev_file_watch_list` - İzleme listesini göster
4. `gorev_file_watch_stats` - Dosya izleme istatistikleri

### ÖZEL ARAÇLAR (5)

1. `ozet_goster` - Çalışma alanı özetini göster
2. `gorev_suggestions` - Çalışma alanından yapılacaklar için öneriler al
3. `gorev_export` - Görevleri JSON ya da CSV dosyasına yaz
4. `gorev_import` - Dışa aktarılmış bir dosyayı çalışma alanına oku
5. `gorev_ai` - Yapay zeka işlemleri (configure|chat|suggest|analyze|decompose|search|estimate|status)

> **Şablon takma adları:** yerleşik şablonlar `bug`, `feature`, `debt`, `research`, `bug2`, `spike`, `performance`,
> `security` ve `refactor` takma adlarıyla çağrılır (bkz. `templateden_gorev_olustur`)
>
> **Görev ID'leri:** görevin ID'sini alan her araç, görevin ID'sini (`gorev_listele` ve `gorev_detay` bunu
> gösterir) ya da ilk 8 ya da daha fazla karakterini alır; kısa bir başlangıç yalnızca tek bir görev başlıyorsa
> görevi adlandırır. Birden çok görevin başlangıcı olan bir ID, o görevleri adlandırarak reddedilir; hiçbir
> görevin değilse görev bulunamadı sayılır. Aracın yazdığı ve yanıtladığı her şey görevi tam ID'siyle adlandırır

---

## 🔧 Detaylı Araç Spesifikasyonları

### TEMEL ARAÇLAR

#### 1. gorev_listele

Görevleri filtreler ve hiyerarşik bir ağaç olarak listeler.

**Parametreler**:

- `status` (opsiyonel): Durum filtresi (beklemede|devam_ediyor|tamamlandi|iptal)
- `sort` (opsiyonel): Son tarihe göre sıralama (due_date_asc|due_date_desc), en erken ya da en geç son tarih önce.
  Son tarihi olmayan görev `due_date_asc` ile başta, `due_date_desc` ile sonda gelir. Verilmezse görevler
  oluşturulma sırasına göre, en yeni önce gelir
- `filter` (opsiyonel): Hızlı filtre (urgent|overdue): 7 gün içinde teslim, ya da vadesi geçmiş
- `tag` (opsiyonel): Etiket adına göre filtrele
- `all_projects` (opsiyonel): boolean; `true` ise tüm projelerin görevleri, `false` ya da verilmezse yalnızca aktif
  projenin görevleri, aktif proje varsa
- `limit` (opsiyonel): Döndürülecek en fazla kök görev (varsayılan: 50, en çok 200)
- `offset` (opsiyonel): Sayfalama için atlanan kök görev sayısı (varsayılan: 0)

Değerleri dışında bir `status`, `sort` ya da `filter` reddedilir.

**Çıktı:** Kök görev başına bir ağaç, alt görevleriyle. Her görev bir durum simgesi, başlığı ve önceliği (`yuksek`,
`orta` ya da `dusuk`, kısaltılmış), sonra açıklaması, son tarihi, etiketleri, kaç görevi beklediği ve tam ID'si ile
gösterilir. İlk satırda kaç kök görev olduğu yazar. Sayfalama kök görevlere uygulanır; alt görevler üst görevleriyle
birlikte gösterilir. Bir yanıt yaklaşık 20.000 karakterde kalır: sonraki görev sığmazsa, yanıt kaç görevin
gösterilmediğini söyler.

`status`, `filter` ya da `tag` ile seçilen bir alt görev üst görevinin altında, o da kendi üst görevinin
altında, kök göreve kadar gösterilir; bu üst görevlerin kendileri seçilmemiş olsa da. Yalnız alt görevi için
listelenen kök görevler, seçilen görevlerden sonra gelir.

**Örnek:**

```json
{
  "status": "devam_ediyor",
  "all_projects": false,
  "limit": 20
}
```

---

#### 2. gorev_detay

Bir görevin detaylı bilgilerini gösterir.

**Parametreler**:

- `id` (zorunlu): Görevin ID'si

**Çıktı**:

- Görevin başlığı
- ID, durum, öncelik, oluşturma ve güncelleme zamanı
- Projesinin adı ve varsa üst görevinin başlığı
- Son tarihi ve etiketleri
- Kaç görevi beklediği, kaçının tamamlanmadığı ve kaç görevin onu beklediği
- Açıklaması
- Görevin bağlantıları: beklediği görevler, her biri tamamlanmış olup olmadığını söyleyen bir imiyle; onu bekleyen
  görevler; ilgili görevler (bkz. `gorev_bagimlilik_ekle`)
- Görev `beklemede` durumundaysa ve tamamlanmamış bir bağlantısı varsa bir uyarı

Çağrı, görevin görüntülendiğini AI bağlamı için kaydeder (bkz. `gorev_context`).
`beklemede` durumundaki bir görev, tamamlanmamış bir görevi beklemiyorsa, görüntülendiğinde
`devam_ediyor` durumuna geçer.

**Örnek:**

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000"
}
```

---

#### 3. gorev_guncelle

Bir görevin durumunu ve/veya önceliğini günceller.

**Parametreler**:

- `id` (zorunlu): Görevin ID'si
- `status` (opsiyonel): Yeni durum (beklemede|devam_ediyor|tamamlandi|iptal)
- `priority` (opsiyonel): Yeni öncelik (dusuk|orta|yuksek)

**Not:** `status` ya da `priority`'den en az biri verilmelidir. Verilen ama boş bir durum reddedilir.

**Doğrulama:**

- `beklemede` durumundaki bir görev, beklediği bir görev `tamamlandi` olana kadar `devam_ediyor` durumuna geçirilemez
- Alt görevlerinden biri `tamamlandi` değilken görev `tamamlandi` yapılamaz

**Örnekler:**

```json
// Yalnızca durumu güncelle
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "status": "devam_ediyor"
}

// Yalnızca önceliği güncelle
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "priority": "yuksek"
}

// Her ikisini birden güncelle
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "status": "devam_ediyor",
  "priority": "yuksek"
}
```

---

#### 4. gorev_duzenle

Bir görevin içeriğini düzenler.

**Parametreler**:

- `id` (zorunlu): Görevin ID'si
- `title` (opsiyonel): Yeni başlık. Boş başlık yok sayılır
- `description` (opsiyonel): Yeni açıklama (markdown desteklenir). Boş metin açıklamayı siler
- `priority` (opsiyonel): Yeni öncelik (dusuk|orta|yuksek)
- `due_date` (opsiyonel): Yeni son tarih (YYYY-MM-DD). Boş metin son tarihi siler
- `project_id` (opsiyonel): Görevin taşınacağı proje

**Not:** En az bir alan verilmelidir. Üç değerden biri olmayan bir `priority` reddedilir ve görev olduğu gibi kalır.

**Örnek:**

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "Güncellenmiş görev başlığı",
  "priority": "yuksek",
  "due_date": "2026-12-31"
}
```

---

#### 5. gorev_sil

Güvenlik kontrolleriyle görev siler.

**Parametreler**:

- `id` (zorunlu): Görevin ID'si
- `confirm` (zorunlu): boolean; `true` olmalıdır, başka her değer reddedilir

**Güvenlik kontrolleri:**

- Alt görevleri olan görev silinemez (önce alt görevler silinir)
- Görevin tüm bağlantıları kaldırılır
- Onay, yanlışlıkla silmeyi engeller

**Örnek:**

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "confirm": true
}
```

---

#### 6. template_listele

Kullanılabilir görev şablonlarını listeler.

**Parametreler**:

- `category` (opsiyonel): Yalnızca bu kategorideki şablonlar; kategori sürecin dilinde yazılır (`GOREV_LANG`,
  `--lang`), örneğin `Teknik` ya da `Technical`

**Çıktı:** Şablonlar kategorilerine göre gruplandırılır. Her şablonda:

- Adı, ID'si ve varsa takma adı
- Açıklaması ve başlık şablonu
- Alanları: ad, tip (text, select ya da date), zorluğu, varsayılanı ve seçenekleri

**Örnek:**

```json
{
  "category": "Teknik"
}
```

---

#### 7. templateden_gorev_olustur

Şablon kullanarak görev oluşturur.

**Parametreler**:

- `template_id` (zorunlu): Şablonun ID'si ya da takma adı. Yerleşik şablonlar `bug`, `feature`, `debt`, `research`,
  `bug2`, `spike`, `performance`, `security` ve `refactor` takma adlarıyla çağrılır
- `values` (zorunlu): Şablonun zorunlu her alanı için bir değer tutan nesne. Alan adları `template_listele`'in
  gösterdiği adlardır ve her dilde aynıdır; `select` alanı seçeneklerinden birini alır. Zorunlu bir alan,
  yerleşik her şablonda `priority` olduğu gibi varsayılanı olsa da verilir; zorunlu olmayan bir alan
  verilmezse varsayılanı kullanılır, varsayılanı yoksa boş değer alır; böylece görevde yer tutucu kalmaz

Değerler arasında `priority`, `due_date`, `tags` ya da `project_id` adlı biri göreve önceliğini, bitiş tarihini,
etiketlerini ya da projesini verir; şablonda bu adda bir alan olmasa bile: yerleşik şablonların ilk üç adda alanları
vardır. Başka adlı bir tarih alanı görevin metninde kalır.

Görev, bir `project_id` değerinin adlandırdığı projeye gider; böyle bir değer yoksa aktif projeye. Aktif proje de yoksa
çağrı başarısız olur.

**Şemanın bildirmediği parametreler:** işleyici değerleri `degerler` adıyla da okur.

**Hatalar:** çalışma alanında olmayan bir şablon; eksik ya da boş bir zorunlu alan (yanıtta zorunlu alanların
listesi ve bir örnek gelir); seçeneklerinden olmayan bir `select` değeri; `YYYY-MM-DD` biçiminde
olmayan bir tarih.

**Örnek:**

```json
{
  "template_id": "bug",
  "values": {
    "title": "Login butonu çalışmıyor",
    "description": "Kullanıcı giriş sayfasında login butonu tıklamaya yanıt vermiyor",
    "module": "auth",
    "environment": "production",
    "steps": "1. Login sayfasına git 2. Email ve şifre gir 3. Login butonuna tıkla",
    "expected": "Kullanıcı ana sayfaya yönlendirilmeli",
    "actual": "Hiçbir şey olmuyor",
    "priority": "yuksek",
    "tags": "bug,auth"
  }
}
```

---

#### 8. proje_listele

Tüm projeleri listeler.

**Parametreler**: Zorunlu değil

**Çıktı:** Proje başına adı, ID'si, varsa açıklaması, oluşturma tarihi ve kaç görev tuttuğu.

---

#### 9. proje_olustur

Yeni proje oluşturur.

**Parametreler**:

- `name` (zorunlu): Proje adı
- `definition` (opsiyonel): Proje açıklaması

**Şemanın bildirmediği parametreler:** işleyici bu ikisini `isim` ve `tanim` adlarıyla da okur.

**Örnek:**

```json
{
  "name": "Mobil Uygulama Yenileme",
  "definition": "Mobil uygulamanın arayüz ve kullanıcı deneyiminin baştan tasarlanması"
}
```

---

#### 10. proje_gorevleri

Bir projenin görevlerini duruma göre gruplandırarak listeler.

**Parametreler**:

- `project_id` (zorunlu): Projenin ID'si
- `limit` (opsiyonel): Döndürülecek en fazla görev (varsayılan: 50)
- `offset` (opsiyonel): Sayfalama için atlanan görev sayısı (varsayılan: 0)

**Şemanın bildirmediği parametreler:** işleyici proje ID'sini `proje_id` adıyla da okur.

**Çıktı:** Projenin görevleri `devam_ediyor`, `beklemede`, `tamamlandi`, `iptal` sırasıyla, her biri tek satırda
başlığı, önceliği, açıklaması, son tarihi ve ID'sinin ilk 8 karakteriyle. Diğer araçlar bu karakterleri, başka hiçbir
görev bunları paylaşmıyorsa, alır (bkz. Görev ID'leri). Son görevden sonraki bir sayfa `Daha fazla görev yok`
yanıtını verir

**Örnek:**

```json
{
  "project_id": "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
  "limit": 30
}
```

---

#### 11. gorev_bagimlilik_ekle

İki görevi bağlar: `source_id` görevi önce tamamlanır, `target_id` görevi onu bekler.

**Parametreler**:

- `source_id` (zorunlu): Önce tamamlanması gereken görevin ID'si; işleyici referansın eski adı olan
  `bagli_gorev_id`'yi de kabul eder
- `target_id` (zorunlu): Başka bir görevi bekleyen görevin ID'si; işleyici `gorev_id`'yi de kabul eder
- `connection_type` (opsiyonel): Bağlantı türü (depends_on|related|iliskili|blocker); işleyici `baglanti_tipi`'ni de
  kabul eder. Varsayılan `depends_on`. Yeni bir bağlantı, bu modelden önce yazılmış üç türle de kurulabilir:
  `onceki`, `bagimli` ve `blocks`. Başka her tür reddedilir

**Bir bağlantının anlamı:** kaynak görev önce yapılır, hedef görev onu bekler. `related` ya da `iliskili` türünde
bir bağlantı yalnızca iki görevin ilgili olduğunu söyler: hiçbir şeyi bekletmez. Başka her türdeki bağlantı hedefi
bekletir; kaynak `tamamlandi` olana kadar `devam_ediyor` durumuna geçemez. Bu modelden önce yazılmış türler
(`onceki`, `bagimli`, `blocks`) için de kural aynıdır: eskiden yalnızca `onceki` bekletirdi, şimdi ilişki dışında
her tür bekletir. Çalışma alanında bulunan bir bağlantı, türü ne olursa olsa, sunucunun bilmediği bir tür olsa bile,
bu kuralla okunur.

**Yanıtlar:** `✓ <hedef> artık <kaynak> için bekliyor (<tür>)`, ilişki için `✓ <kaynak> ve <hedef> bağlandı (<tür>)`

**Hatalar:** sunucunun tanımadığı bir tür; yanıt türü ve bir bağlantının kurulabileceği türleri adlandırır. Bir
görevin kendisi için beklemesi; hiçbir görevin başlatılamayacağı bir daire kapatacak bağlantı (daire aranırken
ilişki izlenmez); çalışma alanında olmayan bir görev. Her biri çağıranın hatasıdır: araç bunu bir araç sonucu
olarak yanıtlar ve hiçbir şey saklanmaz. Çalışma alanında bulunan bir bağlantı olduğu gibi bırakılır ve ilk
seferdeki gibi yanıtlanır.

**Örnek:**

```json
{
  "source_id": "def67890",
  "target_id": "abc12345",
  "connection_type": "blocker"
}
```

---

### BİRLEŞİK ARAÇLAR

#### 12. aktif_proje

Aktif projeyi yönetir (3 işlemli birleşik işleyici).

**Parametreler**:

- `action` (zorunlu): (set|get|clear)
- `project_id` (`set` için zorunlu): Aktif yapılacak projenin ID'si; işleyici `proje_id`'yi de kabul eder

**İşlemler:**

- **set**: Aktif projeyi ayarlar. Proje var olmalı
- **get**: Aktif projeyi ID'si, açıklaması ve kaç görev tuttuğuyla, ya da aktif proje olmadığını gösterir
- **clear**: Aktif proje ayarını kaldırır

**Örnekler:**

```json
// Aktif projeyi ayarla
{
  "action": "set",
  "project_id": "6ba7b810-9dad-11d1-80b4-00c04fd430c8"
}

// Aktif projeyi göster
{
  "action": "get"
}

// Aktif proje ayarını kaldır
{
  "action": "clear"
}
```

---

#### 13. gorev_hierarchy

Görev hiyerarşisini yönetir (3 işlemli birleşik işleyici).

**Parametreler**:

- `action` (zorunlu): (create_subtask|change_parent|show)
- `task_id` (`change_parent` için zorunlu): Taşınacak görevin ID'si. `show` da görevi burada alır
- `parent_id` (`create_subtask` için zorunlu): Üst görevin ID'si. `change_parent` yeni üst görevi burada alır;
  boş ya da verilmezse kök seviye. `show` da gösterilecek görevi burada alır
- `title` (`create_subtask` için zorunlu): Alt görevin başlığı
- `description` (`create_subtask` için opsiyonel): Alt görevin açıklaması
- `priority` (`create_subtask` için opsiyonel): Alt görevin önceliği (dusuk|orta|yuksek); verilmezse `orta`
- `due_date` (`create_subtask` için opsiyonel): Alt görevin son tarihi (YYYY-MM-DD)
- `tags` (`create_subtask` için opsiyonel): Alt görevin etiketleri, etiketlerin virgülle ayrıldığı tek bir metin

**İşlemler:**

- **create_subtask**: Üst görevin altına, onun projesinde, `beklemede` durumunda bir alt görev oluşturur. Üç değerden
  biri olmayan bir `priority` reddedilir ve alt görev oluşturulmaz
- **change_parent**: Görevi `parent_id` altına, boş ya da verilmezse kök seviyeye taşır. Yeni üst görev var olmalı;
  görevin kendisi ya da alt görevlerinden biri olamaz ve görevle aynı projede olmalıdır. Aracın önceki sürümündeki
  adlar olan `gorev_id` (görev için) ve `new_parent_id` (yeni üst görev için) takma ad olarak okunur: bildirilen ad
  değer içerdiğinde o, yoksa takma adı okunur
- **show**: Görevin hiyerarşisini gösterir: üstündeki görevler, kaç alt görevi olduğu ve kaçının tamamlanmış,
  devam ediyor ya da beklemede olduğu, tamamlanma yüzdesi ve doğrudan alt görevleri

**Örnekler:**

```json
// Alt görev oluştur
{
  "action": "create_subtask",
  "parent_id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "Login doğrulamasını ekle",
  "description": "Login formuna istemci tarafı doğrulama ekle"
}

// Üst görevi değiştir
{
  "action": "change_parent",
  "task_id": "7c9e6679-7425-40de-944b-e07fc1f90ae7",
  "parent_id": "550e8400-e29b-41d4-a716-446655440000"
}

// Hiyerarşiyi göster
{
  "action": "show",
  "parent_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

---

#### 14. gorev_bulk

Birden fazla görevde tek seferde işlem yapar.

**Parametreler**:

- `operation` (zorunlu): (transition|tag|update)
- `ids` (zorunlu): Görevlerin ID'lerinin dizisi
- `data` (zorunlu): İşleme ait alanlar. Her işlemin ona ihtiyacı var; olmadan işlem reddedilir

`data`'nın alanları işleme göre değişir.

**İşlem: update** her görevi aynı alanlarla günceller. `data` şu alanları alır: `status` (dört durumdan biri),
`priority` (dusuk, orta, yuksek), `title` (boş olamaz), `description` ve `due_date` (YYYY-MM-DD). Başka adlı bir
alan hiçbir şeyi değiştirmez; geçersiz bir değer her görev için başarısız sayılır.

Alanlar arasında bir `status` varsa her görev, `gorev_guncelle`'deki durum geçişi kurallarından geçer:
`beklemede` durumundaki bir görev, beklediği bir görev `tamamlandi` olana kadar `devam_ediyor` durumuna
geçirilemez; alt görevlerinden biri `tamamlandi` değilken görev `tamamlandi` yapılamaz. Böyle bir görev,
nedeniyle birlikte başarısızlar arasında sayılır; öteki görevler değişir.

```json
{
  "operation": "update",
  "ids": ["550e8400-e29b-41d4-a716-446655440000", "7c9e6679-7425-40de-944b-e07fc1f90ae7"],
  "data": {
    "priority": "yuksek",
    "status": "devam_ediyor"
  }
}
```

**İşlem: transition** her görevi yeni bir duruma geçirir. `data` şu alanları alır: `status` (zorunlu, dört durumdan
biri; işleyici `new_status`'u da kabul eder) ve boolean `force` (bağımlılık denetimini atla), `check_dependencies`
ve `dry_run` (rapor ver, hiçbir şeyi değiştirme). Verilmezlerse hepsi `false`'tur.

```json
{
  "operation": "transition",
  "ids": ["550e8400-e29b-41d4-a716-446655440000", "7c9e6679-7425-40de-944b-e07fc1f90ae7"],
  "data": {
    "status": "devam_ediyor",
    "force": false,
    "check_dependencies": true,
    "dry_run": false
  }
}
```

**İşlem: tag** etiket ekler, kaldırır ya da değiştirir. `data` şu alanları alır: `tags` (zorunlu, etiket adları
dizisi) ve `operation` ile verilen etiket işlemi (add|remove|replace; işleyici `tag_operation`'ı da kabul eder,
verilmezse `add`'dir), ayrıca boolean `dry_run`.

```json
{
  "operation": "tag",
  "ids": ["550e8400-e29b-41d4-a716-446655440000", "7c9e6679-7425-40de-944b-e07fc1f90ae7"],
  "data": {
    "tags": ["frontend", "acil"],
    "operation": "add",
    "dry_run": false
  }
}
```

**Yanıtlar:** kaç görevin işlendiği, kaçının başarılı olduğu, başarısız olduğu ya da uyarı aldığı, ne kadar sürdüğü ve
başarıyla başarısız görevler, her başarısızlığın nedeniyle.

---

#### 15. gorev_filter_profile

Çalışma alanının filtre profillerini kaydeder, yükler, listeler ya da siler. Profil, bir adla `filter_profiles`
tablosunda saklanan bir arama filtresi kümesidir; görevler gibi çalışma alanına bağlıdır: bir çalışma alanında
kaydedilen profil başka çalışma alanında listelenmiyor.

**Parametreler**:

- `action` (zorunlu): (save|load|list|delete)
- `name` (`save` için zorunlu): profilin adı. Bu adda bir profil çalışma alanında varsa yerinde güncellenir;
  yoksa oluşturulur
- `filters` (`save` için zorunlu): profilin tuttuğu filtreler. `gorev_search`'ün uyguladığı filtrelerdir, her biri
  bir metin: `durum` (beklemede, devam_ediyor, tamamlandi, iptal), `oncelik` (dusuk, orta, yuksek), `proje_id`,
  `etiket`, `son_tarih` (today, tomorrow, this_week, overdue, upcoming, no_date). En az bir filtre gerekli
- `description` (`save` için opsiyonel): profilin açıklaması
- `profile_id` (`load`, `delete`): profilin ID'si
- `profile_name` (`load`, `delete`): profilin adı, `profile_id` yerine. Sayı olan bir metin ID'yi adlandırır

**Yanıtlar**:

- `save` ve `load`: profil ID'si, adı, açıklaması, `gorev_search`'ün `mode=advanced` ile `filters` olarak aldığı
  JSON nesnesi biçimindeki filtreleri ve kaç kez yüklendiğiyle birlikte. `load` kullanımı sayar
- `list`: çalışma alanındaki profiller, aynı ayrıntılarla
- `delete`: silinen profilin adı ve ID'si

**Hatalar:** çalışma alanında olmayan bir profil bulunamaz; `gorev_search`'ün kabul etmediği filtreler (bilinmeyen
bir anahtar, metin olmayan bir değer, var olmayan bir durum, öncelik ya da son tarih filtresi) çağıranın hatasıdır
ve hiçbir şey saklanmaz.

**Örnek:**

```json
// Filtre profili kaydet
{
  "action": "save",
  "name": "acil-gorevlerim",
  "description": "Önce yapılması gerekenler",
  "filters": {
    "durum": "beklemede",
    "oncelik": "yuksek"
  }
}

// Profil ID'siyle ya da adıyla yükle
{
  "action": "load",
  "profile_id": "5"
}
{
  "action": "load",
  "profile_name": "acil-gorevlerim"
}

// Filtre profilini sil
{
  "action": "delete",
  "profile_name": "acil-gorevlerim"
}
```

**Bir `load` yanıtı**:

```text
✅ Filtre profili yüklendi: acil-gorevlerim (ID: 5)

- **ID:** 5
- **Ad:** acil-gorevlerim
- **Açıklama:** Önce yapılması gerekenler
- **Filtreler:** {"durum":"beklemede","oncelik":"yuksek"}
- **Kullanım sayısı:** 1
💡 **Kullanım:** `gorev_search` ile `mode=advanced` ve `filters={"durum":"beklemede","oncelik":"yuksek"}`
```

Yanıt sürecin dilini izler (`GOREV_LANG`, `--lang`).

---

#### 16. gorev_ide

Sunucunun çalıştığı makinedeki IDE'lere Gorev uzantısını kurar, kaldırır, günceller ve durumunu gösterir.

**Parametreler**:

- `action` (zorunlu): (detect|install|uninstall|status|update)
- `ide_type` (şemada opsiyonel): (vscode|cursor|windsurf|all). `install` ve `update` için gerekli, `all` tespit
  edilen tüm IDE'ler demek; `uninstall` için `vscode`, `cursor` ya da `windsurf`'dan biri gerekli ve `all`
  reddedilir; `detect` ve `status` yok sayar
- `extension_id` (`uninstall` için opsiyonel): Kaldırılacak uzantı; verilmezse Gorev uzantısı

**İşlemler:**

- **detect**: Makinede tespit edilen IDE'ler; her biri türü, çalıştırılabilir dosyası, yapılandırma ve uzantı
  yollarıyla, ya da hiçbir IDE tespit edilmediği
- **install**: GitHub'dan sorulan en son sürüm, seçilen IDE'ye ya da tespit edilen tüm IDE'lere kurulur: sürüm ve
  IDE başına başarılı olup olmadığı
- **uninstall**: Uzantı IDE'den kaldırılır
- **status**: Tespit edilen her IDE için uzantının kurulu olup olmadığı ve sürümü, en son sürümden eski olup
  olmadığı. En son sürüm GitHub'dan sorulur; ağ yoksa rapor onsuz devam eder
- **update**: En son sürüm, IDE'deki sürümün üzerine kurulur; yanıtı `install` ile aynıdır

**Örnek:**

```json
{
  "action": "install",
  "ide_type": "all"
}
```

---

#### 17. gorev_context

AI oturumunun çalıştığı görevi yönetir.

**Parametreler**:

- `action` (zorunlu): (set_active|get_active|recent|summary)
- `task_id` (`set_active` için zorunlu): Aktif yapılacak görevin ID'si
- `limit` (`recent` için opsiyonel): Kaç görev gösterileceği (varsayılan: 5)

**İşlemler:**

- **set_active**: Oturumun aktif görevini ayarlar ve görevin görüntülendiğini kaydeder.
  `beklemede` durumundaki bir görev, tamamlanmamış bir görevi beklemiyorsa, aktif görev
  yapıldığında `devam_ediyor` durumuna geçer
- **get_active**: Aktif görev; durumu, önceliği ve projesi ile açıklamasıyla, ya da aktif görev olmadığı
- **recent**: Oturumun en son uğraştığı görevler
- **summary**: Aktif görev, çalışılan proje, oturumun oluşturduğu, güncellediği ve tamamladığı görevler, sıradaki
  görevler ve engelleyen görevler

**Örnek:**

```json
{
  "action": "set_active",
  "task_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

---

#### 18. gorev_search

Görevleri doğal dil, gelişmiş filtreler ya da arama geçmişiyle arar.

**Parametreler**:

- `mode` (zorunlu): (nlp|advanced|history)
- `query` (opsiyonel): arama metni; `nlp` modunda zorunlu, `advanced` modunda isteğe bağlı
- `filters` (opsiyonel): gelişmiş modda uygulanan filtreler, her biri bir metin: `durum`, `oncelik`, `proje_id`,
  `etiket`, `son_tarih` (`gorev_filter_profile`'ın değerleri tam olarak bunlardır)
- `limit` (opsiyonel): geçmiş modunda kaç arama gösterileceği (varsayılan: 20, en çok 100)
- `max_results` (gelişmiş modda opsiyonel): Aramanın en fazla kaç sonuç döndürdüğü (varsayılan: 50)
- `sort_by` (gelişmiş modda opsiyonel): Sonuçların neye göre sıralandığı (relevance|created|updated|due_date|priority);
  verilmezse `relevance`
- `sort_direction` (gelişmiş modda opsiyonel): Sıralamanın yönü (asc|desc); verilmezse `desc`
- `use_fuzzy_search` (gelişmiş modda opsiyonel): Tam metin araması `max_results`'ın yarısından az sonuç bulduğunda
  bulanık aramanın çalışıp çalışmayacağı (varsayılan: `true`)
- `fuzzy_threshold` (gelişmiş modda opsiyonel): Bulanık bir eşleşmenin gereken benzerliği, 0.0 ile 1.0 arasında bir
  sayı (varsayılan: 0.6)

Değerleri dışında bir `sort_by` ya da `sort_direction` reddedilir. Tamamlanan görevler de sonuçlara girer.

**Şemanın bildirmediği parametreler:** işleyici arama metnini `arama_metni` adıyla da okur.

**Mod: nlp** (Doğal Dil İşleme)

Doğal dil sorgularını anlar:

```json
{
  "mode": "nlp",
  "query": "kullanıcı kayıt formu"
}
```

Bir sorgu yalnız okur: hiçbir görevi değiştirmez. Sorgunun adlandırdığı çalışma alanının görevleriyle yanıtlanır.

**Mod: advanced**

Sorgu dizisindeki anahtar:değer örüntülerini çözer:

```json
{
  "mode": "advanced",
  "query": "durum:devam_ediyor oncelik:yuksek etiket:frontend"
}
```

Otomatik olarak şuna ayrıştırılır:

```json
{
  "filters": {
    "durum": "devam_ediyor",
    "oncelik": "yuksek",
    "etiket": "frontend"
  }
}
```

Sorgu, `filters` verilmediğinde bu şekilde ayrıştırılır. Yanıt sorguyu, kaç sonuç olduğunu, ne kadar sürdüğünü,
bulanık aramanın kullanılıp kullanılmadığını ve en iyi beş sonucu gösterir.

**Mod: history**

Bu araçla, hangi modda olursa olsun, çalışma alanında yapılan aramaları en yeniden eskiye doğru listeler: arama
metni, kaç sonucu olduğu, ne kadar sürdüğü, ne zaman yapıldığı ve filtreleri varsa filtreleri. Aramalar, görevler
gibi çalışma alanına bağlı olarak `search_history` tablosunda saklanır: bir çalışma alanında yapılan arama başka
çalışma alanının geçmişinde görünmez. Uydurma bir şey yoktur: arama yapılmadıysa yanıt bunu söyler.

```json
{
  "mode": "history",
  "limit": 5
}
```

**Yanıt**:

```text
## 🕘 Arama Geçmişi (2)

1. 'release notes' — 1 sonuç, 5 ms, 2026-12-17 18:29
2. 'login' — 3 sonuç, 12 ms, 2026-12-17 18:28, filtreler: {"durum":"beklemede"}
```

---

### Dosya İzleme Araçları

Dört araç da dosya izleyici başlatılamadı: "kullanılamıyor" yanıtı verir.

Durum güncellemesi açıkken (bkz. `gorev_file_watch_stats`), `beklemede` durumundaki bir görev
`devam_ediyor` durumuna geçer; beklediği bir görev `tamamlandi` olmadıkça geçmez (`gorev_guncelle`'deki kural burada da geçerlidir).

#### 19. gorev_file_watch_add

Bir görev için izlenecek dosya yolunu ekler.

**Parametreler**:

- `task_id` (zorunlu): Var olan bir görevin ID'si
- `file_path` (zorunlu): İzlenecek dosyanın yolu

**Örnek:**

```json
{
  "task_id": "550e8400-e29b-41d4-a716-446655440000",
  "file_path": "/path/to/project/tasks.md"
}
```

---

#### 20. gorev_file_watch_remove

Bir görev için izlenen dosya yolunu kaldırır.

**Parametreler**:

- `task_id` (zorunlu): Görevin ID'si
- `file_path` (zorunlu): İzleme listesinden çıkarılacak dosyanın yolu

**Örnek:**

```json
{
  "task_id": "550e8400-e29b-41d4-a716-446655440000",
  "file_path": "/path/to/project/tasks.md"
}
```

---

#### 21. gorev_file_watch_list

Bir görev için izlenen dosya yollarını listeler.

**Parametreler**:

- `task_id` (opsiyonel): Yolları listelenecek görevin ID'si; verilmezse tüm izlenen yollar görevleriyle
  listelenir

**Çıktı:** Görevin tam adıyla birlikte izlenen yolları, ya da yol olmadığı. `task_id` verilmezse her izlenen yol,
bağlı olduğu görevlerle, ya da hiçbir yol izlenmediği.

**Örnek:**

```json
{
  "task_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

---

#### 22. gorev_file_watch_stats

Dosya izleyicinin istatistiklerini ve yapılandırmasını gösterir.

**Parametreler**: Zorunlu değil

**Çıktı:** Kaç yolun, kaç görev için izlendiği; sonra yapılandırma: bir değişikliğin görevin durumunu güncelleyip
güncellemediği, bekleme süresi (debounce), en büyük dosya boyutu, izlenen uzantılar ve yok sayılan örüntüler.

**Örnek:**

```json
{}
```

---

### ÖZEL ARAÇLAR

#### 23. ozet_goster

Çalışma alanının özetini gösterir.

**Parametreler**: Zorunlu değil

**Çıktı:** Proje ve görev sayıları, durumlara göre görev dağılımı (`beklemede`, `devam_ediyor`, `tamamlandi`) ve
önceliklere göre dağılım (`yuksek`, `orta`, `dusuk`).

**Örnek:**

```json
{}
```

---

#### 24. gorev_suggestions

Çalışma alanındaki görevlere bakarak sıradaki işler için öneriler verir.

**Parametreler**:

- `limit` (opsiyonel): Döndürülecek en fazla öneri sayısı (varsayılan: 10)
- `types` (opsiyonel): Döndürülecek öneri türleri: `deadline_risk`, `next_action`, `similar_task` ve `template`'den
  oluşan bir dizi; verilmezse her tür

**Çıktı:** Kaç öneri olduğu ve ne kadar sürdükleri; türlerine göre gruplu olarak: son tarihini kaçırma riski
taşıyan bir görev, atılacak sonraki adım, aktif göreve benzer bir görev ve uyan bir şablon. Her öneri önceliğini,
başlığını, açıklamasını, atılacak adımı, bir güven değerini ve ilgili olduğu görevi gösterir.

**Örnek:**

```json
{}
```

---

#### 25. gorev_export

Çalışma alanındaki görevleri, sunucunun çalıştığı makinede bir dosyaya yazar. `gorev_import` okuduğu dosya JSON
dosyasıdır. CSV dosyası, bir tablo için her göreve bir satır tutar.

**Parametreler**:

- `output_path` (zorunlu): Yazılacak dosyanın yolu. Eksik bir dizin oluşturulur
- `format` (opsiyonel): (json|csv), varsayılan `json`
- `include_completed` (opsiyonel): boolean (varsayılan: `true`)
- `include_dependencies` (opsiyonel): boolean (varsayılan: `true`). Dışa aktarılan görevler arasındaki bağlantılar
- `include_templates` (opsiyonel): boolean (varsayılan: `false`). Çalışma alanının şablonları, yalnızca JSON
  dosyasında
- `include_ai_context` (opsiyonel): boolean (varsayılan: `false`). Görevlerle ilgili AI etkileşimleri, yalnızca
  JSON dosyasında
- `project_filter` (opsiyonel): Proje ID'lerinin dizisi. Yalnızca bu projelerin görevleri
- `date_range` (opsiyonel): RFC 3339 tarih-saatleri olarak `{ "from", "to" }`. Yalnızca bu aralıkta oluşturulan
  görevler

JSON dosyası projeleri, görevleri, etiketleri ve etiket bağlantılarını, görevler arasındaki bağımlılıkları ve
istenmişse şablonlarla AI bağlamını tutar. CSV dosyasında `ID`, `Title`, `Description`, `Status`, `Priority`,
`Project`, `Created`, `Updated` ve `Tags` sütunları vardır; etiketler `;` ile ayrılır.

Dosya, yolunun yanında geçici bir adla yazılır ve tamamlanınca yerine yerleştirilir; başarısız bir dışa aktarma var olan
dosyayı olduğu gibi bırakır. Yeni dosya yalnızca sahibi tarafından okunabilir.

**Çıktı:** Dosyanın yolu ve kaç görev, proje, etiket ve şablon tuttuğu

**Örnek:**

```json
{
  "output_path": "/home/user/gorev-backup.json",
  "include_templates": true
}
```

---

#### 26. gorev_import

`gorev_export` ile yazılmış bir dosyayı çalışma alanına okur.

**Parametreler**:

- `file_path` (zorunlu): Sunucunun çalıştığı makinedeki bir JSON dışa aktarma dosyasının yolu
- `import_mode` (opsiyonel): (merge), tek mod. Bir içe aktarma çalışma alanının verisini hiçbir zaman değiştirmez ve atomiktir: tek bir işlemde çalışır, başarısız bir adım her adımı geri alır
- `conflict_resolution` (opsiyonel): (skip|overwrite|prompt), varsayılan `skip`, aşağıya bakın
- `preserve_ids` (opsiyonel): boolean (varsayılan: `false`). Dosyanın ID'leri korunsun. Verilmezse dosyadaki her
  şey yeni ID'ler alır, kayıtlar arasındaki başvurular bunları izler
- `dry_run` (opsiyonel): boolean (varsayılan: `false`). Dosyanın ne tuttuğunu ve neyin var olduğunu raporla,
  hiçbir şeyi değiştirme
- `project_mapping` (opsiyonel): Nesne. Dosyadaki bir proje ID'si için, görevlerinin gideceği çalışma alanındaki
  projenin ID'si

Çakışma, dosyadaki bir projenin, şablonun ya da görevin çalışma alanında zaten var olmasıdır. `skip` ve `prompt`
var olanı korur, `overwrite` onu dosyadaki sürümle değiştirir. Yanıt her çakışmayı çözümüyle listeler. Bir şablon
takma adı ve diliyle tanınır; bu yüzden yerleşik şablonlar onlara sahip bir çalışma alanına aktarılabilir.

Deneme çalıştırması (`dry_run`) içe aktarmanın karşılaşacağı çakışmaları, vereceği ID'lerle raporlar.

Dosyanın AI etkileşimleri (`gorev_export`'ta `include_ai_context`) içe aktarmanın oluşturduğu görevlere zaman
zaman damgalarıyla eklenir. Zaten var olan görev kendisininkini korur, çakışmasının çözümü ne olursa olsun; böylece bir
dosya yeniden aktarılabilir.

Dosyanın bağlantıları `gorev_bagimlilik_ekle`'nin denetimlerinden geçer: sunucunun tanımadığı bir türde olan ya da
bir görevin kendisini ya da kendisini bekleyen bir görevi beklemesine yol açan bağlantı, diğerleri aktarılırken
aktarılmaz; `warnings` aktarılmayan bağlantıları adlandırır.

**Örnek:**

```json
{
  "file_path": "/home/user/gorev-backup.json",
  "conflict_resolution": "overwrite",
  "dry_run": true
}
```

---

#### 27. gorev_ai

Proje için yapılandırılmış bir yapay zeka sağlayıcısını çağırır. Sekiz işlemli tek araç: `configure`, `chat`,
`suggest`, `analyze`, `decompose`, `search`, `estimate` ve `status`.

**Parametreler**:

- `action` (zorunlu): (configure|chat|suggest|analyze|decompose|search|estimate|status)
- `project_id` (opsiyonel): işlemin çalıştığı proje; verilmezse aktif proje
- `provider` (`configure` için): (openrouter|anannas)
- `api_key` (`configure` için): sağlayıcının anahtarı
- `model` (`configure`, opsiyonel): model tanımlayıcısı, varsayılan `openai/gpt-4o-mini`
- `temperature` (`configure`, opsiyonel): varsayılan 0.7
- `max_tokens` (`configure`, opsiyonel): varsayılan 2000
- `message` (`chat` için): gönderilecek mesaj
- `max_results` (`suggest`, opsiyonel): varsayılan 10
- `context` (`suggest`, opsiyonel): önerilerin hesaba kattığı metin
- `task_id` (`decompose` için): bölünecek görevin ID'si
- `max_depth` (`decompose`, opsiyonel): varsayılan 3
- `title` (`estimate` için): süresi tahmin edilecek görevin başlığı
- `description` (`estimate`, opsiyonel): tahminin dayandığı açıklama
- `tags` (`estimate`, opsiyonel): tahminin dayandığı etiket adları, bir dizi
- `query` (`search` için): arama metni
- `limit` (`search`, opsiyonel): varsayılan 10

**İşlemler:**

- `configure`: Sağlayıcıyı çalışan süreçte kaydeder; bu kayıt sağlayıcıyı, anahtarı ve ağı denetler. Sonra
  sağlayıcıyı, anahtarı ve modeli proje için veritabanına saklar. Anahtar saklanmadan önce mühürlenir: mühürleyen
  anahtar, yalnız sahibinin okuyabildiği `~/.gorev-daemon/ai.key` dosyasıdır; tek başına kopyalanan veritabanı
  anahtar ele vermez. Yanıt projeyi, sağlayıcıyı ve modeli adlandırır. Sürecin kaydedemediği bir sağlayıcı,
  sağlayıcının hatasıyla yanıtlanır ve hiçbir şey saklanmaz. Anahtar ancak mühürlenerek saklanır: mühürleme
  olmazsa da hiçbir şey saklanmaz ve neden yanıtla birlikte verilir.
- `chat`: Mesajı sağlayıcıya gönderir ve modelin yanıtını döndürür.
- `suggest`: Modelin proje için önerileriyle yanıtlar: açıklamalı başlıkların numaralı listesi, ya da öneri olmadığı.
- `analyze`: Projenin görev sayılarını modele gönderir ve analiziyle yanıtlar: risk düzeyi, kritik yol, risk
  etkenleri, darboğazlar ve öneriler.
- `decompose`: Görevi modele gönderir ve önerdiği alt görevlerle yanıtlar: her birinin açıklaması, tahmini saati
  ve bağımlılıklarıyla numaralı bir liste, ya da görevin bölünemediği.
- `search`: Arama metninde `gorev_search`'ün tam metin aramasını çalıştırır. Yapılandırma yoksa yanıt başlığında
  bunu söyler; varsa her sonucun açıklamasını ekler. Arama `gorev_search`'ün geçmişine kaydedilir.
- `estimate`: Başlığı, açıklaması ve etiketleriyle tanımlanan bir görevin tahmini saatini, modelin güven değeri ve
  gerekçesiyle yanıtlar.
- `status`: Projenin yapay zeka yapılandırması olup olmadığını, varsa sağlayıcısını ve modelini söyler.
  Yapılandırmayı veritabanı üzerinden okur: anahtarı hiçbir zaman göstermez, hiçbir sağlayıcıyı çağırmaz ve süreçte
  kayıtlı bir sağlayıcıya ihtiyaç duymaz. Yapılandırması olmayan proje hata değildir: yanıt bunu söyler.
  Açılamayan bir anahtar, örneğin veritabanı başka bir makineden gelmişse, bunu söyleyen bir satır ekler.

**Yapılandırma:** `chat`, `suggest`, `analyze`, `decompose` ve `estimate` proje için bir yapılandırma ister. Süreç
yalnızca kendi kaydettiği yapılandırmaları tutar; bu yüzden her işlem önce veritabanına kaydedileni yükler ve
anahtarı kullanıcının anahtar dosyasıyla açar (`GOREV_SECRET_KEY_FILE` başka bir dosya adlandırır).
Yapılandırması olmayan proje şu yanıtı verir: `AI is not configured for this project. Call gorev_ai with
action=configure first.` Sürecin kaydedemediği kayıtlı bir yapılandırma, sağlayıcının hatasıyla yanıtlanır;
`search` onsuz da devam eder. O dosya olmadan açılamayan bir anahtar, dosya adlandırılarak ve sağlayıcının yeniden
yapılandırılması istenerek yanıtlanır; `search` onsuz da devam eder. Bir işlemin istekte verilmeyen bir
parametresi yanıtta adlandırılır. Yanıtlar sürecin dilini izler (`GOREV_LANG`, `--lang`).

**Bir `status` yanıtı:** etiketleri her dilde aynı olan birkaç satır, böylece VS Code uzantısı onları okuyabilir.
`Project` projeyi adlandırır, `Configured` `yes` ya da `no`'dur; yapılandırılmış bir proje `Provider` ve `Model`
satırlarını ekler:

```text
Project: 3f2a9c1e-5b7d-4e6f-8a9b-0c1d2e3f4a5b
Configured: yes
Provider: openrouter
Model: openai/gpt-4o-mini
```

A key which cannot be opened adds one line after `Model`:

```text
Project: 3f2a9c1e-5b7d-4e6f-8a9b-0c1d2e3f4a5b
Configured: yes
Provider: openrouter
Model: openai/gpt-4o-mini
Key: cannot be opened on this machine, configure the provider again with gorev_ai action=configure
```

```text
Project: 3f2a9c1e-5b7d-4e6f-8a9b-0c1d2e3f4a5b
Configured: no
```

**Örnek:**

```json
// Aktif projeyi yapılandır
{
  "action": "configure",
  "provider": "openrouter",
  "api_key": "sk-or-..."
}

// Bir görevi alt görevlere böl
{
  "action": "decompose",
  "task_id": "550e8400-e29b-41d4-a716-446655440000",
  "max_depth": 2
}

// Henüz var olmayan bir görevin süresini tahmin et
{
  "action": "estimate",
  "title": "Migrate the login form to the new API",
  "tags": ["backend", "auth"]
}

// Aktif projenin yapay zeka yapılandırması var mı?
{
  "action": "status"
}
```

**Bir `estimate` yanıtı**:

```text
Time estimation for 'Migrate the login form to the new API':
Estimated: 3.5 hours
Confidence: 72%
Reasoning: The form has three endpoints to adapt and a test suite to update.
```

---

## 🔌 Daemon Yapılandırması

MCP istemcileri sunucuya daemon üzerinden bağlanır; araçlar daemon sürecinde çalışır.

### Sunucuyu Başlatma

```bash
# Varsayılan port: 5082
gorev serve

# Özel port
gorev serve --api-port 8080

# Ayrıntılı günlük
gorev serve --debug

# Arka planda daemon
gorev daemon --detach
```

### Lock Dosyası

Daemon, tek bir örnek çalıştığından emin olmak ve servis keşfi için bir lock dosyası tutar.

- **Linux/macOS:** `~/.gorev-daemon/.lock`
- **Windows:** `%USERPROFILE%\.gorev-daemon\.lock`

**Lock dosyasının içeriği:**

```json
{
  "pid": 12345,
  "port": "5082",
  "start_time": "2026-12-18T10:30:00Z",
  "daemon_url": "http://localhost:5082",
  "version": "0.19.0"
}
```

### REST API ve WebSocket

REST API, `/api/v1` altındadır ve öncelikle VS Code uzantısı ile Web UI için tasarlanmıştır; MCP istemcileri MCP
araçlarını kullanır. Uç noktalarının listesi
[Daemon Mimarisi Dokümantasyonu](../../docs/architecture/daemon-architecture.md) belgesinde. WebSocket
endpoint'i `ws://localhost:5082/ws` deneyseldir: görev güncellemelerini canlı yayınlar.

---

## 🔧 Sorun Giderme

### Yaygın Hatalar

#### 1. "Görev bulunamadı"

**Neden:** Yanlış görev ID'si (sekiz karakterden kısa olanlar çözümlenmez), ya da görev silinmiş
**Çözüm:** ID'yi `gorev_listele` ya da `gorev_detay` ile doğrulayın

#### 2. "Bağımlılıklar tamamlanmamış"

**Neden:** `devam_ediyor` durumuna geçerken beklenen görevler henüz tamamlanmamış
**Çözüm:**

- Bağımlılıkları `gorev_detay` ile kontrol edin
- Önce beklenen görevleri tamamlayın
- Toplu geçişte `force: true` denetimi atlar (dikkatli kullanın)

#### 3. "Alt görevler tamamlanmamış"

**Neden:** `tamamlandi` durumuna geçerken alt görevler henüz tamamlanmamış
**Çözüm:**

- Alt görevleri `gorev_hierarchy` ile `action=show` vererek kontrol edin
- Önce tüm alt görevleri tamamlayın

#### 4. "Geçersiz durum"

**Neden:** Dört durumdan biri olmayan bir değer
**Çözüm:** Geçerli durumlar: `beklemede`, `devam_ediyor`, `tamamlandi`, `iptal`

#### 5. "Dairesel bağımlılık tespit edildi"

**Neden:** Görev A → B → C → A gibi dairesel bir zincir oluşturuluyor
**Çözüm:** Bağımlılık yapısını yeniden tasarlayın

#### 6. "Alt görevleri olan görev silinemez"

**Neden:** Güvenlik önlemi, veri kaybını önler
**Çözüm:** Önce tüm alt görevleri silin

#### 7. "Parametre gerekli"

**Neden:** Araç, şemasında zorunlu olan bir parametre almadı; örneğin `gorev_guncelle` çağrısında `status` da
`priority` de yok
**Çözüm:** Yanıt hangi parametrenin ya da parametrelerin eksik olduğunu adlandırır

### Debug İpuçları

1. **Ayrıntılı Günlük:**

   ```bash
   gorev serve --debug
   ```

2. **API Sağlık Kontrolü:**

   ```bash
   curl http://localhost:5082/api/health
   ```

3. **Görev ID Doğrulama:**

   ```json
   {"mode": "advanced", "query": "<arama metni>"}
   ```

4. **Bağımlılık Ağacı:**

   ```json
   {"action": "show", "parent_id": "<görevin ID'si>"}
   ```

---

## 📝 Notlar

- Alan adları Türkçe kalır (gorev, proje, durum), teknik terimler İngilizce'dir; parametre adları şemadaki adlardır
- Görev açıklamaları tam markdown formatını destekler
- Tarih formatı: `YYYY-MM-DD` (örn. `2026-12-30`)
- ID'ler UUID v4 formatındadır
- FTS5 tam metin arama SQLite extension'ı gerektirir (genellikle dahildir)
- Bulanık arama Levenshtein benzerliği kullanır
- Arama geçmişi otomatik olarak kaydedilir
- Filtre profilleri JSON formatında saklanır
- Araçların yanıtları sürecin dilini izler (`GOREV_LANG`, `--lang`)

---

## 📊 Sürüm Geçmişi

### v0.19.0 (29 Aralık 2026) - Doğal Dilde Bir Sorgu Yalnız Okur

- **gorev_search** (`nlp`): bir sorgu hiçbir görevi değiştirmez ve bir kalıp her koşuda aynı şekilde yanıtlanır:
  `yüksek öncelik` yüksek öncelikli görevleri, `tamamlanmamış` beklemede ve devam eden görevleri verir. Bir sorgu
  bir işlemi adlandırıyorsa, kendi başına bir sözcük olarak ilk adlandırdığı işlem okunur
- **Her araç**: yanıtın tamamı çağrının dilinde kurulur; `initialize` derlemenin sürümünü söyler
- **gorev_file_watch_list**: dosya sisteminin artık izleyemediği bir yol listelenmez
- **gorev_export**, **gorev_import**: yoldaki `~` sürecin ana dizinidir

### v0.18.1 (25 Aralık 2026) - Süzülen Alt Görev Üstünün Altında Gösterilir; Sağlayıcının Anahtarı Mühürlenir

- **gorev_listele**: `status`, `filter` ya da `tag` ile süzülen bir alt görev, üst görevinin altında, o da
  kendi üstünün altında, kök göreve dek gösterilir; üst görev, beklediği görevleri söyler
- **gorev_guncelle**, **gorev_bagimlilik_ekle**: bir enum değerini adlandıran açıklama hepsini adlandırır; şemasının
  enum değerleriyle her aracın açıklamasını okuyan bir test vardır
- **templateden_gorev_olustur**: zorunlu olmayan ve varsayılanı olmayan bir alan boş değer alır; görevde yer
  tutucu kalmaz
- **gorev_ai**: sağlayıcının anahtarı depolanmadan önce mühürlenir; açılamayan bir anahtar `status` ile söylenir

### v0.18.0 (20 Aralık 2026) - Görev, ID'sinin başlangıcıyla adlandırılır; belgeler kayıt defterini izler

- **Görev ID'leri**: görevin ID'sini alan bir araç, görevin tam ID'sini ya da ilk 8 ve daha fazla
  karakterini, tek bir görev başlıyorsa, alır; birden çok görevin başlangıcı olan bir ID o görevleri
  adlandırarak reddedilir, olmayan bir görev ise verildiği gibi ID'siyle yanıtlanır
- **proje_gorevleri**: projenin iptal edilmiş görevlerini de listeler, son görevden sonraki bir sayfa
  "Daha fazla görev yok" yanıtını verir
- **gorev_sil**: eksik onayın iletisi `confirm` adını anar
- **templateden_gorev_olustur**: zorunlu bir alan, varsayılanı olsa da verilir
- **gorev_guncelle**: durum ve öncelik şemanın geçerli değerleriyle kontrol edilir; çağrı, görevi
  güncellemeden önce yalnız ID'sini okur
- **Çağıranın hatası**: çağıranın yanlış yaptığı bir şey, tamamlanmamış bir görevi bekleyen görevin
  başlatılması, alt görevleri tamamlanmamış görevin tamamlanması, daire kapatacak bir taşıma ya da
  üç öncelikten dışarıda bir öncelik, işlem başarısız iletisiyle değil yalnız kendi iletisiyle
  yanıtlanır
- **gorev_detay**: bağlantıların sayıları bir kez okunan bağlantılardan gelir; **proje_gorevleri**:
  bir sayfa, durum gruplarına göre sıralanan görevler üzerinden tek geçişte yazılır
- **gorev_detay**: görevin beklediği bir görev, tamamlanma imiyle birlikte tek satırdır,
  `- ⏳ Başlık (`durum`)`. Öncesinde madde içinde madde yazılıyordu
- **gorev_detay**, **gorev_context**: tamamlanmamış bir görevi bekleyen görev, görüntülendiğinde
  ya da aktif görev yapıldığında başlatılmaz. Öncesinde başlatılıyordu; onu bekleyen bir görev
  olmayan görev hâlâ başlatılır
- **templateden_gorev_olustur**: şablonun alanlarının kuralları veri katmanının kurallarıdır;
  REST API de aynı kurallardan geçer. `YYYY-MM-DD` biçiminde olmayan bir tarih alanı reddedilir;
  öncesinde görevin tarihi konmuyordu
- **gorev_context**: özet, araçların oluşturduğu, güncellediği ve tamamladığı görevleri sayar.
  Öncesinde hiçbir araç ne yaptığını kaydetmiyordu, bu yüzden sayılar sıfırda kalıyordu.
  `gorev_bulk` ile yapılan bir işlem de sayılır
- **gorev_bulk** (`update`), dosya izleyici ve doğal dil sorgusu: durum, `gorev_guncelle`'nin
  yazdığı gibi durum geçişi kurallarından geçerek yazılır. Bitmemiş bir görevi bekleyen görev, izlenen
  bir dosyanın değişmesiyle, toplu güncellemeyle ya da `gorev_search` ile yapılan bir sorguyla
  başlatılmaz; toplu güncelleme ve sorgu, bitmemiş alt görevi olan bir görevi tamamlamaz; üçü de durumu
  kurallara danışmadan yazıyordu
- **gorev_ai**: sekiz işlemli tek araç, 27. araç
- **Parametre adları**: bu referans, İngilizce referans ve kullanıcı kılavuzu parametreleri ve enum değerlerini
  şemanın yaptığı gibi adlandırır; `internal/mcp` paketindeki bir test üç belgeyi kayıt defteriyle uyumlu tutar
- **Şemanın bildirmediği parametreler**: bir işleyicinin okuduğu, şemanın bildirmediği parametreler belgelerde
  parametre listesinden ayrı yazılır

### v0.17.0 (24 Aralık 2025) - Araçlar Birleşir ve İstemci Takibi

Bu sürüm tek başına yayımlanmadı: v0.18.0 ile çıkar.

- **Araçların birleşmesi**: 23 araç, `action` alan yedi araca, `gorev_search` için `mode` alan
  araca dönüşür; `gorev_suggestions` yenidir. Sunucu artık 26 araç kaydeder; bu sayı v0.16.3 ile 41.
  Hangi aracın yerini hangisinin aldığını changelog anlatır
- **Parametre adları**: araçların parametreleri İngilizce adlarla okunur; bir işleyicinin hâlâ
  okuduğu adları Şemanın bildirmediği parametreler bölümü araç başına anlatır
- **İstemci Takibi**: çoklu istemci desteği için `/api/v1/daemon/clients/*` uç noktaları ve
  `/api/v1/daemon/heartbeat`
- **MCP Proxy Kaydı**: MCP istemcileri daemon'a kaydolur, her 60 saniyede bir sinyal (heartbeat) gönderir
- **Akıllı Kapatma**: VS Code uzantısı daemon'u durdurmadan önce aktif istemcileri kontrol eder
- **Özet Paneli**: ilerleme çubukları ve son tarih özeti olan yeni HTML panel
- **gorev_guncelle**: durumun yanında öncelik de alır

### v0.16.3 (7 Ekim 2025) - Daemon Mimarisi ve Çoklu İstemci Desteği

- Sunucu bir daemon olarak çalışır; birçok MCP istemcisi onu birlikte kullanır ve uzantı onu başlatır
- npm paketi bir ikili dosyayı yalnız paketin sürümündeyse tutar; böylece yükseltme yeni ikili
  dosyayı kurar
- Araçlar v0.15.24 ile aynı: 41

### v0.16.0 (30 Eylül 2025) - Gömülü Web Arayüzü, Çoklu Çalışma Alanı Desteği, REST API

- Web arayüzü ve kullandığı REST API, ikili dosyanın içinde; uzantı sunucuyla REST API üzerinden
  konuşur
- Araçlar v0.15.24 ile aynı: 41

---

## 🔗 İlgili Kaynaklar

- [İngilizce MCP Araçları Referansı](../../docs/api/MCP_TOOLS_REFERENCE.md)
- [MCP Araçları Kullanım Kılavuzu](../../docs/guides/user/mcp-tools.md)
- [Daemon Mimarisi Dokümantasyonu](../../docs/architecture/daemon-architecture.md)
- [CHANGELOG](../../CHANGELOG.md)
- [NPM Package](https://www.npmjs.com/package/@mehmetsenol/gorev-mcp-server)
- [GitHub Repository](https://github.com/msenol/Gorev)
