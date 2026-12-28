# Changelog

All notable changes to the **mihomoTui** project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

---

## [v0.2.0] - 2026-12-28

### ✨ Highlights

- **Dark / Light Dual-Theme System**: Added crisp `dark` (default) and `light` themes with instant runtime switching via Settings (`F8`), Command Palette, or CLI `-t/--theme`, including recursive widget re-theming and high-contrast light-mode inline tag adaptation.
- **Upgraded Dashboard (`F1`)**: Live Unicode traffic sparklines, peak/session totals, TCP/UDP breakdown, Top 3 hosts & proxy chains, quick proxy-mode buttons, and one-click core ops (`Flush FakeIP`, `Flush DNS`, `Close All`, `Restart Core`).
- **Proxies Page (`F2`)**: Added latency sorting (`S`), hide-timeout toggle (`U`), semantic latency coloring, Vim `h/l` navigation, configurable delay test URL/timeout, and fixed search-box shortcut interception.
- **Connections Page (`F3`)**: Switched batch close to `DELETE /connections`, added download/upload/host sorting (`S`) and aggregate traffic summary, and fixed filtered-row selection and short-ID slice panics.
- **Logs Page (`F4`)**: Added non-destructive search highlighting, plain-text export (`E`), Vim `g/G` scrolling, and dynamic dropdown relabeling on language switch.
- **Supercharged Command Palette (`:` / `：` / `Ctrl+P`)**: Added arrow-key selection, mode switching, cache flushes, core restart, inline **DNS Lookup** modal, saved multi-endpoint switching, and theme/language toggles.
- **Mihomo REST API & CLI Extensions**: Added `CloseAllConnections`, `FlushFakeIPCache`, `FlushDNSCache`, `RestartCore`, `RefreshProxyProvider`, `HealthCheckProxyProvider`, `QueryDNS`, Unix socket context-aware dialing, and CLI flags `-u/--url`, `-s/--secret`, `-t/--theme`.
- **Stability & Real-Terminal Fixes**:
  - Replaced per-call goroutine spawning in `PostUi` with a batched FIFO UI dispatcher and graceful `App.Stop()` lifecycle synchronization.
  - Added live 10s `Header` health monitoring and automatic `StatusBar` stream reconnection on API endpoint changes.
  - Fixed real-terminal `Ctrl+Q` (`tcell.KeyCtrlQ`) exit handling, full-width Chinese IME punctuation (`：` / `？`), `HelpPage` shortcut numbering, and `UnifiedSettingsPage` form `Tab` navigation.
  - Added full interactive TUI, real OS PTY, and light-theme cell-level E2E regression tests.

---

## [v0.1.0] - 2026-08-21

### 🎉 Initial Release

Welcome to the first official release of **mihomoTui** — A modern, full-featured terminal UI client for Mihomo (Clash.Meta) built with Go and tview.

### ✨ Key Features

#### 1. Dashboard & System Monitoring (`F1`)
- Real-time upstream / downstream traffic rate visualization and memory usage tracking.
- One-click toggles for proxy running modes (`Rule`, `Global`, `Direct`), `Allow LAN`, and `TUN` mode.
- Core connection status and version indicator with auto-reconnection.

#### 2. Proxies & Latency Testing (`F2`)
- Multi-group and multi-provider node browsing with real-time latency badges.
- Batch HTTP ping testing (Space) and single-node delay re-test (R).
- Instant keyword filtering (`/`) and keyboard navigation.

#### 3. Real-Time Connections Monitor (`F3`)
- Live connection inspector with metadata (source/destination IP, port, matched rule, transferred payload, duration).
- Quick search, single connection termination, and close-all connections (`D` / `Del`).

#### 4. Streaming Log Viewer (`F4`)
- Real-time SSE streaming logs with level filtering (`debug`, `info`, `warning`, `error`).
- Pause / resume streaming (`Space`), log clearing (`C`), and search (`/`).

#### 5. Profile Management (`F5`)
- Local profile discovery, seamless activation, creation, and backup.
- Built-in configuration file editor with unsaved changes protection.

#### 6. Universal Subscription Manager (`F6`)
- Multi-protocol parser supporting **Clash/Mihomo YAML**, **Surge**, **Base64**, **V2Ray (vmess)**, **Shadowsocks (ss)**, **Trojan**, **Hysteria2 (hy2)**, and raw proxy lists.
- UserInfo quota & expiration date extraction and visual progress bars.

#### 7. Unified Configuration Editor (`F7`)
- **Proxy Groups**: Visual management of `select`, `url-test`, `fallback`, and `load-balance` groups.
- **Routing Rules**: View, insert, delete, reorder (`Alt+↑`/`Alt+↓`), and batch paste rule lists.
- **Rule Providers**: Manage behavioral rule sets (`domain`, `ipcidr`, `classical`) with auto-update intervals.

#### 8. Settings & Dynamic Internationalization (`F8`)
- External controller endpoint & secret management.
- Dynamic runtime language switching between **Simplified Chinese** (`zh`) and **English** (`en`) without restarting.

#### 9. Global Power Tools
- **Command Palette (`:`)**: Fast fuzzy finder to jump across all pages and actions.
- **Help Center (`?` / `F12`)**: Full-screen shortcut reference guide.
- **CLI Flags**: Support for `-v` / `--version` and `-h` / `--help`.

#### 10. Robust Architecture
- High-concurrency SSE stream safety with zero UI freeze.
- Atomic file writes with Unix permissions preservation.
- Full E2E terminal testing integration via `mcp-tui-test`.
