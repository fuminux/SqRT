<div align="center">

# √ SqRT

**Cascading Multi-Hop VPNⁿ Client for Windows & Linux**  
Powered by **Xray-core**, **TUN (Wintun / Kernel TUN)**, **Go + Wails v2**, and **Material Design 3**

[![Platform](https://img.shields.io/badge/Platform-Windows%20%7C%20Linux%20x64-00658B?style=flat-square)](https://github.com/fuminux/SqRT)
[![Core](https://img.shields.io/badge/Core-Xray%20v26.11.9-006C49?style=flat-square)](https://github.com/XTLS/Xray-core)
[![Stack](https://img.shields.io/badge/Stack-Go%20%2B%20WebView2-76D1FF?style=flat-square)](https://wails.io/)
[![License](https://img.shields.io/badge/License-MIT-informational?style=flat-square)](LICENSE)

[English](#english) · [Русский](#русский) · [Screenshots](#screenshots)

<br /><br />

<img src="docs/screenshots/chain.jpg" alt="SqRT — Multi-Hop Chain (Ocean Dark)" width="880" />

<sub><b>Multi-Hop Cascade (VPNⁿ)</b> — Xray-core <code>dialerProxy</code> chain builder with Wintun TUN status, per-hop latency, and SVG country flags.</sub>

</div>

---

## English

**SqRT** is a Windows desktop proxy/VPN configurator built around **unlimited multi-hop chaining ($VPN^n$)**. Traffic enters a native Windows **Wintun** TUN adapter (or System Proxy) and travels sequentially through any number of proxy nodes via Xray `dialerProxy` — letting you combine entry whitelist relays, intermediate hops, and clean exit servers in one click.

### Key Features

- **Unlimited Multi-Hop Cascades ($VPN^n$)**
  - Chain `Hop 1 → Hop 2 → Hop 3 → … → Hop N` across `VLESS` (REALITY / Vision / XHTTP / gRPC / WS), `VMess`, `Trojan`, `Shadowsocks`, `SOCKS5`, and `HTTP`.
  - Add, reorder, remove, and run **real end-to-end chain tests** (verifies full handshake latency + real Exit IP).
- **System TUN Adapter & System Proxy**
  - Native Xray-core Layer-3 `tun` inbound (`wintun.dll`) with WFP DNS leak protection (`dns-out` + `port 53` hijack) and automatic routing table cleanup.
  - Non-admin fallback via Windows WinINet System Proxy, plus 1-click UAC elevation when switching to TUN.
- **Subscriptions, HWID & Flags**
  - Multiple subscriptions + manual URI/Base64/Xray-JSON/sing-box-JSON/Clash-YAML import.
  - Built-in **HWID** (`x-hwid`, `x-device-os`, `x-ver-os`, `x-device-model`) and customizable `User-Agent` (`Happ`, `v2RayTun`, `FlClashX`, `v2rayN`) with automatic fallback for Remnawave/Happ panels.
  - Offline vector country SVG flags (`flag-icons`) parsed from emojis or country/city names.
- **Presets & Smart Split-Tunneling**
  - Save full chains + tunnel mode + routing rules as 1-click presets.
  - Built-in LAN bypass (`geoip:private`), RU bypass (`geosite:category-ru`, `geoip:ru`, `.ru/.рф/.su`), ad blocking, force-proxy priority domains, and custom DNS.
- **Material Design 3 + Themes + Tray + Auto-Updater**
  - Frameless custom titlebar, **Google Sans** typography, **RU / EN** localization, and radial View Transitions.
  - **6 color palettes** (**Ocean**, **Amber** with falling autumn leaves, **Radiation** with rotating biohazard signs, **Winter** with scroll-synced snowdrifts, **Sakura** with falling petals, **Bloody** with streaks & drops) — each supporting a unified **Dark / Light** switch.
  - Native Windows system tray (`×` minimizes to tray, left-click restores, right-click menu).
  - Dedicated **SqRT-Setup** WebView2 installer + GitHub Releases auto-updater.

### Architecture

```mermaid
flowchart LR
  PC["Windows Apps"] --> TUN["Wintun TUN / System Proxy"]
  TUN -->|"port 53"| DNS["Xray dns-out"]
  TUN -->|"LAN / RU / Bypass"| Direct["Direct (Physical NIC)"]
  TUN -->|"Proxy Traffic"| Exit["Hop N (Exit)"]
  Exit -->|"dialerProxy"| Mid["Hop ... (Relay)"]
  Mid -->|"dialerProxy"| Entry["Hop 1 (Entry)"]
  Entry --> Internet["Internet"]
```

---

## Русский

**SqRT** — десктопный клиент-конфигуратор для Windows, построенный вокруг идеи **многозвенных цепочек («VPN в степени», $VPN^n$)**. Трафик с виртуального сетевого адаптера **Wintun** (или системного прокси) проходит последовательно через любое количество серверов (`Узел 1 → Узел 2 → … → Узел N`) через нативный `dialerProxy` в **Xray-core**.

### Основные возможности

- **Цепочки любой длины ($VPN^n$)** — каскадирование `VLESS` (REALITY, Vision, gRPC, WS, XHTTP), `VMess`, `Trojan`, `Shadowsocks`, `SOCKS5`, `HTTP`, перестановка узлов и **сквозная проверка всей цепочки** с измерением реальной задержки и выходного IP.
- **Подключение к системе как адаптер (Wintun TUN)** — L3-туннель с защитой от утечек DNS (`dns-out` + WFP) и безопасной очисткой маршрутов, либо **Системный прокси** без прав администратора.
- **Несколько подписок и HWID** — Base64, URI-списки, Xray JSON, sing-box JSON, Clash YAML, встроенная передача `x-hwid` / `User-Agent` для панелей Remnawave и Happ, векторные SVG-флаги стран и TCP-пинг.
- **Пресеты и обход проксирования** — сохранение готовых профилей в 1 клик, встроенный обход LAN и RU (`.ru/.рф/.su`, `geosite:category-ru`, `geoip:ru`), блокировка рекламы, приоритетные списки.
- **Material Design 3 и темы** — кастомная безрамочная рамка окна, шрифт **Google Sans**, **RU / EN** локализация, 6 тем (**Океан**, **Янтарь** с осенними листьями, **Радиация**, **Зима** с сугробами, **Сакура** с лепестками, **Bloody**), единый свитч Светлая/Тёмная тема и плавные анимации.
- **Трей, установщик и автообновление** — сворачивание в трей по `×`, установка через красивый WebView2-установщик **SqRT-Setup** и проверка/установка обновлений из GitHub Releases.

---

## Screenshots

<table>
  <tr>
    <td align="center" width="50%">
      <img src="docs/screenshots/servers.jpg" alt="SqRT — Subscriptions & Servers" />
      <br />
      <sub><b>Subscriptions &amp; Servers</b> — Multi-sub traffic/expiry, search, SVG flags, TCP ping &amp; 1-click chain toggle.</sub>
    </td>
    <td align="center" width="50%">
      <img src="docs/screenshots/settings-sakura.jpg" alt="SqRT — Themes & Settings (Sakura Light)" />
      <br />
      <sub><b>Settings &amp; Themes (Sakura Light)</b> — 6 MD3 themes with particle effects, unified Light/Dark toggle, RU/EN &amp; TUN/Proxy modes.</sub>
    </td>
  </tr>
</table>

### Installer / Установщик

<p align="center">
  <img src="docs/screenshots/setup.png" alt="SqRT Setup Installer" width="460" />
  <br />
  <sub><b>SqRT Setup</b> — Standalone MD3 WebView2 installer bundling <code>SqRT.exe</code>, <code>xray.exe</code>, <code>wintun.dll</code>, and GeoIP/Geosite databases.</sub>
</p>

---

### Linux Support / Версия для Linux

- **WebKit2GTK 4.1 + GTK3** native UI (`libwebkit2gtk-4.1-0`, `libgtk-3-0`).
- **Kernel TUN (`/dev/net/tun`)**: supports `sudo setcap cap_net_admin,cap_net_bind_service+ep ./bin/xray` (run TUN **without root**!) or GUI elevation via `pkexec`.
- **Desktop System Proxy**: automatic GNOME (`gsettings`) & KDE Plasma (`kwriteconfig5`/`kwriteconfig6`) proxy switching without root.
- **System Tray**: pure-Go D-Bus `StatusNotifierItem` + `dbusmenu` (KDE Plasma, Waybar, XFCE, GNOME AppIndicator). On trayless GNOME, closing `×` exits cleanly instead of hiding.
- **Install on Linux (`amd64`):**
  - **`.deb` (Ubuntu / Debian / Mint / Pop!_OS):** `sudo apt install ./SqRT-linux-amd64.deb` (auto-installs `libwebkit2gtk-4.1-0` and grants `cap_net_admin` for rootless TUN)
  - **`.AppImage`:** `chmod +x SqRT-linux-amd64.AppImage && ./SqRT-linux-amd64.AppImage`
  - **`.tar.gz` (Any distro):**
    ```bash
    tar -xzf SqRT-linux-amd64.tar.gz
    sudo ./install.sh  # auto-installs WebKit2GTK 4.1, menu shortcut & rootless TUN cap_net_admin
    ```

### Build from Source / Сборка из исходников

**Windows Prerequisites:** Go 1.27+, Node.js 20+, Wails v2 CLI (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`), WebView2 Runtime.  
**Linux Prerequisites:** Go 1.27+, Node.js 20+, Wails v2 CLI, `libgtk-3-dev`, `libwebkit2gtk-4.1-dev` (`wails build -clean -o sqrt -tags webkit2_41`).

```powershell
# 1. Place xray.exe, wintun.dll, geoip.dat, geosite.dat into ./bin
# 2. Run backend tests
$env:CGO_ENABLED = "0"
go test -v ./...

# 3. Build SqRT.exe
cd frontend; npm install; npm run build; cd ..
wails build -clean
Copy-Item bin\* build\bin\bin\ -Force

# 4. Build SqRT-Setup.exe installer
cd build\bin
tar -a -c -f ..\..\installer\payload.zip SqRT.exe bin\xray.exe bin\wintun.dll bin\geoip.dat bin\geosite.dat bin\LICENSE bin\LICENSE-Wintun
cd ..\..\installer\frontend; npm install; npm run build; cd ..
wails build -clean
```

---

### Contributors / Контрибьюторы

- **[fuminux](https://github.com/fuminux)** — диктатор местного разлива: сделай то, сделай это, не делай ошибок
- **Antigravity (Google DeepMind / Gemini)** — остальное
