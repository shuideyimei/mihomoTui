# mihomoTui - 终端下的桌面级 Mihomo 客户端

<p align="center">
  <img src="static/image.png" alt="mihomoTui Dashboard" width="900">
</p>

<p align="center">
  <strong>在终端中体验桌面级客户端的强大与优雅 — 基于 Go 1.24 + tview 构建的现代化 <a href="https://github.com/MetaCubeX/mihomo">Mihomo</a> 代理管理 TUI。</strong>
</p>

<p align="center">
  <a href="https://go.dev"><img src="https://img.shields.io/badge/Go-1.24-00ADD8?style=flat-square&logo=go" alt="Go Version"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-green.svg?style=flat-square" alt="License"></a>
  <a href="https://github.com/MetaCubeX/mihomo"><img src="https://img.shields.io/badge/Mihomo-Meta-blue?style=flat-square" alt="Mihomo Meta"></a>
  <a href="#界面预览"><img src="https://img.shields.io/badge/UI-tview%20%2B%20tcell-orange?style=flat-square" alt="TUI"></a>
  <a href="README.md"><img src="https://img.shields.io/badge/Language-English-lightgrey?style=flat-square" alt="English README"></a>
</p>

---

## 🌟 核心特性

- 🖥️ **现代终端 UI 设计** — 基于 [tview](https://github.com/rivo/tview) 构建，支持响应式布局、**黑 / 白双主题**（`F8` / 命令面板 / `-t dark|light` 免重启实时切换）、平滑焦点切换与完备鼠标交互。
- 🌐 **代理节点与测速管理** — 实时展示代理提供者、代理组与节点表格，支持全组测速（`Space`）、单节点测速（`R`）、延迟/名称排序（`S`）、隐藏超时节点（`U`）、红黄绿语义延迟着色、Vim `h/l` 左右切换、可配置测速 URL/超时及实时搜索（`/`）。
- ⚡ **模式与核心运维控制** — 一键切换 `Rule`、`Global`、`Direct` 模式及 `Allow LAN` / `TUN` 开关，仪表板内置快捷运维（清理 FakeIP / DNS 缓存、断开全部连接、重启核心）。
- 📊 **系统监控与流量曲线** — 实时绘制 Unicode 上下行流量趋势图（Sparkline）、峰值/累计流量、内存占用（Inuse / OS Limit）、TCP/UDP 统计与 Top 3 域名/链路，顶部状态栏每 10 秒自动健康检测。
- 🔗 **活跃连接实时监控** — 查看 TCP/UDP 连接元数据，支持关键词搜索（`/`）、按下载/上传/域名排序（`S`）、流量汇总、关闭单连接（`D`/`Del`）及调用 `DELETE /connections` 一键全关（`X`）。
- 📝 **实时日志流式过滤** — SSE 实时捕获 Mihomo 日志，支持级别筛选（`debug`/`info`/`warning`/`error`）、不破坏颜色标签的搜索高亮、暂停/继续（`Space`）、导出纯文本日志（`E`）、`g/G` 跳顶/跳底与清空（`C`）。
- 🗂️ **多配置文件管理 (Profiles)** — 智能发现本地多份配置，支持即时无缝切换激活、新建、备份与内置编辑器在线编辑 YAML 文件（带未保存防丢保护）。
- 📥 **全能订阅导入与转换** — 支持从 Remote URL 或本地文件一键导入，兼容 **Clash/Mihomo YAML**、**Surge**、**Base64**、**V2Ray (vmess)**、**Shadowsocks (ss)**、**Trojan**、**Hysteria2 (hy2)** 及纯文本代理列表，自动解析提取 UserInfo 流量剩余与过期时间。
- 🛠️ **统一配置编辑器 (Editor)** — 在单个页面内通过 `Tab` / `Shift+Tab` 极速切换三大核心子模块：
  - **代理组 (Proxy Groups)**：可视化增删改查 `select`、`url-test`、`fallback`、`load-balance` 策略组，支持正则过滤节点与自定义健康检查。
  - **路由规则 (Rules)**：查看、新增（DOMAIN, DOMAIN-SUFFIX, IP-CIDR, GEOIP, GEOSITE, RULE-SET, MATCH 等）、删除、上下调整顺序（`Alt+↑`/`Alt+↓`/`M` 移动至指定位置）及批量粘贴导入。
  - **规则集提供者 (Rule Providers)**：管理 HTTP / 本地行为规则集（`domain`, `ipcidr`, `classical`），支持定时自动更新与预设快速导入。
- ⚙️ **统一系统与 API 设置** — 配置外部控制器地址与密钥，支持 **深色/浅色主题** 与 **中/英文 (i18n)** 免重启热切换，以及 CLI 覆盖参数（`-u/--url`、`-s/--secret`、`-t/--theme`）。
- 🚀 **增强型命令面板** — 任意页面按 `:`、全角 `：` 或 **`Ctrl+P`**（不受中文输入法与表单焦点影响）唤起命令面板，支持页面跳转、切换模式、清缓存、重启核心、**内联 DNS 查询诊断**、**多端点保存/切换**、主题与语言切换。
- ❓ **快捷键速查中心** — 任意页面按 `?`、`？` 或 `F12` 弹出全屏快捷键帮助弹窗。
- 🛡️ **原子存储与 FIFO 调度** — 原子写入保留 Unix UID/GID 权限、防 SSRF 保护，以及批量 FIFO UI 线程调度器，杜绝高频刷新乱序与 goroutine 泛滥。

---

## 📸 界面预览

<table align="center">
  <tr>
    <td align="center" width="50%">
      <strong>1. 仪表盘 (Dashboard - F1)</strong><br>
      <img src="picture/01-dashboard.png" alt="Dashboard" width="100%">
    </td>
    <td align="center" width="50%">
      <strong>2. 代理节点管理 (Proxies - F2)</strong><br>
      <img src="picture/02-proxies.png" alt="Proxies" width="100%">
    </td>
  </tr>
  <tr>
    <td align="center" width="50%">
      <strong>3. 活跃连接监控 (Connections - F3)</strong><br>
      <img src="picture/03-connections.png" alt="Connections" width="100%">
    </td>
    <td align="center" width="50%">
      <strong>4. 实时日志流 (Logs - F4)</strong><br>
      <img src="picture/04-logs.png" alt="Logs" width="100%">
    </td>
  </tr>
  <tr>
    <td align="center" width="50%">
      <strong>5. 配置文件管理 (Profiles - F5)</strong><br>
      <img src="picture/05-profiles.png" alt="Profiles" width="100%">
    </td>
    <td align="center" width="50%">
      <strong>6. 订阅导入与解析 (Subscriptions - F6)</strong><br>
      <img src="picture/06-subscriptions.png" alt="Subscriptions" width="100%">
    </td>
  </tr>
  <tr>
    <td align="center" width="50%">
      <strong>7. 代理组配置 (Proxy Groups - F7)</strong><br>
      <img src="picture/07-editor-groups.png" alt="Proxy Groups" width="100%">
    </td>
    <td align="center" width="50%">
      <strong>8. 路由规则管理 (Rules - F7)</strong><br>
      <img src="picture/08-editor-rules.png" alt="Rules" width="100%">
    </td>
  </tr>
  <tr>
    <td align="center" width="50%">
      <strong>9. 规则提供者 (Rule Providers - F7)</strong><br>
      <img src="picture/09-editor-providers.png" alt="Rule Providers" width="100%">
    </td>
    <td align="center" width="50%">
      <strong>10. 系统设置与多语言 (Settings - F8)</strong><br>
      <img src="picture/10-settings.png" alt="Settings" width="100%">
    </td>
  </tr>
  <tr>
    <td align="center" width="50%">
      <strong>11. 命令面板 (Command Palette - : / Ctrl+P)</strong><br>
      <img src="picture/11-palette.png" alt="Command Palette" width="100%">
    </td>
    <td align="center" width="50%">
      <strong>12. 快捷键帮助中心 (Help - ? / F12)</strong><br>
      <img src="picture/12-help.png" alt="Help" width="100%">
    </td>
  </tr>
  <tr>
    <td align="center" colspan="2">
      <strong>13. 浅色主题 (Light Theme - <code>-t light</code> / 实时切换)</strong><br>
      <img src="picture/13-light-theme.png" alt="Light Theme Dashboard" width="70%">
    </td>
  </tr>
</table>

---

## ⌨️ 快捷键速查

### 全局导航快捷键

| 快捷键 | 功能 | 说明 |
|:---|:---|:---|
| `F1` / `Alt+1` / `Ctrl+1` | **仪表盘** | 查看流量、系统内存、代理模式与核心状态 |
| `F2` / `Alt+2` / `Ctrl+2` | **代理** | 查看/切换代理节点，批量 HTTP 测速 |
| `F3` / `Alt+3` / `Ctrl+3` | **连接** | 实时连接监控与单/多连接关闭 |
| `F4` / `Alt+4` / `Ctrl+4` | **日志** | 实时日志流展示、过滤与暂停 |
| `F5` / `Alt+5` / `Ctrl+5` | **配置文件** | 配置文件切换、新建与内置在线编辑 |
| `F6` / `Alt+6` / `Ctrl+6` | **订阅** | 订阅链接/本地文件导入与更新 |
| `F7` / `Alt+7` / `Ctrl+7` | **配置编辑** | 聚合编辑代理组、路由规则与规则提供者 |
| `F8` / `Alt+8` / `Ctrl+8` | **系统设置** | API Endpoint 设置与中英语言切换 |
| `:` / `：` / `Ctrl+P` | **命令面板** | 唤起动作与导航面板（模式切换、清缓存、DNS 查询、多端点、主题/语言） |
| `?` / `？` / `F12` | **帮助中心** | 显示 / 关闭快捷键指南弹窗 |
| `Esc` | **焦点返回** | 将焦点退出当前输入并返回左侧导航栏 |
| `Tab` / `Shift+Tab` | **切换焦点 / 子标签** | 在页面控件间切换，或在配置编辑器子标签间切换 |
| `Ctrl+C` / `Ctrl+Q` | **退出** | 优雅退出应用程序 |

### 模块专属快捷键

<details>
<summary><strong>🔹 路由规则页面 (Rules) 快捷键</strong></summary>

- `A`：弹出表单新增规则
- `D`：删除当前选中的规则（带确认对话框）
- `M`：将选中规则移动到指定行号
- `P`：粘贴批量导入多行规则文本
- `Alt+↑` / `Alt+↓`：将当前规则上移 / 下移一行
- `/`：快速聚焦到规则搜索过滤框
- `R`：重新从核心加载规则
</details>

<details>
<summary><strong>🔹 代理页面 (Proxies) 快捷键</strong></summary>

- `Space`：对当前选中代理组发起批量延迟测速
- `R`：对当前选中节点发起单节点测速
- `S`：切换排序方式（`默认` → `延迟↑` → `名称↑`）
- `U`：隐藏 / 显示超时节点
- `h` / `l`（或 `←` / `→`）：在代理组列表与节点列表间切换焦点
- `/`：聚焦节点搜索框（`Esc` 清空并返回节点列表）
- `Enter`：切换当前代理组的选中节点
</details>

<details>
<summary><strong>🔹 活跃连接页面 (Connections) 快捷键</strong></summary>

- `D` / `Del`：关闭选中的单个连接
- `X` / `Ctrl+X`：关闭全部活跃连接（`DELETE /connections`，带确认弹窗）
- `S`：切换排序方式（`默认` → `下载↓` → `上传↓` → `域名↑`）
- `/`：搜索主机名、目标 IP、规则、链路或进程路径
- `C`：清空当前搜索筛选
- `T`：开启 / 关闭自动刷新
- `F5` / `Ctrl+R`：立即刷新连接列表
</details>

<details>
<summary><strong>🔹 实时日志页面 (Logs) 快捷键</strong></summary>

- `/`：聚焦日志搜索框（不破坏 tview 颜色标签的关键词高亮）
- `Space`：暂停 / 恢复实时日志流
- `E`：导出日志至 `~/.config/mihomoTui/logs-export-*.log`
- `g` / `G`：滚动到顶部 / 底部
- `C`：清空日志缓冲区
</details>

---

## 🚀 快速开始

> 📖 更多详细安装指南与疑难解答请参阅 [**QUICKSTART_ZH.md**](QUICKSTART_ZH.md)。

### 前置要求

1. **Go 1.24.1+**（支持源码编译）
2. **支持 256 色 / UTF-8 与鼠标事件的终端**（如 iTerm2, WezTerm, Alacritty, Windows Terminal 等）
3. 正在运行且开启了 `external-controller` 的 **[Mihomo](https://github.com/MetaCubeX/mihomo)** 核心

### 方式 1：通过 Go 一键安装（推荐）

```bash
go install github.com/shuideyimei/mihomoTui@latest
mihomoTui
```

### 方式 2：下载预编译二进制

前往 [GitHub Releases](https://github.com/shuideyimei/mihomoTui/releases) 页面下载对应操作系统的最新压缩包（Linux / macOS / Windows），解压后即可直接运行：

```bash
# 以 macOS (Apple Silicon) 为例
tar -zxvf mihomoTui_v0.2.0_darwin_arm64.tar.gz
./mihomoTui

# 可选 CLI 启动参数（仅覆盖本次运行，不修改 config.json）
./mihomoTui -u http://127.0.0.1:9090 -s your-secret -t light
./mihomoTui -u unix:///tmp/mihomo.sock -t dark
```

### 方式 3：源码克隆构建

```bash
# 1. 克隆代码仓库
git clone https://github.com/shuideyimei/mihomoTui.git
cd mihomoTui

# 2. 安装依赖并编译运行
go mod tidy
go run main.go
```

---

## 🛠️ 项目架构

项目采用清晰的 **三层分层架构 (3-Tier Layered Architecture)** 与 **事件驱动总线 (Event-Driven Architecture)**：

```
                      ┌────────────────────────────────────────┐
                      │               main / app               │
                      └───────────────────┬────────────────────┘
                                          │
        ┌─────────────────────────────────┼────────────────────────────────┐
        ▼                                 ▼                                ▼
┌────────────────┐               ┌────────────────┐               ┌────────────────┐
│  Presentation  │ ──(调用服务)──►│ Service Layer  │ ──(接口调用)──►│ Repository/Drv │
│  (tview Pages) │               │ (Rule/Group/..)│               │ (YAML / API)   │
└───────┬────────┘               └────────────────┘               └────────┬───────┘
        │ (订阅/发布)                                                      │ (原子写入)
        ▼                                                                  ▼
┌────────────────┐                                                ┌────────────────┐
│    EventBus    │ ◄───────────────────────────────────────────── │ Local Storage  │
│ (TopicProxy..) │                                                │ (config.yaml)  │
└────────────────┘                                                └────────────────┘
```

### 目录结构

```
mihomoTui/
├── main.go                          # 程序入口与日志生命周期管理
├── go.mod / go.sum                  # Go 模块定义
├── LICENSE                          # MIT 许可证
├── static/
│   └── image.png                    # README 首屏展示图
├── picture/                         # 各页面高分辨率预览截图
│
├── internal/
│   ├── app.go                       # 应用程序启动、依赖注入与生命周期协调
│   ├── hotkey.go                    # 全局键盘事件调度
│   ├── palette.go                   # 命令面板 (Command Palette) 实现
│   │
│   ├── api/                         # Mihomo REST API 与 SSE 流式通信客户端
│   ├── config/                      # 应用配置管理与低阶 YAML AST 操作
│   ├── events/                      # 线程安全解耦事件总线 (EventBus)
│   ├── i18n/                        # 国际化语言包 (zh / en 字典与查表器)
│   ├── models/                      # 核心领域实体定义 (RuleDisplay, GroupEntry...)
│   ├── parser/                      # 多协议订阅格式解析器 (Clash, Surge, V2Ray...)
│   ├── repository/                  # 数据持久层抽象接口与 LocalYAMLDriver 实现
│   ├── service/                     # 业务服务层 (Rule, ProxyGroup, Provider, Profile)
│   ├── subscription/                # 远程/本地订阅安全获取与 SSRF 防护
│   ├── types/                       # 标准配置文档模型 (ConfigDocument)
│   │
│   └── ui/                          # TUI 核心组件与页面
│       ├── ui.go                    # UI 线程调度器与全局 Modal 控制
│       ├── theme.go                 # 全局配色主题
│       ├── navigation.go            # 导航栏元数据与页面路由信息
│       ├── components/              # 通用组件 (Header, StatusBar, NavBar...)
│       └── pages/                   # 各功能页面实现 (Dashboard, Proxies, Editor...)
```

---

## 🤝 参与贡献

欢迎提交 Issue 和 Pull Request！

1. Fork 本仓库
2. 创建特性分支：`git checkout -b feature/AmazingFeature`
3. 提交你的修改：`git commit -m 'feat: add some amazing feature'`
4. 运行全量测试验证：`go test -race -count=1 ./...`
5. 推送到分支并提交 Pull Request

---

## 📄 许可证

本项目采用 [MIT License](LICENSE) 许可证。

## 💖 鸣谢

- [Mihomo (MetaCubeX)](https://github.com/MetaCubeX/mihomo) — 强大的核心代理引擎
- [tview](https://github.com/rivo/tview) — 终端 UI 基础库
- [tcell](https://github.com/gdamore/tcell/v2) — 终端底层处理与模拟驱动
