# mihomoTui - Modern Terminal UI for Mihomo

<p align="center">
  <img src="static/image.png" alt="mihomoTui Dashboard" width="900">
</p>

<p align="center">
  <strong>Provide a desktop-client-grade experience directly in the terminal — a modern, responsive TUI for managing the <a href="https://github.com/MetaCubeX/mihomo">Mihomo</a> (Clash.Meta) proxy core, built with Go 1.24 and tview.</strong>
</p>

<p align="center">
  <a href="https://go.dev"><img src="https://img.shields.io/badge/Go-1.24-00ADD8?style=flat-square&logo=go" alt="Go Version"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-green.svg?style=flat-square" alt="License"></a>
  <a href="https://github.com/MetaCubeX/mihomo"><img src="https://img.shields.io/badge/Mihomo-Meta-blue?style=flat-square" alt="Mihomo Meta"></a>
  <a href="#screenshots"><img src="https://img.shields.io/badge/UI-tview%20%2B%20tcell-orange?style=flat-square" alt="TUI"></a>
  <a href="README_ZH.md"><img src="https://img.shields.io/badge/Language-简体中文-lightgrey?style=flat-square" alt="Simplified Chinese README"></a>
</p>

---

## 🌟 Key Features

- 🖥️ **Modern Desktop-Grade TUI** — Built on [tview](https://github.com/rivo/tview) with responsive flex layouts, **Dark / Light dual themes** with instant runtime switching (`F8` / Command Palette / `-t dark|light`), smooth focus management, and full mouse support.
- 🌐 **Proxy & Node Management** — Real-time display of proxy providers, groups, and nodes with batch HTTP latency testing (`Space`), single-node re-test (`R`), latency/name sorting (`S`), hide-timeout filtering (`U`), semantic latency coloring, Vim `h/l` navigation, configurable test URL/timeout, and live search filtering (`/`).
- ⚡ **Core Mode & Quick Ops Control** — One-key toggling of `Rule`, `Global`, and `Direct` modes, `Allow LAN` and `TUN` controls, plus one-click maintenance operations (`Flush FakeIP`, `Flush DNS`, `Close All Connections`, `Restart Core`).
- 📊 **Real-time Dashboard & Sparklines** — Live Unicode traffic sparklines (`↑`/`↓`), peak & session totals, memory usage (Inuse / OS Limit), TCP/UDP breakdown, Top 3 hosts & proxy chains, and auto-reconnecting core health indicator (10s interval).
- 🔗 **Active Connections Inspector** — View active TCP/UDP connections with full metadata, keyword search (`/`), download/upload/host sorting (`S`), aggregate traffic summary, single-connection termination (`D`/`Del`), and batch close-all via `DELETE /connections` (`X`).
- 📝 **Live Streamed Logs** — Stream Mihomo logs via SSE with level filtering (`debug`, `info`, `warning`, `error`), non-destructive search highlighting, pause/resume (`Space`), plain-text export (`E`), Vim `g/G` scrolling, and clear (`C`).
- 🗂️ **Profile Management (Profiles)** — Multi-profile discovery across common system paths, hot-switching active profiles on the fly with automatic core reloading, and an in-TUI text editor for direct YAML edits with unsaved-change protection.
- 📥 **Universal Subscription Management** — Import proxy subscriptions from remote URLs or local files with built-in format auto-detection for **Clash/Mihomo YAML**, **Surge**, **Base64**, **V2Ray (vmess)**, **Shadowsocks (ss)**, **Trojan**, **Hysteria2 (hy2)**, and plain-text proxy lists, complete with UserInfo bandwidth/expiration extraction.
- 🛠️ **Unified Configuration Editor (Editor)** — Seamlessly switch across three core submodules via `Tab` / `Shift+Tab`:
  - **Proxy Groups**: Visual CRUD management for `select`, `url-test`, `fallback`, and `load-balance` groups with regex node filtering and custom health check URLs/intervals.
  - **Routing Rules**: View, add (DOMAIN, DOMAIN-SUFFIX, IP-CIDR, GEOIP, GEOSITE, RULE-SET, MATCH, etc.), edit, delete, reorder (`Alt+↑`/`Alt+↓`/`M` move-to), and batch paste-import rules.
  - **Rule Providers**: Manage behavioral rule-sets (`domain`, `ipcidr`, `classical`) from HTTP or local paths with automatic update intervals and batch import presets.
- ⚙️ **Unified System & API Settings** — Configure external-controller API endpoints and secrets, switch between **Dark / Light** themes and **zh / en** languages dynamically without restarting, and manage CLI overrides (`-u/--url`, `-s/--secret`, `-t/--theme`).
- 🚀 **Action Command Palette** — Press `:`, `：`, or `Ctrl+P` anywhere to jump across pages, switch proxy modes, flush FakeIP/DNS caches, restart core, run inline **DNS Lookup**, switch saved controller endpoints, or toggle theme/language.
- ❓ **Interactive Help Center** — Press `?`, `？`, or `F12` anywhere to display a full-screen hotkey cheatsheet overlay.
- 🛡️ **Atomic Persistence & FIFO UI Dispatcher** — Atomic file writes preserving Unix UID/GID permissions, anti-SSRF protections, and a batched FIFO UI update dispatcher preventing race conditions and goroutine storms.

---

## 📸 Screenshots

<table align="center">
  <tr>
    <td align="center" width="50%">
      <strong>1. Dashboard (F1)</strong><br>
      <img src="picture/01-dashboard.png" alt="Dashboard" width="100%">
    </td>
    <td align="center" width="50%">
      <strong>2. Proxies & Latency Test (F2)</strong><br>
      <img src="picture/02-proxies.png" alt="Proxies" width="100%">
    </td>
  </tr>
  <tr>
    <td align="center" width="50%">
      <strong>3. Connections Inspector (F3)</strong><br>
      <img src="picture/03-connections.png" alt="Connections" width="100%">
    </td>
    <td align="center" width="50%">
      <strong>4. Real-time Logs (F4)</strong><br>
      <img src="picture/04-logs.png" alt="Logs" width="100%">
    </td>
  </tr>
  <tr>
    <td align="center" width="50%">
      <strong>5. Profile Management (F5)</strong><br>
      <img src="picture/05-profiles.png" alt="Profiles" width="100%">
    </td>
    <td align="center" width="50%">
      <strong>6. Subscription Import (F6)</strong><br>
      <img src="picture/06-subscriptions.png" alt="Subscriptions" width="100%">
    </td>
  </tr>
  <tr>
    <td align="center" width="50%">
      <strong>7. Proxy Groups Editor (F7)</strong><br>
      <img src="picture/07-editor-groups.png" alt="Proxy Groups" width="100%">
    </td>
    <td align="center" width="50%">
      <strong>8. Routing Rules Editor (F7)</strong><br>
      <img src="picture/08-editor-rules.png" alt="Rules" width="100%">
    </td>
  </tr>
  <tr>
    <td align="center" width="50%">
      <strong>9. Rule Providers Editor (F7)</strong><br>
      <img src="picture/09-editor-providers.png" alt="Rule Providers" width="100%">
    </td>
    <td align="center" width="50%">
      <strong>10. Settings & Language (F8)</strong><br>
      <img src="picture/10-settings.png" alt="Settings" width="100%">
    </td>
  </tr>
  <tr>
    <td align="center" width="50%">
      <strong>11. Command Palette (: / Ctrl+P)</strong><br>
      <img src="picture/11-palette.png" alt="Command Palette" width="100%">
    </td>
    <td align="center" width="50%">
      <strong>12. Help & Keybindings (? / F12)</strong><br>
      <img src="picture/12-help.png" alt="Help" width="100%">
    </td>
  </tr>
  <tr>
    <td align="center" colspan="2">
      <strong>13. Light Theme (<code>-t light</code> / Runtime Switch)</strong><br>
      <img src="picture/13-light-theme.png" alt="Light Theme Dashboard" width="70%">
    </td>
  </tr>
</table>

---

## ⌨️ Keyboard Shortcuts

### Global Navigation Shortcuts

| Shortcut | Destination | Description |
|:---|:---|:---|
| `F1` / `Alt+1` / `Ctrl+1` | **Dashboard** | View traffic, memory usage, proxy mode, and core status |
| `F2` / `Alt+2` / `Ctrl+2` | **Proxies** | Select proxy nodes and perform batch latency testing |
| `F3` / `Alt+3` / `Ctrl+3` | **Connections** | Monitor active connections and terminate individual/all connections |
| `F4` / `Alt+4` / `Ctrl+4` | **Logs** | Real-time log stream display with level filters |
| `F5` / `Alt+5` / `Ctrl+5` | **Profiles** | Switch active config profiles or edit YAML in-place |
| `F6` / `Alt+6` / `Ctrl+6` | **Subscriptions** | Import subscriptions from remote URLs or local files |
| `F7` / `Alt+7` / `Ctrl+7` | **Config Editor** | Unified editor for Proxy Groups, Rules, and Rule Providers |
| `F8` / `Alt+8` / `Ctrl+8` | **Settings** | Configure API endpoints and switch UI language (zh/en) |
| `:` / `：` / `Ctrl+P` | **Command Palette** | Open quick fuzzy-search modal for pages, core ops, DNS lookup, endpoints, and theme/language |
| `?` / `？` / `F12` | **Help Center** | Open/close interactive shortcut cheatsheet |
| `Esc` | **Focus Navigation** | Return focus from inputs to the navigation sidebar |
| `Tab` / `Shift+Tab` | **Cycle Focus / Subtabs** | Cycle between UI widgets, or switch subtabs in Editor |
| `Ctrl+C` / `Ctrl+Q` | **Quit** | Gracefully exit application |

### Page-Specific Shortcuts

<details>
<summary><strong>🔹 Rules Page Shortcuts</strong></summary>

- `A`: Open dialog to add a new rule
- `D`: Delete currently selected rule (with confirmation modal)
- `M`: Move selected rule to a specific position/line number
- `P`: Paste and bulk-import multiline rule text
- `Alt+↑` / `Alt+↓`: Shift selected rule up / down by one line
- `/`: Focus search filter box
- `R`: Reload rules from the core
</details>

<details>
<summary><strong>🔹 Proxies Page Shortcuts</strong></summary>

- `Space`: Run batch HTTP latency test on the active proxy group
- `R`: Test latency for the selected node
- `S`: Cycle node sort order (`Default` → `Delay ↑` → `Name ↑`)
- `U`: Toggle hiding timed-out nodes
- `h` / `l` (or `←` / `→`): Switch focus between proxy groups and node list
- `/`: Focus proxy node search filter (`Esc` clears and returns to node list)
- `Enter`: Switch active node in the selected group
</details>

<details>
<summary><strong>🔹 Connections Page Shortcuts</strong></summary>

- `D` / `Del`: Close the selected connection
- `X` / `Ctrl+X`: Close all active connections (`DELETE /connections`, with confirmation)
- `S`: Cycle sort order (`Default` → `Download ↓` → `Upload ↓` → `Host ↑`)
- `/`: Search connection by host, destination IP, rule, chain, or process
- `C`: Clear active search filter
- `T`: Toggle live connection auto-refresh
- `F5` / `Ctrl+R`: Refresh connections immediately
</details>

<details>
<summary><strong>🔹 Logs Page Shortcuts</strong></summary>

- `/`: Focus log search filter (with non-destructive match highlighting)
- `Space`: Pause / resume live log streaming
- `E`: Export buffered logs to `~/.config/mihomoTui/logs-export-*.log`
- `g` / `G`: Jump to top / bottom of log view
- `C`: Clear log buffer
</details>

---

## 🚀 Quick Start

> 📖 For comprehensive installation instructions and troubleshooting, see [**QUICKSTART.md**](QUICKSTART.md).

### Prerequisites

1. **Go 1.24.1+** (for building from source)
2. **Terminal with UTF-8, 256-color, and mouse support** (e.g. iTerm2, WezTerm, Alacritty, Windows Terminal)
3. A running **[Mihomo](https://github.com/MetaCubeX/mihomo)** instance with `external-controller` enabled

### Method 1: Install via Go (Recommended)

```bash
go install github.com/shuideyimei/mihomoTui@latest
mihomoTui
```

### Method 2: Download Pre-built Binaries

Download the latest release archive for your platform from [GitHub Releases](https://github.com/shuideyimei/mihomoTui/releases):

```bash
# Example for macOS (Apple Silicon)
tar -zxvf mihomoTui_v0.2.0_darwin_arm64.tar.gz
./mihomoTui

# Optional CLI overrides (do not overwrite config.json)
./mihomoTui -u http://127.0.0.1:9090 -s your-secret -t light
./mihomoTui -u unix:///tmp/mihomo.sock -t dark
```

### Method 3: Build from Source

```bash
# 1. Clone the repository
git clone https://github.com/shuideyimei/mihomoTui.git
cd mihomoTui

# 2. Download dependencies and run
go mod tidy
go run main.go
```

---

## 🛠️ Architecture Overview

The application follows a clean **3-Tier Layered Architecture** with an **Event-Driven Bus**:

```
                      ┌────────────────────────────────────────┐
                      │               main / app               │
                      └───────────────────┬────────────────────┘
                                          │
        ┌─────────────────────────────────┼────────────────────────────────┐
        ▼                                 ▼                                ▼
┌────────────────┐               ┌────────────────┐               ┌────────────────┐
│  Presentation  │ ──(Calls)────►│ Service Layer  │ ──(Invokes)──►│ Repository/Drv │
│  (tview Pages) │               │ (Rule/Group/..)│               │ (YAML / API)   │
└───────┬────────┘               └────────────────┘               └────────┬───────┘
        │ (Subscribe / Publish)                                            │ (Atomic Write)
        ▼                                                                  ▼
┌────────────────┐                                                ┌────────────────┐
│    EventBus    │ ◄───────────────────────────────────────────── │ Local Storage  │
│ (TopicProxy..) │                                                │ (config.yaml)  │
└────────────────┘                                                └────────────────┘
```

### Project Structure

```
mihomoTui/
├── main.go                          # Program entry point and log shutdown management
├── go.mod / go.sum                  # Go module definition
├── LICENSE                          # MIT License
├── static/
│   └── image.png                    # Hero overview image
├── picture/                         # High-resolution page preview screenshots
│
├── internal/
│   ├── app.go                       # Bootstrap orchestration, DI wiring, and lifecycle coordination
│   ├── hotkey.go                    # Global keyboard event dispatcher
│   ├── palette.go                   # Command Palette implementation
│   │
│   ├── api/                         # Mihomo REST API and SSE stream client
│   ├── config/                      # App config management and low-level YAML AST manipulation
│   ├── events/                      # Thread-safe decoupled EventBus
│   ├── i18n/                        # Internationalization packages (zh / en dictionaries and lookup)
│   ├── models/                      # Core domain entities (RuleDisplay, GroupEntry...)
│   ├── parser/                      # Multi-protocol subscription parsers (Clash, Surge, V2Ray...)
│   ├── repository/                  # Persistence interface abstractions and LocalYAMLDriver
│   ├── service/                     # Business services (Rule, ProxyGroup, Provider, Profile)
│   ├── subscription/                # Remote/local subscription fetcher with SSRF defense
│   ├── types/                       # Normalized configuration document types (ConfigDocument)
│   │
│   └── ui/                          # TUI core components and pages
│       ├── ui.go                    # UI thread dispatcher and modal controller
│       ├── theme.go                 # Theme color palette and styles
│       ├── navigation.go            # Navigation metadata and page routing definitions
│       ├── components/              # Reusable UI widgets (Header, StatusBar, NavBar...)
│       └── pages/                   # Feature page implementations (Dashboard, Proxies, Editor...)
```

---

## 🤝 Contributing

Contributions, issues, and feature requests are welcome!

1. Fork the Project
2. Create your Feature Branch: `git checkout -b feature/AmazingFeature`
3. Commit your Changes: `git commit -m 'feat: add some amazing feature'`
4. Run full test suite: `go test -race -count=1 ./...`
5. Push to the Branch: `git push origin feature/AmazingFeature`
6. Open a Pull Request

---

## 📄 License

Distributed under the [MIT License](LICENSE).

## 💖 Acknowledgments

- [Mihomo (MetaCubeX)](https://github.com/MetaCubeX/mihomo) — High-performance core proxy engine
- [tview](https://github.com/rivo/tview) — Rich interactive terminal UI library
- [tcell](https://github.com/gdamore/tcell/v2) — Terminal engine and screen simulation driver
