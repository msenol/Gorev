# 🚀 Gorev

<div align="center">

> ⚠️ **UYARI: AKTİF GELİŞTİRME** ⚠️
>
> Bu proje şu anda **aktif geliştirme** altındadır. Sık sık breaking changes, API değişiklikleri ve özellik
> güncellemeleri olabilir. Üretim ortamlarında dikkatli kullanın.
>
> **Last Updated:** December 29, 2026 | **Version:** v0.19.0

[🇺🇸 English](README.md) | [🇹🇷 Türkçe](README.tr.md)

> 🛡️ **v0.19.0**: doğal dilde bir sorgu `gorev_search` üzerinden hiçbir görevi değiştirmez;
> `gorev daemon-status` çalışıp yanıt vermeyen bir daemon'un kilit dosyasını artık silmez. [Ayrıntılar
> changelog'da](CHANGELOG.md)
>
> 🔒 **v0.18.1**: REST API varsayılan olarak yalnızca `127.0.0.1` üzerinde dinler; başka bir adres
> `GOREV_API_HOST` ile verilir. AI sağlayıcısının anahtarı depolanmadan önce mühürlenir. [Ayrıntılar
> changelog'da](CHANGELOG.md)
>
> 🎉 **v0.18.0**: AI entegrasyonu (`gorev_ai`), Türkçe ve İngilizce şablonlar ile mesajlar, her durum
> değişikliği için tek kural. [Yeniliklere Bak](#-v0180-yenilikleri)

![Go Version](https://img.shields.io/badge/Go-1.23+-00ADD8?style=flat-square&logo=go)
![MCP](https://img.shields.io/badge/MCP-Compatible-4A154B?style=flat-square&logo=anthropic)
![License](https://img.shields.io/badge/License-MIT-green?style=flat-square)
![Test Coverage](https://img.shields.io/badge/Coverage-76.7%25-yellow?style=flat-square)
![Platform](https://img.shields.io/badge/Platform-Linux%20|%20macOS%20|%20Windows-blue?style=flat-square)

**MCP uyumlu AI asistanları (Claude, VS Code, Windsurf, Cursor) için Türkçe ve İngilizce görev yönetimi**

[Özellikler](#-özellikler) • [Kurulum](#-kurulum) • [Kullanım](#-kullanım) • [Dokümantasyon](#-dokümantasyon) •
[Katkıda Bulunma](#katkıda-bulunma)

</div>

## 🌍 English Summary

**Gorev** is a powerful **Model Context Protocol (MCP)** server written in Go that provides task management capabilities
 to AI assistants (Claude, VS Code, Windsurf, Cursor). It features unlimited subtask hierarchy, dependency management,
 tagging system, and templates for structured task creation.

**Key Features**: Natural language task creation, project organization, due date tracking, AI context management,
 enhanced NLP processing, advanced search & filtering with FTS5, 27 MCP tools (11 core, 7 unified,
 4 file watcher and 5 special), and optional VS Code extension with rich visual interface.

**Quick Start**: [Installation Guide](README.md#-installation) | [VS Code Extension](https://marketplace.visualstudio.com/items?itemName=mehmetsenol.gorev-vscode)

---

## 🎯 Gorev Nedir

Gorev, **Model Context Protocol (MCP)** standardını kullanarak MCP uyumlu tüm AI editörler (Claude Desktop, VS Code,
Windsurf, Cursor, Zed vb.) ile doğal dilde iletişim kurabilen, Go dilinde yazılmış güçlü bir görev yönetim sunucusudur.
Proje yönetimi, görev takibi ve organizasyon ihtiyaçlarınızı AI asistanlarının yetenekleriyle birleştirerek
verimliliğinizi artırır.

### 🏗️ Üç Modüllü Yapı

1. **gorev-mcpserver** - Go dilinde yazılmış MCP server (ana bileşen)
   - Embedded Web UI 🌐 - React arayüzü binary'ye gömülü
   - REST API server (Fiber framework)
   - MCP protokol desteği
2. **gorev-vscode** - VS Code extension'ı (opsiyonel görsel arayüz)
3. **gorev-web** - React + TypeScript kaynak kodu (development)

MCP protokolü sayesinde server'a herhangi bir MCP uyumlu editörden bağlanabilirsiniz. Web arayüzü
`npx @mehmetsenol/gorev-mcp-server serve` komutuyla otomatik olarak http://localhost:5082 adresinde hazır olur. VS Code
extension'ı ise IDE içinde zengin görsel deneyim sunar.

### 🔌 Daemon Mimarisi

Gorev, **arka plan daemon process** olarak çalışır ve şu avantajları sağlar:

**Temel Özellikler:**

- **Tek Instance Yönetimi**: Lock dosyası (`~/.gorev-daemon/.lock`) port çakışmalarını önler
- **Çoklu İstemci Desteği**: Birden fazla MCP istemcisi (Claude, VS Code, Windsurf, Cursor) aynı anda bağlanabilir
- **Otomatik Başlatma**: VS Code extension daemon'u otomatik tespit eder ve başlatır
- **Sağlık İzleme**: `/api/health` endpoint'i ile gerçek zamanlı durum kontrolü
- **WebSocket Desteği**: Gerçek zamanlı görev güncelleme olayları (deneysel)

**Hızlı Başlangıç:**

```bash
# Daemon'u arka planda başlat
gorev daemon --detach

# Daemon durumunu kontrol et
curl http://localhost:5082/api/health

# Web arayüzü otomatik olarak hazır
open http://localhost:5082
```

**Mimari Bileşenler:**

- **Lock Dosyası**: `~/.gorev-daemon/.lock` PID, port, versiyon ve daemon URL içerir
- **REST API Server**: VS Code extension ve Web UI için 37 endpoint (Fiber framework)
- **MCP Proxy**: stdio MCP protokol isteklerini internal handler'lara yönlendirir
- **WebSocket Server**: Görev güncellemeleri için gerçek zamanlı olay yayını
- **Workspace Manager**: SHA256 tabanlı ID'lerle çoklu workspace desteği

**VS Code Entegrasyonu:**
Extension daemon yaşam döngüsünü otomatik yönetir:

1. Aktivasyonda daemon'un çalışıp çalışmadığını kontrol eder (lock dosyasını okur)
2. Çalışmıyorsa daemon'u başlatır
3. Tüm işlemler için REST API'ye bağlanır
4. Deaktivasyonda daemon'u kapatır (eğer extension başlattıysa)

Detaylı teknik özellikler için [Daemon Mimari Dokümantasyonu](docs/architecture/daemon-architecture.md)'na bakın.

## 🎉 v0.18.0 Yenilikleri

22 Aralık 2026'da yayınlandı. v0.17.0'ın kendi yayını yoktu; iki sürüm birlikte geldi: v0.16.3'ten yükselten bir
istemci aşağıdakilerin hepsini alır.

### 🤖 AI Entegrasyonu

- **`gorev_ai`** - Sekiz eylemli tek araç: projenin görevleri hakkında sohbetten bir görevin süre tahminine kadar,
  OpenRouter ya da Anannas üzerinden
- **VS Code extension'ında AI paneli** - Projenin görevleri hakkında sohbet, proje analizi ve görev süre tahmini;
  status bar, aktif projenin bir yapılandırması olup olmadığını söyler
- **`gorev_suggestions`** - Son tarihini kaçırma riski taşıyan görev, atılacak sonraki adım ve uygun bir şablon;
  yalnızca workspace'in görevlerinden

### 🌍 Türkçe ve İngilizce

- **Her dilde dokuz şablon** - Alan adları iki dilde aynı; [Şablonlar](#-breaking-change-template-zorunluluğu)
  bölümü bunları listeler
- **Sunucunun tamamında tek dil** - `--lang en` ya da `GOREV_LANG=en` araçların, şablonların ve komut satırının
  dilini belirler; extension editörün dilini izler, Web UI'da dil değiştirici vardır

### 🧰 27 MCP Aracı

- **Eylem alan yedi araç**, 23 aracın yerini aldı: `aktif_proje`, `gorev_bulk`, `gorev_hierarchy`,
  `gorev_filter_profile`, `gorev_ide`, `gorev_context` ve `gorev_search`
- **Görev, ID'sinin başıyla adlandırılır** - ID'nin ilk 8 ya da daha fazla karakteri, tek bir görevde varsa yeter
- **Her durum değişikliği için tek kural** - Tamamlanmamış bir görevi bekleyen görev başlamaz; açık alt görevi olan
  görev tamamlanmaz. Araçlar, REST API, dosya izleyici ve extension bu kurala uyar
- **Görevler arası bağlantılar için tek model** - Bağlantının kaynak görevi önce yapılır, hedef görev onu bekler

### 🌐 REST API, Web UI ve Testler

- **REST API'nin filtreleri çalışıyor** - Durum filtresi, tam metin arama ve API üzerinden dışa/içe aktarma hiç
  çalışmamıştı; her rotanın belgeleri çalışan bir sunucunun yanıtlarından yazıldı
  ([REST API Referansı](docs/api/rest-api-reference.md))
- **Playwright testleri gerçek sunucuya karşı çalışır** - Web UI'ı da sunan `gorev serve`
- **CI testlerin ihtiyacını kurar** - Web UI, Go testlerinden önce derlenir

### 📦 Yayın Hattı

- **Bir etiket her şeyi yayınlar** - Sağlama toplamlarıyla beş binary, npm paketi ve MCP Registry kaydı; release
  notları [changelog](CHANGELOG.md)'dan gelir

### ⬆️ v0.16.3'ten Yükseltme

- **23 araç yok oldu.** Bunlardan birini çağıran bir prompt ya da skill, yerini alan aracı istemelidir:
  [MCP Araçları Referansı](docs/api/MCP_TOOLS_REFERENCE.md#-version-history)'nın sürüm geçmişi onu adlandırır
- **`gorev_bagimlilik_ekle` ile yapılan bir bağlantı artık diğer görevi bekletir.** Yanlış görevi bekleten bir
  bağlantı silinip yeniden yapılmalıdır; ayrıntılar v0.18.0'ın changelog girdisinde

### Önceki sürümler

v0.17.0, v0.16.x ve önceki sürümler [changelog](CHANGELOG.md)'da anlatılır.

## ✨ Özellikler

### 📝 Görev Yönetimi

- **Akıllı görev oluşturma** - Doğal dil komutlarıyla
- **Markdown desteği** - Zengin açıklama formatı
- **Durum yönetimi** - Beklemede → Devam ediyor → Tamamlandı
- **Öncelik seviyeleri** - Düşük, Orta, Yüksek
- **Esnek düzenleme** - Tüm görev özelliklerini güncelleme

### 📁 Proje Organizasyonu

- **Hiyerarşik yapı** - Projeler altında görev gruplandırma
- **Aktif proje sistemi** - Varsayılan proje ile hızlı işlem
- **Proje bazlı raporlama** - Detaylı istatistikler
- **Çoklu proje desteği** - Sınırsız proje oluşturma

### 🔗 Gelişmiş Özellikler

- **📅 Son tarih takibi** - Deadline yönetimi ve acil görev filtreleme
- **🏷️ Etiketleme sistemi** - Çoklu etiket ile kategorilendirme
- **🔄 Görev bağımlılıkları** - İlişkili görevler arası otomasyon
- **📋 İki dilde dokuz şablon** - Alan adları Türkçe ve İngilizce aynı; bkz.
  [Şablonlar](#-breaking-change-template-zorunluluğu)
- **🔍 Gelişmiş filtreleme** - Durum, etiket, tarih bazlı sorgulama
- **🌳 Alt görev hiyerarşisi** - Sınırsız derinlikte görev ağacı yapısı
- **📊 İlerleme takibi** - Ana görevde alt görev tamamlanma yüzdesi
- **📁 File System Watcher** - Dosya değişikliklerini izleme ve otomatik görev durum geçişleri
- **🔔 Otomatik Durum Güncelleme** - Dosya değişikliklerinde "beklemede" → "devam_ediyor" otomasyonu
- **⚙️ Konfigürasyon Yönetimi** - Ignore patterns ve izleme kuralları özelleştirmesi

### 🤖 AI Entegrasyonu

- **`gorev_ai`** - Proje başına yapılandırılan OpenRouter ya da Anannas üzerinden sohbet, öneriler, proje analizi,
  görev ayrıştırma ve süre tahmini
- **🔍 Gelişmiş Arama & Filtreleme** - FTS5 full-text search ve akıllı filtreleme (v0.15.0)
- **🧠 Gelişmiş NLP İşleme** - Akıllı doğal dil anlama ve yorumlama (v0.14.0)
- **Doğal dil işleme** - AI asistanlarla konuşarak görev yönetimi
- **Çoklu editör desteği** - Claude, VS Code, Windsurf, Cursor, Zed
- **Bağlamsal anlama** - Akıllı komut yorumlama ve parametre çıkarımı
- **MCP standardı** - Tüm MCP uyumlu araçlarla uyumluluk
- **🌐 MCP Registry** - Otomatik keşfedilebilirlik ve kolay kurulum (v0.15.24+)
- **🌍 Uluslararası Destek** - Türkçe ve İngilizce tam dil desteği (v0.11.0+)

### 🌐 Web UI Özellikleri

- **Modern React Arayüzü** - TypeScript + Vite ile hızlı ve responsive
- **Proje Bazlı Görünüm** - Proje kartları ve gerçek zamanlı istatistikler
- **Görev Yönetimi** - CRUD işlemleri template sistemi ile
- **Alt Görev Görünümü** - Hiyerarşik görev listesi (collapse/expand)
- **Bağımlılık Göstergesi** - Visual dependency indicators (🔗 count + ⚠️ incomplete)
- **Durum Yönetimi** - Inline dropdown'larla hızlı güncelleme
- **Gelişmiş Filtreleme** - Durum, öncelik, proje bazlı filtreleme
- **🌍 Dil Değiştirici** - Türkçe/İngilizce arasında geçiş, MCP sunucusu ile senkronize
- **Responsive Tasarım** - Tailwind CSS ile mobil uyumlu
- **Gerçek Zamanlı Sync** - React Query ile otomatik veri güncelleme
- **🚀 Kurulum Gerektirmez**: `npx @mehmetsenol/gorev-mcp-server serve` komutuyla otomatik aktif!
- **Embedded UI**: Go binary'sine gömülü, ayrı kurulum yok
- **Erişim**: http://localhost:5082 (varsayılan port)

### 🎨 VS Code Extension Özellikleri (Opsiyonel)

- **İki Dil Desteği** - Türkçe ve İngilizce arayüz 🌍
- **TreeView Panelleri** - Görev, proje ve şablon listeleri
- **Görsel Arayüz** - Tıkla ve kullan deneyimi
- **Status Bar** - Anlık durum bilgisi
- **Komut Paleti** - Hızlı erişim (Ctrl+Shift+G)
- **Renk Kodlaması** - Öncelik bazlı görsel ayırt etme
- **Context Menüler** - Sağ tık işlemleri
- **Otomatik Dil Algılama** - VS Code diline göre otomatik arayüz dili
- **[Marketplace'den İndir](https://marketplace.visualstudio.com/items?itemName=mehmetsenol.gorev-vscode)** 🚀
- **[Diğer IDE'lere Kurulum](docs/legacy/tr/vscode-extension-kurulum.md)** (Cursor, Windsurf, VSCodium vb.)

## 📦 Kurulum

### 🚀 NPM ile Kolay Kurulum (Önerilen!)

> ⚠️ **Windows Kullanıcıları**: NPM kullanımı için Node.js kurulumu gereklidir. [Node.js indirin](https://nodejs.org/)
> ve yükledikten sonra sistemi yeniden başlatın.

#### Global Kurulum

```bash
npm install -g @mehmetsenol/gorev-mcp-server
```

Veya doğrudan NPX ile kullanın (kurulum gerektirmez):

```bash
npx @mehmetsenol/gorev-mcp-server serve
```

#### MCP Client Konfigürasyonu

**Claude Desktop için:**

```json
// ~/.config/Claude/claude_desktop_config.json (Linux)
// ~/Library/Application Support/Claude/claude_desktop_config.json (macOS)
// %APPDATA%/Claude/claude_desktop_config.json (Windows)
{
  "mcpServers": {
    "gorev": {
      "command": "npx",
      "args": [
        "-y",
        "@mehmetsenol/gorev-mcp-server@latest"
      ],
      "env": {
        "GOREV_LANG": "tr"
      }
    }
  }
}
```

**Kilo Code (VS Code Extension) için:**

```json
// .kilocode/mcp.json (workspace root)
{
  "mcpServers": {
    "gorev": {
      "command": "npx",
      "args": [
        "-y",
        "@mehmetsenol/gorev-mcp-server@latest"
      ],
      "env": {
        "GOREV_LANG": "tr"
      }
    }
  }
}
```

**Cursor için:**

```json
// .cursor/mcp.json (workspace root)
{
  "mcpServers": {
    "gorev": {
      "command": "npx",
      "args": [
        "-y",
        "@mehmetsenol/gorev-mcp-server@latest"
      ],
      "env": {
        "GOREV_LANG": "en"
      }
    }
  }
}
```

> 📚 **Daha fazla örnek**: [MCP Configuration Examples](docs/guides/mcp-config-examples.md)

#### 🔧 Windows NPX Kurulum Sorunu Giderme

Eğer `ENOENT: spawn npx` hatası alıyorsanız:

1. **Node.js kurulu mu kontrol edin:**

   ```cmd
   node --version
   npm --version
   npx --version
   ```

2. **Node.js kurulumunu yapın:**
   - [Node.js web sitesinden](https://nodejs.org/) LTS sürümü indirin
   - Installer'ı çalıştırırken "Add to PATH" seçeneğini işaretleyin
   - Kurulum sonrası bilgisayarı yeniden başlatın

3. **NPX ayrı kurulumu (gerekirse):**

   ```cmd
   npm install -g npx
   ```

4. **PATH kontrolü:**

   ```cmd
   echo %PATH%
   ```

   Node.js paths (`C:\Program Files\nodejs\`) görünmeli.

### 🔧 Geleneksel Kurulum (Otomatik)

```bash
# Linux/macOS
curl -fsSL https://raw.githubusercontent.com/msenol/Gorev/main/install.sh | bash

# Specific version
curl -fsSL https://raw.githubusercontent.com/msenol/Gorev/main/install.sh | VERSION=v0.19.0 bash
```

### Manuel Kurulum

<details>
<summary><b>🪟 Windows</b></summary>

**Otomatik Kurulum (PowerShell):**

```powershell
# PowerShell'de çalıştırın (Admin yetkisi gerekmez)
irm https://raw.githubusercontent.com/msenol/Gorev/main/install.ps1 | iex

# Veya belirli versiyon için:
$env:VERSION="v0.19.0"; irm https://raw.githubusercontent.com/msenol/Gorev/main/install.ps1 | iex
```

**Manuel Kurulum:**

```powershell
# PowerShell (Admin olarak çalıştırın)
New-Item -ItemType Directory -Force -Path "C:\Program Files\gorev"
Invoke-WebRequest -Uri "https://github.com/msenol/gorev/releases/latest/download/gorev-windows-amd64.exe" `
  -OutFile "C:\Program Files\gorev\gorev.exe"
[Environment]::SetEnvironmentVariable("Path", $env:Path + ";C:\Program Files\gorev", [EnvironmentVariableTarget]::Machine)

# Test
gorev version
```

</details>

<details>
<summary><b>🍎 macOS</b></summary>

```bash
# Binary indirme
curl -L https://github.com/msenol/gorev/releases/latest/download/gorev-darwin-amd64 -o gorev
chmod +x gorev
sudo mv gorev /usr/local/bin/
```

</details>

<details>
<summary><b>🐧 Linux</b></summary>

```bash
# Binary indirme
curl -L https://github.com/msenol/gorev/releases/latest/download/gorev-linux-amd64 -o gorev
chmod +x gorev
sudo mv gorev /usr/local/bin/

# Test
gorev version
```

</details>

<details>
<summary><b>🐳 Docker</b></summary>

Hiçbir kayıt defterinde hazır imaj yoktur: depodaki `Dockerfile` imajı kaynaktan derler (Web UI ve sunucu). Depodaki
`docker-compose.yml` sunucuyu merkezi kipte çalıştırır: veri `/data` altında, API http://localhost:5082 adresinde.
İlk başlatma imajı derler.

```bash
docker compose up -d      # Sunucuyu başlat
docker compose down       # Durdur
```

Ayrıntılar: [Docker Kılavuzu](docs/docker/README.md).

</details>

### MCP Editör Entegrasyonu

<details>
<summary><b>🤖 Claude Desktop</b></summary>

Konfigürasyon dosyası konumları:

- **Windows**: `%APPDATA%\Claude\claude_desktop_config.json`
- **macOS**: `~/Library/Application Support/Claude/claude_desktop_config.json`
- **Linux**: `~/.config/Claude/claude_desktop_config.json`

```json
{
  "mcpServers": {
    "gorev": {
      "command": "/path/to/gorev-mcpserver/gorev",
      "args": ["serve"],
      "env": {
        "GOREV_LANG": "tr"
      }
    }
  }
}
```

> **🌍 Dil Desteği**: `GOREV_LANG` environment variable ile dil seçimi:
>
> - `tr` (varsayılan) - Türkçe
> - `en` - English
>
> Alternatif olarak `--lang` parametresi: `gorev serve --lang=en`

</details>

<details>
<summary><b>💻 VS Code</b></summary>

#### Seçenek 1: Gorev VS Code Extension (Tavsiye Edilen)

1. **Extension'ı Yükleyin**:
   - **[VS Code Marketplace](https://marketplace.visualstudio.com/items?itemName=mehmetsenol.gorev-vscode)** üzerinden
   - Veya komut satırından:

   ```bash
   code --install-extension mehmetsenol.gorev-vscode
   ```

   - Veya VS Code içinde: Extensions → "gorev" ara → Install

2. **Extension Ayarları** (`settings.json`): varsayılan olan `auto` kipinde extension sunucuyu npm paketiyle
   başlatır. Yerel bir binary kullanmak için:

   ```json
   {
     "gorev.connectionMode": "local",
     "gorev.serverPath": "/path/to/gorev-mcpserver/gorev",
     "gorev.showStatusBar": true
   }
   ```

3. **Kullanım**:
   - Activity Bar'da Gorev ikonuna tıklayın
   - `Ctrl+Shift+G` ile hızlı görev oluşturun
   - TreeView'lardan görev/proje yönetin

#### Seçenek 2: MCP Extension ile

VS Code, çalışma alanının kökündeki `.vscode/mcp.json` dosyasını okur; sunucu `servers` altına girer:

```json
{
  "servers": {
    "gorev": {
      "command": "npx",
      "args": [
        "-y",
        "@mehmetsenol/gorev-mcp-server@latest"
      ],
      "env": {
        "GOREV_LANG": "tr"
      }
    }
  }
}
```

</details>

<details>
<summary><b>🌊 Windsurf</b></summary>

Çalışma alanının kökündeki `.windsurf/mcp.json` dosyasına ekleyin:

```json
{
  "mcpServers": {
    "gorev": {
      "command": "npx",
      "args": [
        "-y",
        "@mehmetsenol/gorev-mcp-server@latest"
      ],
      "env": {
        "GOREV_LANG": "tr"
      }
    }
  }
}
```

</details>

<details>
<summary><b>⚡ Cursor</b></summary>

Çalışma alanının kökündeki `.cursor/mcp.json` dosyasına ekleyin:

```json
{
  "mcpServers": {
    "gorev": {
      "command": "npx",
      "args": [
        "-y",
        "@mehmetsenol/gorev-mcp-server@latest"
      ],
      "env": {
        "GOREV_LANG": "tr"
      }
    }
  }
}
```

</details>

## 🎮 Kullanım

### AI Asistan ile Örnek Komutlar

```text
"Yeni bir görev oluştur: API dokümantasyonu yazılacak yarın deadline ile"
"Bu hafta için yüksek öncelikli görevleri göster"
"Bug etiketli açık görevleri listele"
"Mobil App v2 projesini aktif yap"
"Sprint planlaması için yeni proje oluştur"
"'API dokümantasyonu yazılacak' görevini tamamlandı olarak işaretle"
"'API dokümantasyonu yazılacak' görevini AI ile alt görevlere ayır"
"Son oluşturduğum görev nasıl gidiyor?"
"Frontend kategorisindeki görevleri göster"
"Bugün deadline olan acil görevler var mı?"
"Feature request şablonundan yeni görev oluştur"
"Proje dosyalarını izlemeye başla"
"Dosya değişikliklerinde otomatik durum geçişi yap"
"Watch listesini göster"
```

> 💡 **İpucu**: Bu komutlar Claude, VS Code Copilot, Windsurf AI, Cursor ve diğer MCP uyumlu AI asistanlarla kullanılabilir.

### CLI Komutları

```bash
# Daemon yönetimi (önerilen)
gorev daemon --detach        # Daemon'u arka planda başlat
gorev daemon-status          # Daemon durumunu kontrol et
gorev daemon-stop            # Çalışan daemon'u durdur

# Geliştirme/test (foreground mod)
gorev serve                  # Normal mod
gorev serve --debug          # Debug modunda
gorev serve --api-port 8080  # Farklı port

# Şablonlar (varsayılan Türkçe, --lang en ile İngilizce)
gorev template list          # Workspace'in şablonlarını listele
gorev template aliases       # Şablonların takma adlarını listele
gorev template show <id>     # Bir şablonun alanlarını göster

# Görevler ve projeler, sunucunun araçları üzerinden
gorev mcp list               # 27 aracı listele
gorev mcp list-tasks         # Görevleri listele
gorev mcp create-task --template=<alias> --title "..." # Şablondan görev oluştur
gorev mcp task-detail <id>   # Görev detayı
gorev mcp projects           # Projeleri listele

# Diğer
gorev ide status             # Kurulu IDE'lerin hangisinde extension var
gorev version                # Versiyon bilgisi
gorev help                   # Yardım
```

## 📚 Dokümantasyon

Detaylı dokümantasyon için [docs/](docs/) klasörüne bakın:

### Başlangıç

- 🚀 [Hızlı Başlangıç](docs/guides/getting-started/quick-start.md) - 10 dakikada kurulum ve kullanım
- 📦 [Kurulum Kılavuzu](docs/guides/getting-started/installation.md) - Platform-specific installation
- 🆘 [Sorun Giderme](docs/guides/getting-started/troubleshooting.md) - Yaygın sorunlar ve çözümleri
- 🔄 [Göç Kılavuzu (v0.15→v0.16)](docs/migration/v0.15-to-v0.16.md) - v0.15'ten yükseltme

### Özellikler

- 🌐 [Web UI Kılavuzu](docs/guides/features/web-ui.md) - Gömülü React arayüz dokümantasyonu
- 🗂️ [Multi-Workspace Desteği](docs/guides/features/multi-workspace.md) - Çoklu proje yönetimi
- 📋 [Template Sistemi](docs/guides/features/template-system.md) - Yapılandırılmış görev oluşturma
- 🤖 [AI Context Yönetimi](docs/guides/features/ai-context-management.md) - AI asistan entegrasyonu

### Referans

- 🛠️ [MCP Araçları](gorev-mcpserver/docs/mcp-araclari.md) - 27 MCP aracının komple referansı (45'ten birleştirildi)
- 🔧 [MCP Konfigürasyon Örnekleri](docs/guides/mcp-config-examples.md) - IDE kurulum kılavuzları
- 📖 [Kullanım Kılavuzu](docs/guides/user/usage.md) - Detaylı kullanım örnekleri
- 🎨 [VS Code Extension](gorev-vscode/README.tr.md) - Extension dokümantasyonu

### Geliştirme

- 🏗️ [Sistem Mimarisi](docs/architecture/architecture-v2.md) - bir tasarım; ikilinin yaptığını
  [Daemon Mimarisi](docs/architecture/daemon-architecture.md) anlatır
- 💻 [Katkı Kılavuzu](CONTRIBUTING.md) - Nasıl katkıda bulunulur
- 🗺️ [Eylül 2025 Yol Haritası](ROADMAP.md) - o dönemin planı, bir kayıt; yapılanlar [changelog](CHANGELOG.md)'da
- 📚 [Haziran 2025 Yol Haritası](docs/development/TASKS.md) - projenin v0.7.0-beta.1'deki hali, bugün bir kayıt;
  tüm sürümler [changelog](CHANGELOG.md)'da
- 🚀 **[VS Code Marketplace](https://marketplace.visualstudio.com/items?itemName=mehmetsenol.gorev-vscode)** -
  Extension'ı indir

### AI Assistant Documentation

- 🌍 [AGENTS.md](AGENTS.md) - AI kodlama ajanları için kılavuz
- 🤖 [CLAUDE.md](CLAUDE.md) - Claude Code ve diğer MCP uyumlu editörler için kılavuz

## 🏗 Mimari

### Proje Yapısı

```text
gorev/
├── gorev-mcpserver/        # MCP Server (Go)
│   ├── cmd/gorev/         # CLI ve server entry point
│   ├── internal/
│   │   ├── mcp/           # MCP protokol katmanı
│   │   └── gorev/        # Business logic
│   └── test/              # Integration testler
├── gorev-vscode/           # VS Code Extension (TypeScript)
│   ├── src/
│   │   ├── commands/      # VS Code komutları
│   │   ├── providers/     # TreeView sağlayıcıları
│   │   └── mcp/           # MCP client
│   └── package.json       # Extension manifest
└── docs/                   # Proje dokümantasyonu
```

### Bileşen Etkileşimi

```text
┌───────────────┐     ┌───────────────┐     ┌────────────────┐
│ Claude/Cursor │     │   VS Code     │     │ VS Code + Gorev│
│               │     │ + MCP Plugin  │     │   Extension    │
└──────┬───────┘     └──────┬───────┘     └───────┬────────┘
       │                      │                      │
       └──────────────────────┴──────────────────────┘
                              │ MCP Protocol
                        ┌─────┴─────┐
                        │ Gorev MCP  │
                        │   Server   │
                        └─────┬─────┘
                              │
                        ┌─────┴─────┐
                        │   SQLite   │
                        └───────────┘
```

## 🧪 Geliştirme

### Gereksinimler

- Go 1.23+
- Make (opsiyonel)
- `golangci-lint` (kod kalitesi için)

### Komutlar

```bash
# Bağımlılıkları indir
make deps

# Sunucunun ve extension'ın testlerini çalıştır
make test

# Sunucunun coverage raporu
make server-coverage

# Lint kontrolü
make lint

# Sunucuyu her platform için derle
make release-build

# Docker image
make docker-build
```

### Katkıda Bulunma

1. Projeyi fork'layın
2. Feature branch oluşturun (`git checkout -b feature/amazing-feature`)
3. Değişikliklerinizi commit'leyin (`git commit -m 'feat: add amazing feature'`)
4. Branch'inizi push'layın (`git push origin feature/amazing-feature`)
5. Pull Request açın

Detaylı bilgi için [Katkı Kılavuzu](CONTRIBUTING.md)'na bakın.

## 📊 Proje Durumu

- **Versiyon**: v0.19.0 🚀
- **Test Coverage**: Sunucunun deyimlerinin %70,7'i (`make test-coverage`)
- **Go Version**: 1.23+
- **MCP SDK**: mark3labs/mcp-go v0.6.0
- **Database**: SQLite (embedded)
- **Security**: Production-ready audit compliant
- **Thread Safety**: Sunucunun tamamı CI'da race detector altında çalışır

## 🤝 Topluluk

- 📦 [GitHub Releases](https://github.com/msenol/gorev/releases)
- 🐛 [Issue Tracker](https://github.com/msenol/gorev/issues)
- 📖 [Wiki](https://github.com/msenol/gorev/wiki)

## ⚠️ BREAKING CHANGE: Template Zorunluluğu

### v0.10.0'dan İtibaren Template Kullanımı Zorunludur

`gorev_olustur` tool artık kullanılamaz. Tüm görevler template kullanılarak oluşturulmalıdır.

#### 🔄 Eski Kullanım (Artık Çalışmaz)

```bash
gorev_olustur baslik="Bug fix" aciklama="..." oncelik="yuksek"
```

#### ✅ Yeni Kullanım (Zorunlu)

```bash
# 1. Önce template listesini görün
template_listele

# 2. Template kullanarak görev oluşturun; alan adları iki dilde de aynıdır
templateden_gorev_olustur template_id='feature' values={
  'title': 'Karanlık mod',
  'description': 'Arayüz için karanlık bir tema',
  'purpose': 'Gece çalışırken gözü yormamak',
  'users': 'Tüm kullanıcılar',
  'criteria': 'Sistem ayarını izler',
  'priority': 'orta'
}
```

#### 🆕 Template'ler

Dahili şablonlar dokuz takma ada yanıt verir: `bug`, `bug2`, `debt`, `feature`, `performance`, `refactor`,
`research`, `security` ve `spike`. Her biri Türkçe ve İngilizce vardır; `template_listele` onları sunucunun dilinde
listeler.

#### 🎯 Neden Template Zorunlu

- **Tutarlılık**: Her görev belirli standartlara uygun
- **Kalite**: Zorunlu alanlar eksik bilgi girişini engeller
- **Otomasyon**: Template tipine göre otomatik workflow
- **Raporlama**: Görev tipine göre detaylı metrikler

## 📄 Lisans

Bu proje [MIT Lisansı](LICENSE) altında lisanslanmıştır.

---

<div align="center">

Made with ❤️ by [msenol](https://github.com/msenol/gorev/graphs/contributors)

📚 *Documentation enhanced by Claude (Anthropic) - Your AI pair programming assistant*

**[⬆ Başa Dön](#-gorev)**

</div>
