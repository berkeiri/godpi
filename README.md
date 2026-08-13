<div align="center">

```
  ██████╗  ██████╗ ██████╗ ██████╗ ██╗
 ██╔════╝ ██╔═══██╗██╔══██╗██╔══██╗██║
 ██║  ███╗██║   ██║██║  ██║██████╔╝██║
 ██║   ██║██║   ██║██║  ██║██╔═══╝ ██║
 ╚██████╔╝╚██████╔╝██████╔╝██║     ██║
  ╚═════╝  ╚═════╝ ╚═════╝ ╚═╝     ╚═╝
```

# GoDPI

**Ultra-fast, driverless, cross-platform GoodbyeDPI alternative for macOS, Windows & Linux.**  
*Sürücüsüz, sıfır hız/ping kaybı ile çalışan yeni nesil DPI ve sansür atlatma aracı.*

[![Go Version](https://img.shields.io/badge/Go-1.21%2B-00ADD8?style=flat&logo=go)](https://golang.org)
[![Platform](https://img.shields.io/badge/Platform-macOS%20%7C%20Windows%20%7C%20Linux-brightgreen)](#)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![No Driver Needed](https://img.shields.io/badge/Driver-Not%20Required-orange)](#)

[English](#-english) • [Türkçe](#-türkçe) • [☕ Destek Ol](#-destek-ol--buy-me-a-coffee)

</div>

---

## 🇹🇷 Türkçe

### 🎯 GoDPI Nedir?
**GoDPI**, internet servis sağlayıcılarının (ISS) uyguladığı **DPI (Derin Paket İnceleme)** ve **DNS engellerini** aşmak için geliştirilmiş açık kaynaklı, bağımsız bir araçtır.

VPN **değildir**; trafiğinizi yurt dışına taşımaz. Bu sayede **hızınızı düşürmez ve pinginizi artırmaz**. Paketleri yerelde (bilgisayarınızdan çıkarken) DPI filtrelerinin analiz edemeyeceği mikro-parçalara ayırarak doğrudan hedef sunucuya iletir.

---

### 🖱️ Hızlı Başlangıç (Çift Tıkla Çalıştır)

Terminal komutlarıyla uğraşmak istemiyorsanız:

#### 🍏 macOS (Apple Silicon & Intel)
1. Klasördeki **`GoDPI.command`** dosyasına veya `dist/GoDPI.app` uygulamasına **çift tıklayın**.
2. Sistem proxy'si otomatik açılır ve sansürsüz internet aktif olur.
3. Kapatmak için açılan pencereyi kapatmanız veya `Ctrl + C` yapmanız yeterlidir.

#### 🪟 Windows (64-bit)
1. Klasördeki **`GoDPI.bat`** veya `dist/godpi-windows-amd64.exe` dosyasına **çift tıklayın**.
2. Windows Internet ayarları otomatik olarak devreye girer.

---

### ✨ Öne Çıkan Özellikler

- ⚡ **Sıfır Hız/Ping Kaybı:** Doğrudan bağlantı kurar, VPN sunucusu darboğazı yaşatmaz.
- 🛡️ **Sürücüsüz Çalışma:** Windows'ta `WinDivert` gibi çekirdek sürücüleri gerektirmez, macOS'ta doğrudan çalışır.
- 🧩 **Akıllı TLS/SNI Parçalama:** TLS `ClientHello` paketlerini mikro-segmentlere bölerek DPI duvarını yanıltır.
- 🔒 **DNS over HTTPS (DoH):** Cloudflare (`1.1.1.1`) ve Google (`8.8.8.8`) üzerinden şifreli DNS sorgusu yaparak DNS zehirlemelerini önler.
- 🔄 **Otomatik Sistem Proxy:** Başlatıldığında sistem proxy'sini açar, kapandığında temizleyerek eski haline getirir.
- 🪶 **Ultra Hafif:** Yalnızca ~10-15 MB RAM tüketir, pil ömrünü etkilemez.

---

### ⚙️ Komut Satırı Seçenekleri (CLI)

```bash
# macOS
./dist/godpi-darwin-arm64 [seçenekler]

# Windows
godpi-windows-amd64.exe [seçenekler]
```

| Parametre | Varsayılan | Açıklama |
| :--- | :--- | :--- |
| `-port` | `8080` | Proxy dinleme portu |
| `-host` | `127.0.0.1` | Proxy dinleme IP adresi |
| `-dns` | `https://1.1.1.1/dns-query` | DoH sağlayıcısı URL |
| `-no-doh` | `false` | DoH yerine sistem DNS'ini kullanır |
| `-auto-proxy` | `true` | Sistem proxy'sini otomatik yapılandırır |
| `-mode` | `chunked` | Atlatma modu (`chunked`, `sni`, `header`) |
| `-delay` | `2` | Parçalar arası bekleme süresi (ms) |
| `-chunk-size` | `20` | Parça büyüklüğü (byte) |
| `-fake` | `false` | Sahte paket enjeksiyonunu aktif eder |

---

### ❓ Sıkça Sorulan Sorular (SSS)

**1. GoDPI açıkken internet hızım yavaşlar mı?**  
Hayır. GoDPI bir VPN olmadığı için trafiğinizi uzak bir sunucuya göndermez, doğrudan web sitelerine bağlanırsınız.

**2. Programı kapattığımda internetim kesilir mi?**  
Hayır. Program kapatıldığında (`Ctrl+C` veya pencere kapatıldığında) macOS ve Windows üzerindeki proxy ayarlarını otomatik olarak eski haline döndürür.

---

### ☕ Destek Ol / Buy Me a Coffee

GoDPI projesini faydalı bulduysanız ve geliştirilmesine destek olmak isterseniz bir kahve ısmarlayabilirsiniz:

| Ağ | Kripto Para | Cüzdan Adresi |
| :--- | :--- | :--- |
| **TRC20 (TRON)** | **USDT / TRX** | `TF8JLjEBNSYppsGpRBs9tW2nUqb1jjmJPS` |

```text
TRC20: TF8JLjEBNSYppsGpRBs9tW2nUqb1jjmJPS
```

---

<br/>

---

## 🇬🇧 English

### 🎯 What is GoDPI?
**GoDPI** is an open-source, lightweight, cross-platform DPI (Deep Packet Inspection) evasion tool and GoodbyeDPI alternative for macOS, Windows, and Linux.

It is **NOT a VPN**. It doesn't route your traffic through intermediate remote servers. Instead, it runs locally on your machine, intercepting outgoing TLS/HTTPS requests and slicing `ClientHello` packets into micro-fragments that DPI middleboxes cannot inspect or block.

---

### 🖱️ Quick Start (1-Click Launch)

#### 🍏 macOS
Double-click **`GoDPI.command`** or open `dist/GoDPI.app`.

#### 🪟 Windows
Double-click **`GoDPI.bat`** or run `dist/godpi-windows-amd64.exe`.

---

### ✨ Features
- 🚀 **Zero Latency / Native Speed:** Direct peer-to-peer connection to servers.
- 🔌 **No Kernel Drivers Required:** Works completely in userland without drivers (`WinDivert` etc.).
- 🛡️ **TLS SNI Fragmentation:** Slices `ClientHello` packets to defeat stateful ISP censorship filters.
- 🌐 **Built-in DNS over HTTPS (DoH):** Queries Cloudflare / Google DoH to bypass DNS hijacking.
- 🎛️ **Auto System Proxy:** Enables system proxy on startup, cleanly restores on exit (`SIGINT`/`SIGTERM`).
- 🪶 **Minimal Footprint:** ~10-15 MB RAM usage, single standalone static binary.

---

### 🛠️ Building from Source

```bash
# Clone the repository
git clone https://github.com/berkeiri/godpi.git
cd godpi

# Build for current OS
go build -o godpi .

# Build for all platforms (macOS ARM/Intel, Windows, Linux)
./build.sh
```

---

### ☕ Support / Donate

If GoDPI helped you bypass censorship and you'd like to support ongoing development:

- **USDT / TRX (TRC20):**
```text
TF8JLjEBNSYppsGpRBs9tW2nUqb1jjmJPS
```

---

## 📜 Disclaimer / Yasal Uyarı
This tool is intended for educational, privacy, and research purposes to analyze network protocols and test DPI resilience. Users are responsible for complying with their local laws and regulations.

---

## 📄 License
Released under the [MIT License](LICENSE).
