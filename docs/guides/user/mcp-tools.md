# MCP Araçları Kullanım Kılavuzu

Gorev, kayıt defterinin (registry) kaydettiği **27 MCP aracını** sağlar: 11 temel, 7 birleşik, 4 dosya izleme ve 5
özel araç. Bu kılavuz her aracı, şemasının bildirdiği parametreleriyle ve örnek çağrılarıyla anlatır. Parametre
adları şemadaki adlardır: bir araç, başka bir adla gelen parametreyi okumaz.

> **Kaldırılan araç**: `gorev_olustur` v0.10.0'da kullanımdan kaldırıldı ve v0.11.1'de silindi. Görev oluşturmak
> için [templateden_gorev_olustur](#templateden_gorev_olustur) kullanılır. Sunucu `gorev_olustur` çağrısını "bilinmeyen
> araç" olarak yanıtlar.

Bir işleyicinin (handler) okuduğu ama şemanın bildirmediği bir parametre varsa, araçta **Şemanın bildirmediği
parametreler** başlığıyla ayrıca yazılıdır: sunucu bir çağrıyı şemaya göre denetlemez, bu yüzden istemci parametreyi
gönderirse çalışır.

## 📋 Araç Listesi

### Görev Yönetimi

1. [gorev_listele](#gorev_listele) - Görevleri listeleme ve filtreleme
2. [gorev_detay](#gorev_detay) - Görev detaylarını görüntüleme (markdown)
3. [gorev_guncelle](#gorev_guncelle) - Görevin durumunu ve önceliğini güncelleme
4. [gorev_duzenle](#gorev_duzenle) - Görev içeriğini düzenleme
5. [gorev_sil](#gorev_sil) - Görev silme
6. [gorev_bagimlilik_ekle](#gorev_bagimlilik_ekle) - Görevler arası bağlantı kurma

### Görev Şablonları

1. [template_listele](#template_listele) - Görev şablonlarını listeleme
2. [templateden_gorev_olustur](#templateden_gorev_olustur) - Şablondan görev oluşturma

### Proje Yönetimi

1. [proje_olustur](#proje_olustur) - Yeni proje oluşturma
2. [proje_listele](#proje_listele) - Tüm projeleri listeleme
3. [proje_gorevleri](#proje_gorevleri) - Bir projenin görevlerini listeleme

### Birleşik Araçlar

1. [aktif_proje](#aktif_proje) - Aktif projeyi ayarlama, görüntüleme ve kaldırma
2. [gorev_hierarchy](#gorev_hierarchy) - Görev hiyerarşisi: alt görev oluşturma, üst görevi değiştirme, gösterme
3. [gorev_bulk](#gorev_bulk) - Toplu işlem: durum geçişi, etiket, alan güncelleme
4. [gorev_filter_profile](#gorev_filter_profile) - Filtre profili kaydetme, yükleme, listeleme, silme
5. [gorev_ide](#gorev_ide) - IDE uzantısını tespit etme, kurma, kaldırma, durumunu görme, güncelleme
6. [gorev_context](#gorev_context) - AI oturumunun aktif görevi, son görevler ve özeti
7. [gorev_search](#gorev_search) - Doğal dil, gelişmiş filtreler ve arama geçmişiyle arama

### Dosya İzleme Araçları

1. [gorev_file_watch_add](#gorev_file_watch_add) - İzlenecek dosya ekleme
2. [gorev_file_watch_remove](#gorev_file_watch_remove) - İzleme listesinden dosya kaldırma
3. [gorev_file_watch_list](#gorev_file_watch_list) - İzleme listesini gösterme
4. [gorev_file_watch_stats](#gorev_file_watch_stats) - Dosya izleme istatistikleri

### Özel Araçlar

1. [ozet_goster](#ozet_goster) - Çalışma alanı özeti
2. [gorev_suggestions](#gorev_suggestions) - Yapılacaklar için öneriler
3. [gorev_export](#gorev_export) - Görevleri JSON veya CSV dosyasına yazma
4. [gorev_import](#gorev_import) - Dışa aktarılmış bir dosyayı çalışma alanına okuma
5. [gorev_ai](#gorev_ai) - Yapay zeka işlemleri

> **Görev ID'leri**: görevin ID'sini alan her araç, görevin ID'sini (`gorev_listele` ve `gorev_detay` bunu
> gösterir) ya da ilk 8 ya da daha fazla karakterini alır; kısa bir başlangıç yalnızca tek bir görev başlıyorsa
> görevi adlandırır. Birden çok görevin başlangıcı olan bir ID, o görevleri adlandırarak reddedilir; hiçbir
> görevin değilse görev bulunamadı sayılır. Aracın yazdığı ve yanıtladığı her şey görevi tam ID'siyle adlandırır

---

## gorev_listele

Görevleri filtreleyerek, hiyerarşik bir ağaç olarak listeler.

### Parametreler

| Parametre | Tip | Zorunlu | Açıklama | Varsayılan |
|-----------|-----|---------|----------|------------|
| `status` | string | ❌ | Durum filtresi (beklemede\|devam_ediyor\|tamamlandi\|iptal) | - |
| `sort` | string | ❌ | Son tarihe göre sıralama (due_date_asc\|due_date_desc): en erken ya da en geç son tarih önce; son tarihi olmayan görev `due_date_asc` ile başta, `due_date_desc` ile sonda | - |
| `filter` | string | ❌ | Hızlı filtre (urgent\|overdue): 7 gün içinde teslim, ya da vadesi geçmiş | - |
| `tag` | string | ❌ | Etiket adına göre filtreleme | - |
| `all_projects` | boolean | ❌ | `true` ise tüm projelerdeki görevler; `false` ya da verilmezse yalnızca aktif projenin görevleri | `false` |
| `limit` | number | ❌ | Döndürülecek en fazla kök görev (en çok 200) | 50 |
| `offset` | number | ❌ | Sayfalama için atlanan kök görev sayısı | 0 |

Değerleri dışında bir `status`, `sort` ya da `filter` reddedilir. Verilmezse görevler oluşturulma sırasına göre,
en yeni önce gelir. Son tarih filtresi için `gorev_search` aracı `mode=advanced` ile çağrılır ve `filters` içinde `son_tarih`
verilir.

`status`, `filter` ya da `tag` ile seçilen bir alt görev üst görevinin altında, o da kendi üst görevinin
altında, kök göreve kadar gösterilir; bu üst görevlerin kendileri seçilmemiş olsa da. Yalnız alt görevi için
listelenen kök görevler, seçilen görevlerden sonra gelir.

### Örnek Kullanım

**Tüm görevler:**

```json
{
  "name": "gorev_listele",
  "arguments": {}
}
```

**Duruma göre filtreleme:**

```json
{
  "name": "gorev_listele",
  "arguments": {
    "status": "devam_ediyor"
  }
}
```

**Tüm projelerdeki görevler:**

```json
{
  "name": "gorev_listele",
  "arguments": {
    "all_projects": true
  }
}
```

**Etiketle filtreleme:**

```json
{
  "name": "gorev_listele",
  "arguments": {
    "tag": "güvenlik"
  }
}
```

**Sayfalama:**

```json
{
  "name": "gorev_listele",
  "arguments": {
    "limit": 100,
    "offset": 100
  }
}
```

**Not:**

- `all_projects` `false` ya da verilmezse ve aktif proje varsa, yalnızca aktif projenin görevleri listelenir.
- Sayfalama kök görevlere uygulanır; alt görevler üst görevleriyle birlikte gösterilir. Bir yanıt yaklaşık 20.000
  karakterde kalır: sonraki görev sığmazsa, yanıt kaç görevin gösterilmediğini söyler.

### Yanıt

```markdown
Toplam 2 görev
=== E-ticaret Sitesi ===

[🔄] API authentication implementasyonu (Y)
  JWT tabanlı authentication sistemi kur. | Son Tarih: 20/12 | ID:550e8400-e29b-41d4-a716-446655440000

[⏳] README dosyasını güncelle (O)
  ID:550e8400-e29b-41d4-a716-446655440001
```

---

## gorev_detay

Bir görevin detaylı bilgilerini markdown formatında görüntüler. Bağımlılıklar her zaman gösterilir (boş olsa bile).

### Parametreler

| Parametre | Tip | Zorunlu | Açıklama | Varsayılan |
|-----------|-----|---------|----------|------------|
| `id` | string | ✅ | Görevin ID'si | - |

Çağrı, görevin görüntülendiğini AI bağlamı için kaydeder (bkz. [gorev_context](#gorev_context)).
`beklemede` durumundaki bir görev, tamamlanmamış bir görevi beklemiyorsa, görüntülendiğinde
`devam_ediyor` durumuna geçer.

### Örnek Kullanım

```json
{
  "name": "gorev_detay",
  "arguments": {
    "id": "550e8400-e29b-41d4-a716-446655440000"
  }
}
```

### Yanıt

Yanıtta görevin başlığı; ID'si, durumu, önceliği, oluşturma ve güncelleme zamanı; proje adı ve varsa üst görevin
başlığı; son tarihi ve etiketleri; beklediği ve kendisini bekleyen görevlerin sayıları; açıklaması; ve bağlantıları
yer alır: beklediği görevler (tamamlanmış olup olmadıklarıyla), kendisini bekleyen görevler ve ilgili görevler.
Görev `beklemede` durumundaysa ve tamamlanmamış bir bağlantısı varsa bir uyarı eklenir.

---

## gorev_guncelle

Bir görevin durumunu ve/veya önceliğini günceller.

### Parametreler

| Parametre | Tip | Zorunlu | Açıklama | Varsayılan |
|-----------|-----|---------|----------|------------|
| `id` | string | ✅ | Görevin ID'si | - |
| `status` | string | ❌ | Yeni durum (beklemede\|devam_ediyor\|tamamlandi\|iptal) | - |
| `priority` | string | ❌ | Yeni öncelik (dusuk\|orta\|yuksek) | - |

**Not:** `status` ya da `priority`'den en az biri verilmelidir. Verilen ama boş bir durum reddedilir.

**Doğrulama:**

- `beklemede` durumundaki bir görev, beklediği bir görev `tamamlandi` olana kadar `devam_ediyor` durumuna geçirilemez
- Alt görevlerinden biri `tamamlandi` değilken görev `tamamlandi` yapılamaz

### Örnek Kullanım

```json
{
  "name": "gorev_guncelle",
  "arguments": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "status": "tamamlandi"
  }
}
```

```json
{
  "name": "gorev_guncelle",
  "arguments": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "status": "devam_ediyor",
    "priority": "yuksek"
  }
}
```

---

## gorev_duzenle

Bir görevin başlığını, açıklamasını, önceliğini veya son tarihini düzenler.

### Parametreler

| Parametre | Tip | Zorunlu | Açıklama | Varsayılan |
|-----------|-----|---------|----------|------------|
| `id` | string | ✅ | Görevin ID'si | - |
| `title` | string | ❌ | Yeni başlık. Boş başlık yok sayılır | - |
| `description` | string | ❌ | Yeni açıklama (markdown destekler). Boş metin açıklamayı siler | - |
| `priority` | string | ❌ | Yeni öncelik (dusuk\|orta\|yuksek) | - |
| `due_date` | string | ❌ | Yeni son tarih (YYYY-MM-DD). Boş metin son tarihi siler | - |
| `project_id` | string | ❌ | Görevin taşınacağı proje | - |

**Not:** En az bir alan verilmelidir. Üç değerden biri olmayan bir `priority` reddedilir ve görev olduğu gibi kalır.

### Örnek Kullanım

```json
{
  "name": "gorev_duzenle",
  "arguments": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "title": "JWT Authentication Sistemi v2",
    "description": "## JWT Authentication\n\n- Refresh token desteği\n- Role-based access control",
    "priority": "dusuk",
    "due_date": "2026-12-31"
  }
}
```

---

## gorev_sil

Bir görevi kalıcı olarak siler.

### Parametreler

| Parametre | Tip | Zorunlu | Açıklama | Varsayılan |
|-----------|-----|---------|----------|------------|
| `id` | string | ✅ | Görevin ID'si | - |
| `confirm` | boolean | ✅ | `true` olmalıdır; başka her değer reddedilir | - |

**Güvenlik:** Alt görevi olan bir görev silinmez (önce alt görevler silinir). Görevin tüm bağlantıları kaldırılır.

### Örnek Kullanım

```json
{
  "name": "gorev_sil",
  "arguments": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "confirm": true
  }
}
```

**Uyarı:** Bu işlem geri alınamaz!

---

## proje_olustur

Yeni bir proje oluşturur. Projeler görevleri gruplamak için kullanılır.

### Parametreler

| Parametre | Tip | Zorunlu | Açıklama | Varsayılan |
|-----------|-----|---------|----------|------------|
| `name` | string | ✅ | Proje adı | - |
| `definition` | string | ❌ | Proje tanımı/açıklaması | "" |

**Şemanın bildirmediği parametreler:** işleyici bu ikisini `isim` ve `tanim` adlarıyla da okur.

### Örnek Kullanım

```json
{
  "name": "proje_olustur",
  "arguments": {
    "name": "Mobil Uygulama v2.0",
    "definition": "React Native ile cross-platform mobil uygulama. iOS ve Android desteği."
  }
}
```

---

## proje_listele

Sistemdeki tüm projeleri görev sayılarıyla birlikte listeler.

### Parametreler

Bu araç parametre almaz.

### Örnek Kullanım

```json
{
  "name": "proje_listele",
  "arguments": {}
}
```

### Yanıt

```markdown
## Proje Listesi

### E-ticaret Sitesi
- **ID:** 6ba7b810-9dad-11d1-80b4-00c04fd430c8
- **Tanım:** Online satış platformu geliştirme projesi
- **Oluşturma:** 15 Jan 2024, 10:00
- **Görev Sayısı:** 12
```

---

## proje_gorevleri

Belirtilen projeye ait görevleri durum gruplarına göre listeler: `devam_ediyor`, `beklemede`, `tamamlandi`, `iptal`
sırasıyla. Son görevden sonraki bir sayfa `Daha fazla görev yok` yanıtını verir.

### Parametreler

| Parametre | Tip | Zorunlu | Açıklama | Varsayılan |
|-----------|-----|---------|----------|------------|
| `project_id` | string | ✅ | Proje ID'si | - |
| `limit` | number | ❌ | Maksimum görev sayısı | 50 |
| `offset` | number | ❌ | Sayfalama için atlanan görev sayısı | 0 |

**Şemanın bildirmediği parametreler:** işleyici proje ID'sini `proje_id` adıyla da okur.

**Not:** Yanıtta her görevin ID'sinin ilk 8 karakteri gösterilir. Diğer araçlar bu karakterleri, başka hiçbir görev
bunları paylaşmıyorsa, alır (bkz. Görev ID'leri)

### Örnek Kullanım

```json
{
  "name": "proje_gorevleri",
  "arguments": {
    "project_id": "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
    "limit": 30
  }
}
```

---

## template_listele

Kullanılabilir görev şablonlarını listeler. Şablonlar görev oluşturmayı hızlandırır ve standartlaştırır.

### Parametreler

| Parametre | Tip | Zorunlu | Açıklama | Varsayılan |
|-----------|-----|---------|----------|------------|
| `category` | string | ❌ | Yalnızca bu kategorideki şablonlar; kategori sürecin dilinde yazılır (`GOREV_LANG`, `--lang`), örneğin `Teknik` ya da `Technical` | - |

**Yanıt:** Şablonlar kategorilerine göre gruplandırılır. Her şablonda adı, ID'si ve varsa takma adı; açıklaması ve
başlık şablonu; alanları (ad, tip, zorluğu, varsayılanı ve seçenekleri) gösterilir.

### Örnek Kullanım

```json
{
  "name": "template_listele",
  "arguments": {
    "category": "Teknik"
  }
}
```

---

## templateden_gorev_olustur

Seçilen şablonu kullanarak özelleştirilmiş bir görev oluşturur.

### Parametreler

| Parametre | Tip | Zorunlu | Açıklama | Varsayılan |
|-----------|-----|---------|----------|------------|
| `template_id` | string | ✅ | Şablonun ID'si ya da takma adı. Yerleşik şablonlar `bug`, `feature`, `debt`, `research`, `bug2`, `spike`, `performance`, `security` ve `refactor` takma adlarıyla çağrılır | - |
| `values` | object | ✅ | Şablonun zorunlu her alanı için bir değer. Alan adları `template_listele`'in gösterdiği adlardır ve her dilde aynıdır; `select` alanı seçeneklerinden birini alır. Zorunlu bir alan, yerleşik her şablonda `priority` olduğu gibi varsayılanı olsa da verilir; zorunlu olmayan bir alan verilmezse varsayılanı kullanılır, varsayılanı yoksa boş değer alır; böylece görevde yer tutucu kalmaz | - |

Değerler arasında `priority`, `due_date`, `tags` ya da `project_id` adlı biri göreve önceliğini, bitiş tarihini,
etiketlerini ya da projesini verir; şablonda bu adda bir alan olmasa bile: yerleşik şablonların ilk üç adda alanları
vardır. Başka adlı bir tarih alanı görevin metninde kalır.

Görev, bir `project_id` değerinin adlandırdığı projeye gider; böyle bir değer yoksa aktif projeye. Aktif proje de yoksa
çağrı başarısız olur.

**Şemanın bildirmediği parametreler:** işleyici değerleri `degerler` adıyla da okur.

**Hatalar:** çalışma alanında olmayan bir şablon; eksik ya da boş bir zorunlu alan (yanıtta zorunlu alanların
listesi ve bir örnek gelir); seçeneklerinden olmayan bir `select` değeri; `YYYY-MM-DD` biçiminde
olmayan bir tarih.

### Örnek Kullanım

```json
{
  "name": "templateden_gorev_olustur",
  "arguments": {
    "template_id": "bug",
    "values": {
      "title": "Login butonu çalışmıyor",
      "description": "Kullanıcı giriş sayfasında login butonu tıklamaya yanıt vermiyor",
      "module": "auth",
      "environment": "production",
      "steps": "1. Login sayfasına git\n2. Email ve şifre gir\n3. Login butonuna tıkla",
      "expected": "Kullanıcı ana sayfaya yönlendirilmeli",
      "actual": "Hiçbir şey olmuyor, buton tepki vermiyor",
      "priority": "yuksek",
      "tags": "bug,auth"
    }
  }
}
```

---

## gorev_bagimlilik_ekle

Görevler arası bağlantı kurar: `source_id` görevi önce tamamlanır, `target_id` görevi onu bekler.

### Parametreler

| Parametre | Tip | Zorunlu | Açıklama | Varsayılan |
|-----------|-----|---------|----------|------------|
| `source_id` | string | ✅ | Önce tamamlanması gereken görevin ID'si (`bagli_gorev_id` da kabul edilir) | - |
| `target_id` | string | ✅ | Bekleyen görevin ID'si (`gorev_id` da kabul edilir) | - |
| `connection_type` | string | ❌ | Bağlantı türü (depends_on\|related\|iliskili\|blocker), `baglanti_tipi` da kabul edilir | `depends_on` |

Yeni bir bağlantı, bu modelden önce yazılmış üç türle de kurulabilir: `onceki`, `bagimli` ve `blocks`. Başka her
tür reddedilir.

`related` ve `iliskili` yalnızca iki görevin ilgili olduğunu söyler, hiçbir şeyi bekletmez. Diğer her tür,
`target_id` görevini `source_id` tamamlanana kadar bekletir. Bu modelden önce yazılmış türler için de kural aynıdır:
eskiden yalnızca `onceki` bekletirdi, şimdi ilişki dışında her tür bekletir. Çalışma alanında bulunan bir bağlantı,
türü ne olursa olsa bu kuralla okunur.

### Örnek Kullanım

```json
{
  "name": "gorev_bagimlilik_ekle",
  "arguments": {
    "source_id": "550e8400-e29b-41d4-a716-446655440000",
    "target_id": "7c9e6679-7425-40de-944b-e07fc1f90ae7",
    "connection_type": "depends_on"
  }
}
```

### Yanıt

Araç sonucunun metni:

```text
✓ 7c9e6679-7425-40de-944b-e07fc1f90ae7 artık 550e8400-e29b-41d4-a716-446655440000 için bekliyor (depends_on)
```

**Not:** Bağımlılık eklendikten sonra, bekleyen görev "devam_ediyor" durumuna geçmek için önce tamamlanması gereken
görevin "tamamlandi" durumunda olması gerekir. Bir görev kendisi için, ya da kendisini bekleyen bir görev için
bekleyemez: böyle bir bağlantı bir daire kapatır ve reddedilir. Sunucunun tanımadığı bir tür de çağıranın hatasıdır:
araç, türü ve geçerli türleri adlandıran sunucu iletisiyle bir araç sonucu olarak yanıt verir ve hiçbir şey
saklanmaz. Çalışma alanında bulunan bir bağlantı ikinci kez eklenmez.

---

## aktif_proje

Aktif projeyi yönetir: ayarlar, gösterir veya kaldırır. `aktif_proje_ayarla`, `aktif_proje_goster` ve
`aktif_proje_kaldir` araçlarının yerini tek araçta, `action` parametresiyle alır.

Aktif proje ayarlandığında, `templateden_gorev_olustur` ve `gorev_listele` komutları varsayılan olarak bu projeyi
kullanır. Aktif proje ayarı kaldırıldığında görev oluşturma başarısız olur, listeleme tüm projeler üzerinden çalışır.

### Parametreler

| Parametre | Tip | Zorunlu | Açıklama | Varsayılan |
|-----------|-----|---------|----------|------------|
| `action` | string | ✅ | (set\|get\|clear) | - |
| `project_id` | string | `set` için | Aktif yapılacak projenin ID'si (`proje_id` da kabul edilir). Proje var olmalı | - |

### Örnek Kullanım

```json
{
  "name": "aktif_proje",
  "arguments": {
    "action": "set",
    "project_id": "6ba7b810-9dad-11d1-80b4-00c04fd430c8"
  }
}
```

```json
{
  "name": "aktif_proje",
  "arguments": {
    "action": "get"
  }
}
```

```json
{
  "name": "aktif_proje",
  "arguments": {
    "action": "clear"
  }
}
```

### Yanıt

`set`:

```json
{
  "content": [{
    "type": "text",
    "text": "✓ Aktif proje ayarlandı: E-ticaret Sitesi"
  }]
}
```

`get`:

```markdown
## Aktif Proje

**Proje:** E-ticaret Sitesi
**ID:** 6ba7b810-9dad-11d1-80b4-00c04fd430c8
**Açıklama:** Online satış platformu geliştirme projesi
**Görev Sayısı:** 12
```

Aktif proje yoksa:

```text
Henüz aktif proje ayarlanmamış.
```

`clear`:

```json
{
  "content": [{
    "type": "text",
    "text": "✓ Aktif proje ayarı kaldırıldı."
  }]
}
```

---

## gorev_hierarchy

Görev hiyerarşisini yönetir. `gorev_altgorev_olustur`, `gorev_ust_degistir` ve `gorev_hiyerarsi_goster` araçlarının
yerini tek araçta, `action` parametresiyle alır.

### Parametreler

| Parametre | Tip | Zorunlu | Açıklama | Varsayılan |
|-----------|-----|---------|----------|------------|
| `action` | string | ✅ | (create_subtask\|change_parent\|show) | - |
| `task_id` | string | `change_parent` için | Taşınacak görevin ID'si. `show` da görevi burada alır | - |
| `parent_id` | string | `create_subtask` için | Üst görevin ID'si. `change_parent` yeni üst görevi burada alır; boş ya da verilmezse kök seviye. `show` da gösterilecek görevi burada alır | - |
| `title` | string | `create_subtask` için | Alt görevin başlığı | - |
| `description` | string | ❌ | Alt görevin açıklaması (`create_subtask`) | - |
| `priority` | string | ❌ | Alt görevin önceliği (dusuk\|orta\|yuksek); verilmezse `orta` | `orta` |
| `due_date` | string | ❌ | Alt görevin son tarihi (YYYY-MM-DD) | - |
| `tags` | string | ❌ | Alt görevin etiketleri, etiketlerin virgülle ayrıldığı tek bir metin | - |

**İşlemler:**

- **create_subtask**: Üst görevin altına, onun projesinde, `beklemede` durumunda bir alt görev oluşturur. Üç değerden
  biri olmayan bir `priority` reddedilir ve alt görev oluşturulmaz
- **change_parent**: Görevi `parent_id` altına, boş ya da verilmezse kök seviyeye taşır. Yeni üst görev var olmalı;
  görevin kendisi ya da alt görevlerinden biri olamaz ve görevle aynı projede olmalıdır. Aracın önceki sürümündeki
  adlar olan `gorev_id` (görev için) ve `new_parent_id` (yeni üst görev için) takma ad olarak okunur: bildirilen ad
  değer içerdiğinde o, yoksa takma adı okunur
- **show**: Görevin hiyerarşisini gösterir: üstündeki görevler, alt görevlerinin sayısı ve kaçarı tamamlanmış,
  devam ediyor ya da beklemede; tamamlanma yüzdesi ve doğrudan alt görevleri

### Örnek Kullanım

```json
{
  "name": "gorev_hierarchy",
  "arguments": {
    "action": "create_subtask",
    "parent_id": "550e8400-e29b-41d4-a716-446655440000",
    "title": "API endpoint'lerini test et",
    "description": "Tüm REST API endpoint'lerinin unit test'lerini yaz"
  }
}
```

```json
{
  "name": "gorev_hierarchy",
  "arguments": {
    "action": "change_parent",
    "task_id": "7c9e6679-7425-40de-944b-e07fc1f90ae7",
    "parent_id": "550e8400-e29b-41d4-a716-446655440000"
  }
}
```

```json
{
  "name": "gorev_hierarchy",
  "arguments": {
    "action": "show",
    "parent_id": "550e8400-e29b-41d4-a716-446655440000"
  }
}
```

---

## gorev_bulk

Birden fazla görevde tek seferde işlem yapar. `gorev_batch_update`, `gorev_bulk_transition` ve `gorev_bulk_tag`
işlemlerinin yerini tek araçta, `operation` parametresiyle alır.

### Parametreler

| Parametre | Tip | Zorunlu | Açıklama | Varsayılan |
|-----------|-----|---------|----------|------------|
| `operation` | string | ✅ | (transition\|tag\|update) | - |
| `ids` | array | ✅ | Görevlerin ID'leri | - |
| `data` | object | ✅ | İşleme ait alanlar. Her işlemin ona ihtiyacı var; olmadan işlem reddedilir | - |

`data`'nın alanları işleme göre değişir.

**update:** Her görevi aynı alanlarla günceller. `data` şu alanları alır: `status` (dört durumdan biri),
`priority` (dusuk\|orta\|yuksek), `title` (boş olamaz), `description` ve `due_date` (YYYY-MM-DD). Başka adlı bir
alan hiçbir şeyi değiştirmez; geçersiz bir değer her görev için başarısız sayılır.

Alanlar arasında bir `status` varsa her görev, `gorev_guncelle`'deki durum geçişi kurallarından geçer:
`beklemede` durumundaki bir görev, beklediği bir görev `tamamlandi` olana kadar `devam_ediyor` durumuna
geçirilemez; alt görevlerinden biri `tamamlandi` değilken görev `tamamlandi` yapılamaz. Böyle bir görev,
nedeniyle birlikte başarısızlar arasında sayılır; öteki görevler değişir.

```json
{
  "name": "gorev_bulk",
  "arguments": {
    "operation": "update",
    "ids": ["550e8400-e29b-41d4-a716-446655440000", "7c9e6679-7425-40de-944b-e07fc1f90ae7"],
    "data": {
      "priority": "yuksek",
      "status": "devam_ediyor"
    }
  }
}
```

**transition:** Her görevi yeni bir duruma geçirir. `data` şu alanları alır: `status` (zorunlu, dört durumdan biri;
`new_status` da kabul edilir) ve boolean `force` (bağımlılık denetimini atla), `check_dependencies` ve `dry_run`
(rapor ver, hiçbir şeyi değiştirme). Verilmezlerse hepsi `false`'tur.

```json
{
  "name": "gorev_bulk",
  "arguments": {
    "operation": "transition",
    "ids": ["550e8400-e29b-41d4-a716-446655440000", "7c9e6679-7425-40de-944b-e07fc1f90ae7"],
    "data": {
      "status": "devam_ediyor",
      "check_dependencies": true,
      "dry_run": false
    }
  }
}
```

**tag:** Etiket ekler, kaldırır ya da değiştirir. `data` şu alanları alır: `tags` (zorunlu, etiket adları dizisi) ve
etiket işlemi `operation` (add\|remove\|replace; `tag_operation` da kabul edilir, verilmezse `add`), ayrıca
boolean `dry_run`.

```json
{
  "name": "gorev_bulk",
  "arguments": {
    "operation": "tag",
    "ids": ["550e8400-e29b-41d4-a716-446655440000"],
    "data": {
      "tags": ["acil", "backend"],
      "operation": "add"
    }
  }
}
```

**Yanıt:** Kaç görevin işlendiği, kaçının başarılı olduğu, başarısız olduğu ya da uyarı aldığı, ne kadar sürdüğü ve
başarıyla başarısız görevler, her başarısızlığın nedeniyle.

---

## gorev_filter_profile

Çalışma alanının filtre profillerini kaydeder, yükler, listeler ya da siler. Profil, bir adla `filter_profiles`
tablosunda saklanan bir arama filtresi kümesidir; görevler gibi çalışma alanına bağlıdır: bir çalışma alanında
kaydedilen profil başka çalışma alanında listelenmiyor.

### Parametreler

| Parametre | Tip | Zorunlu | Açıklama | Varsayılan |
|-----------|-----|---------|----------|------------|
| `action` | string | ✅ | (save\|load\|list\|delete) | - |
| `name` | string | `save` için | Profil adı. Bu adda bir profil varsa güncellenir, yoksa oluşturulur | - |
| `filters` | object | `save` için | Profilin tuttuğu filtreler; `gorev_search`'ün uyguladığı filtrelerdir, her biri bir metin: `durum` (beklemede, devam_ediyor, tamamlandi, iptal), `oncelik` (dusuk, orta, yuksek), `proje_id`, `etiket`, `son_tarih` (today, tomorrow, this_week, overdue, upcoming, no_date). En az bir filtre gerekli | - |
| `description` | string | ❌ | Profilin açıklaması (`save`) | - |
| `profile_id` | string | `load`, `delete` için | Profilin ID'si | - |
| `profile_name` | string | `load`, `delete` için | Profilin adı, `profile_id` yerine. Sayı olan bir metin ID'yi adlandırır | - |

**Yanıtlar:**

- `save` ve `load`: profil ID'si, adı, açıklaması, `gorev_search`'ün `mode=advanced` ile `filters` olarak aldığı
  JSON nesnesi biçimindeki filtreleri ve kaç kez yüklendiğiyle birlikte. `load` kullanımı sayar
- `list`: çalışma alanındaki profiller, aynı ayrıntılarla
- `delete`: silinen profilin adı ve ID'si

**Hatalar:** çalışma alanında olmayan bir profil bulunamaz; `gorev_search`'ün kabul etmediği filtreler (bilinmeyen
bir anahtar, metin olmayan bir değer, var olmayan bir durum, öncelik ya da son tarih filtresi) çağıranın hatasıdır
ve hiçbir şey saklanmaz.

### Örnek Kullanım

```json
{
  "name": "gorev_filter_profile",
  "arguments": {
    "action": "save",
    "name": "acil-gorevlerim",
    "description": "Önce yapılması gerekenler",
    "filters": {
      "durum": "beklemede",
      "oncelik": "yuksek"
    }
  }
}
```

```json
{
  "name": "gorev_filter_profile",
  "arguments": {
    "action": "load",
    "profile_name": "acil-gorevlerim"
  }
}
```

---

## gorev_ide

Sunucunun çalıştığı makinedeki IDE'lere Gorev uzantısını kurar, kaldırır, günceller ve durumunu gösterir.

### Parametreler

| Parametre | Tip | Zorunlu | Açıklama | Varsayılan |
|-----------|-----|---------|----------|------------|
| `action` | string | ✅ | (detect\|install\|uninstall\|status\|update) | - |
| `ide_type` | string | ❌ | (vscode\|cursor\|windsurf\|all). `install` ve `update` için gerekli, `all` tespit edilen tüm IDE'ler demek; `uninstall` için `vscode`, `cursor` ya da `windsurf`'dan biri gerekli ve `all` reddedilir; `detect` ve `status` yok sayar | - |
| `extension_id` | string | ❌ | `uninstall` için kaldırılacak uzantı; verilmezse Gorev uzantısı | - |

**İşlemler:**

- **detect**: Makinede tespit edilen IDE'ler; her biri türü, çalıştırılabilir dosyası, yapılandırma ve uzantı
  yollarıyla, ya da hiçbir IDE tespit edilmediği
- **install**: GitHub'dan sorulan en son sürüm, seçilen IDE'ye ya da tespit edilen tüm IDE'lere kurulur: sürüm ve
  IDE başına başarılı olup olmadığı
- **uninstall**: Uzantı IDE'den kaldırılır
- **status**: Tespit edilen her IDE için uzantının kurulu olup olmadığı ve sürümü, en son sürümden eski olup
  olmadığı. En son sürüm GitHub'dan sorulur; ağ yoksa rapor onsuz devam eder
- **update**: En son sürüm, IDE'deki sürümün üzerine kurulur; yanıtı `install` ile aynıdır

### Örnek Kullanım

```json
{
  "name": "gorev_ide",
  "arguments": {
    "action": "install",
    "ide_type": "all"
  }
}
```

```json
{
  "name": "gorev_ide",
  "arguments": {
    "action": "status"
  }
}
```

---

## gorev_context

AI oturumunun çalıştığı görevi yönetir. `gorev_set_active`, `gorev_get_active`, `gorev_recent` ve
`gorev_context_summary` araçlarının yerini tek araçta, `action` parametresiyle alır.

### Parametreler

| Parametre | Tip | Zorunlu | Açıklama | Varsayılan |
|-----------|-----|---------|----------|------------|
| `action` | string | ✅ | (set_active\|get_active\|recent\|summary) | - |
| `task_id` | string | `set_active` için | Aktif yapılacak görevin ID'si | - |
| `limit` | number | ❌ | `recent` için kaç görev gösterileceği | 5 |

**İşlemler:**

- **set_active**: Oturumun aktif görevini ayarlar ve görevin görüntülendiğini kaydeder.
  `beklemede` durumundaki bir görev, tamamlanmamış bir görevi beklemiyorsa, aktif görev
  yapıldığında `devam_ediyor` durumuna geçer
- **get_active**: Aktif görev; durumu, önceliği, projesi ve açıklamasıyla, ya da aktif görev olmadığı
- **recent**: Oturumun en son uğraştığı görevler
- **summary**: Aktif görev, çalışılan proje, oturumun oluşturduğu, güncellediği ve tamamladığı görevler, sıradaki
  görevler ve engelleyen görevler

### Örnek Kullanım

```json
{
  "name": "gorev_context",
  "arguments": {
    "action": "set_active",
    "task_id": "550e8400-e29b-41d4-a716-446655440000"
  }
}
```

---

## gorev_search

Görevleri doğal dil, gelişmiş filtreler ya da arama geçmişiyle arar. `gorev_nlp_query`, `gorev_search_advanced`
ve `gorev_search_history` araçlarının yerini tek araçta, `mode` parametresiyle alır.

### Parametreler

| Parametre | Tip | Zorunlu | Açıklama | Varsayılan |
|-----------|-----|---------|----------|------------|
| `mode` | string | ✅ | (nlp\|advanced\|history) | - |
| `query` | string | `nlp` için | Arama metni; gelişmiş modda isteğe bağlı | - |
| `filters` | object | ❌ | Gelişmiş modda uygulanan filtreler, her biri bir metin: `durum`, `oncelik`, `proje_id`, `etiket`, `son_tarih` (`gorev_filter_profile`'ın değerleri tam olarak bunlardır) | - |
| `limit` | number | ❌ | Geçmiş modunda kaç arama gösterileceği (en çok 100) | 20 |
| `max_results` | number | ❌ | Gelişmiş modda aramanın en fazla kaç sonuç döndürdüğü | 50 |
| `sort_by` | string | ❌ | Gelişmiş modda sonuçların neye göre sıralandığı (relevance\|created\|updated\|due_date\|priority) | `relevance` |
| `sort_direction` | string | ❌ | Gelişmiş modda sıralamanın yönü (asc\|desc) | `desc` |
| `use_fuzzy_search` | boolean | ❌ | Gelişmiş modda tam metin araması `max_results`'ın yarısından az sonuç bulduğunda bulanık aramanın çalışıp çalışmayacağı | `true` |
| `fuzzy_threshold` | number | ❌ | Gelişmiş modda bulanık bir eşleşmenin gereken benzerliği, 0.0 ile 1.0 arasında | 0.6 |

Değerleri dışında bir `sort_by` ya da `sort_direction` reddedilir. Tamamlanan görevler de sonuçlara girer.

**Şemanın bildirmediği parametreler:** işleyici arama metnini `arama_metni` adıyla da okur.

### Mod: nlp

Doğal dil sorgularını anlar:

```json
{
  "name": "gorev_search",
  "arguments": {
    "mode": "nlp",
    "query": "kullanıcı kayıt formu"
  }
}
```

Durumun değişmesini isteyen bir sorgu da `gorev_guncelle`'deki durum geçişi kurallarına uyar: bitmemiş bir
görevi bekleyen görev başlatılmaz, bitmemiş alt görevi olan görev tamamlanmaz; o zaman sorgu hiçbir görevi
değiştirmez ve bir arama olarak yanıtlanır.

### Mod: advanced

Sorgu dizisindeki anahtar:değer örüntülerini çözer:

```json
{
  "name": "gorev_search",
  "arguments": {
    "mode": "advanced",
    "query": "durum:devam_ediyor oncelik:yuksek etiket:frontend"
  }
}
```

`filters` verilmediğinde sorgu şöyle ayrıştırılır:

```json
{
  "filters": {
    "durum": "devam_ediyor",
    "oncelik": "yuksek",
    "etiket": "frontend"
  }
}
```

Yanıt; sorguyu, kaç sonuç olduğunu, ne kadar sürdüğünü, bulanık aramanın kullanılıp kullanılmadığını ve en iyi beş
sonucu gösterir.

### Mod: history

Bu araçla, hangi modda olursa olsun, çalışma alanında yapılan aramaları en yeniden eskiye doğru listeler: arama
metni, kaç sonucu olduğu, ne kadar sürdüğü, ne zaman yapıldığı ve filtreleri varsa filtreleri. Aramalar, görevler
gibi çalışma alanına bağlı olarak `search_history` tablosunda saklanır: bir çalışma alanında yapılan arama başka
çalışma alanının geçmişinde görünmez. Hiç arama yapılmadıysa yanıt bunu söyler.

```json
{
  "name": "gorev_search",
  "arguments": {
    "mode": "history",
    "limit": 5
  }
}
```

**Yanıt:**

```text
## 🕘 Arama Geçmişi (2)

1. 'release notes' — 1 sonuç, 5 ms, 2026-12-17 18:29
2. 'login' — 3 sonuç, 12 ms, 2026-12-17 18:28, filtreler: {"durum":"beklemede"}
```

---

## gorev_file_watch_add

Bir görev için izlenecek dosya yolunu ekler.

### Parametreler

| Parametre | Tip | Zorunlu | Açıklama | Varsayılan |
|-----------|-----|---------|----------|------------|
| `task_id` | string | ✅ | Var olan bir görevin ID'si | - |
| `file_path` | string | ✅ | İzlenecek dosyanın yolu | - |

### Örnek Kullanım

```json
{
  "name": "gorev_file_watch_add",
  "arguments": {
    "task_id": "550e8400-e29b-41d4-a716-446655440000",
    "file_path": "/path/to/project/tasks.md"
  }
}
```

---

## gorev_file_watch_remove

Bir görev için izlenen dosya yolunu kaldırır.

### Parametreler

| Parametre | Tip | Zorunlu | Açıklama | Varsayılan |
|-----------|-----|---------|----------|------------|
| `task_id` | string | ✅ | Görevin ID'si | - |
| `file_path` | string | ✅ | İzleme listesinden çıkarılacak dosyanın yolu | - |

### Örnek Kullanım

```json
{
  "name": "gorev_file_watch_remove",
  "arguments": {
    "task_id": "550e8400-e29b-41d4-a716-446655440000",
    "file_path": "/path/to/project/tasks.md"
  }
}
```

---

## gorev_file_watch_list

Bir görev için izlenen dosya yollarını listeler.

### Parametreler

| Parametre | Tip | Zorunlu | Açıklama | Varsayılan |
|-----------|-----|---------|----------|------------|
| `task_id` | string | ❌ | Yolları listelenecek görevin ID'si; verilmezse tüm izlenen yollar görevleriyle listelenir | - |

**Yanıt:** Görevin tam adıyla birlikte izlenen yolları, ya da yol olmadığı. `task_id` verilmezse her izlenen yol,
bağlı olduğu görevlerle, ya da hiçbir yol izlenmediği.

### Örnek Kullanım

```json
{
  "name": "gorev_file_watch_list",
  "arguments": {
    "task_id": "550e8400-e29b-41d4-a716-446655440000"
  }
}
```

---

## gorev_file_watch_stats

Dosya izleyicinin istatistiklerini ve yapılandırmasını gösterir.

### Parametreler

Bu araç parametre almaz.

**Yanıt:** Kaç yolun, kaç görev için izlendiği; sonra yapılandırma: bir değişikliğin görevin durumunu güncelleyip
güncellemediği, bekleme süresi (debounce), en büyük dosya boyutu, izlenen uzantılar ve yok sayılan örüntüler.

Dosya izleyici başlatılamadı: dört dosya izleme aracı da "kullanılamıyor" yanıtı verir.

Durum güncellemesi açıkken (bkz. `gorev_file_watch_stats`), `beklemede` durumundaki bir görev
`devam_ediyor` durumuna geçer; beklediği bir görev `tamamlandi` olmadıkça geçmez (`gorev_guncelle`'deki kural burada da geçerlidir).

### Örnek Kullanım

```json
{
  "name": "gorev_file_watch_stats",
  "arguments": {}
}
```

---

## ozet_goster

Çalışma alanının özetini gösterir.

### Parametreler

Bu araç parametre almaz.

### Örnek Kullanım

```json
{
  "name": "ozet_goster",
  "arguments": {}
}
```

### Yanıt

Proje ve görev sayıları, durumlara göre görev dağılımı (`beklemede`, `devam_ediyor`, `tamamlandi`) ve önceliklere
göre dağılım (`yuksek`, `orta`, `dusuk`):

```markdown
## Özet Rapor

**Toplam Proje:** 3
**Toplam Görev:** 15

### Durum Dağılımı
- Beklemede: 8
- Devam Ediyor: 3
- Tamamlandı: 4

### Öncelik Dağılımı
- Yüksek: 5
- Orta: 7
- Düşük: 3
```

---

## gorev_suggestions

Çalışma alanındaki görevlere bakarak sıradaki işler için öneriler verir.

### Parametreler

| Parametre | Tip | Zorunlu | Açıklama | Varsayılan |
|-----------|-----|---------|----------|------------|
| `limit` | number | ❌ | Döndürülecek en fazla öneri sayısı | 10 |
| `types` | array | ❌ | Döndürülecek öneri türleri: `deadline_risk`, `next_action`, `similar_task` ve `template`'den oluşan bir dizi; verilmezse her tür | - |

**Yanıt:** Kaç öneri olduğu ve ne kadar sürdükleri; türlerine göre gruplu olarak: son tarihini kaçırma riski
taşıyan bir görev, atılacak sonraki adım, aktif göreve benzer bir görev ve uyan bir şablon. Her öneri önceliğini,
başlığını, açıklamasını, atılacak adımı, bir güven değerini ve ilgili olduğu görevi gösterir.

### Örnek Kullanım

```json
{
  "name": "gorev_suggestions",
  "arguments": {}
}
```

---

## gorev_export

Çalışma alanındaki görevleri, sunucunun çalıştığı makinede bir dosyaya yazar. `gorev_import` okuduğu dosya JSON
dosyasıdır. CSV dosyası, bir tablo için her göreve bir satır tutar.

### Parametreler

| Parametre | Tip | Zorunlu | Açıklama | Varsayılan |
|-----------|-----|---------|----------|------------|
| `output_path` | string | ✅ | Yazılacak dosyanın yolu. Eksik bir dizin oluşturulur | - |
| `format` | string | ❌ | (json\|csv) | `json` |
| `include_completed` | boolean | ❌ | Tamamlanan görevler dahil edilsin | `true` |
| `include_dependencies` | boolean | ❌ | Dışa aktarılan görevler arasındaki bağlantılar | `true` |
| `include_templates` | boolean | ❌ | Çalışma alanının şablonları, yalnızca JSON dosyasında | `false` |
| `include_ai_context` | boolean | ❌ | Görevlerle ilgili AI etkileşimleri, yalnızca JSON dosyasında | `false` |
| `project_filter` | array | ❌ | Proje ID'leri. Yalnızca bu projelerin görevleri | - |
| `date_range` | object | ❌ | RFC 3339 tarih-saatleri olarak `{ "from", "to" }`. Yalnızca bu aralıkta oluşturulan görevler | - |

JSON dosyası projeleri, görevleri, etiketleri ve etiket bağlantılarını, görevler arasındaki bağımlılıkları ve
istenmişse şablonlarla AI bağlamını tutar. CSV dosyasında `ID`, `Title`, `Description`, `Status`, `Priority`,
`Project`, `Created`, `Updated` ve `Tags` sütunları vardır; etiketler `;` ile ayrılır.

Dosya, yolunun yanında geçici bir adla yazılır ve tamamlanınca yerine yerleştirilir; başarısız bir dışa aktarma var olan
dosyayı olduğu gibi bırakır. Yeni dosya yalnızca sahibi tarafından okunabilir.

### Örnek Kullanım

```json
{
  "name": "gorev_export",
  "arguments": {
    "output_path": "/home/user/gorev-backup.json",
    "include_templates": true
  }
}
```

---

## gorev_import

`gorev_export` ile yazılmış bir dosyayı çalışma alanına okur.

### Parametreler

| Parametre | Tip | Zorunlu | Açıklama | Varsayılan |
|-----------|-----|---------|----------|------------|
| `file_path` | string | ✅ | Sunucunun çalıştığı makinedeki bir JSON dışa aktarma dosyasının yolu | - |
| `import_mode` | string | ❌ | (merge), tek mod. Bir içe aktarma çalışma alanının verisini hiçbir zaman değiştirmez | `merge` |
| `conflict_resolution` | string | ❌ | (skip\|overwrite\|prompt), aşağıya bakın | `skip` |
| `preserve_ids` | boolean | ❌ | Dosyanın ID'leri korunsun. Verilmezse dosyadaki her şey yeni ID'ler alır, kayıtlar arasındaki başvurular bunları izler | `false` |
| `dry_run` | boolean | ❌ | Dosyanın ne tuttuğunu ve neyin var olduğunu raporla, hiçbir şeyi değiştirme | `false` |
| `project_mapping` | object | ❌ | Dosyadaki bir proje ID'si için, görevlerinin gideceği çalışma alanındaki projenin ID'si | - |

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

### Örnek Kullanım

```json
{
  "name": "gorev_import",
  "arguments": {
    "file_path": "/home/user/gorev-backup.json",
    "conflict_resolution": "overwrite",
    "dry_run": true
  }
}
```

---

## gorev_ai

Proje için yapılandırılmış bir yapay zeka sağlayıcısını çağırır. Sekiz işlemli tek araç: `configure`, `chat`,
`suggest`, `analyze`, `decompose`, `search`, `estimate` ve `status`.

### Parametreler

| Parametre | Tip | Zorunlu | Açıklama | Varsayılan |
|-----------|-----|---------|----------|------------|
| `action` | string | ✅ | (configure\|chat\|suggest\|analyze\|decompose\|search\|estimate\|status) | - |
| `project_id` | string | ❌ | Üzerinde işlem yapılan proje; verilmezse aktif proje | - |
| `provider` | string | `configure` için | (openrouter\|anannas) | - |
| `api_key` | string | `configure` için | Sağlayıcının anahtarı | - |
| `model` | string | ❌ | Model tanımlayıcısı (`configure`) | `openai/gpt-4o-mini` |
| `temperature` | number | ❌ | (`configure`) | 0.7 |
| `max_tokens` | number | ❌ | (`configure`) | 2000 |
| `message` | string | `chat` için | Gönderilecek mesaj | - |
| `max_results` | number | ❌ | (`suggest`) | 10 |
| `context` | string | ❌ | Önerilerin hesaba kattığı metin (`suggest`) | - |
| `task_id` | string | `decompose` için | Bölünecek görevin ID'si | - |
| `max_depth` | number | ❌ | (`decompose`) | 3 |
| `title` | string | `estimate` için | Süresi tahmin edilecek görevin başlığı | - |
| `description` | string | ❌ | Tahminin dayandığı açıklama (`estimate`) | - |
| `tags` | array | ❌ | Tahminin dayandığı etiket adları (`estimate`) | - |
| `query` | string | `search` için | Arama metni | - |
| `limit` | number | ❌ | (`search`) | 10 |

**İşlemler:**

- **configure**: Sağlayıcıyı çalışan süreçte kaydeder; bu kayıt sağlayıcıyı, anahtarı ve ağı denetler. Sonra
  sağlayıcıyı, anahtarı ve modeli proje için veritabanına saklar. Anahtar saklanmadan önce mühürlenir: mühürleyen
  anahtar, yalnız sahibinin okuyabildiği `~/.gorev-daemon/ai.key` dosyasıdır; tek başına kopyalanan veritabanı
  anahtar ele vermez. Yanıt projeyi, sağlayıcıyı ve modeli adlandırır. Sürecin kaydedemediği bir sağlayıcı,
  sağlayıcının hatasıyla yanıtlanır ve hiçbir şey saklanmaz. Anahtar ancak mühürlenerek saklanır: mühürleme
  olmazsa da hiçbir şey saklanmaz ve neden yanıtla birlikte verilir.
- **chat**: Mesajı sağlayıcıya gönderir, modelin yanıtıyla yanıtlar.
- **suggest**: Modelin proje için önerileriyle yanıtlar: açıklamalı başlıkların numaralı listesi, ya da öneri olmadığı.
- **analyze**: Projenin görev sayılarını modele gönderir ve analiziyle yanıtlar: risk düzeyi, kritik yol, risk
  etkenleri, darboğazlar ve öneriler.
- **decompose**: Görevi modele gönderir ve önerdiği alt görevlerle yanıtlar: her birinin açıklaması, tahmini saati
  ve bağımlılıklarıyla numaralı bir liste, ya da görevin bölünemediği.
- **search**: Arama metninde `gorev_search`'ün tam metin aramasını çalıştırır. Yapılandırma yoksa yanıt başlığında
  bunu söyler; varsa her sonucun açıklamasını ekler. Arama `gorev_search`'ün geçmişine kaydedilir.
- **estimate**: Başlığı, açıklaması ve etiketleriyle tanımlanan bir görevin tahmini saatini, modelin güven değeri ve
  gerekçesiyle yanıtlar.
- **status**: Projenin yapay zeka yapılandırması olup olmadığını, varsa sağlayıcısını ve modelini söyler.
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
parametresi, yanıtta adlandırılır. Yanıtlar sürecin dilini (`GOREV_LANG`, `--lang`) izler.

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

### Örnek Kullanım

```json
{
  "name": "gorev_ai",
  "arguments": {
    "action": "configure",
    "provider": "openrouter",
    "api_key": "sk-or-..."
  }
}
```

```json
{
  "name": "gorev_ai",
  "arguments": {
    "action": "decompose",
    "task_id": "550e8400-e29b-41d4-a716-446655440000",
    "max_depth": 2
  }
}
```

```json
{
  "name": "gorev_ai",
  "arguments": {
    "action": "estimate",
    "title": "Migrate the login form to the new API",
    "tags": ["backend", "auth"]
  }
}
```

---

## 💡 Kullanım İpuçları

### 1. ID Yönetimi

- Görev ID'leri UUID formatındadır; araçlar tam ID'yi ya da ilk 8 ve daha fazla karakterini alır
- Tam ID'yi `gorev_listele` ve `gorev_detay` gösterir; `proje_gorevleri` yalnızca ilk 8 karakteri gösterir. Kısa
  bir ID'yi yalnızca tek bir görev başlıyorsa araçlar alır
- Bir görev başlığıyla referans verilemez

### 2. Durum Geçişleri

Önerilen durum geçiş sırası:

```text
beklemede → devam_ediyor → tamamlandi
```

Dördüncü durum `iptal`'dir. `devam_ediyor` için beklenen tüm görevlerin, `tamamlandi` için tüm alt görevlerin
tamamlanmış olması gerekir.

### 3. Öncelik Seviyeleri

- **yuksek**: Acil ve kritik işler
- **orta**: Normal iş akışı
- **dusuk**: İleride yapılabilecek işler

### 4. Hatalar

Bir araç, hataları araç sonucu olarak (`isError: true`) iletisiyle yanıtlar: var olmayan bir görev ya da proje,
geçersiz bir durum ya da öncelik, eksik bir zorunlu parametre. Yanıtta neyin yanlış olduğu adlandırılır.

---

## 🔄 Gelecek Sürümlerde Eklenecek Araçlar

### Planlanan Araçlar

1. ~~**gorev_bagla** - Görevler arası bağımlılık oluşturma~~ ✅ Eklendi (gorev_bagimlilik_ekle)
2. ~~**gorev_ara** - Görevlerde arama yapma~~ ✅ Eklendi (gorev_search)
3. ~~**gorev_filtrele** - Çoklu kriterlere göre filtreleme~~ ✅ Eklendi (gorev_search, gorev_filter_profile)
4. ~~**gorev_etiketle** - Görevlere etiket ekleme~~ ✅ Eklendi (gorev_bulk, tag işlemi)
5. **gorev_not_ekle** - Göreve not/yorum ekleme
6. **proje_sil** - Proje silme (görevleriyle birlikte)
7. **rapor_olustur** - Detaylı proje raporları
8. ~~**proje_ihrac** - Projeyi JSON/Markdown formatında dışa aktarma~~ ✅ Eklendi (gorev_export)
9. ~~**proje_ice_aktar** - JSON formatında proje içe aktarma~~ ✅ Eklendi (gorev_import)
10. **gorev_istatistik** - Görev tamamlanma süreleri ve istatistikler

### Özellik Önerileri

Yeni araç önerileri için [GitHub Issues](https://github.com/msenol/gorev/issues) üzerinden talepte bulunabilirsiniz.

---

## 📚 İlgili Dokümantasyon

- [Kullanım Kılavuzu](usage.md) - Pratik kullanım örnekleri
- [Örnekler](../../examples/quick-start-examples.md) - Gerçek dünya senaryoları
- [API Referansı](../../api/reference.md) - Programatik erişim
- [MCP Araçları Referansı](../../api/MCP_TOOLS_REFERENCE.md) - İngilizce eksiksiz referans
