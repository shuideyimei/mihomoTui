package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"mihomoTui/internal/testapi"
	"mihomoTui/internal/ui"
	"mihomoTui/internal/ui/pages"

	"github.com/gdamore/tcell/v2"
	"github.com/mattn/go-runewidth"
)

type CellExport struct {
	Char  string `json:"c"`
	Fg    string `json:"fg"`
	Bg    string `json:"bg"`
	Bold  bool   `json:"b"`
	Dim   bool   `json:"d"`
	Width int    `json:"w"`
}

type ScreenExport struct {
	Width  int            `json:"width"`
	Height int            `json:"height"`
	Title  string         `json:"title"`
	Name   string         `json:"name"`
	Theme  string         `json:"theme"`
	Cells  [][]CellExport `json:"cells"`
}

func colorToHex(c tcell.Color) string {
	if c == tcell.ColorDefault {
		return ""
	}
	r, g, b := c.RGB()
	return fmt.Sprintf("#%02x%02x%02x", r, g, b)
}

func captureScreen(a *App, simScreen tcell.SimulationScreen, name, title, theme string) ScreenExport {
	var exp ScreenExport
	done := make(chan struct{})
	go func() {
		a.app.QueueUpdate(func() {
			cells, w, h := simScreen.GetContents()
			grid := make([][]CellExport, h)
			for y := 0; y < h; y++ {
				row := make([]CellExport, w)
				for x := 0; x < w; x++ {
					idx := y*w + x
					var c CellExport
					c.Width = 1
					if idx < len(cells) {
						sim := cells[idx]
						if len(sim.Runes) > 0 {
							c.Char = string(sim.Runes)
							rw := runewidth.RuneWidth(sim.Runes[0])
							if rw == 2 {
								c.Width = 2
							}
						} else {
							c.Char = " "
						}
						fg, bg, attr := sim.Style.Decompose()
						c.Fg = colorToHex(fg)
						c.Bg = colorToHex(bg)
						c.Bold = (attr & tcell.AttrBold) != 0
						c.Dim = (attr & tcell.AttrDim) != 0
					} else {
						c.Char = " "
					}
					row[x] = c
				}
				grid[y] = row
			}
			exp = ScreenExport{
				Width:  w,
				Height: h,
				Title:  title,
				Name:   name,
				Theme:  theme,
				Cells:  grid,
			}
			close(done)
		})
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
	}
	return exp
}

func seedScreenshotConfigs(t *testing.T, home string) {
	t.Helper()
	mihomoDir := filepath.Join(home, ".config", "mihomo")
	if err := os.MkdirAll(mihomoDir, 0755); err != nil {
		t.Fatalf("mkdir mihomo dir: %v", err)
	}
	sampleYAML := `mixed-port: 7890
allow-lan: false
mode: rule
log-level: info
external-controller: 127.0.0.1:9090

proxy-providers:
  primary-airport:
    type: http
    url: https://example.com/sub/primary
    interval: 3600
    health-check:
      enable: true
      url: http://www.gstatic.com/generate_204
      interval: 300
  backup-airport:
    type: http
    url: https://example.com/sub/backup
    interval: 7200

proxy-groups:
  - name: Proxy
    type: select
    proxies: [Auto, HK-01, JP-01, SG-01, DIRECT]
  - name: Auto
    type: url-test
    use: [primary-airport]
    url: http://www.gstatic.com/generate_204
    interval: 300
  - name: Streaming
    type: select
    proxies: [Proxy, JP-01, US-01, DIRECT]

rule-providers:
  reject:
    type: http
    behavior: domain
    url: https://raw.githubusercontent.com/Loyalsoldier/clash-rules/release/reject.txt
    interval: 86400
  icloud:
    type: http
    behavior: domain
    url: https://raw.githubusercontent.com/Loyalsoldier/clash-rules/release/icloud.txt
    interval: 86400
  cncidr:
    type: http
    behavior: ipcidr
    url: https://raw.githubusercontent.com/Loyalsoldier/clash-rules/release/cncidr.txt
    interval: 86400

rules:
  - DOMAIN-SUFFIX,google.com,Proxy
  - DOMAIN-SUFFIX,github.com,Proxy
  - DOMAIN-KEYWORD,youtube,Streaming
  - RULE-SET,reject,REJECT
  - RULE-SET,cncidr,DIRECT
  - DOMAIN-SUFFIX,baidu.com,DIRECT
  - MATCH,Proxy
`
	if err := os.WriteFile(filepath.Join(mihomoDir, "config.yaml"), []byte(sampleYAML), 0600); err != nil {
		t.Fatalf("write config.yaml: %v", err)
	}
	if err := os.WriteFile(filepath.Join(mihomoDir, "backup.yaml"), []byte(sampleYAML), 0600); err != nil {
		t.Fatalf("write backup.yaml: %v", err)
	}
}

func TestGenerateScreenshotsV3(t *testing.T) {
	if os.Getenv("GEN_SCREENSHOTS") != "1" {
		t.Skip("Skipping screenshot generation unless GEN_SCREENSHOTS=1")
	}

	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	seedScreenshotConfigs(t, tmpHome)

	srv := testapi.NewMockMihomoServer()
	defer func() {
		srv.CloseClientConnections()
		srv.Close()
	}()

	outDir := "/tmp/mihomo_screens"
	_ = os.MkdirAll(outDir, 0755)

	targetW, targetH := 120, 34

	pagesToCapture := []struct {
		id       string
		title    string
		theme    string
		pageIdx  int
		subtab   int
		modalKey rune
		keys     []rune
		waitMs   int
	}{
		{id: "01-dashboard", title: "Dashboard 仪表板 (Dark)", theme: "dark", pageIdx: 0, waitMs: 2600},
		{id: "02-proxies", title: "Proxies 代理节点 (Dark)", theme: "dark", pageIdx: 1, keys: []rune{'l', ' ', 's'}, waitMs: 1200},
		{id: "03-connections", title: "Connections 活跃连接 (Dark)", theme: "dark", pageIdx: 2, keys: []rune{'s'}, waitMs: 900},
		{id: "04-logs", title: "Logs 实时日志 (Dark)", theme: "dark", pageIdx: 3, waitMs: 1100},
		{id: "05-profiles", title: "Profiles 配置文件管理 (Dark)", theme: "dark", pageIdx: 5, waitMs: 800},
		{id: "06-subscriptions", title: "Subscriptions 订阅管理 (Dark)", theme: "dark", pageIdx: 6, waitMs: 800},
		{id: "07-editor-groups", title: "Proxy Groups 代理组配置 (Dark)", theme: "dark", pageIdx: 7, subtab: 0, waitMs: 800},
		{id: "08-editor-rules", title: "Rules 路由规则管理 (Dark)", theme: "dark", pageIdx: 7, subtab: 1, waitMs: 900},
		{id: "09-editor-providers", title: "Rule Providers 规则提供者 (Dark)", theme: "dark", pageIdx: 7, subtab: 2, waitMs: 800},
		{id: "10-settings", title: "Settings 系统与API设置 (Dark)", theme: "dark", pageIdx: 8, waitMs: 800},
		{id: "11-palette", title: "Command Palette 命令面板 (Dark)", theme: "dark", pageIdx: 0, modalKey: ':', waitMs: 2200},
		{id: "12-help", title: "Help 帮助与快捷键 (Dark)", theme: "dark", pageIdx: 0, modalKey: '?', waitMs: 1200},
		{id: "13-light-theme", title: "Dashboard 仪表板 (Light)", theme: "light", pageIdx: 0, waitMs: 2600},
	}

	for _, item := range pagesToCapture {
		simScreen := tcell.NewSimulationScreen("UTF-8")
		if err := simScreen.Init(); err != nil {
			t.Fatalf("sim init: %v", err)
		}

		appInstance := NewApp("mihomoTui", "v0.2.0")
		appInstance.SetOverrides(srv.URL, "secret", item.theme)
		appInstance.app.SetScreen(simScreen)
		if err := appInstance.Initialize(); err != nil {
			t.Fatalf("Init error: %v", err)
		}

		go appInstance.Run()

		time.Sleep(180 * time.Millisecond)
		simScreen.SetSize(targetW, targetH)
		appInstance.app.QueueEvent(tcell.NewEventResize(targetW, targetH))
		time.Sleep(180 * time.Millisecond)

		done := make(chan struct{})
		ui.Updater.PostUi(func() {
			if item.pageIdx != 0 {
				appInstance.switchPage(item.pageIdx)
			}
			if item.pageIdx == 7 {
				if ed, ok := appInstance.pageLifecycle["editor"].(*pages.EditorPage); ok {
					ed.SwitchTab(item.subtab)
				}
			}
			close(done)
		})
		<-done

		time.Sleep(time.Duration(item.waitMs) * time.Millisecond)

		for _, r := range item.keys {
			appInstance.app.QueueEvent(tcell.NewEventKey(tcell.KeyRune, r, tcell.ModNone))
			time.Sleep(250 * time.Millisecond)
		}

		if item.modalKey != 0 {
			appInstance.app.QueueEvent(tcell.NewEventKey(tcell.KeyRune, item.modalKey, tcell.ModNone))
			time.Sleep(350 * time.Millisecond)
		}

		// Trigger final sync redraw before capturing (never call Draw inside QueueUpdateDraw).
		appInstance.app.Sync()
		time.Sleep(180 * time.Millisecond)

		exp := captureScreen(appInstance, simScreen, item.id, item.title, item.theme)
		b, _ := json.MarshalIndent(exp, "", "  ")
		if err := os.WriteFile(filepath.Join(outDir, item.id+".json"), b, 0644); err != nil {
			t.Fatalf("write json: %v", err)
		}

		appInstance.Stop()
		time.Sleep(100 * time.Millisecond)
	}
	ui.ApplyTheme("dark")
}
