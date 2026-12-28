# Arama ve Filtreleme Kılavuzu

**Geçerli Olduğu Sürüm:** v0.18.1
**Son Güncelleme:** 18 Aralık 2026

Bir görevi bulmanın, sık kullandığınız filtreleri saklamanın ve sıradaki işi seçmenin yolu. Hepsi üç
araçta toplanır: `gorev_search`, `gorev_filter_profile` ve `gorev_suggestions`; `gorev_listele` de
hızlı filtreleriyle işin basit yanını görür.

## İçindekiler

1. [Hızlı Başlangıç](#hızlı-başlangıç)
2. [gorev_search ile Arama](#gorev_search-ile-arama)
3. [Filtre Profilleri](#filtre-profilleri)
4. [Listeleme ve Hızlı Filtreler](#listeleme-ve-hızlı-filtreler)
5. [Öneriler](#öneriler)
6. [Pratik Örnekler](#pratik-örnekler)
7. [İpuçları ve Püf Noktaları](#ipuçları-ve-püf-noktaları)
8. [Komut Satırından](#komut-satırından)
9. [Teknik Detaylar](#teknik-detaylar)

## Hızlı Başlangıç

Bir görevi bulmanın üç yolu var; soruya en yakın olanı seçin:

**1. Duruma, etikete ya da teslim tarihine göre listele** (`gorev_listele`): aktif projenin
`devam_ediyor` görevleri, `bug` etiketli görevler, gelecek hafta teslim olanlar.

**2. Bir cümleyle sor** (`gorev_search`, `mode=nlp`): "yüksek öncelikli görevler".

**3. Metin ve filtrelerle ara** (`gorev_search`, `mode=advanced`): başlıkta ya da açıklamada "login"
geçen, `yuksek` öncelikli görevler.

Her araçtan dönen yanıt metindir; asistan onu okur. Parametrelerin tam listesi
[MCP Araçları Referansı](../../gorev-mcpserver/docs/mcp-araclari.md) içinde; bu kılavuz bir amaca nasıl
ulaşıldığını gösterir.

## gorev_search ile Arama

`gorev_search` üç kipli (mode) tek araçtır: `nlp`, `advanced` ve `history`. v0.15 sürümünün
`gorev_search_advanced`, `gorev_nlp_query` ve `gorev_search_history` araçlarının yerini alır.

### Mod: nlp

Türkçe kalıpları tanır ve kalıbın sorduğu görevleri verir:

| Sorgudaki kalıp       | Verdiği görevler                                  |
|-----------------------|---------------------------------------------------|
| `bugün`               | Oturumun bugün uğraştığı görevler                 |
| `son oluşturduğum`    | En son oluşturulan görev                          |
| `son oluşturulan`     | En son oluşturulan görevler, en çok beş           |
| `yüksek öncelik`      | Yüksek öncelikli görevler, durumu ne olursa olsun |
| `tamamlanmamış`       | Beklemede ve devam eden görevler                  |
| `devam eden`          | Devam eden görevler                               |
| `tamamlanan`          | Tamamlanan görevler                               |
| `acil`                | Önümüzdeki yedi gün içinde teslim olacak görevler |
| `gecikmiş`            | Teslim tarihi geçmiş görevler                     |
| `blokaj`              | Tamamlanmamış bir görevi bekleyen görevler        |
| `etiket:ad`, `tag:ad` | Bu etiketi taşıyan görevler                       |

```json
{
  "name": "gorev_search",
  "arguments": {
    "mode": "nlp",
    "query": "yüksek öncelikli görevler"
  }
}
```

`yüksek öncelikli` gibi bir sözcük de `yüksek öncelik` kalıbını taşır. Sorguda iki kalıp geçerse önce geçen
yanıtlar. Hiçbiri geçmiyorsa başlık ya da açıklama sorgudaki her sözcüğü içeren görevler verilir;
`proje:` ya da `project:` ile başlayan bir sorgu görev vermez. Sorgu yalnız okur: hiçbir görevi değiştirmez.

**Yanıt**, bulunan görevleri durumu, önceliği, projesi, etiketleri ve son tarihiyle listeler; sonuç yoksa
bunu söyler.

### Mod: advanced

Tam metin arama (FTS5) ve filtreler. Parametreler:

| Parametre          | Varsayılan | Anlamı                                                              |
|--------------------|------------|---------------------------------------------------------------------|
| `query`            |            | Başlık, açıklama ve etiketlerde aranacak metin                       |
| `filters`          |            | Aşağıdaki filtrelerden herhangi biri, her biri bir metin             |
| `max_results`      | 50         | En çok kaç sonuç                                                     |
| `sort_by`          | relevance  | `relevance`, `created`, `updated`, `due_date` ya da `priority`       |
| `sort_direction`   | desc       | `asc` ya da `desc`                                                   |
| `use_fuzzy_search` | true       | Metin az sonuç bulduğunda bulanık aramaya geçilsin mi                |
| `fuzzy_threshold`  | 0.6        | 0.0 ile 1.0 arasında benzerlik eşiği                                 |

**Filtreler**, her biri tek bir metindir; bir profil de tam olarak bunları saklar:

| Filtre     | Değerler                                                                  |
|------------|---------------------------------------------------------------------------|
| `durum`    | `beklemede`, `devam_ediyor`, `tamamlandi`, `iptal`                        |
| `oncelik`  | `dusuk`, `orta`, `yuksek`                                                 |
| `proje_id` | Bir projenin ID'si                                                        |
| `etiket`   | Bir etiket adı                                                            |
| `son_tarih`| `today`, `tomorrow`, `this_week`, `overdue`, `upcoming`, `no_date`        |

Yalnızca filtre verilmiş bir arama metin aramaz, filtrelerin uydurduğu her görevi getirir; `query` da
verilirse sonuçlar hem metni hem filtreleri karşılar. Tamamlanan görevler de sonuçlarda olur.

**Sorgudan filtre:** `filters` verilmediğinde sorgudaki `anahtar:değer` çiftleri filtreye çevrilir:

```json
{
  "name": "gorev_search",
  "arguments": {
    "mode": "advanced",
    "query": "durum:devam_ediyor oncelik:yuksek etiket:frontend"
  }
}
```

Bu, `filters` olarak `{"durum": "devam_ediyor", "oncelik": "yuksek", "etiket": "frontend"}` vermekle
aynıdır. Değer, aramanın bildiği bir durum ya da öncelik olmalıdır; örneğin `durum:devam_ediyor`. Durum ve
öncelik adlandıran kalıplar da filtreye çevrilir, Türkçe ve İngilizce: "yüksek öncelik", "high priority",
"bekleyen", "pending", "devam eden", "in progress", "tamamlanan", "completed", "iptal edilen", "cancelled".
Bir filtrenin ilk biçimi uygulanır; sayılmayan bir biçim metin içinde kalır ve aranır. Filtre olmayan bir
sorguda, örneğin `login görevlerini göster`de, sözcükler başlık, açıklama ve etiketlerde aranır.

Metin ve filtre birlikte gerekiyorsa `query`'ye yalnızca metni, filtrelere ayrıntıyı verin:

```json
{
  "name": "gorev_search",
  "arguments": {
    "mode": "advanced",
    "query": "login",
    "filters": {
      "oncelik": "yuksek",
      "son_tarih": "overdue"
    },
    "sort_by": "due_date",
    "sort_direction": "asc",
    "max_results": 20
  }
}
```

**Yanıt**, sorguyu, kaç sonuç bulunduğunu, ne kadar sürdüğünü, bulanık aramanın kullanılıp
kullanılmadığını ve en iyi beş sonucu puanlarıyla gösterir:

```text
Advanced Search Results:
Query: 'login'
Found 3 results in 4 ms
Fuzzy search: false

Top results:
- Login button not working (Score: 0.87)
- Session expires early (Score: 0.74)
- Implement login validation (Score: 0.61)
```

`max_results` sonucun tamamını sınırlar; yanıt yalnızca ilk beşini gösterir.

### Mod: history

Bu araçla, hangi kipte olursa olsun, çalışma alanında yapılan aramaları en yeniden eskiye listeler:
arama metni, kaç sonucu olduğu, ne kadar sürdüğü, ne zaman yapıldığı ve filtreleri varsa filtreleri.

```json
{
  "name": "gorev_search",
  "arguments": {
    "mode": "history",
    "limit": 10
  }
}
```

**Yanıt**:

```text
## Arama Geçmişi (2)

1. 'login' — 3 results, 4 ms, 2026-12-18 09:41, filters: {"oncelik":"yuksek"}
2. 'yüksek öncelikli beklemede görevler' — 5 results, 12 ms, 2026-12-18 09:40
```

`limit` varsayılan olarak 20, en çok 100 arama gösterir. Aramalar, görevler gibi çalışma alanına bağlı
olarak `search_history` tablosunda saklanır: bir çalışma alanında yapılan arama başka çalışma alanının
geçmişinde görünmez. Hiç arama yapılmadıysa yanıt bunu söyler. Geçmişteki bir aramayı yinelemek için
metnini ve filtrelerini `mode=advanced` ile yeniden gönderin.

## Filtre Profilleri

Sık kullandığınız filtreleri bir ad altında saklar, sonra yükler, listeler ya da silersiniz. Hepsi
`gorev_filter_profile` aracıdır; `action` parametresi işlemi seçer: `save`, `load`, `list`, `delete`.

### Profil Kaydetme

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

`filters`, `gorev_search`'ün uyguladığı filtrelerden en az birini, her birini bir metin olarak alır.
Aynı adla bir profil varsa yerinde güncellenir, yoksa yeni bir profil kurulur. Bilinmeyen bir anahtar
ya da var olmayan bir değer çağıranın hatasıdır; hiçbir şey saklanmaz.

### Profil Yükleme

```json
{
  "name": "gorev_filter_profile",
  "arguments": {
    "action": "load",
    "profile_name": "acil-gorevlerim"
  }
}
```

**Yanıt**, profilin ID'sini, adını, açıklamasını, kaç kez yüklendiğini ve filtrelerini `gorev_search`'ün
alacağı JSON biçiminde verir:

```text
✅ Filter profile loaded: acil-gorevlerim (ID: 5)

- **ID:** 5
- **Name:** acil-gorevlerim
- **Description:** Önce yapılması gerekenler
- **Filters:** {"durum":"beklemede","oncelik":"yuksek"}
- **Use Count:** 1
💡 **Usage:** `gorev_search` with `mode=advanced` and `filters={"durum":"beklemede","oncelik":"yuksek"}`
```

Profil yüklemek aramayı yapmaz; yanıtın son satırı aramayı vermeyi gösterir. Asistan ikisini art arda
çağırır: önce `load`, sonra `gorev_search`. Profil, `profile_id` ile de adlandırılabilir.

### Profilleri Listeleme ve Silme

```json
{
  "name": "gorev_filter_profile",
  "arguments": {
    "action": "list"
  }
}
```

```json
{
  "name": "gorev_filter_profile",
  "arguments": {
    "action": "delete",
    "profile_name": "acil-gorevlerim"
  }
}
```

Profiller, görevler gibi çalışma alanına bağlıdır: bir çalışma alanında kaydedilen profil başka çalışma
alanında listelenmez.

### Kullanışlı Profiller

| Ad                  | Filtreler                                                           | Ne işe yarar                          |
|---------------------|---------------------------------------------------------------------|---------------------------------------|
| Acil Görevler       | `{"durum": "beklemede", "oncelik": "yuksek"}`                       | Önce yapılması gerekenler             |
| Gecikmişler         | `{"son_tarih": "overdue"}`                                          | Son tarihi geçen görevler             |
| Bu Hafta            | `{"son_tarih": "this_week"}`                                        | Bu hafta teslim olanlar               |
| Tarihi Olmayanlar   | `{"son_tarih": "no_date"}`                                          | Son tarih verilmemiş görevler         |
| Bir Projenin Açıkları| `{"proje_id": "<proje ID'si>", "durum": "beklemede"}`             | Bir projenin beklemede görevleri      |
| Bir Etiketin Devam Edenleri | `{"etiket": "frontend", "durum": "devam_ediyor"}`           | Bir etiketin sürmekte olan işleri     |

Aynı profil, bir `son_tarih` filtresiyle birlikte `durum` vermediğinde tamamlanan görevleri de getirir;
yalnızca açık görevleri istiyorsanız `durum` ekleyin.

## Listeleme ve Hızlı Filtreler

Arama kadar esnek olmayan, ama hiyerarşik ağaç olarak ve aktif projeyle çalışan araç `gorev_listele`:

```json
{
  "name": "gorev_listele",
  "arguments": {
    "status": "devam_ediyor",
    "filter": "urgent",
    "sort": "due_date_asc",
    "all_projects": false,
    "limit": 20
  }
}
```

- `status`: dört durumdan biri.
- `tag`: bir etiket adı.
- `filter`: `urgent` (7 gün içinde teslim) ya da `overdue` (son tarihi geçmiş).
- `sort`: `due_date_asc` ya da `due_date_desc`.
- `all_projects`: `false` ya da verilmezse yalnızca aktif projenin görevleri; `true` ise tüm projeler.
- `limit` ve `offset`: kök görevleri sayfalara böler (varsayılan 50, en çok 200); alt görevler üstleriyle
  birlikte gösterilir.

`gorev_listele`'yi seçin, görevleri alt görevleriyle birlikte görmek istiyorsunuz; `gorev_search`'ü
birden çok filtre ya da metin gerektiğinde. Listeleme hiçbir şey kaydetmez; arama geçmişe yazılır.

## Öneriler

Ne arayacağınızı bilmiyorsanız `gorev_suggestions` çalışma alanından öneri üretir; bu bir arama değil,
"sıra neye gelir" sorusunun yanıtıdır:

```json
{
  "name": "gorev_suggestions",
  "arguments": {
    "limit": 10,
    "types": ["deadline_risk", "next_action"]
  }
}
```

Öneri türleri:

- **Deadline Warnings**: son tarihini kaçırma riski taşıyan görevler
- **Next Actions**: aktif görevden sonra yapılacaklar
- **Similar Tasks**: aktif göreve benzeyen görevler
- **Template Suggestions**: duruma uyan bir şablon

`limit` öneri sayısını (varsayılan 10), `types` hangi türlerin istendiğini sınırlar; `types` verilmezse
her türden öneri gelir. Her öneri bir öncelik, bir açıklama, yapılacak işlem, bir güven yüzdesi ve ilgili
görevle gösterilir. Aktif görev `gorev_context` ile ayarlanmışsa öneriler ona göre biçimlenir.

## Pratik Örnekler

### 1. Günlük Görev Kontrolü

Bugün teslimi gelen ve gecikmiş görevler:

```json
{
  "name": "gorev_search",
  "arguments": {
    "mode": "advanced",
    "filters": { "son_tarih": "overdue" },
    "sort_by": "due_date",
    "sort_direction": "asc"
  }
}
```

Aynı arama `son_tarih` filtresini `today` yaparak bugüne, `this_week` yaparak haftaya çevrilir.

### 2. Proje Temizliği

Bir projedeki tamamlanmış görevler:

```json
{
  "name": "gorev_search",
  "arguments": {
    "mode": "advanced",
    "filters": {
      "proje_id": "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
      "durum": "tamamlandi"
    },
    "sort_by": "updated",
    "sort_direction": "desc"
  }
}
```

### 3. Bug Avı

Başlığında ya da açıklamasında "bug" geçen, `bug` etiketli açık görevler; yazım hatası da olsa bulunur:

```json
{
  "name": "gorev_search",
  "arguments": {
    "mode": "advanced",
    "query": "bug",
    "filters": {
      "etiket": "bug",
      "durum": "beklemede"
    },
    "use_fuzzy_search": true
  }
}
```

Yalnızca bir durumu arayabildiğiniz için `devam_ediyor` görevler için aynı aramayı `durum` filtresini
değiştirerek yineleyin.

### 4. Sprint Planlama

Beklemede olan yüksek öncelikli görevler, önce en yakın teslimli:

```json
{
  "name": "gorev_search",
  "arguments": {
    "mode": "advanced",
    "filters": {
      "durum": "beklemede",
      "oncelik": "yuksek"
    },
    "sort_by": "due_date",
    "sort_direction": "asc",
    "max_results": 30
  }
}
```

## İpuçları ve Püf Noktaları

### 1. Doğru Aracı Seçin

- **`gorev_listele`**: durum, etiket, hızlı filtre; hiyerarşik ağaç; aktif proje.
- **`gorev_search` nlp**: bir cümle; hızlı, kalıplarla sınırlı.
- **`gorev_search` advanced**: metin, birden çok filtre, sıralama, en çok sonuç.
- **`gorev_filter_profile`**: aynı filtreyi her gün.

### 2. Etkili Arama Stratejileri

- **Anahtar kelimeler**: kısa ve belirgin terimler; "login" gibi.
- **Etiket sistemi**: görevleri kategorize etmek için etiketleri kullanın; `etiket` filtresi tam adı arar.
- **Son tarih filtreleri**: `overdue`, `today`, `this_week`, `upcoming`, `no_date`; bir tarih aralığı
  gerekiyorsa `sort_by=due_date` ile sıralayıp `max_results` ile sınırlayın.
- **Tamamlananlar**: arama onları da getirir; açık görevleri istiyorsanız `durum` filtresini verin.

### 3. Filtre Profili İpuçları

- **Anlamlı isimler**: profile açıklayıcı bir ad verin.
- **Açıklama**: `description` alanı ile neye yaradığını yazın.
- **Güncelleme**: aynı adla `save` etmek profili yerinde günceller; yeni bir profil açmaz.

### 4. Bulanık Arama İpuçları

- Bulanık arama, tam metin arama `max_results`'ın yarısından az sonuç bulduğunda devreye girer.
- Benzerlik, sorgunun başlığın, açıklamanın ya da etiketlerin tamamıyla Levenshtein benzerliğidir; uzun
  bir başlığın içindeki bir yazım hatası için düşük puan verir, kısa ve başlığa benzeyen sorgular için
  iyidir.
- Eşiği (`fuzzy_threshold`) düşürmek daha çok, yükseltmek daha az sonuç getirir; varsayılan 0.6.

### 5. Hata Ayıklama

- **Sonuç bulunamadı**: filtreleri gevşetin; `durum`'u çıkarın; `use_fuzzy_search=true` bırakın; yazımı
  `gorev_search` `mode=history` ile önceki aramalarla karşılaştırın.
- **Çok fazla sonuç**: `max_results`'ı düşürün, bir filtre ekleyin, `sort_by` ile sıralayın.
- **Filtre çalışmıyor**: her filtre tek bir metindir; bir liste (`["beklemede", "devam_ediyor"]`)
  verilirse uygulanmaz. Bilinmeyen bir anahtar da yok sayılır.

## Komut Satırından

Aynı araçlar `gorev mcp call` ile çağrılır; değer JSON ise JSON olarak alınır:

```bash
# Doğal dil
gorev mcp call gorev_search mode=nlp 'query=yüksek öncelikli görevler'

# Filtrelerle
gorev mcp call gorev_search mode=advanced \
  'filters={"durum":"beklemede","oncelik":"yuksek"}' sort_by=due_date sort_direction=asc

# Geçmiş
gorev mcp call gorev_search mode=history limit=5

# Profil
gorev mcp call gorev_filter_profile action=save name=acil-gorevlerim \
  'filters={"durum":"beklemede","oncelik":"yuksek"}'
```

## Teknik Detaylar

### FTS5 Dizini

- **İndekslenmiş alanlar**: başlık (`title`), açıklama (`description`) ve etiketler (`tags`).
- **Tablo**: `gorevler_fts`, SQLite FTS5; tetikleyiciler onu `gorevler` ve `gorev_etiketleri`
  değişiklikleriyle eş tutar.
- **Arama**: sorgudaki her kelime önek olarak eşleşir ve kelimeler VEYA'ya bağlanır; "data" kelimesi
  "database" içinde bulunur; "login button" ise "login" ya da "button" geçen görevleri getirir.

### Bulanık Arama

- **Levenshtein benzerliği**: sorgu ile başlık, açıklama ve etiket metinlerinin her birinin tamamı
  karşılaştırılır; en yüksek puan alandan gelir.
- **Büyük/küçük harf**: duyarsız.
- **Unicode**: Türkçe karakterler desteklenir.

### Çalışma Alanı

Arama geçmişi ve filtre profilleri, görevler gibi çalışma alanına bağlıdır; `search_history` ve
`filter_profiles` tabloları her çalışma alanı için ayrı satır tutar. Veri modelleri
[API Referansı](../api/api-referans.md) içinde.

---

## İlgili Belgeler

- [MCP Araçları Referansı](../../gorev-mcpserver/docs/mcp-araclari.md): `gorev_search`, `gorev_filter_profile`
  ve `gorev_suggestions` parametreleri
- [MCP Araçları Kullanım Kılavuzu](../guides/user/mcp-tools.md): örnek çağrılar
- [AI Context Management Guide](../guides/features/ai-context-management.md): aktif görev ve öneriler
  (İngilizce)
- [API Referansı](../api/api-referans.md): veri modelleri ve veritabanı şeması
