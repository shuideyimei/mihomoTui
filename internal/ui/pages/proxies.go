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

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type proxySortMode int

const (
	proxySortDefault proxySortMode = iota
	proxySortDelay
	proxySortName
)

const proxyNodesHeaderRows = 1

// ProxiesPage represents the proxies management page
type ProxiesPage struct {
	*tview.Flex

	// Components
	groupsList    *tview.List
	switchButtons *tview.Flex
	nodesList     *tview.Table
	statusText    *tview.TextView // Simple status display
	searchInput   *tview.InputField
	filterText    string
	sortMode      proxySortMode
	hideTimeout   bool
	delayTestURL  string
	delayTimeout  int

	// Button references for mode switching
	ruleBtn   *tview.Button
	globalBtn *tview.Button
	directBtn *tview.Button

	bus       *events.Bus
	modeUnsub func()

	// Data
	providersData map[string]*models.ProxyProvider
	proxiesData   map[string]*models.Proxy // Flat proxy data from /proxies
	proxyGroups   []*models.Proxy          // Extracted groups
	selectedGroup string
	selectedNode  string
	currentMode   string
	groupDelays   map[string]map[string]int // group name -> node name -> delay

	// Control
	cancel          context.CancelFunc
	autoRefreshCtx  context.Context
	autoRefreshStop context.CancelFunc
	mutex           sync.RWMutex

	// State
	isActive       bool
	isTestingDelay bool
	lastUpdate     time.Time

	// Guards isTestingDelay flag against concurrent reads/writes
	delayMu sync.Mutex

	// Navigation
	focusableComponents []tview.Primitive
	currentFocusIndex   int
	buttonNav           *components.FocusNavigator
	focusableButtons    []*tview.Button
}

// NewProxiesPage creates a new proxies management page
func NewProxiesPage(bus ...*events.Bus) *ProxiesPage {
	page := &ProxiesPage{
		Flex:          tview.NewFlex(),
		providersData: make(map[string]*models.ProxyProvider),
		proxiesData:   make(map[string]*models.Proxy),
		currentMode:   "rule", // Default mode
		delayTestURL:  "http://www.gstatic.com/generate_204",
		delayTimeout:  3000,
	}
	if len(bus) > 0 && bus[0] != nil {
		page.bus = bus[0]
	}

	page.setupLayout()
	page.setupEventHandlers()

	return page
}

// SetDelayTestConfig sets the URL and timeout (ms) used for proxy latency tests.
func (p *ProxiesPage) SetDelayTestConfig(url string, timeout int) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if url != "" {
		p.delayTestURL = url
	}
	if timeout > 0 {
		p.delayTimeout = timeout
	}
}

func (p *ProxiesPage) nodesListTitle() string {
	p.mutex.RLock()
	sortMode := p.sortMode
	hideTimeout := p.hideTimeout
	p.mutex.RUnlock()

	title := i18n.T("proxy.node_list")
	var badges []string
	switch sortMode {
	case proxySortDelay:
		badges = append(badges, i18n.T("proxy.sort_delay"))
	case proxySortName:
		badges = append(badges, i18n.T("proxy.sort_name"))
	}
	if hideTimeout {
		badges = append(badges, i18n.T("proxy.hide_timeout_badge"))
	}
	if len(badges) > 0 {
		return fmt.Sprintf(" %s [%s] ", title, strings.Join(badges, " · "))
	}
	return fmt.Sprintf(" %s ", title)
}

func (p *ProxiesPage) cycleSortMode() {
	p.mutex.Lock()
	p.sortMode = (p.sortMode + 1) % 3
	p.mutex.Unlock()
	p.nodesList.SetTitle(p.nodesListTitle())
	p.updateNodesListContent()
}

func (p *ProxiesPage) toggleHideTimeout() {
	p.mutex.Lock()
	p.hideTimeout = !p.hideTimeout
	hide := p.hideTimeout
	p.mutex.Unlock()
	p.nodesList.SetTitle(p.nodesListTitle())
	p.updateNodesListContent()
	if hide {
		p.showInfo(i18n.T("proxy.hide_timeout_on"))
	} else {
		p.showInfo(i18n.T("proxy.hide_timeout_off"))
	}
}

func (p *ProxiesPage) lookupNodeDelay(name string, nodeLookup map[string]*models.Proxy) (int, bool) {
	p.mutex.RLock()
	selectedGroup := p.selectedGroup
	groupDelays := p.groupDelays
	p.mutex.RUnlock()

	if groupDelays != nil {
		if gd, ok := groupDelays[selectedGroup]; ok {
			if delay, exists := gd[name]; exists {
				return delay, true
			}
		}
	}
	if node, found := nodeLookup[name]; found && len(node.History) > 0 {
		return node.History[len(node.History)-1].Delay, true
	}
	return -1, false
}

// SetBus sets the event bus instance for the proxies page
func (p *ProxiesPage) SetBus(bus *events.Bus) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.bus = bus
}

// Activate initializes the page when it becomes active
func (p *ProxiesPage) Activate() {
	p.Deactivate()

	p.mutex.Lock()
	p.isActive = true
	bus := p.bus
	if p.modeUnsub != nil {
		p.modeUnsub()
		p.modeUnsub = nil
	}
	if bus != nil {
		p.modeUnsub = bus.Subscribe(events.TopicProxyModeChanged, func(ev interface{}) {
			if event, ok := ev.(events.ProxyModeChangedEvent); ok {
				p.mutex.Lock()
				p.currentMode = strings.ToLower(event.Mode)
				p.mutex.Unlock()
				ui.Updater.PostUi(func() {
					p.updateButtonStyles()
				})
			}
		})
	}
	p.mutex.Unlock()

	// Start auto-refresh
	p.startAutoRefresh()

	// Load data in background controlled by autoRefreshCtx
	p.mutex.RLock()
	ctx := p.autoRefreshCtx
	p.mutex.RUnlock()

	go func() {
		p.loadProvidersData()
		p.mutex.RLock()
		active := p.isActive
		p.mutex.RUnlock()
		if !active || (ctx != nil && ctx.Err() != nil) {
			return
		}
		ui.Updater.PostUi(func() {
			p.updateGroupsList()
			p.statusText.SetText(i18n.T("proxy.loaded"))
		})
	}()
}

// Deactivate deactivates the proxies page
func (p *ProxiesPage) Deactivate() {
	p.mutex.Lock()
	p.isActive = false
	if p.modeUnsub != nil {
		p.modeUnsub()
		p.modeUnsub = nil
	}
	p.mutex.Unlock()

	// Stop auto-refresh
	p.stopAutoRefresh()

	// Cancel any ongoing operations
	if p.cancel != nil {
		p.cancel()
		p.cancel = nil
	}
}

// UpdateTexts refreshes all localized labels on the proxies page
func (p *ProxiesPage) UpdateTexts() {
	ui.Updater.PostUi(func() {
		p.SetTitle(fmt.Sprintf(" %s ", i18n.T("proxy.title")))
		if p.statusText != nil {
			p.statusText.SetText(i18n.T("proxy.loaded"))
		}
		if p.searchInput != nil {
			p.searchInput.SetLabel(i18n.T("proxy.search"))
			p.searchInput.SetPlaceholder(i18n.T("proxy.search_placeholder"))
		}
		if p.groupsList != nil {
			p.groupsList.SetTitle(fmt.Sprintf(" %s ", i18n.T("proxy.group_select")))
		}
		if p.nodesList != nil {
			p.nodesList.SetTitle(p.nodesListTitle())
		}
		if p.ruleBtn != nil {
			p.ruleBtn.SetLabel(i18n.T("proxy.mode_rule"))
		}
		if p.globalBtn != nil {
			p.globalBtn.SetLabel(i18n.T("proxy.mode_global"))
		}
		if p.directBtn != nil {
			p.directBtn.SetLabel(i18n.T("proxy.mode_direct"))
		}
		p.updateGroupsList()
		p.updateNodesListContent()
	})
}

// setupLayout sets up the proxies page layout
func (p *ProxiesPage) setupLayout() {
	// Create components
	p.createGroupsList()
	p.createSwitchButtons()
	p.createNodesList()
	p.createStatusText()
	p.createSearchInput()

	// Initialize navigation system
	p.initializeNavigation()

	// Create left panel (groups list + switch buttons + status)
	leftPanel := tview.NewFlex().SetDirection(tview.FlexRow)
	leftPanel.AddItem(p.groupsList, 0, 3, true)
	leftPanel.AddItem(p.switchButtons, 1, 0, false)
	leftPanel.AddItem(p.statusText, 1, 0, false)

	// Create right panel (search input + nodes list)
	rightPanel := tview.NewFlex().SetDirection(tview.FlexRow)
	rightPanel.AddItem(p.searchInput, 1, 0, false)
	rightPanel.AddItem(p.nodesList, 0, 1, false)

	p.SetDirection(tview.FlexRow)
	p.AddItem(components.NewResponsiveSplit(leftPanel, rightPanel, 96, 1, 2), 0, 1, true)

	p.SetBorder(false)
	p.SetTitle(fmt.Sprintf(" %s ", i18n.T("proxy.title")))
}

// createStatusText creates the status display
func (p *ProxiesPage) createStatusText() {
	p.statusText = tview.NewTextView()
	components.StyleStatusLine(p.statusText)
	p.statusText.SetText(i18n.T("proxy.loading"))
}

// createSearchInput creates the search input for filtering nodes
func (p *ProxiesPage) createSearchInput() {
	p.searchInput = tview.NewInputField()
	p.searchInput.SetFieldBackgroundColor(ui.ThemeInputBg)
	p.searchInput.SetLabel(i18n.T("proxy.search"))
	p.searchInput.SetPlaceholder(i18n.T("proxy.search_placeholder"))
	p.searchInput.SetChangedFunc(func(text string) {
		p.filterText = text
		p.updateNodesListContent()
		if text == "" {
			p.statusText.SetText(i18n.T("proxy.loaded"))
		}
	})
	p.searchInput.SetFieldWidth(0)
	p.searchInput.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEsc:
			p.searchInput.SetText("")
			p.filterText = ""
			p.updateNodesListContent()
			p.focusNodesList()
			return nil
		case tcell.KeyEnter, tcell.KeyDown:
			p.focusNodesList()
			return nil
		}
		return event
	})
}

// createGroupsList creates the proxy groups list
func (p *ProxiesPage) createGroupsList() {
	p.groupsList = tview.NewList()
	p.groupsList.SetBorder(true)
	p.groupsList.SetTitle(fmt.Sprintf(" %s ", i18n.T("proxy.group_select")))
	components.StyleSelectableList(p.groupsList)
}

// createSwitchButtons creates the mode switch buttons
func (p *ProxiesPage) createSwitchButtons() {
	p.switchButtons = tview.NewFlex()
	components.StyleActionBar(p.switchButtons)

	// Create buttons for rule, global, direct modes
	p.ruleBtn = tview.NewButton(i18n.T("proxy.mode_rule"))
	p.globalBtn = tview.NewButton(i18n.T("proxy.mode_global"))
	p.directBtn = tview.NewButton(i18n.T("proxy.mode_direct"))

	// Initialize button navigation
	p.focusableButtons = []*tview.Button{p.ruleBtn, p.globalBtn, p.directBtn}
	p.buttonNav = components.NewFocusNavigator()
	p.buttonNav.SetComponents([]tview.Primitive{
		p.ruleBtn, p.globalBtn, p.directBtn,
	})

	// Set initial button styles
	p.updateButtonStyles()

	// Gray background, no light blue
	components.StyleButton(p.ruleBtn, components.ButtonNormal)
	components.StyleButton(p.globalBtn, components.ButtonNormal)
	components.StyleButton(p.directBtn, components.ButtonNormal)

	// Add button click handlers for mode switching
	p.ruleBtn.SetSelectedFunc(func() {
		p.switchMode("rule")
	})
	p.globalBtn.SetSelectedFunc(func() {
		p.switchMode("global")
	})
	p.directBtn.SetSelectedFunc(func() {
		p.switchMode("direct")
	})

	p.switchButtons.AddItem(p.ruleBtn, 0, 1, false)
	p.switchButtons.AddItem(p.globalBtn, 0, 1, false)
	p.switchButtons.AddItem(p.directBtn, 0, 1, false)

	// Set up input capture for button navigation
	p.switchButtons.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyLeft:
			p.buttonNav.Prev()
			return nil
		case tcell.KeyRight:
			p.buttonNav.Next()
			return nil
		}
		return event
	})
}

// updateButtonStyles updates button labels based on current mode
func (p *ProxiesPage) updateButtonStyles() {
	p.mutex.RLock()
	mode := p.currentMode
	p.mutex.RUnlock()

	// Use plain text with ▶ indicator on active mode
	rLabel := i18n.T("proxy.mode_rule")
	gLabel := i18n.T("proxy.mode_global")
	dLabel := i18n.T("proxy.mode_direct")

	switch mode {
	case "rule":
		rLabel = "▶ Rule"
	case "global":
		gLabel = "▶ Global"
	case "direct":
		dLabel = "▶ Direct"
	}

	p.ruleBtn.SetLabel(rLabel)
	p.globalBtn.SetLabel(gLabel)
	p.directBtn.SetLabel(dLabel)
}

// createNodesList creates the proxy nodes table
func (p *ProxiesPage) createNodesList() {
	p.nodesList = tview.NewTable().SetFixed(1, 0)
	p.nodesList.SetBorder(true)
	p.nodesList.SetTitle(fmt.Sprintf(" %s ", i18n.T("proxy.node_list")))
	components.StyleFocusBorder(p.nodesList)
	p.nodesList.SetSelectable(true, false)

	// Set table headers
	headers := []string{i18n.T("proxy.node_name"), i18n.T("proxy.node_type"), i18n.T("proxy.node_delay"), i18n.T("proxy.node_status")}
	for i, header := range headers {
		cell := tview.NewTableCell(header).
			SetTextColor(tcell.ColorGray).
			SetAlign(tview.AlignCenter).
			SetSelectable(false)
		p.nodesList.SetCell(0, i, cell)
	}
}

// setupEventHandlers sets up event handlers
func (p *ProxiesPage) setupEventHandlers() {
	// Groups list selection handler
	p.groupsList.SetChangedFunc(func(index int, mainText, secondaryText string, shortcut rune) {
		p.mutex.RLock()
		if index >= 0 && index < len(p.proxyGroups) && p.proxyGroups[index] != nil {
			p.selectedGroup = p.proxyGroups[index].Name
		} else {
			p.selectedGroup = extractGroupName(mainText)
		}
		p.mutex.RUnlock()
		p.updateNodesListContent()
	})

	// Groups list input handler
	p.groupsList.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyRight:
			p.focusNodesList()
			return nil
		case tcell.KeyCtrlR:
			p.Refresh()
			return nil
		}
		switch event.Rune() {
		case 'l', 'L':
			p.focusNodesList()
			return nil
		case '/':
			p.currentFocusIndex = 2
			ui.Updater.SetFocus(p.searchInput)
			return nil
		}
		return event
	})

	// Nodes table selection handler
	p.nodesList.SetSelectionChangedFunc(func(row, column int) {
		if row > 0 { // Skip header row
			cell := p.nodesList.GetCell(row, 0)
			if cell != nil {
				// Get the clean node name from reference or text
				if ref := cell.GetReference(); ref != nil {
					if nodeName, ok := ref.(string); ok {
						p.selectedNode = nodeName
					} else {
						p.selectedNode = strings.TrimPrefix(cell.Text, "✓ ")
					}
				} else {
					p.selectedNode = strings.TrimPrefix(cell.Text, "✓ ")
				}
			}
		}
	})

	// Nodes table input handler
	p.nodesList.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyLeft:
			p.focusGroupsList()
			return nil
		case tcell.KeyEnter:
			p.selectCurrentNode()
			return nil
		case tcell.KeyCtrlR:
			p.Refresh()
			return nil
		}

		switch event.Rune() {
		case 'h', 'H':
			p.focusGroupsList()
			return nil
		case '/':
			p.currentFocusIndex = 2
			ui.Updater.SetFocus(p.searchInput)
			return nil
		case 's', 'S':
			p.cycleSortMode()
			return nil
		case 'u', 'U':
			p.toggleHideTimeout()
			return nil
		case ' ':
			p.testGroupDelay()
			return nil
		case 'r', 'R':
			p.testSelectedNodeDelay()
			return nil
		}

		return event
	})
}

// loadProvidersData loads data from /providers/proxies and /proxies APIs
func (p *ProxiesPage) loadProvidersData() {
	providers, pErr := api.Client.GetProviders()
	proxies, xErr := api.Client.GetProxies()

	p.mutex.Lock()
	if providers != nil {
		p.providersData = providers.Providers
		log.Printf("Loaded %d providers", len(providers.Providers))
	} else if pErr != nil {
		log.Printf("Failed to get providers: %v", pErr)
	}
	if proxies != nil {
		p.proxiesData = proxies
		log.Printf("Loaded %d proxies", len(proxies))
	} else if xErr != nil {
		log.Printf("Failed to get proxies: %v", xErr)
	}
	p.lastUpdate = time.Now()
	p.mutex.Unlock()
}

// extractGroups returns groups from /proxies API only.
func (p *ProxiesPage) extractGroups() []*models.Proxy {
	p.mutex.RLock()
	defer p.mutex.RUnlock()

	var groups []*models.Proxy
	seen := make(map[string]bool)

	for name, proxy := range p.proxiesData {
		if proxy == nil || name == "" || seen[name] {
			continue
		}
		if len(proxy.All) > 0 || proxy.Now != "" {
			seen[name] = true
			if proxy.Name == "" {
				proxy.Name = name
			}
			groups = append(groups, proxy)
		}
	}

	return groups
}

// sortGroups sorts groups: "Proxy" first, "Auto" second, "GLOBAL" third, rest alphabetically
func (p *ProxiesPage) sortGroups(groups []*models.Proxy) []*models.Proxy {
	sort.SliceStable(groups, func(i, j int) bool {
		ni, nj := groups[i].Name, groups[j].Name
		if ni == "Proxy" {
			return true
		}
		if nj == "Proxy" {
			return false
		}
		if ni == "Auto" {
			return true
		}
		if nj == "Auto" {
			return false
		}
		if ni == "GLOBAL" {
			return true
		}
		if nj == "GLOBAL" {
			return false
		}
		return ni < nj
	})
	return groups
}

// updateGroupsList updates the groups list
func (p *ProxiesPage) updateGroupsList() {
	groups := p.extractGroups()
	groups = p.sortGroups(groups)
	previousGroup := p.selectedGroup
	itemOffset, horizontalOffset := p.groupsList.GetOffset()

	p.mutex.Lock()
	p.proxyGroups = groups
	p.mutex.Unlock()

	p.groupsList.Clear()

	for _, group := range groups {
		secondaryText := ""
		if group.Now != "" {
			secondaryText = fmt.Sprintf(i18n.T("proxy.current"), ui.StripFlagEmoji(group.Now))
		}

		mainText := fmt.Sprintf("[%s] %s", group.Type, ui.StripFlagEmoji(group.Name))
		p.groupsList.AddItem(mainText, secondaryText, 0, nil)
	}

	if len(groups) > 0 {
		selectedIndex := 0
		for i, group := range groups {
			if group != nil && sameProxyName(group.Name, previousGroup) {
				selectedIndex = i
				break
			}
		}
		if itemOffset > selectedIndex {
			selectedIndex = itemOffset
			if selectedIndex >= len(groups) {
				selectedIndex = len(groups) - 1
			}
		}
		p.selectedGroup = groups[selectedIndex].Name
		p.groupsList.SetCurrentItem(selectedIndex)
		p.groupsList.SetOffset(itemOffset, horizontalOffset)
		p.updateNodesListContent()
	} else {
		p.selectedGroup = ""
		p.selectedNode = ""
		p.nodesList.Clear()
	}
}

func (p *ProxiesPage) updateCurrentGroupListItem() {
	p.mutex.RLock()
	defer p.mutex.RUnlock()

	for index, group := range p.proxyGroups {
		if group == nil || !sameProxyName(group.Name, p.selectedGroup) {
			continue
		}

		secondaryText := ""
		if group.Now != "" {
			secondaryText = fmt.Sprintf(i18n.T("proxy.current"), ui.StripFlagEmoji(group.Now))
		}

		mainText, _ := p.groupsList.GetItemText(index)
		p.groupsList.SetItemText(index, mainText, secondaryText)
		return
	}
}

// extractGroupName strips the type prefix from displayed group name
func extractGroupName(mainText string) string {
	idx := strings.Index(mainText, "] ")
	if idx >= 0 {
		return mainText[idx+2:]
	}
	return mainText
}

func sameProxyName(left, right string) bool {
	if left == right {
		return true
	}
	return ui.StripFlagEmoji(left) == ui.StripFlagEmoji(right)
}

// updateNodesListContent updates the nodes list content from the selected group's All list
func (p *ProxiesPage) updateNodesListContent() {
	if p.selectedGroup == "" {
		return
	}

	// Find the selected group in proxyGroups
	var selectedGroupProxy *models.Proxy
	p.mutex.RLock()
	for _, g := range p.proxyGroups {
		if g != nil && sameProxyName(g.Name, p.selectedGroup) {
			selectedGroupProxy = g
			break
		}
	}
	p.mutex.RUnlock()

	if selectedGroupProxy == nil {
		return
	}

	rowOffset, columnOffset := p.nodesList.GetOffset()
	previousNode := p.selectedNode
	if row, _ := p.nodesList.GetSelection(); row > 0 {
		if cell := p.nodesList.GetCell(row, 0); cell != nil {
			if ref := cell.GetReference(); ref != nil {
				if nodeName, ok := ref.(string); ok {
					previousNode = nodeName
				}
			}
		}
	}

	p.nodesList.Clear()

	// Re-add headers
	headers := []string{i18n.T("proxy.node_name"), i18n.T("proxy.node_type"), i18n.T("proxy.node_delay"), i18n.T("proxy.node_status")}
	for i, header := range headers {
		cell := tview.NewTableCell(header).
			SetTextColor(tcell.ColorGray).
			SetAlign(tview.AlignCenter).
			SetSelectable(false)
		p.nodesList.SetCell(0, i, cell)
	}

	allNodes := append([]string(nil), selectedGroupProxy.All...)

	// Build node lookup from all providers
	nodeLookup := p.buildNodeLookup()

	p.mutex.RLock()
	sortMode := p.sortMode
	hideTimeout := p.hideTimeout
	p.mutex.RUnlock()

	// Optionally filter out known timed-out nodes (delay == 0)
	if hideTimeout {
		filtered := make([]string, 0, len(allNodes))
		for _, name := range allNodes {
			if delay, tested := p.lookupNodeDelay(name, nodeLookup); tested && delay == 0 {
				continue
			}
			filtered = append(filtered, name)
		}
		allNodes = filtered
	}

	// Sort nodes according to active sort mode
	switch sortMode {
	case proxySortDelay:
		sort.SliceStable(allNodes, func(i, j int) bool {
			di, ti := p.lookupNodeDelay(allNodes[i], nodeLookup)
			dj, tj := p.lookupNodeDelay(allNodes[j], nodeLookup)
			rank := func(delay int, tested bool) int {
				if tested && delay > 0 {
					return delay
				}
				if tested && delay == 0 {
					return 1_000_000 // timeout last
				}
				return 500_000 // untested after tested
			}
			return rank(di, ti) < rank(dj, tj)
		})
	case proxySortName:
		sort.SliceStable(allNodes, func(i, j int) bool {
			return strings.ToLower(ui.StripFlagEmoji(allNodes[i])) < strings.ToLower(ui.StripFlagEmoji(allNodes[j]))
		})
	}

	// If still no nodes, show empty state
	if len(allNodes) == 0 {
		emptyCell := tview.NewTableCell(i18n.T("proxy.no_nodes")).SetTextColor(tcell.ColorGray).SetAlign(tview.AlignCenter)
		p.nodesList.SetCell(1, 0, emptyCell)
		p.nodesList.SetCell(1, 1, tview.NewTableCell("-").SetTextColor(tcell.ColorGray).SetAlign(tview.AlignCenter))
		p.nodesList.SetCell(1, 2, tview.NewTableCell("-").SetTextColor(tcell.ColorGray).SetAlign(tview.AlignCenter))
		p.nodesList.SetCell(1, 3, tview.NewTableCell("-").SetTextColor(tcell.ColorGray).SetAlign(tview.AlignCenter))
		p.nodesList.SetOffset(rowOffset, columnOffset)
		return
	}

	// Display each entry in the group's All list
	row := 1
	firstNode := ""
	selectedRow := 0
	for _, name := range allNodes {
		// Filter by search text (case-insensitive), matching name, type, and status
		if p.filterText != "" {
			matchType := "-"
			matchStatus := "-"
			if node, found := nodeLookup[name]; found {
				matchType = strings.ToUpper(node.Type)
				if node.UDP {
					matchStatus = "OK"
				} else {
					matchStatus = "TCP"
				}
			}
			switch name {
			case "DIRECT":
				matchType = "DIRECT"
			case "REJECT", "REJECT-DROP", "REJECT-TLS":
				matchType = name
			}
			searchTarget := name + matchType + matchStatus
			if !strings.Contains(strings.ToLower(searchTarget), strings.ToLower(p.filterText)) {
				continue
			}
		}

		if firstNode == "" {
			firstNode = name
		}
		if sameProxyName(name, previousNode) {
			selectedRow = row
		}

		// Name cell
		nameText := ui.StripFlagEmoji(name)
		nameColor := ui.ThemeTextColor
		if name == selectedGroupProxy.Now {
			nameText = "✓ " + ui.StripFlagEmoji(name)
			nameColor = ui.ThemeActiveColor
		}

		nameCell := tview.NewTableCell(nameText).SetTextColor(nameColor)
		nameCell.SetReference(name)
		p.nodesList.SetCell(row, 0, nameCell)

		// Type cell
		typeText := "-"
		typeColor := ui.ThemeMutedTextColor
		switch name {
		case "DIRECT":
			typeText = "DIRECT"
			typeColor = ui.ThemeTextColor
		case "REJECT", "REJECT-DROP", "REJECT-TLS":
			typeText = name
		default:
			if node, found := nodeLookup[name]; found {
				typeText = strings.ToUpper(node.Type)
				typeColor = ui.ThemeMutedTextColor
			}
		}

		typeCell := tview.NewTableCell(typeText).
			SetTextColor(typeColor).
			SetAlign(tview.AlignCenter)
		p.nodesList.SetCell(row, 1, typeCell)

		// Delay cell — semantic theme coloring: good <150ms, warn <400ms, bad >=400ms
		delayText := "-"
		delayColor := tcell.ColorGray
		if delay, tested := p.lookupNodeDelay(name, nodeLookup); tested {
			if delay > 0 {
				delayText = fmt.Sprintf("%dms", delay)
				delayColor = ui.DelayColor(delay)
			} else {
				delayText = i18n.T("proxy.delay_timeout")
				delayColor = ui.DelayColor(0)
			}
		}

		delayCell := tview.NewTableCell(delayText).
			SetTextColor(delayColor).
			SetAlign(tview.AlignCenter)
		p.nodesList.SetCell(row, 2, delayCell)

		// Status cell — minimal
		statusText := "-"
		statusColor := ui.ThemeMutedTextColor
		switch name {
		case "DIRECT", "REJECT", "REJECT-DROP", "REJECT-TLS":
			statusText = "-"
		default:
			if node, found := nodeLookup[name]; found {
				if node.UDP {
					statusText = "OK"
					statusColor = ui.ThemeTextColor
				} else {
					statusText = "TCP"
				}
			}
		}

		statusCell := tview.NewTableCell(statusText).
			SetTextColor(statusColor).
			SetAlign(tview.AlignCenter)
		p.nodesList.SetCell(row, 3, statusCell)
		row++
	}

	visibleNodes := row - 1
	if p.filterText != "" {
		p.statusText.SetText(fmt.Sprintf(i18n.T("proxy.search_results"), visibleNodes, len(allNodes)))
		if visibleNodes == 0 {
			emptyCell := tview.NewTableCell(i18n.T("proxy.no_matches")).
				SetTextColor(tcell.ColorGray).
				SetAlign(tview.AlignCenter).
				SetSelectable(false)
			p.nodesList.SetCell(1, 0, emptyCell)
			for column := 1; column < len(headers); column++ {
				p.nodesList.SetCell(1, column, tview.NewTableCell("-").
					SetTextColor(tcell.ColorGray).
					SetAlign(tview.AlignCenter).
					SetSelectable(false))
			}
		}
	}

	// Select first node
	if row > 1 {
		if selectedRow == 0 {
			selectedRow = 1
			p.selectedNode = firstNode
		}
		firstVisibleRow := proxyNodesHeaderRows + rowOffset
		if firstVisibleRow > selectedRow {
			selectedRow = firstVisibleRow
			if selectedRow >= row {
				selectedRow = row - 1
			}
		}
		p.nodesList.Select(selectedRow, 0)
		p.nodesList.SetOffset(rowOffset, columnOffset)
	}
}

// buildNodeLookup builds a lookup map of proxy name to proxy data across all providers and flat proxies
func (p *ProxiesPage) buildNodeLookup() map[string]*models.Proxy {
	p.mutex.RLock()
	defer p.mutex.RUnlock()

	lookup := make(map[string]*models.Proxy)

	// Collect nodes from providers
	for _, provider := range p.providersData {
		if provider == nil {
			continue
		}
		for _, proxy := range provider.Proxies {
			if proxy != nil && len(proxy.All) == 0 {
				// Only include actual nodes (not groups, which have All)
				lookup[proxy.Name] = proxy
			}
		}
	}

	// Also collect nodes from flat /proxies data if not already found
	for name, proxy := range p.proxiesData {
		if proxy != nil && len(proxy.All) == 0 {
			if _, exists := lookup[name]; !exists {
				lookup[name] = proxy
			}
		}
	}

	return lookup
}

// switchMode switches the proxy mode
func (p *ProxiesPage) switchMode(mode string) {
	if p.currentMode == mode {
		return // Already in this mode
	}

	p.showInfo(fmt.Sprintf(i18n.T("proxy.switching_mode"), mode))

	go func() {
		// Verify client connectivity by getting config
		if _, err := api.Client.GetConfig(); err != nil {
			p.showError(fmt.Sprintf(i18n.T("proxy.fetch_fail"), err))
			return
		}

		patch := map[string]interface{}{
			"mode": mode,
		}
		err := api.Client.PatchConfig(patch)
		if err != nil {
			p.showError(fmt.Sprintf(i18n.T("proxy.mode_switch_fail"), err))
			return
		}

		// Update local state
		p.mutex.Lock()
		p.currentMode = mode
		bus := p.bus
		p.mutex.Unlock()

		// Publish mode change event
		if bus != nil {
			bus.Publish(events.TopicProxyModeChanged, events.ProxyModeChangedEvent{
				Mode: mode,
			})
		}

		// Update button colors
		ui.Updater.PostUi(func() {
			p.updateButtonStyles()
		})

		p.showSuccess(fmt.Sprintf(i18n.T("proxy.mode_switched"), mode))
		log.Printf("Switched to mode: %s", mode)
	}()
}

// selectCurrentNode selects the currently highlighted node
func (p *ProxiesPage) selectCurrentNode() {
	if p.selectedGroup == "" || p.selectedNode == "" {
		return
	}

	go func() {
		err := api.Client.SelectProxy(p.selectedGroup, p.selectedNode)
		if err != nil {
			p.showError(fmt.Sprintf(i18n.T("proxy.switching_proxy"), err))
			return
		}

		p.showSuccess(fmt.Sprintf(i18n.T("proxy.switched_proxy"), p.selectedNode))

		// Update current selection in proxyGroups
		p.mutex.Lock()
		for _, g := range p.proxyGroups {
			if g != nil && sameProxyName(g.Name, p.selectedGroup) {
				g.Now = p.selectedNode
				break
			}
		}
		p.mutex.Unlock()

		// Update UI to reflect the change
		ui.Updater.PostUi(func() {
			p.updateCurrentGroupListItem()
			p.updateNodesListContent()
		})
	}()
}

// testGroupDelay tests the delay of all nodes in the selected group
func (p *ProxiesPage) testGroupDelay() {
	p.delayMu.Lock()
	if p.selectedGroup == "" || p.isTestingDelay {
		p.delayMu.Unlock()
		return
	}

	p.isTestingDelay = true
	p.delayMu.Unlock()
	p.showInfo(i18n.T("proxy.testing_delay_group"))

	go func() {
		defer func() {
			p.delayMu.Lock()
			p.isTestingDelay = false
			p.delayMu.Unlock()
		}()

		p.mutex.RLock()
		testURL := p.delayTestURL
		timeout := p.delayTimeout
		p.mutex.RUnlock()
		if testURL == "" {
			testURL = "http://www.gstatic.com/generate_204"
		}
		if timeout <= 0 {
			timeout = 3000
		}

		delays, err := api.Client.TestGroupDelay(p.selectedGroup, testURL, timeout)
		if err != nil {
			p.showError(fmt.Sprintf(i18n.T("proxy.delay_test_fail"), err))
			return
		}

		p.showSuccess(i18n.T("proxy.delay_done"))

		// Store delays and update UI
		p.mutex.Lock()
		if p.groupDelays == nil {
			p.groupDelays = make(map[string]map[string]int)
		}
		p.groupDelays[p.selectedGroup] = delays
		p.mutex.Unlock()

		ui.Updater.PostUi(func() {
			p.updateNodesListContent()
		})
	}()
}

// testSelectedNodeDelay tests delay for the selected node using R shortcut
func (p *ProxiesPage) testSelectedNodeDelay() {
	p.delayMu.Lock()
	if p.selectedNode == "" || p.isTestingDelay {
		p.delayMu.Unlock()
		return
	}

	p.isTestingDelay = true
	p.delayMu.Unlock()
	p.showInfo(fmt.Sprintf(i18n.T("proxy.testing_delay_node"), p.selectedNode))

	go func() {
		defer func() {
			p.delayMu.Lock()
			p.isTestingDelay = false
			p.delayMu.Unlock()
		}()

		p.mutex.RLock()
		testURL := p.delayTestURL
		timeout := p.delayTimeout
		p.mutex.RUnlock()
		if testURL == "" {
			testURL = "http://www.gstatic.com/generate_204"
		}
		if timeout <= 0 {
			timeout = 5000
		}

		delay, err := api.Client.TestProxyDelay(p.selectedNode, testURL, timeout)
		if err != nil {
			p.showError(fmt.Sprintf(i18n.T("proxy.delay_test_fail"), err))
			return
		}

		if delay > 0 {
			p.showSuccess(fmt.Sprintf(i18n.T("proxy.delay_result"), p.selectedNode, delay))

			// Update delay in data structure directly
			p.mutex.Lock()
			// Update in groupDelays for the selected group
			if p.groupDelays == nil {
				p.groupDelays = make(map[string]map[string]int)
			}
			if p.groupDelays[p.selectedGroup] == nil {
				p.groupDelays[p.selectedGroup] = make(map[string]int)
			}
			p.groupDelays[p.selectedGroup][p.selectedNode] = delay

			// Also update in node history for persistence
			for _, provider := range p.providersData {
				for _, proxy := range provider.Proxies {
					if proxy != nil && proxy.Name == p.selectedNode {
						newHistory := models.ProxyHistory{
							Time:  time.Now(),
							Delay: delay,
						}
						proxy.History = append(proxy.History, newHistory)
						if len(proxy.History) > 10 {
							proxy.History = proxy.History[len(proxy.History)-10:]
						}
						break
					}
				}
			}
			p.mutex.Unlock()

			ui.Updater.PostUi(func() {
				p.updateNodesListContent()
			})
		} else {
			p.showError(fmt.Sprintf(i18n.T("proxy.delay_timeout_msg"), p.selectedNode))
		}
	}()
}

// Refresh refreshes the proxies data
func (p *ProxiesPage) Refresh() {
	if !p.isActive {
		return
	}

	p.showInfo(i18n.T("proxy.refreshing"))
	p.loadProvidersData()

	ui.Updater.PostUi(func() {
		p.updateGroupsList()
	})
}

// startAutoRefresh starts periodic data refresh every 10 seconds
func (p *ProxiesPage) startAutoRefresh() {
	p.stopAutoRefresh() // Stop existing refresh first

	p.mutex.Lock()
	if !p.isActive {
		p.mutex.Unlock()
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	p.autoRefreshCtx = ctx
	p.autoRefreshStop = cancel
	p.mutex.Unlock()

	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				p.mutex.RLock()
				active := p.isActive
				p.mutex.RUnlock()
				if !active || ctx.Err() != nil {
					return
				}

				// Reload provider data silently
				p.loadProvidersData()

				p.mutex.RLock()
				active = p.isActive
				p.mutex.RUnlock()
				if !active || ctx.Err() != nil {
					return
				}

				// Update UI with new data
				ui.Updater.PostUi(func() {
					p.updateGroupsList()
					if p.selectedGroup != "" {
						p.updateNodesListContent()
					}
				})
			}
		}
	}()
}

// stopAutoRefresh stops the periodic refresh
func (p *ProxiesPage) stopAutoRefresh() {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if p.autoRefreshStop != nil {
		p.autoRefreshStop()
		p.autoRefreshStop = nil
	}
}

// Stop stops all background processes
func (p *ProxiesPage) Stop() {
	p.Deactivate()
}

// showError shows an error message
func (p *ProxiesPage) showError(message string) {
	log.Printf("Error: %s", message)
	if p.statusText != nil {
		ui.Updater.PostUi(func() {
			p.statusText.SetText(fmt.Sprintf("[red]%s[white] %s", i18n.T("common.error"), message))
		})
	}
}

// showSuccess shows a success message
func (p *ProxiesPage) showSuccess(message string) {
	log.Printf("Success: %s", message)
	if p.statusText != nil {
		ui.Updater.PostUi(func() {
			p.statusText.SetText(fmt.Sprintf("[green]%s[white] %s", i18n.T("common.success"), message))
		})
	}
}

// showInfo shows an info message
func (p *ProxiesPage) showInfo(message string) {
	log.Printf("Info: %s", message)
	if p.statusText != nil {
		ui.Updater.PostUi(func() {
			p.statusText.SetText(fmt.Sprintf("[yellow]%s[white] %s", i18n.T("common.info"), message))
		})
	}
}

// GetInputCapture returns the input capture function for keyboard shortcuts
func (p *ProxiesPage) GetInputCapture() func(event *tcell.EventKey) *tcell.EventKey {
	return func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyCtrlR:
			p.Refresh()
			return nil
		}

		switch event.Rune() {
		case 'r', 'R':
			p.testSelectedNodeDelay()
			return nil
		}

		return event
	}
}

// Navigation methods

// initializeNavigation initializes the navigation system
func (p *ProxiesPage) initializeNavigation() {
	// Set up focusable components array
	p.focusableComponents = []tview.Primitive{p.groupsList, p.switchButtons, p.searchInput, p.nodesList}
	p.currentFocusIndex = 0
	p.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyBacktab || (event.Key() == tcell.KeyTAB && event.Modifiers()&tcell.ModShift != 0) {
			p.switchToPrevComponent()
			return nil
		}
		if event.Key() == tcell.KeyTAB {
			p.switchToNextComponent()
			return nil
		}
		if event.Key() == tcell.KeyCtrlR {
			p.Refresh()
			return nil
		}

		// Do not hijack printable shortcut keys while typing in the search box.
		if p.searchInput != nil && p.searchInput.HasFocus() {
			return event
		}

		switch event.Rune() {
		case '/':
			p.currentFocusIndex = 2
			ui.Updater.SetFocus(p.searchInput)
			return nil
		case 'h', 'H':
			if p.nodesList != nil && p.nodesList.HasFocus() {
				p.focusGroupsList()
			} else {
				p.showInfo(i18n.T("proxy.info_tab_hint"))
			}
			return nil
		case 'r', 'R':
			p.testSelectedNodeDelay()
			return nil
		case 's', 'S':
			p.cycleSortMode()
			return nil
		case 'u', 'U':
			p.toggleHideTimeout()
			return nil
		}
		return event
	})
}

// switchToNextComponent switches focus to the next component
func (p *ProxiesPage) switchToNextComponent() {
	if len(p.focusableComponents) == 0 {
		return
	}

	p.currentFocusIndex = (p.currentFocusIndex + 1) % len(p.focusableComponents)
	ui.Updater.SetFocus(p.focusableComponents[p.currentFocusIndex])

	// If switching to switchButtons, focus the current button
	if p.currentFocusIndex == 1 && len(p.focusableButtons) > 0 {
		ui.Updater.SetFocus(p.focusableButtons[p.buttonNav.Index()])
	}
}

// switchToPrevComponent switches focus to the previous component
func (p *ProxiesPage) switchToPrevComponent() {
	if len(p.focusableComponents) == 0 {
		return
	}

	p.currentFocusIndex = (p.currentFocusIndex - 1 + len(p.focusableComponents)) % len(p.focusableComponents)
	ui.Updater.SetFocus(p.focusableComponents[p.currentFocusIndex])

	// If switching to switchButtons, focus the current button
	if p.currentFocusIndex == 1 && len(p.focusableButtons) > 0 {
		ui.Updater.SetFocus(p.focusableButtons[p.buttonNav.Index()])
	}
}

// focusGroupsList focuses the groups list
func (p *ProxiesPage) focusGroupsList() {
	p.currentFocusIndex = 0
	ui.Updater.SetFocus(p.groupsList)
}

// focusNodesList focuses the nodes list
func (p *ProxiesPage) focusNodesList() {
	p.currentFocusIndex = 3
	ui.Updater.SetFocus(p.nodesList)
}

// ApplyTheme reapplies theme colors across all proxies page widgets.
func (p *ProxiesPage) ApplyTheme() {
	components.ApplyThemeTree(p.Flex)
	if p.groupsList != nil {
		components.StyleSelectableList(p.groupsList)
	}
	if p.searchInput != nil {
		components.StyleInputField(p.searchInput)
	}
	if p.statusText != nil {
		components.StyleStatusLine(p.statusText)
	}
	p.updateNodesListContent()
}
