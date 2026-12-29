# API Referansı

**Son Güncelleme:** 18 Aralık 2026
**Geçerli Olduğu Sürüm:** v0.19.0

Gorev sunucusunun veri modelleri, komut satırı, yapılandırması, çok dilli desteği ve veritabanı. Veri
modellerini kullanan iki arayüz ayrı belgelenmiştir; bu sayfa onları tekrarlamaz:

- 27 MCP aracı, her aracın parametreleriyle, [İngilizce MCP araçları referansında](MCP_TOOLS_REFERENCE.md)
- 37 REST rotası, her yanıtın JSON'uyla, [REST API referansında](rest-api-reference.md) (İngilizce)

## İçindekiler

- [Genel Bakış](#genel-bakış)
- [Veri Modelleri](#veri-modelleri)
- [MCP Protokolü](#mcp-protokolü)
- [Komut Satırı](#komut-satırı)
- [Yapılandırma](#yapılandırma)
- [Çok Dillilik](#çok-dillilik)
- [Veritabanı Şeması](#veritabanı-şeması)
- [WebSocket Olayları](#websocket-olayları)
- [Hata Yönetimi](#hata-yönetimi)

## Genel Bakış

Gorev, Model Context Protocol (MCP) standardını kullanarak AI asistanlarına görev yönetimi sunan bir
sunucudur. İki arayüzü vardır:

- **MCP (stdio):** AI asistanları araçları stdio üzerinden çağırır. `gorev serve` sunucuyu başlatır;
  arka plan süreci (daemon) ile çalışan istemciler `gorev mcp-proxy` üzerinden bağlanır.
- **REST (HTTP):** Web arayüzü ve VS Code uzantısı `http://localhost:5082/api/v1` altındaki 37 rotayı
  kullanır; başka bir uygulama da kullanabilir. Kimlik doğrulaması yoktur, sunucu yerel kullanım içindir.

Sunucu, kayıt defterinin tanımladığı 27 aracı sunar (bkz. [MCP Protokolü](#mcp-protokolü)). Eski
belgelerde anılan 41 araç, v0.16.0 ile gelen araç birleştirmesinde 27 araca indi; parametre adları
v0.17.0'da İngilizceye çevrildi. Bu belge bugünkü adları anlatır.

## Veri Modelleri

`gorev` paketindeki (`gorev-mcpserver/internal/gorev/modeller.go` ve `ai_context_yonetici.go`)
yapıların (struct) JSON'daki adlarıyla listesi. REST API yanıtları bu adları kullanır; MCP araçları aynı
veriyi metin olarak biçimlendirir.

- Durum değerleri `beklemede`, `devam_ediyor`, `tamamlandi` ve `iptal`.
- Öncelik değerleri `dusuk`, `orta` ve `yuksek`.
- Zaman damgaları RFC 3339, tarihler `YYYY-MM-DD`.
- ID'ler UUID dizeleridir. Bir görev tam ID'siyle ya da, başka hiçbir görevle paylaşmıyorsa, ilk sekiz ya da
  daha fazla karakteriyle adlandırılır; birden çok görevi adlandıran bir başlangıç, adlandırdığı görevlerle
  400 yanıtı alır, hiçbir görevi adlandırmayan bir başlangıç 404 yanıtı alır.
- JSON'un üç yeri VS Code uzantısı okuduğu için Türkçe adını korur: görevin `proje_id` ve `proje_name`
  alanları, görevin `bagimliliklar` listesi ve hiyerarşinin `gorev` anahtarı.

### Görev (Gorev)

```go
type Gorev struct {
    ID          string     `json:"id"`
    Title       string     `json:"title"`
    Description string     `json:"description"`
    Status      string     `json:"status"`
    Priority    string     `json:"priority"`
    ProjeID     string     `json:"proje_id,omitempty"`
    ProjeName   string     `json:"proje_name,omitempty"`
    ParentID    string     `json:"parent_id,omitempty"`
    WorkspaceID string     `json:"workspace_id,omitempty"`
    CreatedAt   time.Time  `json:"created_at"`
    UpdatedAt   time.Time  `json:"updated_at"`
    DueDate     *time.Time `json:"due_date,omitempty"`
    Tags        []*Etiket  `json:"tags,omitempty"`
    Subtasks    []*Gorev   `json:"subtasks,omitempty"`
    Level       int        `json:"level,omitempty"`
    DependencyCount            int            `json:"dependency_count"`
    UncompletedDependencyCount int            `json:"uncompleted_dependency_count"`
    DependentOnThisCount       int            `json:"dependent_on_this_count"`
    Bagimliliklar              []Bagimlilik   `json:"bagimliliklar,omitempty"`
}
```

| JSON alanı                     | Tip    | Açıklama                                                         |
|--------------------------------|--------|------------------------------------------------------------------|
| `id`                           | string | Görevin UUID'si                                                 |
| `title`                        | string | Başlık                                                           |
| `description`                  | string | Markdown                                                          |
| `status`                       | string | Dört durumdan biri                                                |
| `priority`                     | string | `dusuk`, `orta` ya da `yuksek`                                   |
| `proje_id`                     | string | Proje; projesi yoksa verilmez                                     |
| `proje_name`                   | string | Projenin adı; onu yükleyen okumalarda                             |
| `parent_id`                    | string | Üst görev; kökteki görev için verilmez                            |
| `workspace_id`                 | string | Çalışma alanı; listeleme yanıtlarında                             |
| `created_at`, `updated_at`     | string | RFC 3339                                                          |
| `due_date`                     | string | Son tarih yoksa verilmez                                          |
| `tags`                         | list   | Etiketler `{ "id", "name" } olarak; etiket yoksa verilmez         |
| `subtasks`                     | list   | Doğrudan alt görevler; onları yükleyen okumalarda                 |
| `level`                        | number | Ağaç kuran okumalarda derinlik                                    |
| `dependency_count`             | number | Bu görevin beklediği görevler                                     |
| `uncompleted_dependency_count` | number | Bunlardan tamamlanmamış olanlar                                   |
| `dependent_on_this_count`      | number | Bu görevi bekleyen görevler                                       |
| `bagimliliklar`                | list   | Bu görevi bekleyen görevler, `Bagimlilik` olarak                  |

### Bağımlılık (Bagimlilik)

`bagimliliklar` listesinin bir girdisi.

```go
type Bagimlilik struct {
    KaynakID    string `json:"kaynak_id"`
    HedefID     string `json:"hedef_id"`
    BaglantiTip string `json:"baglanti_tip"`
    HedefBaslik string `json:"hedef_baslik,omitempty"`
    HedefDurum  string `json:"hedef_durum,omitempty"`
}
```

`hedef_id`, ayrıntısı tutulan görevi bekleyen görevdir; `kaynak_id` ise o görevdir.

### Bağlantı (Baglanti)

İki görev arasındaki bağlantı: kaynak görev önce yapılır, hedef görev onu bekler; tür bir ilişki
(`related`, `iliskili`) ise yalnızca iki görevin birbiriyle ilgisi olduğunu söyler.

```go
type Baglanti struct {
    ID             string `json:"id"`
    SourceID       string `json:"source_id"`
    TargetID       string `json:"target_id"`
    ConnectionType string `json:"connection_type"`
}
```

`GET /api/v1/tasks/:id/dependencies` rotası aynı bağlantıyı başka adlarla verir: `source_id`, `target_id`,
`connection_type`, `source_title`, `source_status`, `target_title` ve `target_status`.

### Etiket (Etiket)

```go
type Etiket struct {
    ID   string `json:"id"`
    Name string `json:"name"`
}
```

### Proje (Proje)

```go
type Proje struct {
    ID          string    `json:"id"`
    Name        string    `json:"name"`
    Definition  string    `json:"definition"`
    WorkspaceID string    `json:"workspace_id,omitempty"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
    TaskCount   int       `json:"task_count"`
}
```

`task_count` yalnızca projelerin listesinde doldurulur.

### Özet (Ozet)

`ozet_goster` aracının ve `GET /api/v1/summary` rotasının sayıları.

```go
type Ozet struct {
    TotalProjects       int `json:"total_projects"`
    TotalTasks          int `json:"total_tasks"`
    PendingTasks        int `json:"pending_tasks"`
    InProgressTasks     int `json:"in_progress_tasks"`
    CompletedTasks      int `json:"completed_tasks"`
    HighPriorityTasks   int `json:"high_priority_tasks"`
    MediumPriorityTasks int `json:"medium_priority_tasks"`
    LowPriorityTasks    int `json:"low_priority_tasks"`
}
```

### Görev Şablonu (GorevTemplate)

```go
type GorevTemplate struct {
    ID                  string            `json:"id"`
    Name                string            `json:"name"`
    Definition          string            `json:"definition"`
    Alias               string            `json:"alias"`
    DefaultTitle        string            `json:"default_title"`
    DescriptionTemplate string            `json:"description_template"`
    Fields              []TemplateAlan    `json:"fields"`
    SampleValues        map[string]string `json:"sample_values"`
    Category            string            `json:"category"`
    Active              bool              `json:"active"`
    LanguageCode        string            `json:"language_code"`
    BaseTemplateID      *string           `json:"base_template_id"`
}
```

`fields` ve `sample_values` hiçbir zaman `null` değildir: alanları olmayan şablonda `[]` ve `{}` bulunur.
Yerleşik şablonların her biri dil başına bir kez vardır (`language_code` `tr` ya da `en`);
`base_template_id` sürümleri gruplar. Şablondan oluşturulan görevin başlığı ve açıklaması,
`default_title` ve `description_template` içindeki `{{alan}}` yerine değeri konularak kurulur. Yerleşik
şablonlar `bug`, `feature`, `debt`, `research`, `bug2`, `spike`, `performance`, `security` ve `refactor`
takma adlarıyla çağrılır.

### Şablon Alanı (TemplateAlan)

```go
type TemplateAlan struct {
    Name     string   `json:"name"`
    Type     string   `json:"type"`
    Required bool     `json:"required"`
    Default  string   `json:"default"`
    Options  []string `json:"options,omitempty"`
}
```

Alan adları her dilde aynıdır; `templateden_gorev_olustur` değerleri bu adlarla alır. Bir `select` alanı
`options` içinden birini alır; `default` değeri olan alan verilmeyebilir.

### Hiyerarşi (GorevHiyerarsi)

```go
type GorevHiyerarsi struct {
    Gorev              *Gorev   `json:"gorev"`
    ParentTasks        []*Gorev `json:"parent_tasks,omitempty"`
    TotalSubtasks      int      `json:"total_subtasks"`
    CompletedSubtasks  int      `json:"completed_subtasks"`
    InProgressSubtasks int      `json:"in_progress_subtasks"`
    PendingSubtasks    int      `json:"pending_subtasks"`
    ProgressPercentage float64  `json:"progress_percentage"`
}
```

`GET /api/v1/tasks/:id/hierarchy` sayaçlarla ve yüzdeyle yanıtlar; `parent_tasks` orada verilmez.

### Dosya İzleme (FileWatch) ve Dosya Değişikliği (FileChange)

```go
type FileWatch struct {
    ID        string    `json:"id"`
    FilePath  string    `json:"file_path"`
    TaskID    string    `json:"task_id"`
    Active    bool      `json:"active"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

type FileChange struct {
    ID         string    `json:"id"`
    WatchID    string    `json:"watch_id"`
    ChangeType string    `json:"change_type"`
    Timestamp  time.Time `json:"timestamp"`
}
```

`change_type` `created`, `modified` ya da `deleted` olur.

### AI Bağlamı

`gorev_context` aracının okuyup yazdığı veri. Nasıl kullanılacağı
[AI bağlamı kılavuzunda](../guides/features/ai-context-management.md) (İngilizce) var.

```go
type AIInteraction struct {
    ID         string    `json:"id"`
    GorevID    string    `json:"gorev_id"`
    ActionType string    `json:"action_type"`
    Context    string    `json:"context,omitempty"`
    Timestamp  time.Time `json:"timestamp"`
}

type AIContext struct {
    ActiveTaskID string                 `json:"active_task_id,omitempty"`
    RecentTasks  []string               `json:"recent_tasks"`
    SessionData  map[string]interface{} `json:"session_data"`
    LastUpdated  time.Time              `json:"last_updated"`
}
```

- `AIInteraction`, bir asistanın bir göreve yaptığı tek işlemdir: `viewed`, `created`, `updated`,
  `completed`, `set_active` ya da `bulk_operation`; `context` JSON metnidir.
- `AIContext`, çalışma alanının aktif görevini ve en son uğraşılan on görevin ID'sini tutar. Her çalışma
  alanının bir satırı vardır.

`summary` işleminin özeti bunlardan kurulur:

```go
type AIContextSummary struct {
    ActiveTask     *Gorev   `json:"active_task,omitempty"`
    RecentTasks    []*Gorev `json:"recent_tasks"`
    WorkingProject *Proje   `json:"working_project,omitempty"`
    SessionSummary struct {
        Created   int `json:"created"`
        Updated   int `json:"updated"`
        Completed int `json:"completed"`
    } `json:"session_summary"`
    NextPriorities []*Gorev `json:"next_priorities"`
    Blockers       []*Gorev `json:"blockers"`
}
```

`session_summary` son 50 etkileşimi sayar; `next_priorities` en çok beş `yuksek` öncelikli `beklemede`
görev, `blockers` en çok beş, tamamlanmamış bir görevi bekleyen `beklemede` görev tutar.

## MCP Protokolü

### Taşıma (Transport)

MCP sunucusu stdio üzerinden konuşur. `gorev serve` onu REST API ve Web arayüzüyle birlikte başlatır.
Arka plan süreci (daemon) ile çalışan istemci `gorev mcp-proxy` komutunu başlatır: proxy daemon'ı bulur
ya da başlatır, geçerli dizinin çalışma alanını kaydeder ve MCP mesajlarını HTTP üzerinden daemon'a
aktarır (`POST /api/v1/mcp/:tool`). Böylece birden çok istemci tek daemon'a bağlanabilir. Ayrıntılar
[Daemon Mimarisi](../architecture/daemon-architecture.md) belgesinde.

### Yanıt Biçimi

Her araç sonucun `content` alanında metinle yanıtlar:

```json
{
  "content": [
    {
      "type": "text",
      "text": "✓ Gorev güncellendi: 550e8400-e29b-41d4-a716-446655440000"
    }
  ]
}
```

Hiçbir araç yapılandırılmış (structured) içerik döndürmez; asistan metni okur.

### 27 Araç

Kayıt defteri (`gorev-mcpserver/internal/mcp/tool_registry.go`) şu araçları, yalnızca bunları tanımlar:

- Temel: `gorev_listele`, `gorev_detay`, `gorev_guncelle`, `gorev_duzenle`, `gorev_sil`, `template_listele`,
  `templateden_gorev_olustur`, `proje_listele`, `proje_olustur`, `proje_gorevleri`,
  `gorev_bagimlilik_ekle`
- Birleşik, her işlem grubu için tek araç: `aktif_proje`, `gorev_bulk`, `gorev_hierarchy`,
  `gorev_filter_profile`, `gorev_ide`, `gorev_context`, `gorev_search`
- Dosya izleme: `gorev_file_watch_add`, `gorev_file_watch_remove`, `gorev_file_watch_list`,
  `gorev_file_watch_stats`
- Özel: `ozet_goster`, `gorev_suggestions`, `gorev_export`, `gorev_import`, `gorev_ai`

Her aracın parametreleri, değerleri, yanıtları ve hataları [MCP araçları referansındadır](MCP_TOOLS_REFERENCE.md).
Çağırabileceği araçları yapılandırmasında listeleyen bir istemci (Kilo Code'un `alwaysAllow` listesi
gibi) onları bu listedeki adlarıyla anmalıdır: kayıt defterinde olmayan bir ad istemcinin hiçbir şeyi
çağıramamasına yol açar. [MCP Yapılandırma Örnekleri](../guides/mcp-config-examples.md) böyle bir liste
gösterir.

## Komut Satırı

`gorev` bir Cobra komut satırıdır; `npx @mehmetsenol/gorev-mcp-server` aynı ikiliyi çalıştırır. Her komut
`--lang tr|en` alır, bkz. [Çok Dillilik](#çok-dillilik).

### Sunucu ve Daemon

```bash
# stdio üzerinde MCP sunucusu, 5082 portunda REST API ve Web arayüzü
gorev serve [--debug] [--api-port 5082] [--no-api] [--mode local|centralized] [--db-path YOL]

# Yalnızca daemon: REST API ve Web arayüzü, stdio yok
gorev daemon [--port 5082] [--detach] [--mode local|centralized] [--db-path YOL]
gorev daemon-status
gorev daemon-stop

# MCP proxy'si: istemci için stdio, daemon'a aktarılır
gorev mcp-proxy [--debug]
```

- `serve` komutunun `--debug` bayrağı sunucunun yaptığı her şeyi loglar; daemon logunu çalıştığı terminalde
  tutar, `--detach` ile başlatıldıysa hiçbir yere yazmaz.
- `--mode local` her çalışma alanı için bir veritabanı tutar (`.gorev/gorev.db`); `--mode centralized`
  tüm çalışma alanları için tek veritabanı tutar, `--db-path` ile verilen ya da `/data/gorev.db`
  dosyasında. `GOREV_MODE` ve `GOREV_DB_PATH` ortam değişkenleri de aynısını söyler.
- `daemon`, `serve` komutunun `--api-port` bayrağının yerine `--port` alır.
- `daemon-stop` daemon'dan bitmesini ister ve 30 saniye bekler, sonra öldürür. Windows süreçlere sinyal
  göndermez; orada daemon hemen öldürülür.

### Veritabanı ve Şablonlar

```bash
gorev init [--global]          # Geçerli dizine .gorev/gorev.db, ya da ~/.gorev/gorev.db oluştur
gorev template list [category]
gorev template show <şablon-id-ya-da-takma-ad>
gorev template init            # Eksik varsayılan şablonları oluştur
gorev template aliases
gorev seed-test-data [--lang tr|en] [--minimal] [--force]
```

### Araçları Komut Satırından Çağırmak

```bash
# Kayıt defterinin tanımladığı araçlar, parametreleriyle
gorev mcp list

# Araç çağır: her parametre ad=değer, ya da her biri tek bir JSON objesinde
gorev mcp call <araç> [param=değer...] [--json] [--debug]
gorev mcp call gorev_search mode=advanced 'filters={"durum":"beklemede","oncelik":"yuksek"}'
gorev mcp call templateden_gorev_olustur template_id=bug 'values={"title":"Login butonu","module":"auth"}'

# Kısayollar
gorev mcp list-tasks [--all-projects] [--status DURUM] [--limit 50] [--offset 0]
gorev mcp create-task --template=<şablon-id-ya-da-takma-ad> [--title B] [--description A] [--priority Ö] [--value AD=DEĞER...]
gorev mcp task-detail <görev-id>
gorev mcp projects
```

`call` içinde her parametre `ad=değer` biçimindedir ve değer, aracın şemasının o ad için bildirdiği türü
alır; bunu `gorev mcp list` gösterir: bir obje ya da dizi JSON'dur, bir boolean `true` ya da `false`
olur, bir sayı JSON'un yazdığı gibi yazılır, bir metin ise nasıl görünürse görünsün yazıldığı gibi kalır.
Tek bir JSON objesi olan argüman bütün parametreleri taşır. Sunucunun kaydetmediği bir araç, `ad=değer`
biçiminde olmayan bir argüman ve başka türde bir değer, hiçbir şey açılmadan adıyla geri çevrilir.

Kısayollar aynı araçları şemalarındaki adlarla çağırır. `list-tasks`, bayraklarını `gorev_listele` aracına
`status`, `all_projects`, `limit` ve `offset` olarak geçirir. `create-task`, bayraklarını
`templateden_gorev_olustur` aracına şablonun alanlarının değerleri olarak geçirir: `--title`,
`--description` ve `--priority` aynı adlı alanlar için, `--value ad=değer` diğer her alan için. Görev
aktif projeye gider. Şablonun gerektirdiği bir alan eksikse araç alanları dizer; yukarıdaki `call`
biçimi bütün alanları tek bir JSON objesinde alır.

### IDE Uzantıları

```bash
gorev ide detect
gorev ide install [vscode|cursor|windsurf|all]
gorev ide uninstall <vscode|cursor|windsurf>
gorev ide status
gorev ide update [vscode|cursor|windsurf|all]
gorev ide config
gorev ide config set <anahtar> <değer>
```

`config set`, `auto_install`, `auto_update` ve `disable_prompts` anahtarlarıyla `true` ya da `false`,
`check_interval` anahtarıyla `24h` gibi bir süre alır. Komutlar `gorev_ide` aracının işlemlerinin
yaptığını yapar; en son sürüm GitHub'dan sorulur.

### Sürüm

```bash
gorev version
```

## Yapılandırma

### Ortam Değişkenleri

| Değişken                    | Okuyan                                  | Varsayılan | Değerler                          |
|-----------------------------|-----------------------------------------|------------|-----------------------------------|
| `GOREV_LANG`                | sunucu, her komut                       | `tr`       | `en`, `tr`                        |
| `GOREV_DB_PATH`             | `serve`, `daemon`, veritabanını açan komutlar |      | veritabanı dosyasının yolu        |
| `GOREV_ROOT`                | veritabanı araması                      |            | `gorev.db` içeren dizin          |
| `GOREV_MODE`                | `serve`, `daemon`                       | `local`    | `local`, `centralized`            |
| `GOREV_WORKSPACE_ID`        | `serve`, merkezî kipte                  | `default`  | çalışma alanı ID'si               |
| `GOREV_MCP_CONNECTION_MODE` | `mcp-proxy`                             | `auto`     | `auto`, `local`, `docker`, `remote` |
| `GOREV_API_HOST`            | `serve`, `daemon`, `mcp-proxy`          | `127.0.0.1` | bir adres ya da ad               |
| `GOREV_API_PORT`            | `serve`, `daemon`, `mcp-proxy`          | `5082`     | port                              |
| `GOREV_SECRET_KEY_FILE`     | sunucu, bir AI anahtarını saklarken ya da açarken | `~/.gorev-daemon/ai.key` | anahtar dosyasının yolu |
| `GOREV_DOCKER_COMPOSE_FILE` | `mcp-proxy`, docker kipinde             | `./docker-compose.yml` | compose dosyasının yolu |
| `GOREV_SERVER_PATH`         | `mcp-proxy`, yerel kipte                | `gorev`    | `gorev` ikilisinin yolu            |

Hiçbir değişken günlük düzeyini ya da veri dizinini adlandırmaz: `GOREV_DEBUG`, `GOREV_LOG_LEVEL` ve
`GOREV_DATA_DIR` okunmaz. Hata ayıklama iletileri `serve`, `mcp` ve `mcp-proxy` komutlarının `--debug`
bayrağından, veritabanı `GOREV_DB_PATH`'ten ya da aşağıdaki aramadan gelir.

`GOREV_API_HOST` REST API'nin adresini adlandırır. `serve` ve `daemon` bu adreste dinler; değişken yoksa
yalnız `127.0.0.1` üzerinde dinler. `0.0.0.0` ve `::` bu makinenin her ağ arayüzünde dinler (IPv4 ve IPv6).
API'de giriş yok. Kilit dosyası, `mcp-proxy` ve `daemon-status` bu makinedeki daemon'a değişkenin adlandırdığı
adresten; değişken yoksa ya da her arayüzü adlandırıyorsa `localhost` üzerinden ulaşır.

`GOREV_SECRET_KEY_FILE`, AI sağlayıcılarının anahtarlarını saklanmadan önce mühürleyen anahtarın dosyasını
adlandırır. Dosya, ilk anahtar saklandığında yapılır ve yalnız sahibi okur. O dosya olmadan, başka bir makinede ya
da başka bir kullanıcı için, saklanmış bir anahtar açılamaz: sağlayıcıyı orada yeniden yapılandırın.

Veritabanı şu sırayla aranır, bulunan ilk dosya kullanılır: `GOREV_DB_PATH` ile adlandırılan dosya;
geçerli dizindeki ve üç düzey yukarıya kadar olan üst dizinlerdeki `.gorev/gorev.db`; `~/.gorev/gorev.db`;
`GOREV_ROOT` verilmişse onun altındaki `gorev.db`, sonra ikilinin yanındaki ve birkaç üst dizinindeki
`gorev.db`. Hiçbiri yoksa `GOREV_ROOT` altında, ikilinin içinde bulunduğu proje kökünde ya da geçerli
dizinde, veritabanı yapan komutlar (`init`, `serve`) tarafından yeni bir veritabanı kurulur. `gorev mcp`
komutları veritabanını okur ve yapmaz: yoksa bunu söylerler ve `gorev init`'in yaptığını bildirirler.

`mcp-proxy` daemon'ı kilit dosyasıyla (`~/.gorev-daemon/.lock`) bulur. Daemon yoksa
`GOREV_MCP_CONNECTION_MODE`'un dediği gibi bir tane başlatır: `remote`, `GOREV_API_HOST` ve
`GOREV_API_PORT` ile bağlanır; `docker`, `GOREV_DOCKER_COMPOSE_FILE` üzerinde `docker-compose` çalıştırır;
`local`, `GOREV_SERVER_PATH daemon --detach` komutunu `GOREV_API_PORT` üzerinde başlatır; `auto`,
`GOREV_API_HOST` başka bir makine adlandırıyorsa uzakla, sonra `docker-compose` ve bir compose dosyası varsa
docker'la, yoksa yerel ile dener.

### Bayraklar ve Ortam

Bir bayrak ortamdan önce gelir: `--mode`, `GOREV_MODE`'dan; `--db-path`, merkezî kipte `GOREV_DB_PATH`'ten;
`--api-port` ve `--port`, `GOREV_API_PORT`'tan; `--lang`, `GOREV_LANG`'dan.

## Çok Dillilik

Araçların, komut satırının ve şablonların her mesajı Türkçe ve İngilizce vardır. Sürecin dili başlangıçta
bir kez, şu sırayla belirlenir:

1. komutun `--lang` bayrağı
2. `GOREV_LANG` ortam değişkeni
3. `LANG` ortam değişkeninin ilk iki karakteri, desteklenen bir dil adlandırıyorsa
4. Türkçe

REST API, `POST /api/v1/language` rotasıyla MCP yanıtlarının dilini çalışma sırasında değiştirebilir; Web
arayüzü bunu yapar. Yeniden başlatma dili ortamın dediğine döndürür. Şablonlar REST isteğinde
`Accept-Language` başlığını, MCP araçlarında sürecin dilini izler.

```bash
GOREV_LANG=en gorev serve
gorev --lang en serve
```

## Veritabanı Şeması

SQLite. `gorev-mcpserver/internal/veri/migrations/` altındaki göçler (migration) tabloları kurar ve ikiliye
gömülüdür; `gorev init` ve sunucunun ilk başlatılması onları çalıştırır. Tabloların adları Türkçe kalır;
sütunların adları v0.17.0'dan beri İngilizce.

### Görevler, Projeler ve Etiketler

| Tablo               | Sütunlar                                                                                                    |
|---------------------|-------------------------------------------------------------------------------------------------------------|
| `gorevler`          | `id`, `title`, `description`, `status`, `priority`, `project_id`, `parent_id`, `created_at`, `updated_at`, `due_date`, `last_ai_interaction`, `estimated_hours`, `actual_hours`, `workspace_id` |
| `projeler`          | `id`, `name`, `definition`, `created_at`, `updated_at`, `workspace_id`                                     |
| `etiketler`         | `id`, `name`, `workspace_id`                                                                                |
| `gorev_etiketleri`  | `task_id`, `tag_id` (birlikte birincil anahtar)                                                              |
| `aktif_proje`       | `id` (her zaman 1), `project_id`, `workspace_id`                                                             |
| `baglantilar`       | `id`, `source_id`, `target_id`, `connection_type`, `workspace_id`                                           |

`gorev_hiyerarsi` görünümü (view) özyinelemeli bir sorguyla her görevi kökünün altındaki `level` değeriyle
listeler.

### Şablonlar

| Tablo                | Sütunlar                                                                                                    |
|----------------------|-------------------------------------------------------------------------------------------------------------|
| `gorev_templateleri` | `id`, `name`, `definition`, `default_title`, `description_template`, `fields` (JSON), `sample_values` (JSON), `category`, `active`, `created_at`, `updated_at`, `alias`, `language_code`, `base_template_id`, `workspace_id` |

### Arama

| Tablo             | Sütunlar                                                                                                      |
|-------------------|---------------------------------------------------------------------------------------------------------------|
| `gorevler_fts`    | FTS5 sanal tablosu: `task_id`, `title`, `description`, `tags`; tetikleyiciler onu `gorevler` ve `gorev_etiketleri` ile eş tutar |
| `filter_profiles` | `id` (tamsayı), `name`, `description`, `filters` (JSON), `search_query`, `is_default`, `use_count`, `last_used_at`, `created_at`, `updated_at`, `workspace_id` |
| `search_history`  | `id` (tamsayı), `query`, `filters` (JSON), `result_count`, `execution_time_ms`, `created_at`, `workspace_id` |

`gorev_search` aracı `advanced` ve `nlp` kiplerinde `gorevler_fts` tablosunu sorgular. `gorev_filter_profile`
profillerini `filter_profiles` tablosunda saklar; `gorev_search` aracının `history` kipi `search_history`
tablosunu okur. 000018 numaralı göç, 000010 numaralı göçün üzerinde hiç çalışmayan bir arama için
kurduğu `gorevler_search` tablosunu kaldırır.

### AI Bağlamı ve AI Sağlayıcıları

| Tablo                 | Sütunlar                                                                                                      |
|-----------------------|---------------------------------------------------------------------------------------------------------------|
| `ai_interactions`     | `id` (tamsayı), `task_id`, `action_type`, `context`, `timestamp`, `workspace_id`                              |
| `ai_context`          | `id` (her zaman 1), `active_task_id`, `recent_tasks` (JSON), `session_data` (JSON), `last_updated`, `workspace_id` |
| `ai_providers`        | `id`, `project_id`, `provider`, `api_key_encrypted`, `model`, `temperature`, `max_tokens`, `created_at`, `updated_at`, `workspace_id` |
| `ai_models`           | `id`, `provider`, `model_id`, `model_name`, `context_window`, `input_price`, `output_price`, `cached_at` |
| `ai_operations`       | `id`, `project_id`, `operation`, `provider`, `model`, `input_tokens`, `output_tokens`, `total_cost`, `duration_ms`, `success`, `error_message`, `created_at`, `workspace_id` |
| `ai_prompt_templates` | `id`, `operation`, `language_code`, `template_name`, `system_prompt`, `user_prompt_template`, `variables`, `active`, `created_at`, `updated_at` |

`ai_context`, çalışma alanı başına bir satır tutar; `action_type` `viewed`, `created`, `updated`,
`completed`, `set_active` ve `bulk_operation` değerlerinden biridir. `ai_providers` tablosunu `gorev_ai`
aracı yapılandırır.

### Dosya İzleyici

| Tablo                 | Sütunlar                                                                                                      |
|-----------------------|---------------------------------------------------------------------------------------------------------------|
| `task_file_paths`     | `id` (tamsayı), `task_id`, `file_path`, `created_at`, `updated_at`; `task_id` ve `file_path` birlikte tekil |
| `file_watcher_config` | `id` (her zaman 1), `enabled`, `watched_extensions` (JSON), `ignore_patterns` (JSON), `auto_update_status`, `debounce_duration_ms`, `max_file_size_bytes`, `created_at`, `updated_at` |

## WebSocket Olayları

Daemon ve `gorev serve`, `/ws` adresinde WebSocket bağlantısı kabul eder. Görevlerde, projelerde ve
şablonlarda yapılan her değişiklik, çalışma alanının istemcilerine tek bir JSON nesnesi olarak yayınlanır:

```go
type ChangeEvent struct {
    Type        string                 `json:"type"`
    WorkspaceID string                 `json:"workspace_id"`
    EntityID    string                 `json:"entity_id,omitempty"`
    EntityType  string                 `json:"entity_type,omitempty"`
    Action      string                 `json:"action,omitempty"`
    Data        map[string]interface{} `json:"data,omitempty"`
    Timestamp   int64                  `json:"timestamp"`
}
```

Türler `task_created`, `task_updated`, `task_deleted`, `project_created`, `project_updated`,
`project_deleted`, `template_changed` ve `workspace_sync` olur. `timestamp` Unix saniyeleridir. Özellik
deneyseldir; `GET /api/v1/ws/stats` kaç istemcinin bağlı olduğunu söyler.

## Hata Yönetimi

### MCP Araçları

İsteneni yapamayan bir araç, `isError` değeri `true` olan ve metninde neyin yanlış gittiğini sürecin
dilinde söyleyen bir sonuçla yanıtlar. Reddedilen bir çağrı için hiçbir şey saklanmaz.

```json
{
  "content": [
    {
      "type": "text",
      "text": "❌ Hata: no-such-task ID'li görev bulunamadı"
    }
  ],
  "isError": true
}
```

Çağıranın yaptığı hatalar her yerde aynıdır: eksik ya da boş bir parametre, izin verilenlerden olmayan bir
değer, çalışma alanında olmayan bir görev, proje, şablon ya da profil; bir görevin kendisini beklemesine
ya da bir dairesel bağlantıya yol açacak bir bağlantı. Her aracın hataları kendi referansında yazılıdır.

### REST API

İşleyiciler sunulamayan bir istek için `400`, o ID'li kaynak ya da rota yoksa `404`, rota o yöntem için
yoksa `405`, sunucu başarısız olduysa `500` ve uygulanmamış olan `POST /api/v1/tasks` için `501` ile
yanıtlar. Gövde `{ "error": true, "message": "..." }` olur. [REST API referansı](rest-api-reference.md)
her rotanın hatasını listeler.

---

## 📚 İlgili Belgeler

- [MCP Tools Reference](MCP_TOOLS_REFERENCE.md): 27 aracın parametreleriyle referansı (İngilizce)
- [MCP Araçları Referansı](../../gorev-mcpserver/docs/mcp-araclari.md): Türkçe araç referansı
- [REST API Reference](rest-api-reference.md): 37 rota ve JSON'ları (İngilizce)
- [MCP Yapılandırma Örnekleri](../guides/mcp-config-examples.md): bir asistanı bağlamak
- [Daemon Architecture](../architecture/daemon-architecture.md): kilit dosyası, proxy, istemciler
- [Geliştirici Kılavuzu](../development/gelistirme.md): katkıda bulunmak
