# Geliştirici Rehberi

**Version:** v0.19.0
**Last Updated:** 2026-12-29

---

## 📋 İçindekiler

- [Hızlı Başlangıç](#-hızlı-başlangıç)
- [Geliştirme Ortamı Kurulumu](#%EF%B8%8F-geliştirme-ortamı-kurulumu)
- [Proje Mimarisi](#%EF%B8%8F-proje-mimarisi)
- [Kod Standartları](#-kod-standartları)
- [Test Stratejisi](#-test-stratejisi)
- [Contribution Süreci](#-contribution-süreci)
- [Debugging & Troubleshooting](#-debugging--troubleshooting)
- [Release Süreci](#-release-süreci)
- [Yararlı Kaynaklar](#-yararlı-kaynaklar)
- [Contributor Guidelines](#-contributor-guidelines)

## 🚀 Hızlı Başlangıç

### Ön Gereksinimler

- **Go:** 1.23.2+ (`gorev-mcpserver/go.mod`; CI Go 1.23 kullanır)
- **golangci-lint** v2 (`gorev-mcpserver/.golangci.yml` sürüm 2 içindir; CI v2.16.0 kullanır)
- **Node.js:** 18+ (npm paketi ve VS Code eklentisi için)
- **Make**, **Git** ve isteğe bağlı **VS Code**

### İlk Kurulum (5 Dakika)

```bash
# 1. Repository clone
git clone https://github.com/msenol/Gorev.git
cd Gorev

# 2. Bağımlılıklar (Go modülleri, gorev-vscode ve gorev-web)
make deps

# 3. Web UI ve sunucu derlemesi; make build önce gorev-web'i derler
cd gorev-mcpserver
make build

# 4. Sunucu testleri (Web UI önce derlenmiş olmalı)
make test

# 5. Geliştirme sunucusu
./gorev init
./gorev serve --debug
```

`gorev init` çalışma dizininde `.gorev/gorev.db` oluşturur; `gorev init --global` genel veritabanını
`~/.gorev/gorev.db` içine yazar. Go ikilisi, depoda olmayan Web UI derlemesini gömer (bkz.
[Derleme Süreci](#build-process)); bu yüzden Go derlemesi ve testleri önce Web UI derlemesine ihtiyaç duyar.

### Hızlı Test

```bash
# Terminal 2'de: API sunucusu olmadan (5082 portunu kullanmaz) MCP stdio yanıtı; Ctrl+C ile durdurulur
echo '{"jsonrpc": "2.0", "id": 1, "method": "tools/list"}' | ./gorev serve --no-api

# MCP araçlarını komut satırında listele
./gorev mcp list
```

## 🛠️ Geliştirme Ortamı Kurulumu

### Go Environment Setup

```bash
go version  # 1.23.2+ olmalı (go.mod)

# İngilizce mesajlarla çalışmak için
export GOREV_LANG=en
```

Dil öncelik sırası: `--lang` bayrağı, `GOREV_LANG`, `LANG` değerinin ilk iki harfi, varsayılan `tr`. Sunucunun
okuduğu ortam değişkenlerini, varsayılan değerleri ve okunmayan adlarıyla [REST API Referansı](../api/api-referans.md#ortam-değişkenleri)
tablosu verir. Hata ayıklama bir ortam değişkeniyle değil `serve`, `mcp` ve `mcp-proxy` komutlarının `--debug`
bayrağıyla açılır.


### Development Tools

- Kökteki `npm ci` belge denetimlerini (`markdownlint`, `cspell`, `markdown-link-check`) kurar; kökteki
  `make deps` ise Go modüllerini, `gorev-vscode` ve `gorev-web` bağımlılıklarını kurar.

### VS Code Setup

Eklenti geliştirmesi için `gorev-vscode` klasörünü VS Code'da açın ve F5 ile Extension Development Host'u
başlatın; `npm run compile` derler, `npm run watch` izleyerek derler.

Eklentinin bağlantı modu `gorev.connectionMode` ayarıyla seçilir: `auto` (varsayılan), `local`, `docker`,
`remote`. Yerel geliştirmede `local` modu ve yerel `gorev` ikilisi kullanılır:

```json
{
  "gorev.connectionMode": "local",
  "gorev.serverPath": "/path/to/Gorev/gorev-mcpserver/gorev"
}
```

`local` modunda `gorev.serverPath` ikilinin yolunu verir (verilmezse `PATH` içindeki `gorev` kullanılır).
`docker` modunda `gorev.dockerComposeFile` ayarının verdiği dosya (varsayılan `./docker-compose.yml`)
`docker-compose -f <dosya> up -d` ile çalıştırılır. Ayrıntılar için
[VS Code Extension Guide](../../gorev-vscode/README.md) sayfasına bakın.

## 🏗️ Proje Mimarisi

### Klasör Yapısı

```text
gorev/
├── gorev-mcpserver/           # Go sunucusu (github.com/msenol/gorev)
│   ├── cmd/gorev/             # CLI (cobra), daemon, gömülü Web UI ve migration'lar
│   ├── internal/              # Uygulama paketleri (aşağıda)
│   ├── test/                  # Entegrasyon testleri
│   └── docs/                  # Sunucuya özel belgeler (mcp-araclari.md)
├── gorev-npm/                 # npm paketi (@mehmetsenol/gorev-mcp-server)
├── gorev-vscode/              # VS Code eklentisi (TypeScript, 66 komut)
├── gorev-web/                 # Web UI kaynakları (React + Vite)
├── docs/                      # Proje belgeleri
├── scripts/                   # Derleme, belge ve yayın betikleri
├── Dockerfile, docker-compose.yml   # Sunucunun Docker imajı ve merkezi kipte çalıştırılması
├── .github/                   # İş akışları ve web-ui composite action
└── website/                   # Tanıtım sitesi kaynakları
```

`gorev-web` derlemesi (`npm run build`) çıktıyı `gorev-mcpserver/cmd/gorev/web/dist` altına yazar; Go ikilisi
bu dizini `cmd/gorev/web_embed.go` içindeki `//go:embed web/dist` ile gömer. `gorev-npm` paketi kurulumda
(`postinstall.js`) platformuna uygun ikiliyi GitHub sürümlerinden indirir.

### Kod Organizasyonu

**`internal/` paketleri:**

- **`mcp/`**: MCP protokol katmanı, araç kaydı (27 araç) ve işleyiciler
- **`gorev/`**: iş mantığı ve veri erişimi (SQLite), arama, dışa/içe aktarma, AI bağlamı, dosya izleyici
- **`api/`**: `Fiber` REST API sunucusu, gömülü Web UI dosyaları ve MCP köprüsü
- **`ai/`**: AI sağlayıcıları (`openrouter`, `anannas`), istemler ve yanıt temizleme
- **`config/`**: sunucu yapılandırması (`local`/`centralized`, port, veritabanı yolu)
- **`constants/`**: durum ve öncelik değerleri, limitler, parametre ve araç adları
- **`daemon/`**: kilit dosyası, sağlık denetimi, istemci izleme
- **`websocket/`**: gerçek zamanlı güncelleme yayını
- **`i18n/`**: iki dil (TR/EN), `locales/` altındaki dört mesaj dosyası
- **`veri/`**: gömülü SQL migration'ları (`migrations/`, 000001–000019)
- **`testing/`**: test veritabanı kurulumu, fikstürler ve yardımcılar
- **`atomicfile/`**: atomik yazım; okuyucu bir dosyanın ya eski ya da yeni içeriğini görür
- **`homedir/`**: `~/.gorev-daemon` dizini (kilit dosyası ve AI anahtarı)
- **`secret/`**: AI sağlayıcı anahtarlarının veritabanına yazılmadan önce mühürlenmesi

**`cmd/gorev/`**: cobra komutları (`serve`, `init`, `mcp`, `mcp-proxy`, `daemon`, `daemon-status`,
`daemon-stop`, `ide`, `template`, `seed-test-data`, `version`, `completion`, `help`) ve daemon/süreç yönetimi.

### Database Schema

Şema `gorev-mcpserver/internal/veri/migrations/` altındaki migration'larla oluşturulur ve ikiliye gömülür.
000011 migration'ı alan adlarını İngilizceye çevirmiştir; tablo adları ve alan değerleri Türkçedir. Ana tablolar:

```sql
projeler (id, name, definition, workspace_id, created_at, updated_at)
gorevler (id, title, description, status, priority, project_id, parent_id, due_date,
          estimated_hours, actual_hours, last_ai_interaction, workspace_id,
          created_at, updated_at)
baglantilar (id, source_id, target_id, connection_type, workspace_id)
etiketler (id, name, workspace_id)
gorev_etiketleri (task_id, tag_id)
aktif_proje (id, project_id, workspace_id)
gorev_templateleri (id, name, definition, default_title, description_template,
                    fields, sample_values, category, active, alias,
                    language_code, base_template_id, workspace_id, ...)
```

Diğer tablolar: `ai_interactions`, `ai_context`, `ai_providers`, `ai_models`, `ai_operations`,
`ai_prompt_templates`, `filter_profiles`, `search_history`, `task_file_paths`, `file_watcher_config`.
Tam metin araması `gorevler_fts` FTS5 sanal tablosuyla (`task_id`, `title`, `description`, `tags`), hiyerarşi
`gorev_hiyerarsi` görünümüyle yapılır. `status` değerleri `beklemede`, `devam_ediyor`, `tamamlandi`, `iptal`;
`priority` değerleri `dusuk`, `orta`, `yuksek` şeklindedir.

## 📏 Kod Standartları

### Go Code Style

- `gofmt` / `make fmt` (`go fmt ./...`); `golangci-lint` (kök `make lint`, `gorev-mcpserver/.golangci.yml`
  sürüm 2).
- Hata bağlamla sarılır: `fmt.Errorf("bağlam (id: %s): %w", id, err)`. Çağıranın hatası
  `InvalidInputError` (REST API 400, MCP aracı mesajı), kayıt yokluğu `NotFoundError` ile döner
  (`internal/gorev/errors.go`).
- Alan adları İngilizce, alan değerleri ve alan (domain) adları Türkçedir:

```go
// internal/gorev/modeller.go
type Gorev struct {
    ID       string
    Title    string
    Status   string // beklemede, devam_ediyor, tamamlandi, iptal
    Priority string // dusuk, orta, yuksek
    ProjeID  string
}
```

- Testler tablo tabanlıdır ve `testify` (`require`, `assert`) kullanır; `t.Run` ile alt testler çalıştırılır.
  Test veritabanı yardımcıları `internal/testing` içindedir (`SetupTestDatabase`,
  `SetupTestEnvironmentBasic`, `InTheLanguages`).

### I18n Guidelines

- İstek için üretilen mesaj: `i18n.TWithLang(i18n.FromContext(ctx), "key", data)` (MCP işleyicisi `lang`
  kullanır).
- İstek dışındaki mesajlar (komut satırı, açılış, araç açıklamaları): `i18n.T("key", data)`.
- Yeni anahtar `internal/i18n/locales/` altındaki iki dosyaya eklenir: `tr.json`, `en.json`. Çalışma anında
  okunan düz anahtarlar bu dosyalar yüklenirken üretilir; ayrıca bakılacak `*_flat.json` dosyası yoktur.

```go
// İstek içinde
return i18n.TWithLang(i18n.FromContext(ctx), "error.projectNotFound", nil)

// İstek dışında
return i18n.T("cli.serve", nil)
```

## 🧪 Test Stratejisi

### Sunucu Testleri

```bash
cd gorev-mcpserver

# Tüm birim testleri (Web UI önce derlenmiş olmalı)
make test                       # go test -v -cover ./...

# Tek paket
go test ./internal/gorev -v

# Entegrasyon testleri (test/ paketi)
go test ./test -v

# Yarış dedektörü; süre sınırı gerekir. CI paketleri tek tek çalıştırır
go test -race -p 1 -coverprofile=coverage.txt -covermode=atomic -timeout 60m ./...

# Kapsam raporu (coverage.out ve coverage.html); kökten make server-coverage
make test-coverage

# Benchmark (örneğin internal/gorev)
go test ./internal/gorev -bench=. -benchmem
```

- Go paketleri `gorev-mcpserver/internal/...`, `cmd/gorev` ve `test/` altında; ayrı bir `integration` build
  etiketi yoktur.
- `internal/veri` yalnızca gömülü migration'ları içerir.
- Web UI derlemesi (`cmd/gorev/web/dist`) depoda olmadığından testlerden önce `make build` veya `make build-web`
  gerekir; Go iş akışı (`.github/workflows/go-test.yml`) testlerden önce `.github/actions/web-ui` adımını çalıştırır.

### VS Code Eklentisi Testleri

```bash
cd gorev-vscode

# Derleme, lint ve extension host içinde mocha (test/unit)
npm test

# Playwright: mock sunucuya karşı API testleri
npm run test:api

# Playwright: gerçek sunucuya karşı (http://localhost:5082; API_URL ile değiştirilir)
npm run test:e2e
```

`npm test` = `npm run compile && npm run lint && node ./test/runTest.js`; testler `@vscode/test-electron` ile
indirilen VS Code içinde, `test/unit` altındaki mocha dosyalarında (`ui: tdd`, 20 saniye zaman aşımı) çalışır.
Bir görüntü birimi gerekir; `vscode-extension.yml` iş akışı `xvfb-run -a npm test` çalıştırır. `playwright.config.ts`
testleri `test/integration/playwright` altından çalıştırır; `test:e2e` çalışan bir Gorev sunucusu bekler.

### Test Verisi

```bash
# CLI ile örnek veri
./gorev seed-test-data
./gorev seed-test-data --lang=en
./gorev seed-test-data --minimal
./gorev seed-test-data --force
```

Go testlerinde `internal/testing` paketi (`SetupTestDatabase`, `SetupTestEnvironmentWithConfig`,
`SetupTestEnvironmentBasic`, `SeedExportShape`) ve `internal/testing/fixtures` kullanılır; bellek içi
(`:memory:`) veya geçici dosya veritabanı seçilebilir.

### Coverage Targets

- Sunucu: ifade kapsamı %70,7 (`CLAUDE.md`), hedef %80+; `make test-coverage` (`coverage.out`,
  `coverage.html`) veya kökten `make server-coverage`; CI `coverage.txt` dosyasını yükler.
- VS Code eklentisi: kapsam raporu yoktur; paket extension host içinde mocha ile çalışır ve toplayıcı bağlı
  değildir.
- Yeni kod testlerle gelir (`CLAUDE.md`).

## 🤝 Contribution Süreci

### Git Workflow

#### Branch Strategy

Dal adları için önerilen kalıplar:

```text
feature/<description>
fix/<bug-description>
docs/<documentation-area>
refactor/<area>
test/<test-area>
ci/<pipeline-area>
```

#### Commit Messages

Biçim: `<type>(<scope>): <subject>`. Tipler: `feat`, `fix`, `docs`, `test`, `refactor`, `style`, `chore`, `ci`.

```bash
git commit -m "feat(mcp): add advanced search tool"
git commit -m "fix(db): resolve connection pool leak"
git commit -m "docs(api): add comprehensive API reference"
git commit -m "test(handlers): add edge case tests for bulk operations"
```

### Code Review Process

Her pull request'te ve `main`/`develop` dallarına her push'ta üç GitHub Actions iş akışı çalışır:

- **`go-test.yml`**: Web UI derlemesi, `golangci-lint` v2.16.0, ardından Go testleri yarış dedektörüyle
  (Test Stratejisi bölümündeki komut) ve `coverage.txt` yüklemesi.
- **`docs-quality.yml`**: `npm run lint:md:check` (`.markdownlint.json`), `./scripts/check-links.sh` (depo
  içindeki bağlantılar; hedefi olmayan bir bağlantı denetimi düşürür), `npm run docs:links`,
  `npm run docs:spelling` (`cspell.json`), `./scripts/validate-docs.sh --versions --verbose`, gerekli belge
  dosyaları denetimi ve `./scripts/validate-docs.sh --verbose`.
- **`vscode-extension.yml`**: `gorev-vscode` içinde `npm ci` ve `xvfb-run -a npm test`.

İnceleme sırasında kod kalitesi, hata yönetimi, testler ve kapsam, geriye dönük uyum ve belge güncellemeleri
aranır.

### Pre-commit Checks

CLAUDE.md'deki sıra (kök dizinden):

```bash
make fmt                        # Go (go fmt) ve TypeScript (prettier; gorev-vscode)
make deps                       # go.mod veya package.json değiştiyse
make lint                       # golangci-lint, gorev-vscode eslint, gorev-web eslint
(cd gorev-mcpserver && go vet ./...)
make test                       # sunucu + eklenti testleri
```

Kök `make pre-commit` hedefi `fmt lint test` çalıştırır. Belge değişikliklerinde kökte `npm ci` sonrası
`npm run lint:md:check`, `npm run docs:spelling` ve `./scripts/validate-docs.sh --versions` çalıştırın.

## 🐛 Debugging & Troubleshooting

### Debug Mode

```bash
# Ayrıntılı günlükler stderr'e yazılır
./gorev serve --debug

# Aynı bayrak mcp ve mcp-proxy komutlarında da vardır
./gorev mcp --debug
./gorev mcp-proxy --debug

# Dil seçimi
./gorev serve --debug --lang=en
```

`serve` bayrakları: `--debug`, `--api-port`, `--no-api`, `--mode local|centralized`, `--db-path`,
`--lang`. `serve --debug` başlangıçta "Debug mode enabled", `Language: ...`, kullanılan veritabanı yolunu ve
migration ayrıntılarını yazar.

### Common Issues

#### Database Issues

```bash
# Sunucu durdurulduktan sonra veritabanını sıfırla
rm .gorev/gorev.db
./gorev init

# Bütünlük denetimi
sqlite3 .gorev/gorev.db "PRAGMA integrity_check;"

# Genel veritabanı (~/.gorev/gorev.db)
./gorev init --global
```

Veritabanı seçim sırasını [Çok Çalışma Alanı Kılavuzu](../guides/features/multi-workspace.md#resolution-order)
verir. Sunucu açıkken
`-wal` ve `-shm` dosyaları silinmez.

#### MCP Connection Issues

MCP stdio yanıtını doğrulama komutu Hızlı Test bölümündedir.

```bash
# Araçları listele ve bir aracı çağır
./gorev mcp list
./gorev mcp call --help
```

`serve` varsayılan olarak MCP'yi stdio üzerinden sunar ve aynı süreçte REST API ile Web UI'yi 5082 numaralı
port üzerinde açar; port çakışmasında `--api-port` veya `--no-api` kullanılır. Daemon: `gorev daemon --detach`,
`gorev daemon-status`, `gorev daemon-stop`; kilit dosyası `~/.gorev-daemon/.lock` altındadır. Ayrıntılı
günlükler için `--debug` bayrağını kullanın.

#### Performance Issues

```bash
cd gorev-mcpserver

# CPU profili
go test -cpuprofile=cpu.prof -bench=. ./internal/gorev
go tool pprof cpu.prof

# Bellek profili
go test -memprofile=mem.prof -bench=. ./internal/gorev
go tool pprof mem.prof

# Yarış dedektörü (süre sınırı ile)
go test -race -p 1 -timeout 60m ./...
```

## 🚀 Release Süreci

### Sürümü Taşıyan Dosyalar

Bir sürüm aşağıdaki dosyalara yazılır. Son sütun, sürümü geride kalan bir dosyayı söyleyen denetimi adlandırır;
her satırın bir denetimi vardır.

| Dosya | Sürüm nerede | Denetim |
|-------|--------------|---------|
| `gorev-mcpserver/Makefile` | `VERSION`; ikiliye `LDFLAGS` ile gömülür | `scripts/validate-docs.sh --versions` |
| `CHANGELOG.md` | en yeni `## [vX.Y.Z] - tarih` bölümü | aynı denetim, `scripts/release-notes.sh` |
| `gorev-npm/package.json` | `version` | aynı denetim |
| `server.json` | `version` ve `packages[0].version` | aynı denetim |
| `gorev-web/package.json`, `gorev-vscode/package.json`, `gorev-npm/package-lock.json`, `gorev-vscode/package-lock.json` | `version`; kilit dosyalarında `packages[""].version` de | `TestTheVersionHoldersNameTheNewestVersion` |
| `gorev-mcpserver/cmd/gorev/main.go` | `version` sabiti; `make` olmadan derlenen ikili onu okur | aynı test |
| `gorev-mcpserver/internal/ai/providers/http_client.go` | AI sağlayıcılarına giden kullanıcı aracısı (`Gorev/X.Y.Z`) | aynı test |
| `install.sh`, `install.ps1` | iletideki örnek (`VERSION=vX.Y.Z`) | aynı test |
| `README.md`, `README.tr.md`, `gorev-npm/README.md` | banner ve npm sayfasındaki `### vX.Y.Z` başlığı | `TestTheHomepagesNameTheNewestVersion` |
| Sürüm bayrağı taşıyan her sayfa (`CLAUDE.md`, `CONTRIBUTING.md`, `docs/`, `gorev-mcpserver/docs/`, `gorev-web/README.md`); bayrağın etiketleri `CONTRIBUTING.md`'nin [Komut Ekleme](../../CONTRIBUTING.md#adding-a-cli-command) bölümünde | bayrağın sürümü | `TestThePagesOfTodayNameTheNewestVersion`; bayrak elle artırılır |
| Başlığında sürüm taşıyan her sayfa (`docs/api/MCP_TOOLS_REFERENCE.md`, `gorev-mcpserver/docs/mcp-araclari.md`) | ilk başlıktaki sürüm | aynı test; başlık elle artırılır |
| `gorev-vscode/README.md`, `gorev-vscode/README.tr.md`, `gorev-vscode/CHANGELOG.md` | rozetteki sürüm ve en yeni bölüm | `TestTheVersionHoldersNameTheNewestVersion` |

Eski bir sürümü bilerek anlatan sayfa bu denetimlerin dışında tutulur ve bunu tepesinde söyler. Kural ve listesi
`CONTRIBUTING.md`'nin [Komut Ekleme](../../CONTRIBUTING.md#adding-a-cli-command) bölümündedir.

`CHANGELOG.md` satırları CRLF (`\r\n`) ile biter: dosyayı satır sonlarını koruyan bir düzenleyiciyle açın.
Yeni bir satır en çok 118 karakterdir ve bir kod aralığı iki satıra ayrılmaz; bu bir yazım kuralıdır, denetimi
yoktur.

```bash
# Sürüm tutarlılığı (kök dizinden)
./scripts/validate-docs.sh --versions --verbose

# CHANGELOG'daki en yeni sürüm
./scripts/release-notes.sh --latest-version

# Sürümü taşıyan dosyaları ve sayfaları okuyan testler
cd gorev-mcpserver && go test ./internal/mcp/ ./cmd/gorev/
```

`--versions` beş sürümün hepsini okur: bulunamayan ya da sürüm yazmayan bir dosya denetimi düşürür. Etiket iş
akışları Go test paketini çalıştırmaz: tabloda bir test adlandıran satırlar, sürümü yalnızca etiketten önce
çalıştırılan testlerde doğrulanır.

### Build Process

```bash
# Yerel sunucu derlemesi (önce gorev-web derlenir, sonra ./gorev)
cd gorev-mcpserver && make build

# Üç amd64 hedefi: linux-amd64, darwin-amd64, windows-amd64 -> dist/
cd gorev-mcpserver && make build-all

# Kök kısayolu
make release-build               # cd gorev-mcpserver && make build-all

# Tek platform (Web UI önce derlenmiş olmalı)
./scripts/build-binary.sh 0.19.0 linux amd64 dist/gorev-linux-amd64

# Docker imajı (kökteki Dockerfile önce Web UI'yi, sonra sunucuyu derler)
make docker-build
```

Yayın iş akışları beş platformu (`linux-amd64`, `linux-arm64`, `darwin-amd64`, `darwin-arm64`,
`windows-amd64`) `scripts/build-binary.sh` ile derler; `make build-all` yalnızca üç amd64 hedefini üretir.
`make release-build` aynı üç hedefi derler.

### Etiketten Önce

1. Sürümü taşıyan her dosyayı artırın ve `CHANGELOG.md`'ye sürümün bölümünü yazın: `release/vX.Y.Z` adında bir dal.
2. Denetimleri çalıştırın: kökte `make fmt`, `make lint` ve `make test`; `gorev-mcpserver` içinde `go vet ./...`;
   kökte `./scripts/validate-docs.sh --verbose` (markdownlint, bağlantılar, cspell, sürümler, dosya yapısı).
   Etiket iş akışları Go test paketini çalıştırmaz: yayından önce testler geçmelidir.
3. İki yayımlama iş akışını o dalda elle çalıştırın. Elle çalıştırma hiçbir şey yayımlamaz; ne yaptıkları
   aşağıdadır.

   ```bash
   gh workflow run build-release.yml --ref release/vX.Y.Z
   gh workflow run npm-publish.yml --ref release/vX.Y.Z
   ```

4. Dalı bir pull request ile `main`'e birleştirin ve `main`'de Go Test and Lint, Documentation Quality Check ve
   VS Code Extension iş akışlarının yeşil olmasını bekleyin.

### Etiket

Etiket açıklamalıdır ve birleştirilmiş `main` üzerindedir. İki iş akışı `v*` biçimindeki etiketi görür.

```bash
git tag -a vX.Y.Z -F sürüm-notu.txt main
git push origin vX.Y.Z
```

GitHub Release'in notları etiketin metninden değil, `CHANGELOG.md`'den okunur: etiketin bölümü ve önceki
sürümden sonraki tüm sürümler. Etiketin metni, etikete bakan biri için sürümün özetini tutar.

### Otomatik Yayın (Etiket)

Yayımlamadan önce her iki iş akışı da `server.json`'ı `mcp-publisher validate` ile doğrular: kaydı Registry
reddederse sürüm hiçbir kanala çıkmaz. Doğrulama, `.github/workflows/validate-registry-entry.yml` içindeki yeniden
kullanılabilir bir iş akışıdır; `server.json`'ı ya da bu denetimi değiştiren her pull request onu ayrıca çalıştırır.

- **`build-release.yml`**: Web UI'yi (`.github/actions/web-ui`: `gorev-web` içinde `npm install` ve
  `npm run build`) ve beş platform ikilisini derler, runner başına bir ikiliye `version` komutunu çalıştırır
  (`gorev-linux-amd64`, `gorev-darwin-arm64`, `gorev-windows-amd64.exe`) ve GitHub Release oluşturur:
  ikililer, `sha256sum` ile `checksums.txt` ve `CHANGELOG.md`'den okunan notlar. Manuel çalıştırma yalnızca
  ikilileri derler ve çıktı olarak saklar, hiçbir şey yayımlamaz.
- **`npm-publish.yml`**: beş platform ikilisini `gorev-npm/binaries/` altına derler; paketi Ubuntu, Windows ve
  macOS'ta Node 18, 20 ve 22 ile dener (`node index.js --version`, `node bin/gorev-mcp --help`,
  `timeout 10 node index.js serve || true`); `scripts/validate-docs.sh --versions` ve etiketin en yeni
  `CHANGELOG.md` sürümüyle uyumunu denetler; npm 11.5.1+ sürümünü doğrular. Etiket push'unda
  `@mehmetsenol/gorev-mcp-server` paketini **trusted publishing** ile (OIDC, token sırrı yok) npm'e yayımlar
  (sürüm npm'de zaten varsa atlar). Bunun için npmjs.com'daki paket ayarlarında bu iş akışının trusted
  publisher kaydında **Allow npm publish** açık olmalıdır; açık değilken yayın
  `E403 OIDC permission denied for this action` ile düşer. Ardından npm'de sürümün görünmesini bekler,
  OIDC ile oturum açar ve `io.github.msenol/gorev` kaydını MCP Registry'ye `--skip-existing` ile yayımlar.
  Manuel çalıştırma sürümü, paketi ve `server.json` dosyasını doğrular, npm tarball'ını çıktı olarak saklar,
  hiçbir şey yayınlamaz ve Registry işine uğramaz. Etiket push'unda başarılı yayından sonra `cleanup` işi
  `npm-binaries` çıktısını siler.

### Etiketten Sonra: Dört Kanal

İş akışları bittiğinde ilk üç kanal yeni sürümü göstermelidir. Dördüncüsü, Marketplace, eklentinin elle
yayınından sonra gelir (aşağıda):

```bash
# GitHub Release: beş ikili ve checksums.txt
gh release view vX.Y.Z --json assets --jq '.assets[].name'

# npm
npm view @mehmetsenol/gorev-mcp-server version

# MCP Registry; adın eğik çizgisi %2F yazılır
curl -s https://registry.modelcontextprotocol.io/v0/servers/io.github.msenol%2Fgorev/versions/latest |
  jq -r .server.version

# VS Code Marketplace (gorev-vscode içinde)
npx vsce show mehmetsenol.gorev-vscode --json | jq -r '.versions[0].version'
```

### Eklentinin Yayını (Elle)

Eklentiyi hiçbir iş akışı yayımlamaz. `main` üzerinde, `gorev-vscode` içinde:

```bash
npx vsce login mehmetsenol      # yayıncının PAT'i
npm run publish                 # vsce publish: sürümü package.json'dan okur
npx vsce logout mehmetsenol
```

Gizli servisi olmayan bir makinede `vsce login` PAT'i `~/.vsce` dosyasında düz metin olarak saklar: yayından
sonra çıkış yapın. Hesabın açılışı: [Marketplace Publishing Guide](marketplace-publishing.md).

### Bilinen Tuzaklar

v0.18.1'in yayını iki kez durdu ve bir sayfa geride kaldı. Dersleri:

- **npm'deki bir sürüm değiştirilemez.** Yeniden çalıştırılan bir npm işi, README değişse de yeni README'yi
  yayımlamaz: paket sayfası yalnızca yeni bir sürümle değişir. Bu yüzden sürüm, sürümü taşıyan her dosyayla
  birlikte artırılır (yukarıdaki tablo).
- **Registry kaydının `description` alanı en çok 100 karakterdir.** Uzun bir açıklamayı Registry, v0.18.1 npm'e
  çıktıktan sonra reddetmişti; artık `server.json`'ı değiştiren her pull request'te ve yayımdan
  önce doğrulanır (`TestTheRegistryEntryFitsTheLimitOfTheRegistry` aynı sınırı yerelde okur).
- **Bir betik, çalışacağı ortamda denenmeden yayımlanmaz.** v0.18.1 ile çıkan `install.ps1` bir Windows
  runner'ında denendiğinde üç kusur çıktı: başarısız bir kurulum kullanıcının kabuğunu kapatıyor, indirme
  Windows PowerShell'de 30 saniye sürüyor ve sunucunun yarında kestiği indirme hatasız kurulu sayılıyordu.
  Şimdi `install.ps1`'i değiştiren her pull request'te iki PowerShell'de de denenir (`windows-installer.yml`).
- **macOS runner'ları azdır.** Bir macOS işi hiçbir adım atmadan iptal olursa runner bulamamıştır:
  `gh run rerun <id> --failed`. Başarısız bir çalıştırma ikililerini saklar, başarısız işler yeniden çalıştırılır.

### Etiketten Sonra Bir Düzeltme Gerekirse

Kodda bir hata bulunduğunda yeni bir sürüm çıkar. Etiket yalnızca yayının kendisi bozuksa taşınır: bir sayfa,
`server.json` ya da sürüm notları yanlıştır. Düzeltme bir pull request ile `main`'e birleştirilir, sonra etiket
aynı iletiyle yeni `main` üzerine kurulur ve zorla itilir. Yayınlanmış bir etiketi taşımak yayını yapanın
kararıdır.

```bash
git tag -a -f vX.Y.Z -F sürüm-notu.txt main
git push --force origin refs/tags/vX.Y.Z
```

Zorla itilen etiket iki iş akışını yeniden başlatır. Ne düzelir: GitHub Release yayında kalır, altı varlığını ve
notlarını yerinde değiştirir. MCP Registry kaydı, daha önce reddedilmişse yeniden yayımlanır (`--skip-existing`
tuttuğu sürüme dokunmaz). npm'deki paket ve README, yalnızca sürüm daha önce yayımlanmamışsa gelir.

## 📚 Yararlı Kaynaklar

### Internal Documentation

- [MCP Tools Reference](../api/MCP_TOOLS_REFERENCE.md)
- [MCP Araçları (Türkçe)](../../gorev-mcpserver/docs/mcp-araclari.md)
- [MCP Tools Kullanım Kılavuzu](../guides/user/mcp-tools.md)
- [Kurulum Rehberi](../guides/getting-started/installation.md)
- [Daemon Mimarisi](../architecture/daemon-architecture.md)
- [API Referansı](../api/api-referans.md)
- [Test Rehberi](testing-guide.md)
- [Hata Ayıklama Rehberi](debugging-guide.md)
- [Katkı Rehberi](../../CONTRIBUTING.md)

### External Resources

- [Go Documentation](https://go.dev/doc/)
- [MCP Specification](https://modelcontextprotocol.io/)
- [SQLite Documentation](https://sqlite.org/docs.html)
- [Cobra Documentation](https://cobra.dev/)

### Community

- [GitHub Issues](https://github.com/msenol/Gorev/issues)
- [VS Code Marketplace](https://marketplace.visualstudio.com/items?itemName=mehmetsenol.gorev-vscode)

## 🎯 Contributor Guidelines

### Yeni Özellik Ekleme

1. Issue oluşturun veya mevcut issue'yu sahiplenin.
2. Büyük özellikler için tasarım notu hazırlayın.
3. Dal oluşturup uygulamayı yapın.
4. Testleri ekleyin ve belgeleri güncelleyin.
5. Pull request açın; CI denetimlerinin geçmesini bekleyin.

### Bug Fix Süreci

1. Hatayı yeniden üretin.
2. Başarısız bir test yazın.
3. Düzeltmeyi uygulayın.
4. Testin geçtiğini doğrulayın ve regresyon testini ekleyin.

### Documentation Contribution

1. Yazım/bağlantı düzeltmeleri: doğrudan pull request.
2. İçerik güncellemesi: issue, tartışma ve pull request.
3. Yeni belge: tasarım notu, onay ve uygulama.

---

> 🎉 **Welcome to Gorev development!** Sorularınız için GitHub Issues'ı kullanabilirsiniz.
