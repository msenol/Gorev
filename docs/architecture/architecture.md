# Sistem Mimarisi

> **Sürüm**: v0.18.1
> **Son Güncelleme**: 27 Aralık 2026

Bu sayfa, Gorev v0.18.1 kodunun bileşenlerini ve bir isteğin bileşenler arasında nasıl ilerlediğini anlatır.
Araçların, rotaların ve komutların ayrıntısı için bağlantılı sayfalara bakın.

## Genel Bakış

Go modülü `gorev-mcpserver/` altındadır; `gorev` ikilisi `gorev-mcpserver/cmd/gorev` paketinden derlenir. Web
arayüzü `gorev-web/`, VS Code uzantısı `gorev-vscode/`, npm paketi `gorev-npm/` altındadır.

- **CLI** (`cmd/gorev`, Cobra): `gorev serve`, `gorev daemon`, `gorev mcp-proxy`, `gorev mcp`, `gorev init`,
  `gorev template`, `gorev ide`, `gorev seed-test-data`, `gorev version` ve `gorev daemon-status`.
- **MCP (stdio):** `gorev serve` sürecinde `internal/mcp` paketinin `mcp-go` sunucusu; `gorev mcp-proxy` ile
  daemon'a HTTP üzerinden aktarılabilir.
- **REST API:** `internal/api` paketindeki Fiber sunucusu; varsayılan port `5082`, önek `/api/v1`. Adresi
  `GOREV_API_HOST` adlandırır; değişken yoksa sunucu yalnız `127.0.0.1` üzerinde dinler.
- **Web arayüzü ve WebSocket:** REST API ile aynı süreçte, ikiliye gömülü statik dosyalar ve `/ws` ucu.

Paketler:

- `internal/mcp`: `ToolRegistry`, `Handlers` ve stdio ↔ HTTP `Proxy`.
- `internal/api`: `APIServer`, rotalar, `WorkspaceMiddleware`, `mcp_bridge.go`, `WorkspaceManager` ve Web arayüzü.
- `internal/gorev`: `IsYonetici`, `VeriYonetici`, şablonlar, `SearchEngine`, `AIContextYonetici`, `FileWatcher`,
  dışa/içe aktarma ve hata türleri.
- `internal/ai`: AI servisi (`AIService`) ve sağlayıcılar (`providers`).
- `internal/daemon`: kilit dosyası, sağlık denetimi, istemci izleme (`ClientTracker`).
- `internal/websocket`: olay merkezi (`Hub`) ve yayıncı (`HubEventEmitter`).
- `internal/i18n`: dil paketleri ve mesaj çevirisi.
- `internal/veri`: ikiliye gömülü SQL göçleri.
- `internal/config`, `internal/constants`: sunucu kipi, port ve alan adı/değer sabitleri.

## Bileşenler ve Akış

### Doğrudan MCP: `gorev serve`

`gorev serve`, tek süreçte hem MCP sunucusunu hem de REST API'yi çalıştırır. Komutun bayrakları `--debug`,
`--api-port`, `--no-api`, `--mode` ve `--db-path`; kök komuttan gelen `--lang` da geçerlidir.

1. `runServer` önce `getDatabasePath()` ile veritabanı yolunu bulur ve `openVeriYonetici` ile `VeriYonetici`'yi
   açar; göçler ikiliye gömülüdür.
2. `config.DefaultConfig` içine komut satırı bayrakları yazılır. Kip `centralized` ise `IsYonetici`,
   `GOREV_WORKSPACE_ID` (yoksa `default`) ile `YeniIsYoneticiWithWorkspaceID` üzerinden kurulur; değilse
   `YeniIsYonetici` kullanılır.
3. `--no-api` verilmemişse `newAPIServer(apiPortFlag, isYonetici)` ile REST API ve Web arayüzü başlar:
   `api.NewAPIServer` Fiber uygulamasını kurar, `ServeStaticFiles` ikiliye gömülü Web arayüzünü bağlar ve
   `apiServer.StartAsync` sunucuyu ayrı bir goroutine'de dinler.
4. MCP sunucusu ayrı bir goroutine'de `mcp.YeniMCPSunucuWithDebug` ile kurulur; `mcp.ServeSunucu`
   (`server.ServeStdio`) stdin/stdout üzerinden JSON-RPC konuşur.
5. `SIGINT` ya da `SIGTERM` gelince API sunucusu 30 saniyelik bağlamda `Shutdown` ile kapatılır.

stdio çağrıları HTTP'ye uğramaz: `mcp-go` sunucusu aracın şemasını `ToolRegistry`'den alır, çağrıyı
`Handlers` yöntemine verir; işleyici `IsYonetici` (ve gerekirse `AIContextYonetici`, `AIService`,
`FileWatcher`) üzerinden aynı süreçte açılmış veritabanına erişir. Kayıt defteri 27 aracı tanımlar: 11 çekirdek,
7 birleşik, 4 dosya izleyici ve 5 özel araç; şemalar ve işleyiciler `internal/mcp/tool_registry.go` içinde tek
yerde tanımlanır. `mcp.ListTools()` aynı listeyi sürecin dilinde döndürür; `gorev mcp list` ve köprünün
`tools/list` yanıtı bu listeyi kullanır. `gorev mcp` komutları (`list`, `call`, `list-tasks`, `create-task`,
`task-detail`, `projects`) sunucuyu başlatmaz; `callTool` veritabanını doğrudan açar ve aracı süreç içinde
çağırır.

### Daemon ve `gorev mcp-proxy`

`gorev daemon` (`--port`, `--detach`, `--mode`, `--db-path`) stdio MCP sunucusu başlatmaz; yalnızca REST API'yi,
Web arayüzünü ve MCP köprüsünü çalıştırır. `runDaemon` şunları yapar:

1. `daemon.CreateLockFile` ile `~/.gorev-daemon/.lock` dosyasını dışlamalı olarak sahiplenir. Dosya sürecin
   PID'sini, portu, başlangıç zamanını, `daemon.APIURL` ile kurulan `daemon_url` ve `version` alanlarını
   tutar. Var olan kilit çalışan bir daemon'u adlandırıyorsa dosya olduğu gibi kalır ve daemon
   `*daemon.RunningError` ile başlamadan çıkar; süreç vardır ama adresinde yanıt veren yoksa (daemon
   kilitlenmiş olabilir) `*daemon.HeldError` ile. Dosya `atomicfile.CreateExclusive` ile yazılır: ya bütünüyle
   ya da hiç görünmez, bu yüzden aynı anda başlayan bir daemon ya da `daemon-status` yarım dosya okumaz.
2. `newAPIServer(port, nil)` ile çok çalışma alanlı sunucuyu kurar; legacy `IsYonetici` `nil`'dir. Gömülü
   Web arayüzü `ServeStaticFiles` ile bağlanır. Sunucu `daemon.APIAddress` ile `GOREV_API_HOST`'un
   adlandırdığı adreste dinler; değişken yoksa yalnız `127.0.0.1` üzerinde.
3. `SIGINT` ya da `SIGTERM` gelince API sunucusu 30 saniye içinde kapatılır ve daemon kendi yazdığı kilit
   dosyasını siler (`daemon.ReleaseLockFile`); o arada başka bir süreci adlandıran ya da okunamayan dosya kalır.

`--detach` verilmişse komut önce `daemon.GetDaemonInfo` ile çalışan bir daemon olup olmadığına bakar; varsa
onu yazar ve yeni bir süreç başlatmaz. Yoksa kendini `daemon --port ... --mode ... --db-path ... --lang ...`
bağımsız değişkenleriyle yeniden çalıştırır, `daemon.WaitForDaemon` ile `/api/health` ucunu
`daemon.DaemonStartWait` (10 saniye) boyunca yoklar ve sonucu kilit dosyasındaki PID'ye göre bildirir.
Kilit dosyasına tek bir bakış (`LockFile.look`) karar verir; claim, `gorev daemon --detach`, `daemon-status`
ve `gorev mcp-proxy` istemcisi bu bakışa göre okur. Kilit, adlandırdığı süreç vardır ve daemon `/api/health`
ucunda o süreci adlandırarak yanıt verir (eski bir sürümün daemon'u hiçbir süreci adlandırmaz) ya da kilit
10 saniyeden kısa süre önce yazılmışsa çalışan bir daemon'un kilididir. Süreç yoksa ya da adresinde başka bir
daemon yanıt veriyorsa `daemon-status` dosyayı siler. Süreç vardır ama yanıt veren yoksa dosyayı silmez:
adresinde dinleyen yoksa bir sonraki başlatma dosyayı değiştirir (çöken bir daemon'un PID'si o arada başka bir
sürece verilmiştir); adres bağlantıları aldığı halde yanıt vermiyorsa daemon kilitlenmiş olabilir ve başlatma
sebebini yazarak reddedilir. `daemon-stop`, kilidin sürecine `SIGTERM` göndermeden önce sürecin daemon
olduğunu bilir (`LockFile.ProcessToSignal`): daemon `/api/health` ucunda kilidin PID'sini adlandırarak ya da
daha eski bir sürüm olarak, hiçbir süreci adlandırmadan yanıt verir, ya da kilit 10 saniyeden kısa süre önce
yazılmıştır. Başka türlü hiçbir sürece sinyal göndermez ve nedenini söyler; çöken bir daemon'un PID'si başka bir
sürece verilmiş olabilir. Sinyalden sonra 30 saniye bekler ve kapanmayan süreci öldürür. Windows'ta süreçlere
sinyal gönderilmez: daemon orada hemen öldürülür ve kilit dosyası kalır; bir sonraki bakış onu eski bulur.

Çalışma alanları bellekte tutulur: `POST /api/v1/workspaces/register` isteği `WorkspaceManager` üzerinden bir
`WorkspaceContext` oluşturur. Yerel kipte veritabanı `<path>/.gorev/gorev.db` dosyasıdır; çalışma alanı ID'si
için mutlak yolun SHA-256 özetinin ilk 8 bayt kullanılır. Merkezî kipte tek veritabanı paylaşılır ve kayıtlar
`workspace_id` ile ayrılır (bkz. [Çok Çalışma Alanlı Destek](../guides/features/multi-workspace.md)).

`gorev mcp-proxy` (`--debug`) istemcinin stdio'sunu daemon'a bağlar:

1. `getOrStartDaemon` önce kilit dosyasındaki daemon'ı dener; hâlâ başlıyorsa `daemon.DaemonStartWait`
   süresince yanıt vermesini bekler ve ikinci bir daemon başlatmaz. Bulamazsa
   `GOREV_MCP_CONNECTION_MODE` (varsayılan `auto`; `remote`, `docker`, `local`) kipine göre uzak sunucuya
   bağlanır (otomatik kipte yalnız `GOREV_API_HOST` başka bir makine adlandırıyorsa, `daemon.IsAnotherMachine`),
   `docker-compose` çalıştırır ya da `GOREV_SERVER_PATH` ikilisini `daemon --detach --port ...` ile başlatır.
2. `findWorkspaceRoot` geçerli dizinden yukarı yürüyerek `.gorev` dizinini arar; bulamazsa kullanıcının ev
   dizinine düşer.
3. Geçerli çalışma alanı `POST /api/v1/workspaces/register` ile daemon'a kaydettirilir ve yanıttaki
   `workspace_id`, ad ve yol `mcp.WorkspaceContext` içine alınır.
4. `mcp.NewProxy(...).Serve()` stdin'den satır satır JSON-RPC okur. `id` alanı boş olan bildirimler yanıt
   beklemez ve atlanır.
5. İstek daemon'a `POST /api/v1/mcp/<method>` olarak gider (`tools/call`, `tools/list`, `initialize` vb.).
   Gövde isteğin `params` alanıdır; başlıklara `X-Workspace-Id`, `X-Workspace-Path` ve `X-Workspace-Name`
   eklenir. HTTP yanıtı JSON-RPC başarı ya da hata yanıtına çevrilir; 400 ve üzeri HTTP kodları JSON-RPC
   hatası olur.
6. Proxy daemon'a `/api/v1/daemon/clients/register` ile `mcp-proxy` istemcisi olarak kaydolur ve 60 saniyede bir
   `/api/v1/daemon/heartbeat` ile 300 saniyelik TTL'yi yeniler.

Köprü `internal/api/mcp_bridge.go` içindedir. `handleMCPToolCall` isteğin çalışma alanı ID'sini
`WorkspaceMiddleware`'in `locals` değerinden alır ve `WorkspaceManager`'dan `WorkspaceContext`'i çözer. Araç, o
çalışma alanının `Handlers`'ı ile çalışır: `WorkspaceManager` her çalışma alanı için bir `mcp.YeniHandlers`
kurar, dosya izleyicisi ve AI bağlamı onun içinde kalır, ve çalışma alanı kayıttan kalkarken ya da sunucu
kapanırken (`APIServer.Shutdown`, `CloseAll` üzerinden) onu kapatır; veritabanı da kapatılır.
Kayıtlı olmayan bir çalışma alanı için sunucu kendi `isYonetici`'si ile bir işleyici kurar (`globalMCPHandlers`:
ilk istekte kurulur, sunucu kapanırken kapatılır). Yolun kalanı bir araç adıysa
(`gorev_listele` gibi) doğrudan o işleyici çağrılır; `tools/call` ise gövdedeki `name` ve `arguments` ile
özyinelemeli olarak dağıtılır. `tools/list` kayıt defterinin listesini döndürür; `initialize`,
`notifications/initialized`, `resources/list` ve `resources/templates/list` da yanıtlanır. Bilinmeyen araç adı
404 ve sürecin dilinde bir mesajla döner. Değişiklik yapan bazı araç çağrıları (görev güncelleme/silme,
hiyerarşi, bağımlılık, şablon, proje oluşturma, toplu işlem, içe aktarma) çalışma alanının `EventEmitter`'ı ile
WebSocket olayı da yayınlar.

### Web arayüzü ve uzantı için REST

Web arayüzü (`gorev-web/src/api/client.ts`) göreli `/api/v1` tabanıyla, VS Code uzantısı
(`gorev-vscode/src/api/client.ts`) `http://localhost:5082/api/v1` tabanıyla çalışır. Her iki istemci de çalışma
alanı bağlamı varsa `X-Workspace-Id`, `X-Workspace-Path` ve `X-Workspace-Name` başlıklarını gönderir. Uzantı
`POST /workspaces/register` ile çalışma alanı kaydettirebilir; Web arayüzü kayıtlı çalışma alanlarını listeler
ve seçer.

`api.NewAPIServer` Fiber uygulamasını şu sırayla kurar: `recover`, istek günlüğü, CORS (`localhost:5000`–`5003`
için izin verir; çalışma alanı başlıklarını da kabul eder) ve `middleware.WorkspaceMiddleware`. Ara katman
`X-Workspace-Id` başlığını okur, `WorkspaceManager.GetWorkspace` ile çalışma alanını bulur ve `is_yonetici`
değerini Fiber lokallerine yazar. `workspaceOf` bu değeri kullanır; yoksa sunucunun başlatıldığı dizinin,
`serve` sürecinde kurulan `isYonetici`'ye düşer. Daemon'da böyle bir dizin yoktur: orada çalışma alanı
adlandırmayan istek `400`, kayıtlı olmayan bir çalışma alanı adlandıran istek `404` alır.

Rotalar, köprü rotası `/api/v1/mcp/*` dahil, `internal/api/server.go` içindeki `setupRoutes` ile,
WebSocket rotaları `registerWebSocketRoutes` ile kaydedilir. Rotaların tam listesi ve JSON yanıtları
[REST API referansındadır](../api/rest-api-reference.md). Rota işleyicileri çoğunlukla `IsYonetici`
yöntemlerini çağırır; bazıları (`getSummary`, `getTemplates`, aktif proje uçları gibi) `VeriYonetici`'ye
doğrudan erişir. Kısa görev ID'leri `gorevBul` ile çözülür; tam ID ya da tek bir görevi adlandıran kısa ID
kabul edilir, görev yoksa 404, kısa ID birden çok görevi adlandırıyorsa 400 döner. `POST /api/v1/tasks`
uygulanmamıştır ve 501 döner; görev oluşturma `POST /api/v1/tasks/from-template` iledir.

Fiber hata işleyicisi `gorev.IsInvalidInput(err)` doğruysa 400, `*fiber.Error` ise kendi kodunu, aksi halde
500 döner; gövde `{ "error": true, "message": "..." }` biçimindedir. `getContextFromRequest` isteğin
`Accept-Language` başlığının ilk iki karakterini `tr` ya da `en` ise bağlama yazar.

### WebSocket

`internal/websocket` paketindeki `Hub` çalışma alanına göre istemci gruplarını tutar. `NewAPIServer` hub'ı
`wsHub.Run()` goroutine'i ile başlatır. Uçlar:

- `GET /ws`: WebSocket yükseltmesi. Çalışma alanı `workspace_id` sorgusundan ya da `X-Workspace-Id` başlığından
  alınır; boşsa bağlantı kapatılır. Bağlantı kurulunca istemciye bir `workspace_sync` ("connected") olayı gider.
- `GET /api/v1/ws/stats`: bağlı istemci sayısını (`total_clients`) ve `timestamp` alanını döndürür.

`ChangeEvent` alanları `type`, `workspace_id`, `entity_id`, `entity_type`, `action`, `data` ve `timestamp`
olur. Olay türleri `task_created`, `task_updated`, `task_deleted`, `project_created`, `project_updated`,
`project_deleted`, `template_changed` ve `workspace_sync`'tir. `VeriYonetici`, görev yazımlarında kendi
`EventEmitter`'ına haber verir; köprü de araç çağrılarından sonra olay yayınlar. `Hub` olayı yalnızca aynı
`workspace_id` grubuna gider; gönderim tamponu (256) dolu olan bağlantı kapanır. Bu özellik
[API referansında](../api/api-referans.md#websocket-olayları) deneysel olarak not edilmiştir.

## Katmanlar

Çağrı yönü tek yönlüdür: CLI, MCP işleyicileri ile ya da doğrudan iş/veri katmanı ile çalışır; MCP
işleyicileri `IsYonetici`'ye; REST işleyicileri `IsYonetici`'ye (bazıları `VeriYonetici`'ye doğrudan);
`IsYonetici` ise `VeriYoneticiInterface` üzerinden `VeriYonetici`'ye gider.

| Katman | Paket ve tip | Sorumluluk | Çağırdığı |
| --- | --- | --- | --- |
| CLI | `cmd/gorev` (Cobra komutları) | Komutları çözer, bayrakları ve dili belirler; sunucuyu ya da doğrudan bir komutu çalıştırır | `mcp.Handlers`, `VeriYonetici`, `IsYonetici` |
| MCP | `internal/mcp` (`ToolRegistry`, `Handlers`, `Proxy`) | 27 aracın şeması ve işleyicileri; stdio JSON-RPC ve daemon'a HTTP aktarımı | `gorev.IsYonetici` |
| REST | `internal/api` (`APIServer`) | HTTP rotaları, ara katman, MCP köprüsü, statik Web arayüzü | `IsYonetici`, `VeriYonetici`, `mcp.Handlers` |
| İş | `internal/gorev` (`IsYonetici`) | Durum geçişi, bağımlılık döngüsü, hiyerarşi ve silme kuralları; şablon kuralları; çalışma alanı süzgeci | `VeriYoneticiInterface` |
| Veri | `internal/gorev` (`VeriYonetici`) | SQL, işlemler, göçler, tam metin arama, kısa ID çözümü | `database/sql`, `modernc.org/sqlite` |

`IsYonetici`, veri katmanına `VeriYoneticiInterface` üzerinden bağlıdır; `YeniIsYonetici` ve
`YeniIsYoneticiWithWorkspaceID` bu arayüzü alır. `VeriYonetici` aynı arayüzü uygular. `IsYonetici` görev
listesine bağımlılık sayılarını da ekler (`bagimlilikSayilariniIsaretle`, üç toplu sorgu) ve alt görevleri
yükler.

Durum geçişinin kuralları `internal/gorev/is_yonetici.go` içindedir: `GorevGuncelle` önce durumu
`durumHatasi` ile doğrular, sonra `durumGecisiniKontrolEt` çalışır. Kural iki yönlüdür: `beklemede` durumundaki
bir görev, tamamlanmamış bir görevi bekliyorsa `devam_ediyor` durumuna geçemez; `tamamlandi` durumuna geçiş,
tamamlanmamış alt görevi varsa reddedilir. Bekleme yalnızca hedefi tutan bağlantılar içindir; `related` ve
`iliskili` yalnızca ilişki kurar (`Baglanti.BekletirMi()`). `gorev_guncelle`, REST `PUT /api/v1/tasks/:id`,
toplu güncelleme (`AIContextYonetici.BatchUpdate`) ve dosya izleyicinin otomatik başlatması (`otomatikBaslat`)
bu kuralı çağırır; toplu durum geçişi `BatchProcessor.BulkStatusTransition` içinde `force` ve
`check_dependencies` bayraklarıyla ayrıca denetlenir. Bağımlılık ekleme `GorevBagimlilikEkle` ile tür, kendine
bağlantı ve döngü denetiminden geçer.

Özel hata türleri `internal/gorev/errors.go` içindedir:

- `InvalidInputError`: çağıranın hatası (geçersiz durum, öncelik, tarih ya da birden çok görevi adlandıran kısa
  ID; daire kapatacak bağımlılık; bekleyen görevin başlaması; tamamlanmamış alt görevin üzerine tamamlama;
  alt görevi olan görevin silinmesi). REST API bunu `gorev.IsInvalidInput` ile 400'e çevirir.
- `TemplateValuesError`: şablon alanlarının hatası; `MissingFields` listesini taşır ve `Unwrap` ile bir
  `InvalidInputError` olur.
- `NotFoundError`: kaydın bulunamadığını söyler; `Unwrap` ile `sql.ErrNoRows` olur. Rota yardımcıları
  (`gorevBul`) bunu 404'e çevirir.

`invalidInput(ctx, key, data)` iş katmanının `InvalidInputError` hatalarını sürecin ya da bağlamın dilinde
kurar. MCP işleyicileri hatayı aracın yanıtına (`isError: true`) çevirir; CLI `gorev mcp call` yanıtı hata ise
komutu başarısız yapar.

## Depolama

Veritabanı SQLite'tır. Sürücü saf Go olan `modernc.org/sqlite` (`sql.Open("sqlite", dbYolu)`) ve
`internal/gorev/veri_yonetici.go` içindeki `configureSQLiteForConcurrency` ayarları şunlardır:

- `PRAGMA journal_mode=WAL` ve `PRAGMA busy_timeout=10000` (10 saniye);
- `SetMaxOpenConns(5)`, `SetMaxIdleConns(2)`, `SetConnMaxLifetime(time.Hour)`;
- kilitli veritabanı hatalarında (`database is locked`, `SQLITE_BUSY`) üstel geri çekilmeyle (en çok 1 saniye)
  yeniden deneme (`retryOnBusy`).

Göçler `internal/veri/migrations/` altındadır (`000001`–`000019`, her biri `.up.sql` ve `.down.sql`) ve
`internal/veri/embed.go` içindeki `//go:embed migrations/*.sql` ile ikiliye gömülür; `MigrationsFS()` bu dosyaları
döndürür. `cmd/gorev/migrations_embed.go` içindeki `getEmbeddedMigrationsFS` bunu `openVeriYonetici`'ye taşır; sunucu
ise her çalışma alanının veritabanını `WorkspaceManager.openDatabase` ile doğrudan bununla açar. `migrateDBWithFS`
gömülü dosyaları geçici bir dizine çıkarır ve dosya tabanlı göçü çalıştırır: `migrateDB` önce `*.up.sql` dosyalarını
arar ve hiçbirini bulamazsa `error.migrationFilesNotFound` ile döner; sonra `schema_migrations(version, dirty)`
tablosunu kurar ve uygulanmamış her `.up.sql` sürümü sırasıyla `migrationCalistir` içinde tek bir işlemde (transaction)
çalıştırıp sürümü kaydeder. Tablo boşsa `repairMigrationStateIfNeeded` devreye girer: kayıtları silinmiş bir veritabanı,
göçlerin bıraktığı izleri hâlâ taşır; bulunan her iz, o göçün `schema_migrations` kaydı olarak yazılır. Göçlerden sonra
`VarsayilanTemplateleriOlustur` varsayılan şablonları ekler. Göçler arasında FTS5 arama tabloları (`000010`) ve
`workspace_id` alanı (`000013`) da vardır; `SearchEngine` (`internal/gorev/search_engine.go`) FTS5 sorgularını
(`gorevler_fts`) ve isteğe bağlı bulanık aramayı kullanır.

Çalışma alanı izolasyonunun iki kipi `internal/config` içindeki `ServerMode` ile `ModeLocal` ve
`ModeCentralized` sabitleridir; varsayılan `GOREV_MODE` ortam değişkeninden gelir, `--mode` onu geçersiz kılar.

- **Yerel kip:** Her çalışma alanı kendi `<proje>/.gorev/gorev.db` dosyasına sahiptir; satırlarda çalışma alanı
  süzgeci yoktur. Daemon'da `WorkspaceManager.RegisterWorkspace` dosyayı açar ya da oluşturur; ID için mutlak
  yolun SHA-256 özetinin ilk 8 bayt kullanılır. `gorev serve` dosyayı `getDatabasePath()` sırasıyla bulur.
- **Merkezî kip:** Tek veritabanı dosyası paylaşılır; kayıtlar `workspace_id` ile ayrılır. Daemon'da dosya
  `--db-path`, yoksa `GOREV_DB_PATH`, yoksa `/data/gorev.db` olur ve `WorkspaceManager.RegisterWorkspaceByID`
  kaydı ID ile açar. `serve` sürecinde çalışma alanı `GOREV_WORKSPACE_ID` (yoksa `default`) ile
  `YeniIsYoneticiWithWorkspaceID` üzerinden seçilir; `IsYonetici.addWorkspaceFilter` görev listesi süzgecine
  `workspace_id` ekler. Kapsamın tamamı ve veritabanı arama sırası
  [Çok Çalışma Alanlı Destek](../guides/features/multi-workspace.md) ile
  [API Referansı](../api/api-referans.md#ortam-değişkenleri) sayfalarındadır.

`serve`, `init`, `gorev daemon` ve doğrudan veritabanı açan komutlar göçleri ikiliye gömülü `internal/veri`
dosyalarından alır; sunucu her çalışma alanının veritabanını ve merkezî veritabanını `WorkspaceManager.openDatabase`
içinde `YeniVeriYoneticiWithEmbeddedMigrationsAndEventEmitter` ile açar. Çalışma dizini nerede olursa olsun göçler
kullanılabilir: `migrateDB` hiç `.up.sql` dosyası bulamazsa boş bir veritabanı oluşturmak yerine
`error.migrationFilesNotFound` ile hata döner. Çalışma alanlarının nasıl bulunduğu
[Çok Çalışma Alanlı Destek](../guides/features/multi-workspace.md) sayfasındadır.

## Derleme

`gorev-mcpserver/Makefile` içindeki `build` hedefi önce `build-web` hedefini çalıştırır:

```bash
cd ../gorev-web && npm run build
go build -ldflags "-X main.version=... -X main.buildTime=... -X main.gitCommit=..." -o gorev ./cmd/gorev
```

Vite yapılandırması (`gorev-web/vite.config.ts`) çıktıyı `../gorev-mcpserver/cmd/gorev/web/dist` dizinine yazar.
`cmd/gorev/web_embed.go` içindeki `//go:embed web/dist` bu dizini `WebDistFS` değişkenine gömer. `serve` ve
`daemon` süreçleri `api.ServeStaticFiles(apiServer.App(), WebDistFS)` ile `web/dist` alt ağacını Fiber'in
`filesystem` ara katmanı üzerinden, API rotalarından sonra sunar (`index.html` varsayılan dosyadır, dizin
listeleme kapalıdır). Böylece Web arayüzü ikilinin içindedir. `version`, `buildTime` ve `gitCommit` değişkenleri
`main.go` içinde varsayılan değerlerle tanımlıdır (`v0.18.1`, `unknown`, `unknown`); derleme bu değerleri
bayraklarla değiştirir.
Derleme, test ve geliştirme komutlarının ayrıntısı [Geliştirici Rehberi](../development/gelistirme.md)
sayfasındadır.

## Yapılandırma

Sunucunun okuduğu ortam değişkenleri, varsayılanları ve bayraklarla öncelik sırası
[API Referansı](../api/api-referans.md#ortam-değişkenleri) sayfasındaki tablodadır. Bir bayrak ortam
değişkeninden önce gelir; hata ayıklama iletileri `serve`, `mcp` ve `mcp-proxy` komutlarının `--debug`
bayrağından gelir.

## Sağlık Uçları

REST sunucusu iki sağlık ucu sunar:

- `GET /api/health` yolu: `{"status":"healthy","version":..., "pid":..., "uptime":..., "time":...}` döndürür.
  `version` `APIServer.SetVersion` ile verilen sürüm, verilmemişse `"dev"` olur; `pid` sunucunun sürecidir
  (`LockFile.ProcessToSignal` onu okur); `uptime` süreç başlangıcından beri saniye, `time` Unix saniyesi olur.
  `daemon.IsDaemonHealthy` bu uca 2 saniyelik zaman aşımıyla bakar ve yalnızca HTTP 200 bekler;
  `daemon.WaitForDaemon` ucu 500 ms'de bir yoklar.
- `GET /api/v1/health`: `{"status":"ok","pid":...,"time":...}` döndürür.

## Çok Dillilik

`internal/i18n` paketi `github.com/nicksnyder/go-i18n/v2/i18n` paketini kullanır. `internal/i18n/locales/`
altındaki dört dosya (`tr.json`, `en.json`, `tr_flat.json`, `en_flat.json`) çalışma zamanında `tr_flat.json` ve
`en_flat.json` olarak okunur; dosyalar çalışma dizininde ya da ikilinin yanında yoksa `locales_embed.go`
içindeki `//go:embed locales/*.json` kopyası kullanılır. Varsayılan dil Türkçedir; desteklenen diller
`SupportedLanguages()` ile `tr` ve `en` olarak listelenir.

Bir mesajın dili tek bir kuraldan gelir (`FromContext`): varsa isteğin bağlamındaki dil, yoksa sürecin dili,
o da yoksa ortamın dili. `TWithLang(lang, key, data)` dilini açıkça alır; `T(key, data)` sürecin dilini
kullanır. Sürecin dili başlangıçta `resolveLanguage` ile belirlenir: `--lang` bayrağı verilmişse o, değilse
`DetectLanguage` sırasıyla `GOREV_LANG`, `LANG` değişkeninin ilk iki karakteri ve Türkçe'ye bakar. `--lang`
kök komutun kalıcı bayrağıdır ve `PersistentPreRunE` içinde çözülür; `--detach` ile başlatılan daemon kendi
dilini `--lang` ile alt sürece aktarır. `SetLanguage` sürecin dilini atomik olarak değiştirir; boş değer dili
yeniden ortama bırakır.

REST API'de `getContextFromRequest`, `Accept-Language` başlığının ilk iki karakterini alır; `tr` ya da `en`
ise `i18n.WithLanguage` ile bağlama yazar. Başlık yoksa ya da desteklenmeyen bir dilse bağlama dil yazılmaz ve
sürecin dili kullanılır. `GET /api/v1/language` sürecin dilini döndürür; `POST /api/v1/language` gövdedeki
`language` değerini `i18n.IsSupported` ile doğrular ve `i18n.SetLanguage` ile sürecin dilini çalışma sırasında
değiştirir. Bu değişiklik süreçteki MCP yanıtlarını da etkiler; yeniden başlatma dili ortama döndürür. Web
arayüzü dil değişimini bu uca bildirir: `setServerLanguage` (`gorev-web/src/api/client.ts`) isteği diğer
istekler gibi aynı istemci üzerinden gider, sayfayı sunan sunucuya.

MCP araçlarının şemaları ve yanıtları sürecin dilini izler: `ToolRegistry.defineTools` açıklamaları
`i18n.FromContext(context.Background())` diliyle kurar; `Handlers.extractLanguage` da aynı yolu kullanır ve
işleyiciler `i18n.WithLanguage(context.Background(), lang)` bağlamıyla çalışır. CLI komutları da kendi dilini
`resolveLanguage` ile seçer ve hata metinlerini `writeError` ile o dilde yazar. Yeni bir mesaj anahtarı dört dil
dosyasına birlikte eklenir.

## AI Entegrasyonu

AI kodu `internal/ai` paketinde bulunur. `AIService` (`service.go`) sohbet, öneri, görev ayrıştırma, anlamsal arama,
süre tahmini ve proje analizi işlemlerini sağlayıcı kayıt defteri üzerinden yürütür; istemler `prompts.go`,
özellik ve strateji yardımcıları `features.go` ve `strategies.go`, yanıt temizleyici `response_cleaner.go`
içindedir. Sağlayıcılar `internal/ai/providers/` altındadır: `Provider` arayüzü, `openrouter.go`
(OpenRouter) ve `anannas.go` (Anannas) sağlayıcıları, ortak `http_client.go` ve proje ID'sine göre sağlayıcı
tutan tekil `Registry` (`registry.go`). `RegisterFromConfig` önce sağlayıcının `HealthCheck`'ini çağırır.

`gorev_ai` aracı tek araçta sekiz eylem sunar: `configure`, `chat`, `suggest`, `analyze`, `decompose`, `search`,
`estimate` ve `status`. Eylem `project_id` verilmişse onunla, yoksa etkin projeyle çalışır (`aiProjectID`).
`configure` sağlayıcıyı çalışan süreçte kaydeder (sağlayıcı, anahtar ve ağ burada denetlenir), ardından
yapılandırmayı `VeriYonetici.AISAProviderKaydet` ile `ai_providers` tablosuna yazar (`000014` göçü). Anahtar
saklanmadan önce `internal/secret` ile mühürlenir (AES-256-GCM). Mühürleyen anahtar, `homedir.DaemonDir()`
altındaki `ai.key` dosyasıdır; `GOREV_SECRET_KEY_FILE` başka bir dosya adlandırır. Dosya `secret.LoadOrCreate`
ile yapılır: rastgele 32 bayt, `0600` kipinde ve `atomicfile.CreateExclusive` sayesinde ya bütünüyle ya da hiç
görünmez. Böylece veritabanı tek başına kopyalandığında anahtar ele vermez. Eski bir sürümün açık yazdığı kayıt,
`AISAProviderGetir` ile ilk okunduğunda mühürlenir (`sealClearAPIKey`). Diğer eylemler süreçte kayıtlı bir
yapılandırma yoksa `loadAIConfigIfNeeded` ile `AISAProviderGetir` üzerinden okur ve anahtarı
`AIProviderYap.OpenedAPIKey` ile açar; açılamayan anahtar dosyayı adlandırır ve sağlayıcının yeniden
yapılandırılmasını ister. `status` yalnızca veritabanı kaydına bakar, sağlayıcıyı çağırmaz ve anahtarı göstermez;
anahtar açılamıyorsa bunu söyleyen bir satır ekler.
`search` her zaman yerel tam metin aramasını (`SearchEngine.Search`) çalıştırır ve modeli çağırmaz: projenin AI
yapılandırması varsa her sonuca görevin kendi açıklamasının ilk 100 karakterini ekler, yoksa aynı aramayı başka bir
başlıkla döndürür.
AI sağlayıcı yapılandırması olmayan bir proje için yapılandırma isteyen eylemler sürecin dilinde bir hata
döndürür. Oturum bağlamı ayrı bir yöneticidir: `AIContextYonetici` (`ai_context_yonetici.go`) etkin görevi,
son görevleri ve etkileşimleri SQLite'ta tutar; bir görev görüntülendiğinde ya da etkin yapıldığında
`beklemede` ise ve kural izin veriyorsa `devam_ediyor` durumuna geçirir.

## Dosya Takibi

Dosya izleyici `internal/gorev/file_watcher.go` içindeki `FileWatcher` türüdür ve `fsnotify` kullanır.
`NewFileWatcher` izleyiciyi kurar ve kayıtlı izlemeleri yükler. Daha önce dosya izlemiş bir çalışma alanı için
çekirdek izleyicisi (`inotify`) ve olay işleyici goroutine'i hemen başlar; hiçbir yol izlemeyen bir çalışma alanı
için ilk yol eklendiğinde başlar: bir kullanıcı sınırlı sayıda `inotify` örneği tutabilir. Varsayılan
`FileWatcherConfig` (`DefaultFileWatcherConfig`) şunlardır: `.go`, `.js`, `.ts`, `.py`,
`.java`, `.cpp`, `.c`, `.h`, `.md`, `.txt`, `.json`, `.yaml`, `.yml` uzantıları; `node_modules`, `.git`,
`.vscode`, `vendor`, `build`, `dist`, `*.tmp`, `*.log`, `*.swp` ignore kalıpları; 500 ms debounce;
`AutoUpdateStatus` açık; en çok 10 MB dosya. Dosya yolları ve görevler `GorevDosyaYoluEkle`,
`GorevDosyaYoluSil`, `GorevDosyaYollariGetir`, `DosyaYoluGorevleriGetir` ve `000008` göçü ile kaydedilir.

`mcp.YeniHandlers` işleyicileri `isYonetici != nil` olduğunda bu izleyiciyi kendi içinde kurar; kurulamazsa
dört dosya izleme aracı (`gorev_file_watch_add`, `gorev_file_watch_remove`, `gorev_file_watch_list`,
`gorev_file_watch_stats`) izleyicinin kullanılamadığını söyleyen bir yanıt döndürür. Bir dosyaya
yazıldığında ya da dosya oluşturulduğunda, `AutoUpdateStatus` açıksa `otomatikBaslat` çağrılır: görev
`beklemede` ise ve tamamlanmamış bir görevi beklemiyorsa `devam_ediyor` durumuna geçer; her durumda etkileşim
kaydedilir ve görevin son AI etkileşim zamanı güncellenir.

## Bağlantılı Sayfalar

- [MCP Tools Reference](../api/MCP_TOOLS_REFERENCE.md): 27 aracın parametreleri, değerleri ve yanıtları.
- [REST API Reference](../api/rest-api-reference.md): 37 rota ve JSON yanıtları (İngilizce).
- [API Referansı](../api/api-referans.md): veri modelleri, komut satırı, ortam değişkenleri, hatalar.
- [Daemon Architecture](daemon-architecture.md): kilit dosyası, süreç yaşam döngüsü, proxy ve istemciler.
- [Çok Çalışma Alanlı Destek](../guides/features/multi-workspace.md): kipler, kapsam ve veri taşıma.
- [Geliştirici Rehberi](../development/gelistirme.md): kurulum, derleme, test ve kod standartları.
- [Kurulum Rehberi](../guides/getting-started/installation.md): kurulum yolları, Docker ve yapılandırma.

