<div align="center">

```
  ██████╗  ██████╗ ██████╗ ██████╗ ██╗
 ██╔════╝ ██╔═══██╗██╔══██╗██╔══██╗██║
 ██║  ███╗██║   ██║██║  ██║██████╔╝██║
 ██║   ██║██║   ██║██║  ██║██╔═══╝ ██║
 ╚██████╔╝╚██████╔╝██████╔╝██║     ██║
  ╚═════╝  ╚═════╝ ╚═════╝ ╚═╝     ╚═╝
```

# GoDPI Desktop

**Ultra-fast, driverless, native GUI DPI & Censorship Evasion Tool for macOS & Windows.**  
*Sürücüsüz, sıfır hız/ping kaybı ile çalışan, modern grafik arayüzlü (GUI) DPI ve sansür atlatma masaüstü uygulaması.*

[![Go Version](https://img.shields.io/badge/Go-1.21%2B-00ADD8?style=flat&logo=go)](https://golang.org)
[![Platform](https://img.shields.io/badge/Platform-macOS%20%7C%20Windows%20%7C%20Linux-brightgreen)](#)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![GUI Ready](https://img.shields.io/badge/GUI-Native%20Desktop-purple)](#)
[![No Driver Needed](https://img.shields.io/badge/Driver-Not%20Required-orange)](#)

[English](#-english) • [Türkçe](#-türkçe) • [☕ Destek Ol](#-destek-ol--buy-me-a-coffee)

</div>

---

## 🇹🇷 Türkçe

### 🎯 GoDPI Nedir?
**GoDPI**, internet servis sağlayıcılarının (ISS) uyguladığı **DPI (Derin Paket İnceleme)** ve **DNS engellerini** aşmak için geliştirilmiş modern, grafik arayüzlü ve sürücüsüz bir masaüstü uygulamasıdır.

Terminal/SSH pencereleriyle uğraşmadan, tek tıkla doğrudan açılır ve sistem proxy'sini otomatik yönetir.

VPN **değildir**; trafiğinizi yurt dışına taşımaz. Bu sayede **hızınızı düşürmez ve pinginizi artırmaz**. Paketleri yerelde (bilgisayarınızdan çıkarken) DPI filtrelerinin analiz edemeyeceği mikro-parçalara ayırarak doğrudan hedef sunucuya iletir.

---

### 🖥️ Masaüstü Uygulaması Olarak Kullanım

#### 🍏 macOS (Apple Silicon M1/M2/M3/M4 ve Intel)
1. `dist/` klasöründeki **`GoDPI.app`** uygulamasına veya **`GoDPI-macOS-Universal.zip`** arşivini çıkartıp çift tıklayın.
2. Terminal açılmaz, doğrudan modern kontrol paneli açılır.
3. Büyük **Güç Butonuna** basarak DPI korumasını aktif edin.
4. Kapatmak için uygulamadan çıkmanız yeterlidir; sistem proxy'si temizlenir.

#### 🪟 Windows (64-bit)
1. `dist/` klasöründeki **`GoDPI.exe`** dosyasına çift tıklayın.
2. Siyah CMD/Terminal penceresi açılmaz; doğrudan modern grafik arayüz başlar.
3. Tek tıkla korumayı başlatıp durdurabilirsiniz.

---

### ✨ Öne Çıkan Özellikler

- 🖥️ **Modern Masaüstü Arayüzü (GUI):** Siyah terminal/komut satırı olmadan tek tıkla çalışan modern kontrol paneli.
- ⚡ **Sıfır Hız/Ping Kaybı:** Doğrudan bağlantı kurar, VPN sunucusu darboğazı yaşatmaz.
- 🛡️ **Sürücüsüz Çalışma:** Windows'ta `WinDivert` gibi çekirdek sürücüleri gerektirmez, macOS'ta doğrudan çalışır.
- 🧩 **Akıllı TLS/SNI Parçalama:** TLS `ClientHello` paketlerini mikro-segmentlere bölerek DPI duvarını yanıltır.
- 🔒 **DNS over HTTPS (DoH):** Cloudflare (`1.1.1.1`), Google (`8.8.8.8`) ve AdGuard üzerinden şifreli DNS sorgusu yaparak DNS zehirlemelerini önler.
- 🔄 **Otomatik Sistem Proxy:** Başlatıldığında sistem proxy'sini açar, kapandığında temizleyerek eski haline getirir.
- 📊 **Canlı İstatistik ve Loglar:** Bypassed edilen paket sayısını, anlık aktif bağlantıları ve logları görsel olarak takip edin.

---

### ⚙️ Komut Satırı / Sunucu Modu (CLI)

Geliştiriciler veya sunucular için headless CLI modu:

```bash
# macOS
./dist/godpi-cli-darwin-arm64 -cli

# Windows
godpi-cli-windows-amd64.exe -cli

# Linux
./dist/godpi-cli-linux-amd64 -cli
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
**GoDPI** is a native cross-platform GUI desktop application and driverless DPI (Deep Packet Inspection) evasion tool for macOS and Windows.

It is **NOT a VPN**. It runs locally on your machine, slicing `ClientHello` packets into micro-fragments that DPI middleboxes cannot inspect or block, with **zero speed or latency loss**.

---

### 🖱️ Quick Start

#### 🍏 macOS (Apple Silicon & Intel)
Double-click `dist/GoDPI.app` or unzip `dist/GoDPI-macOS-Universal.zip`.

#### 🪟 Windows
Double-click `dist/GoDPI.exe`. No command prompt window is launched.

---

### 🛠️ Building from Source

```bash
# Build frontend and desktop GUI apps for macOS and Windows
./build.sh
```

---

## 📄 License
Released under the [MIT License](LICENSE).
