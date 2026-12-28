package pages

import (
	"context"
	"fmt"
	"log"
	"sort"
	"strings"
	"sync"
	"time"

	"mihomoTui/internal/api"
	"mihomoTui/internal/events"
	"mihomoTui/internal/i18n"
	"mihomoTui/internal/models"
	"mihomoTui/internal/ui"
	"mihomoTui/internal/ui/components"
	"mihomoTui/internal/utils"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const (
	maxTrafficSamples = 30
	sparklineWidth    = 28
)

var sparklineBlocks = []rune{'▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}

// renderSparkline renders up to width samples as a Unicode bar sparkline.
func renderSparkline(samples []int64, width int) string {
	if width <= 0 {
		return ""
	}
	if len(samples) == 0 {
		return strings.Repeat(string(sparklineBlocks[0]), width)
	}
	start := 0
	if len(samples) > width {
		start = len(samples) - width
	}
	view := samples[start:]
	var maxVal int64
	for _, v := range view {
		if v > maxVal {
			maxVal = v
		}
	}
	var b strings.Builder
	// Left-pad with lowest bar when fewer than width samples exist.
	for i := 0; i < width-len(view); i++ {
		b.WriteRune(sparklineBlocks[0])
	}
	for _, v := range view {
		if maxVal <= 0 || v <= 0 {
			b.WriteRune(sparklineBlocks[0])
			continue
		}
		idx := int(float64(v) / float64(maxVal) * float64(len(sparklineBlocks)-1))
		if idx < 0 {
			idx = 0
		} else if idx >= len(sparklineBlocks) {
			idx = len(sparklineBlocks) - 1
		}
		b.WriteRune(sparklineBlocks[idx])
	}
	return b.String()
}

type trafficStat struct {
	name  string
	bytes int64
}

func topTrafficStats(totals map[string]int64, limit int) []trafficStat {
	out := make([]trafficStat, 0, len(totals))
	for k, v := range totals {
		out = append(out, trafficStat{name: k, bytes: v})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].bytes != out[j].bytes {
			return out[i].bytes > out[j].bytes
		}
		return out[i].name < out[j].name
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

// DashboardPage represents the main dashboard page
type DashboardPage struct {
	*tview.Flex

	// Components
	connectionsBox  *tview.TextView
	systemInfoBox   *tview.TextView
	controlButtons  *tview.Flex
	allowLanBtn     *tview.Button
	tunBtn          *tview.Button
	modeRuleBtn     *tview.Button
	modeGlobalBtn   *tview.Button
	modeDirectBtn   *tview.Button
	flushFakeIPBtn  *tview.Button
	flushDNSBtn     *tview.Button
	closeAllBtn     *tview.Button
	restartCoreBtn  *tview.Button
	statusText      *tview.TextView
	operationStatus *tview.TextView // Status bar for operation results

	// Button navigation
	buttonNav *components.FocusNavigator

	// Event bus
	bus    *events.Bus
	unsubs []func()

	// Data
	connectionsData []models.Connection
	memoryData      *models.MemoryUsage
	configData      *models.Config
	upHistory       []int64
	downHistory     []int64
	currentUp       int64
	currentDown     int64
	peakUp          int64
	peakDown        int64
	totalUp         int64
	totalDown       int64

	// Control
	ctx    context.Context
	cancel context.CancelFunc
	mutex  sync.RWMutex

	// Update frequency
	updateInterval time.Duration
}

// NewDashboardPage creates a new dashboard page
func NewDashboardPage(bus ...*events.Bus) *DashboardPage {
	dashboard := &DashboardPage{
		Flex:           tview.NewFlex(),
		updateInterval: 2 * time.Second,
	}
	if len(bus) > 0 && bus[0] != nil {
		dashboard.bus = bus[0]
	}

	dashboard.setupLayout()

	return dashboard
}

// setupLayout sets up the dashboard layout
func (d *DashboardPage) setupLayout() {
	// Create main containers
	d.createConnectionsBox()
	d.createSystemInfoBox()
	d.createControlButtons()
	d.createOperationStatus()

	// Create left column (connections + system info)
	leftCol := tview.NewFlex().SetDirection(tview.FlexRow)
	leftCol.AddItem(d.connectionsBox, 0, 1, false)
	leftCol.AddItem(d.systemInfoBox, 0, 1, false)

	// Create right column (control panel + operation status)
	rightCol := tview.NewFlex().SetDirection(tview.FlexRow)
	rightCol.AddItem(d.controlButtons, 0, 1, true)
	rightCol.AddItem(d.operationStatus, 1, 0, false)

	d.SetDirection(tview.FlexRow)
	d.AddItem(components.NewResponsiveSplit(leftCol, rightCol, 84, 3, 2), 0, 1, true)

	d.SetBorder(false)
	d.SetTitle(fmt.Sprintf(" %s ", i18n.T("dash.title")))
}

// createConnectionsBox creates the connections statistics component
func (d *DashboardPage) createConnectionsBox() {
	d.connectionsBox = tview.NewTextView()
	d.connectionsBox.SetBorder(true)
	d.connectionsBox.SetTitle(fmt.Sprintf(" %s ", i18n.T("dash.conn_stats")))
	d.connectionsBox.SetDynamicColors(true)
	d.connectionsBox.SetText(i18n.T("dash.fetching_conn"))
}

// createSystemInfoBox creates the system resource monitoring component
func (d *DashboardPage) createSystemInfoBox() {
	d.systemInfoBox = tview.NewTextView()
	d.systemInfoBox.SetBorder(true)
	d.systemInfoBox.SetTitle(fmt.Sprintf(" %s ", i18n.T("dash.sys_info")))
	d.systemInfoBox.SetDynamicColors(true)
	d.systemInfoBox.SetText(i18n.T("dash.fetching_sys"))
}

// createControlButtons creates the control buttons component
func (d *DashboardPage) createControlButtons() {
	d.controlButtons = tview.NewFlex()
	d.controlButtons.SetBorder(true)
	d.controlButtons.SetTitle(fmt.Sprintf(" %s ", i18n.T("dash.control_panel")))
	d.controlButtons.SetDirection(tview.FlexRow)

	// Row 1: AllowLAN & TUN toggles
	buttonsRow := tview.NewFlex().SetDirection(tview.FlexColumn)
	d.allowLanBtn = tview.NewButton(i18n.T("dash.allow_lan_off"))
	components.StyleButton(d.allowLanBtn, components.ButtonNormal)
	d.allowLanBtn.SetSelectedFunc(func() { go d.toggleAllowLan() })

	d.tunBtn = tview.NewButton(i18n.T("dash.tun_off"))
	components.StyleButton(d.tunBtn, components.ButtonNormal)
	d.tunBtn.SetSelectedFunc(func() { go d.toggleTun() })

	buttonsRow.AddItem(d.allowLanBtn, 0, 1, true)
	buttonsRow.AddItem(nil, 1, 0, false)
	buttonsRow.AddItem(d.tunBtn, 0, 1, false)

	// Row 2: Proxy Mode quick-switch buttons
	modeRow := tview.NewFlex().SetDirection(tview.FlexColumn)
	d.modeRuleBtn = components.NewButton(i18n.T("proxy.mode_rule"), components.ButtonNormal, func() {
		go d.switchMode("rule")
	})
	d.modeGlobalBtn = components.NewButton(i18n.T("proxy.mode_global"), components.ButtonNormal, func() {
		go d.switchMode("global")
	})
	d.modeDirectBtn = components.NewButton(i18n.T("proxy.mode_direct"), components.ButtonNormal, func() {
		go d.switchMode("direct")
	})
	modeRow.AddItem(d.modeRuleBtn, 0, 1, false)
	modeRow.AddItem(nil, 1, 0, false)
	modeRow.AddItem(d.modeGlobalBtn, 0, 1, false)
	modeRow.AddItem(nil, 1, 0, false)
	modeRow.AddItem(d.modeDirectBtn, 0, 1, false)

	// Row 3: Quick maintenance operations
	opsRow := tview.NewFlex().SetDirection(tview.FlexColumn)
	d.flushFakeIPBtn = components.NewButton(i18n.T("dash.op_flush_fakeip"), components.ButtonNormal, func() {
		go d.flushFakeIP()
	})
	d.flushDNSBtn = components.NewButton(i18n.T("dash.op_flush_dns"), components.ButtonNormal, func() {
		go d.flushDNS()
	})
	d.closeAllBtn = components.NewButton(i18n.T("dash.op_close_all"), components.ButtonDanger, func() {
		ui.Updater.ShowConfirm(i18n.T("conn.title"), i18n.T("conn.close_all_confirm"), func() {
			go d.closeAllConnections()
		})
	})
	d.restartCoreBtn = components.NewButton(i18n.T("dash.op_restart_core"), components.ButtonDanger, func() {
		ui.Updater.ShowConfirm(i18n.T("dash.op_restart_core"), i18n.T("dash.restart_confirm"), func() {
			go d.restartCore()
		})
	})
	opsRow.AddItem(d.flushFakeIPBtn, 0, 1, false)
	opsRow.AddItem(nil, 1, 0, false)
	opsRow.AddItem(d.flushDNSBtn, 0, 1, false)

	opsRow2 := tview.NewFlex().SetDirection(tview.FlexColumn)
	opsRow2.AddItem(d.closeAllBtn, 0, 1, false)
	opsRow2.AddItem(nil, 1, 0, false)
	opsRow2.AddItem(d.restartCoreBtn, 0, 1, false)

	// Initialize button navigation across all controls
	d.buttonNav = components.NewFocusNavigator(
		d.allowLanBtn, d.tunBtn,
		d.modeRuleBtn, d.modeGlobalBtn, d.modeDirectBtn,
		d.flushFakeIPBtn, d.flushDNSBtn,
		d.closeAllBtn, d.restartCoreBtn,
	)

	// Create status text view for mode and port info
	d.statusText = tview.NewTextView()
	d.statusText.SetDynamicColors(true)
	d.statusText.SetText(i18n.T("dash.fetching_status"))

	// Add to main control panel
	d.controlButtons.AddItem(buttonsRow, 1, 0, true)
	d.controlButtons.AddItem(nil, 1, 0, false)
	d.controlButtons.AddItem(modeRow, 1, 0, false)
	d.controlButtons.AddItem(nil, 1, 0, false)
	d.controlButtons.AddItem(opsRow, 1, 0, false)
	d.controlButtons.AddItem(opsRow2, 1, 0, false)
	d.controlButtons.AddItem(nil, 1, 0, false)
	d.controlButtons.AddItem(d.statusText, 0, 1, false)

	// Set up keyboard navigation for buttons
	d.controlButtons.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyBacktab || (event.Key() == tcell.KeyTAB && event.Modifiers()&tcell.ModShift != 0) || event.Key() == tcell.KeyLeft {
			d.buttonNav.Prev()
			return nil
		}
		if event.Key() == tcell.KeyTAB || event.Key() == tcell.KeyRight {
			d.buttonNav.Next()
			return nil
		}
		return event
	})
}

// createOperationStatus creates the operation status bar
func (d *DashboardPage) createOperationStatus() {
	d.operationStatus = tview.NewTextView()
	components.StyleStatusLine(d.operationStatus)
	d.operationStatus.SetText(i18n.T("dash.status_ready"))
}

// Activate activates the dashboard page
func (d *DashboardPage) Activate() {
	d.Deactivate()
	ctx, cancel := context.WithCancel(context.Background())

	d.mutex.Lock()
	d.ctx = ctx
	d.cancel = cancel
	bus := d.bus
	if bus != nil {
		d.unsubs = append(d.unsubs,
			bus.Subscribe(events.TopicTrafficUpdated, func(ev interface{}) {
				if sample, ok := ev.(events.TrafficUpdatedEvent); ok {
					d.recordTrafficSample(sample.Up, sample.Down)
				}
			}),
			bus.Subscribe(events.TopicProxyModeChanged, func(ev interface{}) {
				if event, ok := ev.(events.ProxyModeChangedEvent); ok {
					d.mutex.Lock()
					if d.configData == nil {
						d.configData = &models.Config{}
					}
					d.configData.Mode = event.Mode
					d.mutex.Unlock()
					d.updateControlButtons()
				}
			}),
		)
	}
	d.mutex.Unlock()

	d.startDataUpdates(ctx)
}

// Deactivate deactivates the dashboard page
func (d *DashboardPage) Deactivate() {
	d.mutex.Lock()
	if d.cancel != nil {
		d.cancel()
		d.cancel = nil
	}
	unsubs := d.unsubs
	d.unsubs = nil
	d.mutex.Unlock()

	for _, unsub := range unsubs {
		unsub()
	}
}

func (d *DashboardPage) recordTrafficSample(up, down int64) {
	d.mutex.Lock()
	d.currentUp = up
	d.currentDown = down
	d.totalUp += up
	d.totalDown += down
	if up > d.peakUp {
		d.peakUp = up
	}
	if down > d.peakDown {
		d.peakDown = down
	}
	d.upHistory = append(d.upHistory, up)
	if len(d.upHistory) > maxTrafficSamples {
		d.upHistory = d.upHistory[len(d.upHistory)-maxTrafficSamples:]
	}
	d.downHistory = append(d.downHistory, down)
	if len(d.downHistory) > maxTrafficSamples {
		d.downHistory = d.downHistory[len(d.downHistory)-maxTrafficSamples:]
	}
	d.mutex.Unlock()

	d.updateSystemInfo()
}

// UpdateTexts refreshes all localized labels on the dashboard
func (d *DashboardPage) UpdateTexts() {
	ui.Updater.PostUi(func() {
		d.SetTitle(fmt.Sprintf(" %s ", i18n.T("dash.title")))
		if d.connectionsBox != nil {
			d.connectionsBox.SetTitle(fmt.Sprintf(" %s ", i18n.T("dash.conn_stats")))
		}
		if d.systemInfoBox != nil {
			d.systemInfoBox.SetTitle(fmt.Sprintf(" %s ", i18n.T("dash.sys_info")))
		}
		if d.controlButtons != nil {
			d.controlButtons.SetTitle(fmt.Sprintf(" %s ", i18n.T("dash.control_panel")))
		}
		if d.flushFakeIPBtn != nil {
			d.flushFakeIPBtn.SetLabel(i18n.T("dash.op_flush_fakeip"))
		}
		if d.flushDNSBtn != nil {
			d.flushDNSBtn.SetLabel(i18n.T("dash.op_flush_dns"))
		}
		if d.closeAllBtn != nil {
			d.closeAllBtn.SetLabel(i18n.T("dash.op_close_all"))
		}
		if d.restartCoreBtn != nil {
			d.restartCoreBtn.SetLabel(i18n.T("dash.op_restart_core"))
		}
		d.updateConnectionsDisplay()
		d.updateSystemInfo()
		d.updateControlButtons()
	})
}

// startDataUpdates starts the real-time data update mechanism
func (d *DashboardPage) startDataUpdates(ctx context.Context) {
	d.updateSystemInfo()

	go d.startStreamMemoryUsage(ctx)
	go d.periodicUpdates(ctx)
}

// periodicUpdates handles periodic updates for non-streaming data
func (d *DashboardPage) periodicUpdates(ctx context.Context) {
	ticker := time.NewTicker(d.updateInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if ctx.Err() != nil {
				return
			}
			d.updateConnectionsData()
			d.updateProxyStatusData()
			d.updateSystemInfo()
		}
	}
}

// updateConnectionsData updates connections data
func (d *DashboardPage) updateConnectionsData() {
	connections, err := api.Client.GetConnections()
	if err != nil {
		ui.Updater.PostUi(func() {
			d.connectionsBox.SetText(fmt.Sprintf(i18n.T("dash.conn_fetch_fail"), err))
		})
		return
	}

	d.mutex.Lock()
	d.connectionsData = connections
	d.mutex.Unlock()

	d.updateConnectionsDisplay()
}

// buildConnectionsSummary builds the formatted connection statistics text (goroutine-safe).
func buildConnectionsSummary(connections []models.Connection) string {
	var tcpCount, udpCount int
	var sumUp, sumDown int64
	hostTotals := make(map[string]int64)
	chainTotals := make(map[string]int64)

	for _, conn := range connections {
		switch strings.ToLower(conn.Metadata.Network) {
		case "tcp":
			tcpCount++
		case "udp":
			udpCount++
		}
		sumUp += conn.Upload
		sumDown += conn.Download
		total := conn.Upload + conn.Download

		host := conn.Metadata.Host
		if host == "" {
			host = conn.Metadata.DestinationIP
		}
		if host != "" {
			hostTotals[host] += total
		}
		chain := "DIRECT"
		if len(conn.Chains) > 0 {
			chain = ui.StripFlagEmoji(conn.Chains[0])
		}
		chainTotals[chain] += total
	}

	var b strings.Builder
	fmt.Fprintf(&b, i18n.T("dash.total_conn"), len(connections))
	fmt.Fprintf(&b, "  [gray](TCP: %d · UDP: %d)[-]\n", tcpCount, udpCount)
	fmt.Fprintf(&b, "[gray]%s[-] ↑ [cyan]%s[-]  ↓ [green]%s[-]\n",
		i18n.T("dash.active_traffic"), utils.FormatBytes(sumUp), utils.FormatBytes(sumDown))

	if topHosts := topTrafficStats(hostTotals, 3); len(topHosts) > 0 {
		fmt.Fprintf(&b, "\n[yellow]%s[-]\n", i18n.T("dash.top_hosts"))
		for _, item := range topHosts {
			name := item.name
			if len(name) > 32 {
				name = name[:29] + "..."
			}
			fmt.Fprintf(&b, "  %-32s [gray]%s[-]\n", name, utils.FormatBytes(item.bytes))
		}
	}

	if topChains := topTrafficStats(chainTotals, 3); len(topChains) > 0 {
		fmt.Fprintf(&b, "\n[yellow]%s[-]\n", i18n.T("dash.top_chains"))
		for _, item := range topChains {
			fmt.Fprintf(&b, "  %-24s [gray]%s[-]\n", item.name, utils.FormatBytes(item.bytes))
		}
	}

	return b.String()
}

// updateConnectionsDisplay updates the connections display
func (d *DashboardPage) updateConnectionsDisplay() {
	d.mutex.RLock()
	connections := d.connectionsData
	d.mutex.RUnlock()

	if connections == nil {
		return
	}

	content := ui.AdaptTags(buildConnectionsSummary(connections))
	ui.Updater.PostUi(func() {
		d.connectionsBox.SetText(content)
	})
}

// updateProxyStatusData updates proxy status data
func (d *DashboardPage) updateProxyStatusData() {
	config, err := api.Client.GetConfig()
	if err != nil {
		log.Printf("Failed to get config: %v", err)
		return
	}

	d.mutex.Lock()
	d.configData = config
	d.mutex.Unlock()

	d.updateControlButtons()
}

// updateControlButtons updates the control buttons based on current config
func (d *DashboardPage) updateControlButtons() {
	d.mutex.RLock()
	config := d.configData
	d.mutex.RUnlock()

	if config == nil {
		return
	}

	on := config.AllowLan
	tunOn := false
	if config.Tun != nil {
		if enable, ok := config.Tun["enable"].(bool); ok && enable {
			tunOn = true
		}
	}
	mode := strings.ToLower(config.Mode)
	statusContent := d.buildStatusText(config)

	ui.Updater.PostUi(func() {
		if on {
			d.allowLanBtn.SetLabel(i18n.T("dash.allow_lan_on"))
			d.allowLanBtn.SetStyle(tcell.StyleDefault.Background(ui.ThemeButtonBg).Foreground(ui.ThemeActiveColor))
			d.allowLanBtn.SetActivatedStyle(tcell.StyleDefault.Background(ui.ThemeButtonFocusBg).Foreground(ui.ThemeButtonFocusText))
		} else {
			d.allowLanBtn.SetLabel(i18n.T("dash.allow_lan_off"))
			d.allowLanBtn.SetStyle(tcell.StyleDefault.Background(ui.ThemeButtonBg).Foreground(ui.ThemeMutedTextColor))
			d.allowLanBtn.SetActivatedStyle(tcell.StyleDefault.Background(ui.ThemeButtonFocusBg).Foreground(ui.ThemeButtonFocusText))
		}
		if tunOn {
			d.tunBtn.SetLabel(i18n.T("dash.tun_on"))
			d.tunBtn.SetStyle(tcell.StyleDefault.Background(ui.ThemeButtonBg).Foreground(ui.ThemeActiveColor))
			d.tunBtn.SetActivatedStyle(tcell.StyleDefault.Background(ui.ThemeButtonFocusBg).Foreground(ui.ThemeButtonFocusText))
		} else {
			d.tunBtn.SetLabel(i18n.T("dash.tun_off"))
			d.tunBtn.SetStyle(tcell.StyleDefault.Background(ui.ThemeButtonBg).Foreground(ui.ThemeMutedTextColor))
			d.tunBtn.SetActivatedStyle(tcell.StyleDefault.Background(ui.ThemeButtonFocusBg).Foreground(ui.ThemeButtonFocusText))
		}

		// Mode quick-switch labels
		rLabel := i18n.T("proxy.mode_rule")
		gLabel := i18n.T("proxy.mode_global")
		dLabel := i18n.T("proxy.mode_direct")
		switch mode {
		case "rule":
			rLabel = "▶ " + rLabel
		case "global":
			gLabel = "▶ " + gLabel
		case "direct":
			dLabel = "▶ " + dLabel
		}
		if d.modeRuleBtn != nil {
			d.modeRuleBtn.SetLabel(rLabel)
		}
		if d.modeGlobalBtn != nil {
			d.modeGlobalBtn.SetLabel(gLabel)
		}
		if d.modeDirectBtn != nil {
			d.modeDirectBtn.SetLabel(dLabel)
		}

		d.statusText.SetText(ui.AdaptTags(statusContent))
	})
}

// ApplyTheme reapplies theme colors across all dashboard boxes and buttons.
func (d *DashboardPage) ApplyTheme() {
	components.ApplyThemeTree(d.Flex)
	if d.operationStatus != nil {
		components.StyleStatusLine(d.operationStatus)
		d.operationStatus.SetText(ui.AdaptTags(i18n.T("dash.status_ready")))
	}
	for _, btn := range []*tview.Button{d.modeRuleBtn, d.modeGlobalBtn, d.modeDirectBtn, d.flushFakeIPBtn, d.flushDNSBtn} {
		if btn != nil {
			components.StyleButton(btn, components.ButtonNormal)
		}
	}
	for _, btn := range []*tview.Button{d.closeAllBtn, d.restartCoreBtn} {
		if btn != nil {
			components.StyleButton(btn, components.ButtonDanger)
		}
	}
	d.updateConnectionsDisplay()
	d.updateSystemInfo()
	d.updateControlButtons()
}

// buildStatusText builds the status text content string (goroutine-safe, no UI calls)
func (d *DashboardPage) buildStatusText(config *models.Config) string {
	if config == nil {
		return ""
	}

	var contentBuilder strings.Builder

	var modeColor string
	switch config.Mode {
	case "rule":
		modeColor = ui.ThemeTagModeRule
	case "global":
		modeColor = ui.ThemeTagModeGlobal
	case "direct":
		modeColor = ui.ThemeTagModeDirect
	default:
		modeColor = "[white]"
	}

	fmt.Fprintf(&contentBuilder, i18n.T("dash.mode_label"), modeColor, config.Mode)

	fmt.Fprint(&contentBuilder, i18n.T("dash.port_status"))
	hasPort := false
	if config.Port != 0 {
		fmt.Fprintf(&contentBuilder, i18n.T("dash.http_port"), config.Port)
		hasPort = true
	}
	if config.SocksPort != 0 {
		fmt.Fprintf(&contentBuilder, i18n.T("dash.socks_port"), config.SocksPort)
		hasPort = true
	}
	if config.MixedPort != 0 {
		fmt.Fprintf(&contentBuilder, i18n.T("dash.mixed_port"), config.MixedPort)
		hasPort = true
	}
	if config.RedirPort != 0 {
		fmt.Fprintf(&contentBuilder, i18n.T("dash.redir_port"), config.RedirPort)
		hasPort = true
	}
	if config.TProxyPort != 0 {
		fmt.Fprintf(&contentBuilder, i18n.T("dash.tproxy_port"), config.TProxyPort)
		hasPort = true
	}
	if !hasPort {
		contentBuilder.WriteString(i18n.T("dash.no_active_port"))
	}

	return contentBuilder.String()
}

// showOperationStatus displays operation result status
func (d *DashboardPage) showOperationStatus(message string) {
	ui.Updater.PostUi(func() {
		d.operationStatus.SetText(message)
	})

	d.mutex.RLock()
	ctx := d.ctx
	d.mutex.RUnlock()

	go func() {
		if ctx != nil {
			select {
			case <-ctx.Done():
				return
			case <-time.After(3 * time.Second):
			}
		} else {
			time.Sleep(3 * time.Second)
		}
		ui.Updater.PostUi(func() {
			d.operationStatus.SetText(i18n.T("dash.status_ready"))
		})
	}()
}

// updateSystemInfo updates system information including memory and traffic sparklines
func (d *DashboardPage) updateSystemInfo() {
	d.mutex.RLock()
	mem := d.memoryData
	upHist := append([]int64(nil), d.upHistory...)
	downHist := append([]int64(nil), d.downHistory...)
	curUp, curDown := d.currentUp, d.currentDown
	peakUp, peakDown := d.peakUp, d.peakDown
	totUp, totDown := d.totalUp, d.totalDown
	d.mutex.RUnlock()

	var content strings.Builder
	memUsage := "-"
	if mem != nil {
		if mem.Oslimit > 0 {
			memUsage = fmt.Sprintf("%s / %s", utils.FormatBytes(mem.Inuse), utils.FormatBytes(mem.Oslimit))
		} else {
			memUsage = utils.FormatBytes(mem.Inuse)
		}
	}
	fmt.Fprintf(&content, i18n.T("dash.memory_usage"), memUsage)
	content.WriteByte('\n')
	fmt.Fprintf(&content, "[cyan]↑[-] %s/s  [gray](peak %s/s · total %s)[-]\n",
		utils.FormatBytes(curUp), utils.FormatBytes(peakUp), utils.FormatBytes(totUp))
	fmt.Fprintf(&content, "  [cyan]%s[-]\n", renderSparkline(upHist, sparklineWidth))
	fmt.Fprintf(&content, "[green]↓[-] %s/s  [gray](peak %s/s · total %s)[-]\n",
		utils.FormatBytes(curDown), utils.FormatBytes(peakDown), utils.FormatBytes(totDown))
	fmt.Fprintf(&content, "  [green]%s[-]", renderSparkline(downHist, sparklineWidth))

	text := ui.AdaptTags(content.String())
	ui.Updater.PostUi(func() {
		d.systemInfoBox.SetText(text)
	})
}

// Stop stops all background updates
func (d *DashboardPage) Stop() {
	d.Deactivate()
}

// Refresh manually refreshes all data
func (d *DashboardPage) Refresh() {
	go func() {
		d.updateConnectionsData()
		d.updateProxyStatusData()
		d.updateSystemInfo()
	}()
}

// SetUpdateInterval sets the update interval for periodic updates
func (d *DashboardPage) SetUpdateInterval(interval time.Duration) {
	d.updateInterval = interval
}

// GetInputCapture returns the input capture function for keyboard shortcuts
func (d *DashboardPage) GetInputCapture() func(event *tcell.EventKey) *tcell.EventKey {
	return func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyCtrlR:
			d.Refresh()
			return nil
		}
		return event
	}
}

// startStreamMemoryUsage starts streaming memory data
func (d *DashboardPage) startStreamMemoryUsage(ctx context.Context) {
	for {
		if ctx == nil || ctx.Err() != nil {
			return
		}
		select {
		case <-ctx.Done():
			return
		default:
			err := api.StreamClient.StreamMemoryUsage(ctx, func(memory *models.MemoryUsage) {
				d.mutex.Lock()
				d.memoryData = memory
				d.mutex.Unlock()
			})

			if ctx.Err() != nil {
				return
			}

			if err != nil && err != context.Canceled {
				d.mutex.Lock()
				d.memoryData = nil
				d.mutex.Unlock()
				select {
				case <-ctx.Done():
					return
				case <-time.After(1 * time.Second):
				}
			}
		}
	}
}

func (d *DashboardPage) switchMode(mode string) {
	d.showOperationStatus(fmt.Sprintf(i18n.T("proxy.switching_mode"), mode))
	if err := api.Client.PatchConfig(map[string]interface{}{"mode": mode}); err != nil {
		d.showOperationStatus(fmt.Sprintf("[red]"+i18n.T("proxy.mode_switch_fail")+"[white]", err))
		return
	}
	d.mutex.Lock()
	if d.configData == nil {
		d.configData = &models.Config{}
	}
	d.configData.Mode = mode
	bus := d.bus
	d.mutex.Unlock()

	if bus != nil {
		bus.Publish(events.TopicProxyModeChanged, events.ProxyModeChangedEvent{Mode: mode})
	}
	d.showOperationStatus(fmt.Sprintf("[green]"+i18n.T("proxy.mode_switched")+"[white]", mode))
	d.updateControlButtons()
}

func (d *DashboardPage) flushFakeIP() {
	if err := api.Client.FlushFakeIPCache(); err != nil {
		d.showOperationStatus(fmt.Sprintf("[red]"+i18n.T("dash.op_fail")+"[white]", err))
		return
	}
	d.showOperationStatus("[green]" + i18n.T("dash.op_fakeip_ok") + "[white]")
}

func (d *DashboardPage) flushDNS() {
	if err := api.Client.FlushDNSCache(); err != nil {
		d.showOperationStatus(fmt.Sprintf("[red]"+i18n.T("dash.op_fail")+"[white]", err))
		return
	}
	d.showOperationStatus("[green]" + i18n.T("dash.op_dns_ok") + "[white]")
}

func (d *DashboardPage) closeAllConnections() {
	if err := api.Client.CloseAllConnections(); err != nil {
		d.showOperationStatus(fmt.Sprintf("[red]"+i18n.T("dash.op_fail")+"[white]", err))
		return
	}
	d.showOperationStatus("[green]" + i18n.T("dash.op_close_all_ok") + "[white]")
	d.updateConnectionsData()
}

func (d *DashboardPage) restartCore() {
	if err := api.Client.RestartCore(); err != nil {
		d.showOperationStatus(fmt.Sprintf("[red]"+i18n.T("dash.op_fail")+"[white]", err))
		return
	}
	d.showOperationStatus("[green]" + i18n.T("dash.op_restart_ok") + "[white]")
}

// toggleAllowLan toggles the Allow LAN setting
func (d *DashboardPage) toggleAllowLan() {
	d.mutex.RLock()
	config := d.configData
	d.mutex.RUnlock()

	if config == nil {
		d.showOperationStatus(i18n.T("dash.no_config_err"))
		return
	}

	d.showOperationStatus(i18n.T("dash.toggling_lan"))

	patch := map[string]interface{}{
		"allow-lan": !config.AllowLan,
	}

	err := api.Client.PatchConfig(patch)
	if err != nil {
		d.showOperationStatus(fmt.Sprintf(i18n.T("dash.lan_toggle_fail"), err))
		log.Printf("Failed to toggle Allow LAN: %v", err)
		return
	}

	status := i18n.T("dash.lan_off_label")
	if !config.AllowLan {
		status = i18n.T("dash.lan_on_label")
	}
	d.showOperationStatus(fmt.Sprintf(i18n.T("dash.lan_toggled"), status))
	log.Printf("Allow LAN toggled to: %v", !config.AllowLan)

	go d.updateProxyStatusData()
}

// toggleTun toggles the TUN mode setting
func (d *DashboardPage) toggleTun() {
	d.mutex.RLock()
	config := d.configData
	d.mutex.RUnlock()

	if config == nil {
		d.showOperationStatus(i18n.T("dash.no_config_err"))
		return
	}

	d.showOperationStatus(i18n.T("dash.toggling_tun"))

	currentTunEnabled := false
	if config.Tun != nil {
		if enable, ok := config.Tun["enable"].(bool); ok {
			currentTunEnabled = enable
		}
	}

	newTunEnabled := !currentTunEnabled
	patch := map[string]interface{}{
		"tun": map[string]interface{}{
			"enable": newTunEnabled,
		},
	}

	err := api.Client.PatchConfig(patch)
	if err != nil {
		d.showOperationStatus(fmt.Sprintf(i18n.T("dash.tun_toggle_fail"), err))
		log.Printf("Failed to toggle TUN: %v", err)
		return
	}

	status := i18n.T("dash.tun_off_label")
	if newTunEnabled {
		status = i18n.T("dash.tun_on_label")
	}
	d.showOperationStatus(fmt.Sprintf(i18n.T("dash.tun_toggled"), status))
	log.Printf("TUN toggled to: %v", newTunEnabled)

	go d.updateProxyStatusData()
}
