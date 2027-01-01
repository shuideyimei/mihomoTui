package ruleproviders

import (
	"fmt"
	"log"
	"strings"
	"sync"

	"mihomoTui/internal/i18n"
	"mihomoTui/internal/models"
	"mihomoTui/internal/repository"
	"mihomoTui/internal/service"
	"mihomoTui/internal/ui"
	"mihomoTui/internal/ui/components"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"gopkg.in/yaml.v3"
)

// QuickPreset is a pre-configured rule-provider from Loyalsoldier/clash-rules
type QuickPreset struct {
	Name     string
	URL      string
	Behavior string
	Target   string
}

var quickPresets = []QuickPreset{
	{Name: "reject", URL: "https://raw.githubusercontent.com/Loyalsoldier/clash-rules/release/reject.txt", Behavior: "domain", Target: "REJECT"},
	{Name: "proxy", URL: "https://raw.githubusercontent.com/Loyalsoldier/clash-rules/release/proxy.txt", Behavior: "domain", Target: "PROXY"},
	{Name: "direct", URL: "https://raw.githubusercontent.com/Loyalsoldier/clash-rules/release/direct.txt", Behavior: "domain", Target: "DIRECT"},
	{Name: "private", URL: "https://raw.githubusercontent.com/Loyalsoldier/clash-rules/release/private.txt", Behavior: "domain", Target: "DIRECT"},
	{Name: "icloud", URL: "https://raw.githubusercontent.com/Loyalsoldier/clash-rules/release/icloud.txt", Behavior: "domain", Target: "DIRECT"},
	{Name: "apple", URL: "https://raw.githubusercontent.com/Loyalsoldier/clash-rules/release/apple.txt", Behavior: "domain", Target: "DIRECT"},
	{Name: "google", URL: "https://raw.githubusercontent.com/Loyalsoldier/clash-rules/release/google.txt", Behavior: "domain", Target: "PROXY"},
	{Name: "gfw", URL: "https://raw.githubusercontent.com/Loyalsoldier/clash-rules/release/gfw.txt", Behavior: "domain", Target: "PROXY"},
	{Name: "tld-not-cn", URL: "https://raw.githubusercontent.com/Loyalsoldier/clash-rules/release/tld-not-cn.txt", Behavior: "domain", Target: "PROXY"},
	{Name: "telegramcidr", URL: "https://raw.githubusercontent.com/Loyalsoldier/clash-rules/release/telegramcidr.txt", Behavior: "ipcidr", Target: "PROXY"},
	{Name: "cncidr", URL: "https://raw.githubusercontent.com/Loyalsoldier/clash-rules/release/cncidr.txt", Behavior: "ipcidr", Target: "DIRECT"},
	{Name: "lancidr", URL: "https://raw.githubusercontent.com/Loyalsoldier/clash-rules/release/lancidr.txt", Behavior: "ipcidr", Target: "DIRECT"},
	{Name: "applications", URL: "https://raw.githubusercontent.com/Loyalsoldier/clash-rules/release/applications.txt", Behavior: "classical", Target: "DIRECT"},
}

type Page struct {
	*tview.Flex

	providerService *service.ProviderService
	providers       []models.RuleProviderEntry

	subList    *tview.List
	detailView *tview.TextView
	actionBar  *tview.Flex
	status     *tview.TextView

	importForm     *tview.Form
	nameInput      *tview.InputField
	urlInput       *tview.InputField
	behaviorSelect *tview.DropDown
	intervalInput  *tview.InputField

	selectedIndex int
	showInput     bool
	importing     bool
	mu            sync.Mutex

	pasteTextArea   *tview.TextArea
	pasteImportForm *tview.Flex
}

// ApplyTheme reapplies the active theme palette to the rule providers page.
func (p *Page) ApplyTheme() {
	components.ApplyThemeTree(p.Flex)
	if p.importForm != nil {
		components.ApplyThemeTree(p.importForm)
	}
	if p.pasteImportForm != nil {
		components.ApplyThemeTree(p.pasteImportForm)
	}
	if p.subList != nil {
		components.StyleSelectableList(p.subList)
	}
	if p.status != nil {
		components.StyleStatusLine(p.status)
	}
}

func NewPage(providerService ...*service.ProviderService) *Page {
	var svc *service.ProviderService
	if len(providerService) > 0 {
		svc = providerService[0]
	}
	page := &Page{
		Flex:            tview.NewFlex(),
		providerService: svc,
		selectedIndex:   -1,
	}
	page.setupUI()
	return page
}

func (p *Page) SetProviderService(providerService *service.ProviderService) {
	p.providerService = providerService
}

func (p *Page) getProviderService() *service.ProviderService {
	if p.providerService != nil {
		return p.providerService
	}
	return service.NewProviderService(repository.NewLocalYAMLDriver(), nil)
}

func (p *Page) setupUI() {
	p.setupSubList()

	rightPanel := tview.NewFlex().SetDirection(tview.FlexRow)
	p.detailView = tview.NewTextView()
	p.detailView.SetBorder(true)
	p.detailView.SetTitle(fmt.Sprintf(" %s ", i18n.T("rp.detail_title")))
	p.detailView.SetDynamicColors(true)
	p.detailView.SetWordWrap(true)

	p.actionBar = tview.NewFlex()
	components.StyleActionBar(p.actionBar)
	p.setupActionBar()

	p.status = tview.NewTextView()
	components.StyleStatusLine(p.status)
	p.status.SetText(i18n.T("rp.status_ready"))

	rightPanel.AddItem(p.detailView, 0, 3, false)
	rightPanel.AddItem(p.actionBar, 1, 0, false)
	rightPanel.AddItem(p.status, 1, 0, false)

	p.importForm = tview.NewForm()
	p.importForm.SetBorder(true)
	p.importForm.SetTitle(fmt.Sprintf(" %s ", i18n.T("rp.import_title")))
	components.StyleFocusBorder(p.importForm)
	p.importForm.SetFieldBackgroundColor(ui.ThemeInputBg)
	p.nameInput = tview.NewInputField()
	p.nameInput.SetFieldBackgroundColor(ui.ThemeInputBg)
	p.nameInput.SetLabel(i18n.T("rp.name_label"))
	p.nameInput.SetFieldWidth(0)
	p.urlInput = tview.NewInputField()
	p.urlInput.SetFieldBackgroundColor(ui.ThemeInputBg)
	p.urlInput.SetLabel(i18n.T("rp.url_label"))
	p.urlInput.SetFieldWidth(0)
	p.behaviorSelect = tview.NewDropDown()
	p.behaviorSelect.SetLabel(i18n.T("rp.behavior_label"))
	p.behaviorSelect.SetFieldBackgroundColor(ui.ThemeInputBg)
	p.behaviorSelect.AddOption("domain", nil)
	p.behaviorSelect.AddOption("ipcidr", nil)
	p.behaviorSelect.AddOption("classical", nil)
	p.behaviorSelect.SetCurrentOption(0)
	p.behaviorSelect.SetListStyles(
		tcell.StyleDefault.Background(tcell.ColorDarkGray).Foreground(tcell.ColorWhite),
		tcell.StyleDefault.Background(ui.ThemeHighlightBg).Foreground(tcell.ColorBlack),
	)
	p.intervalInput = tview.NewInputField()
	p.intervalInput.SetFieldBackgroundColor(ui.ThemeInputBg)
	p.intervalInput.SetLabel(i18n.T("rp.interval_label"))
	p.intervalInput.SetFieldWidth(0)
	p.intervalInput.SetText("3600")

	p.importForm.AddFormItem(p.nameInput)
	p.importForm.AddFormItem(p.urlInput)
	p.importForm.AddFormItem(p.behaviorSelect)
	p.importForm.AddFormItem(p.intervalInput)
	p.importForm.AddButton(i18n.T("rp.import_btn"), p.onImportClicked)
	p.importForm.AddButton(i18n.T("rp.cancel_btn"), p.onCancelImport)
	p.importForm.SetButtonsAlign(tview.AlignCenter)
	p.importForm.SetButtonStyle(tcell.StyleDefault.Background(ui.ThemeButtonBg).Foreground(tcell.ColorWhite))
	p.importForm.SetButtonActivatedStyle(tcell.StyleDefault.Background(ui.ThemeButtonFocusBg).Foreground(tcell.ColorBlack))
	p.importForm.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			p.onCancelImport()
			return nil
		}
		return event
	})

	p.setupPasteImport()

	leftPanel := tview.NewFlex().SetDirection(tview.FlexRow)
	leftPanel.AddItem(p.subList, 0, 1, true)

	mainFlex := tview.NewFlex().SetDirection(tview.FlexRow)
	mainFlex.AddItem(components.NewResponsiveSplit(leftPanel, rightPanel, 92, 2, 3), 0, 1, true)

	p.SetDirection(tview.FlexRow)
	p.AddItem(mainFlex, 0, 1, true)
	p.SetBorder(false)
	p.SetTitle(fmt.Sprintf(" %s ", i18n.T("rp.title")))
}

func (p *Page) setupSubList() {
	p.subList = tview.NewList()
	p.subList.SetBorder(true)
	p.subList.SetTitle(fmt.Sprintf(" %s ", i18n.T("rp.sub_list_title")))
	components.StyleSelectableList(p.subList)
	p.subList.SetInputCapture(func(ev *tcell.EventKey) *tcell.EventKey {
		switch ev.Key() {
		case tcell.KeyEnter:
			p.showSelectedDetail()
			return nil
		}
		switch ev.Rune() {
		case 'r', 'R':
			go p.refresh()
			return nil
		case 'd', 'D':
			go p.deleteSelected()
			return nil
		case 'i', 'I':
			p.showImportForm()
			return nil
		case 'p', 'P':
			p.showPasteImport()
			return nil
		}
		return ev
	})
	p.subList.SetChangedFunc(func(idx int, _ string, _ string, _ rune) {
		p.mu.Lock()
		p.selectedIndex = idx
		var rp *models.RuleProviderEntry
		if idx >= 0 && idx < len(p.providers) {
			rp = &p.providers[idx]
		}
		p.mu.Unlock()
		if rp != nil {
			p.showDetail(*rp)
		}
	})
}

func (p *Page) setupActionBar() {
	refreshBtn := components.NewButton(i18n.T("rp.refresh_action"), components.ButtonNormal, func() { go p.refresh() })
	importBtn := components.NewButton(i18n.T("rp.import_action"), components.ButtonPrimary, p.showImportForm)
	quickImportBtn := components.NewButton(i18n.T("rp.quick_import_action"), components.ButtonNormal, p.showQuickImportPage)
	pasteBtn := components.NewButton(i18n.T("rp.paste_action"), components.ButtonNormal, p.showPasteImport)
	deleteBtn := components.NewButton(i18n.T("rp.del_action"), components.ButtonDanger, func() { go p.deleteSelected() })

	p.actionBar.AddItem(refreshBtn, 0, 1, false)
	p.actionBar.AddItem(importBtn, 0, 1, false)
	p.actionBar.AddItem(quickImportBtn, 0, 1, false)
	p.actionBar.AddItem(pasteBtn, 0, 1, false)
	p.actionBar.AddItem(deleteBtn, 0, 1, false)
}

func (p *Page) Activate() {
	go p.refresh()
}

func (p *Page) Deactivate() {}

func (p *Page) showImportForm() {
	p.mu.Lock()
	if p.showInput {
		p.mu.Unlock()
		return
	}
	p.showInput = true
	p.mu.Unlock()

	p.importForm.SetTitle(fmt.Sprintf(" %s ", i18n.T("rp.import_title")))
	p.nameInput.SetText("")
	p.urlInput.SetText("")
	p.behaviorSelect.SetCurrentOption(0)
	p.intervalInput.SetText("3600")
	p.AddItem(p.importForm, 0, 1, true)
}

func (p *Page) onCancelImport() {
	p.mu.Lock()
	if !p.showInput {
		p.mu.Unlock()
		return
	}
	p.showInput = false
	p.mu.Unlock()
	p.RemoveItem(p.importForm)
	ui.Updater.SetFocus(p.subList)
}

func (p *Page) onImportClicked() {
	name := strings.TrimSpace(p.nameInput.GetText())
	url := strings.TrimSpace(p.urlInput.GetText())
	_, behavior := p.behaviorSelect.GetCurrentOption()
	if behavior == "" {
		behavior = "domain"
	}
	intervalStr := strings.TrimSpace(p.intervalInput.GetText())
	interval := 3600
	if intervalStr != "" {
		fmt.Sscanf(intervalStr, "%d", &interval)
	}

	if name == "" {
		p.showError(i18n.T("rp.name_empty"))
		return
	}
	if url == "" {
		p.showError(i18n.T("rp.url_empty"))
		return
	}

	p.showStatus(fmt.Sprintf(i18n.T("rp.importing"), name))
	go p.importFromURL(name, url, behavior, interval)
}

func (p *Page) showQuickImportPage() {
	p.mu.Lock()
	if p.showInput {
		p.mu.Unlock()
		return
	}
	p.showInput = true
	p.mu.Unlock()

	quickList := tview.NewList()
	quickList.SetBorder(true)
	quickList.SetTitle(fmt.Sprintf(" %s ", i18n.T("rp.quick_import_title")))
	quickList.SetTitleAlign(tview.AlignLeft)
	components.StyleSelectableList(quickList)

	for _, preset := range quickPresets {
		desc := fmt.Sprintf("%s | %s", preset.Behavior, preset.URL)
		quickList.AddItem(preset.Name, desc, 0, nil)
	}

	quickList.SetInputCapture(func(ev *tcell.EventKey) *tcell.EventKey {
		return p.onQuickImportKey(ev, quickList)
	})

	p.showStatus(i18n.T("rp.quick_import_hint"))

	p.AddItem(quickList, 0, 1, true)
}

// onQuickImportKey handles key events for the quick-import preset list.
func (p *Page) onQuickImportKey(ev *tcell.EventKey, quickList *tview.List) *tcell.EventKey {
	switch {
	case ev.Key() == tcell.KeyEscape:
		p.hideQuickImport()
		return nil
	case ev.Key() == tcell.KeyEnter:
		idx := quickList.GetCurrentItem()
		if idx >= 0 && idx < len(quickPresets) {
			preset := quickPresets[idx]
			p.hideQuickImport()
			go p.importQuickPresets([]QuickPreset{preset})
		}
		return nil
	case ev.Rune() == 'a' || ev.Rune() == 'A':
		p.hideQuickImport()
		go p.importQuickPresets(quickPresets)
		return nil
	}
	return ev
}

func (p *Page) hideQuickImport() {
	p.mu.Lock()
	if !p.showInput {
		p.mu.Unlock()
		return
	}
	p.showInput = false
	p.mu.Unlock()
	ui.Updater.PostUi(func() {
		items := p.GetItemCount()
		if items > 1 {
			p.RemoveItem(p.GetItem(items - 1))
		}
		ui.Updater.SetFocus(p.subList)
		p.status.SetText(i18n.T("rp.status_ready"))
	})
}

// importQuickPresets imports the given quick presets in batch, skipping any
// that already exist. Used by both single-preset (Enter) and import-all (A).
func (p *Page) importQuickPresets(presets []QuickPreset) {
	p.mu.Lock()
	if p.importing {
		p.mu.Unlock()
		p.showStatus(i18n.T("rp.import_in_progress"))
		return
	}
	p.importing = true
	p.mu.Unlock()
	defer func() {
		p.mu.Lock()
		p.importing = false
		p.mu.Unlock()
	}()

	svc := p.getProviderService()
	providers, err := svc.GetRuleProviders()
	if err != nil {
		p.showError(fmt.Sprintf(i18n.T("rp.config_read_fail"), err))
		return
	}
	existing := make(map[string]bool, len(providers))
	for _, rp := range providers {
		existing[rp.Name] = true
	}

	batch := make([]models.RuleProviderEntry, 0, len(presets))
	skipped := 0
	for _, preset := range presets {
		if existing[preset.Name] {
			skipped++
			continue
		}
		batch = append(batch, models.RuleProviderEntry{
			Name:     preset.Name,
			URL:      preset.URL,
			Behavior: preset.Behavior,
			Interval: 3600,
			Target:   preset.Target,
		})
	}

	if len(batch) == 0 {
		if len(presets) == 1 {
			p.showStatus(i18n.T("rp.quick_import_single_exist"))
		} else {
			p.showStatus(i18n.T("rp.quick_import_all_exist"))
		}
		return
	}

	p.showStatus(fmt.Sprintf(i18n.T("rp.importing_count"), len(batch)))
	_, err = svc.BatchAddRuleProviders(batch)
	if err != nil {
		log.Printf("[ruleproviders] quick import failed: %v", err)
		p.showError(fmt.Sprintf(i18n.T("rp.import_fail"), err))
		return
	}

	msg := fmt.Sprintf(i18n.T("rp.import_ok_count"), len(batch))
	if skipped > 0 {
		msg += fmt.Sprintf(i18n.T("rp.skip_count"), skipped)
	}
	providersList, err := svc.GetRuleProviders()
	if err != nil {
		p.showError(fmt.Sprintf(i18n.T("rp.config_read_fail"), err))
		return
	}
	ui.Updater.PostUi(func() {
		p.mu.Lock()
		p.providers = providersList
		p.mu.Unlock()
		p.updateSubList()
		p.status.SetText(msg)
		ui.Updater.SetFocus(p.subList)
	})
}

func (p *Page) importFromURL(name, url, behavior string, interval int) {
	err := p.getProviderService().AddRuleProvider(name, url, behavior, interval)
	if err != nil {
		p.showError(fmt.Sprintf(i18n.T("rp.import_fail"), err))
		return
	}

	providers, err := p.getProviderService().GetRuleProviders()
	if err != nil {
		p.showError(fmt.Sprintf(i18n.T("rp.config_read_fail"), err))
		return
	}

	ui.Updater.PostUi(func() {
		p.mu.Lock()
		p.providers = providers
		formWasShown := p.showInput
		p.showInput = false
		p.mu.Unlock()
		if formWasShown {
			p.RemoveItem(p.importForm)
		}
		p.updateSubList()
		p.status.SetText(fmt.Sprintf(i18n.T("rp.import_ok"), name))
		ui.Updater.SetFocus(p.subList)
	})
}

func (p *Page) deleteSelected() {
	p.mu.Lock()
	if p.selectedIndex < 0 || p.selectedIndex >= len(p.providers) {
		p.mu.Unlock()
		p.showError(i18n.T("rp.select_first"))
		return
	}
	rp := p.providers[p.selectedIndex]
	p.mu.Unlock()

	ui.Updater.ConfirmDelete(rp.Name, func() {
		go p.deleteProvider(rp)
	})
}

func (p *Page) deleteProvider(rp models.RuleProviderEntry) {
	err := p.getProviderService().DeleteRuleProvider(rp.Name)
	if err != nil {
		p.showError(fmt.Sprintf(i18n.T("rp.del_fail"), err))
		return
	}

	providers, err := p.getProviderService().GetRuleProviders()
	if err != nil {
		p.showError(fmt.Sprintf(i18n.T("rp.config_read_fail"), err))
		return
	}

	ui.Updater.PostUi(func() {
		p.mu.Lock()
		p.providers = providers
		p.mu.Unlock()
		p.updateSubList()
		p.status.SetText(fmt.Sprintf(i18n.T("rp.del_ok"), rp.Name))
		ui.Updater.SetFocus(p.subList)
	})
}

func (p *Page) refresh() {
	providers, err := p.getProviderService().GetRuleProviders()
	if err != nil {
		p.showError(fmt.Sprintf(i18n.T("rp.config_read_fail"), err))
		ui.Updater.PostUi(func() {
			p.mu.Lock()
			p.providers = nil
			p.mu.Unlock()
			p.updateSubList()
			p.detailView.SetText("")
		})
		return
	}

	ui.Updater.PostUi(func() {
		p.mu.Lock()
		p.providers = providers
		p.mu.Unlock()
		p.updateSubList()
		p.status.SetText(i18n.T("rp.refreshed"))
	})
}

func (p *Page) updateSubList() {
	p.subList.Clear()
	p.mu.Lock()
	providers := p.providers
	p.mu.Unlock()

	if len(providers) == 0 {
		p.subList.AddItem(i18n.T("rp.empty_list"), i18n.T("rp.add_hint"), 0, nil)
		return
	}

	for _, rp := range providers {
		sec := rp.Behavior
		if rp.URL != "" {
			urlDisplay := rp.URL
			if len(urlDisplay) > 50 {
				urlDisplay = urlDisplay[:50] + "..."
			}
			sec += " | " + urlDisplay
		}
		if rp.Interval > 0 {
			sec += fmt.Sprintf(" | %ds", rp.Interval)
		}
		p.subList.AddItem(ui.StripFlagEmoji(rp.Name), sec, 0, nil)
	}
}

func (p *Page) showDetail(rp models.RuleProviderEntry) {
	var b strings.Builder
	b.WriteString(fmt.Sprintf(i18n.T("rp.detail_name"), ui.StripFlagEmoji(rp.Name)))
	b.WriteString(fmt.Sprintf(i18n.T("rp.detail_behavior"), rp.Behavior))
	if rp.URL != "" {
		b.WriteString(fmt.Sprintf("[yellow]URL:[white] %s\n", rp.URL))
	}
	if rp.Path != "" {
		b.WriteString(fmt.Sprintf(i18n.T("rp.detail_url"), rp.Path))
	}
	if rp.Type != "" {
		b.WriteString(fmt.Sprintf(i18n.T("rp.detail_type"), rp.Type))
	}
	if rp.Interval > 0 {
		b.WriteString(fmt.Sprintf(i18n.T("rp.detail_interval"), rp.Interval))
	}
	b.WriteString(i18n.T("rp.detail_in_config"))
	p.detailView.SetText(b.String())
}

func (p *Page) showSelectedDetail() {
	p.mu.Lock()
	idx, providers := p.selectedIndex, p.providers
	p.mu.Unlock()
	if idx >= 0 && idx < len(providers) {
		p.showDetail(providers[idx])
	}
}

func (p *Page) showError(msg string) {
	log.Printf("[ruleproviders] error: %s", msg)
	ui.Updater.PostUi(func() { p.status.SetText(fmt.Sprintf("[red]%s[white]", msg)) })
}

func (p *Page) showStatus(msg string) {
	ui.Updater.PostUi(func() { p.status.SetText(msg) })
}

type pasteProviderDef struct {
	Type     string `yaml:"type"`
	Behavior string `yaml:"behavior"`
	URL      string `yaml:"url"`
	Path     string `yaml:"path"`
	Interval int    `yaml:"interval"`
}

func (p *Page) setupPasteImport() {
	p.pasteTextArea = tview.NewTextArea()
	p.pasteTextArea.SetPlaceholder(i18n.T("rp.paste_placeholder"))
	p.pasteTextArea.SetBorder(true)

	btnBar := tview.NewFlex()
	importBtn := components.NewButton(i18n.T("rp.import_btn"), components.ButtonPrimary, func() {
		if p.showInput {
			go p.processPasteImportYAML()
		}
	})
	cancelBtn := components.NewButton(i18n.T("rp.cancel_btn"), components.ButtonNormal, func() {
		p.hidePasteImport()
	})
	btnBar.AddItem(tview.NewBox(), 0, 1, false)
	btnBar.AddItem(importBtn, 0, 1, false)
	btnBar.AddItem(tview.NewBox(), 0, 1, false)
	btnBar.AddItem(cancelBtn, 0, 1, false)
	btnBar.AddItem(tview.NewBox(), 0, 1, false)

	p.pasteImportForm = tview.NewFlex().SetDirection(tview.FlexRow)
	p.pasteImportForm.SetBorder(true)
	p.pasteImportForm.SetTitle(fmt.Sprintf(" %s ", i18n.T("rp.import_title")))
	p.pasteImportForm.AddItem(p.pasteTextArea, 0, 1, true)
	p.pasteImportForm.AddItem(btnBar, 3, 0, false)
}

func (p *Page) showPasteImport() {
	p.mu.Lock()
	if p.showInput {
		p.mu.Unlock()
		return
	}
	p.showInput = true
	p.mu.Unlock()

	p.pasteTextArea.SetText("", true)
	p.AddItem(p.pasteImportForm, 0, 3, true)
	p.showStatus(i18n.T("rp.paste_hint"))
}

func (p *Page) hidePasteImport() {
	p.mu.Lock()
	if !p.showInput {
		p.mu.Unlock()
		return
	}
	p.showInput = false
	p.mu.Unlock()
	p.RemoveItem(p.pasteImportForm)
	p.showStatus(i18n.T("rp.status_ready"))
}

func (p *Page) processPasteImportYAML() {
	// All UI reads must run on the UI goroutine
	ui.Updater.PostUi(func() {
		text := p.pasteTextArea.GetText()
		p.hidePasteImport()
		go p.doProcessPasteImportYAML(text)
	})
}

func (p *Page) doProcessPasteImportYAML(text string) {
	if strings.TrimSpace(text) == "" {
		p.showStatus(i18n.T("rp.paste_empty"))
		return
	}

	var rawProviders map[string]pasteProviderDef
	if err := yaml.Unmarshal([]byte(text), &rawProviders); err != nil {
		p.showStatus(fmt.Sprintf(i18n.T("rp.yaml_parse_fail"), err))
		return
	}

	if len(rawProviders) == 0 {
		p.showStatus(i18n.T("rp.no_providers_found"))
		return
	}

	p.showStatus(fmt.Sprintf(i18n.T("rp.importing_count"), len(rawProviders)))

	var batch []models.RuleProviderEntry
	var errs []string

	for name, def := range rawProviders {
		if name == "" || def.URL == "" || def.Behavior == "" {
			errs = append(errs, fmt.Sprintf(i18n.T("rp.missing_fields"), name))
			continue
		}
		interval := def.Interval
		if interval <= 0 {
			interval = 86400
		}
		batch = append(batch, models.RuleProviderEntry{
			Name:     name,
			URL:      def.URL,
			Behavior: def.Behavior,
			Interval: interval,
		})
	}

	if len(batch) == 0 {
		msg := i18n.T("rp.no_providers_found")
		if len(errs) > 0 {
			msg += fmt.Sprintf(i18n.T("rp.skip_count"), len(errs))
		}
		p.showStatus(msg)
		return
	}

	_, err := p.getProviderService().BatchAddRuleProviders(batch)
	if err != nil {
		log.Printf("[ruleproviders] batch import failed: %v", err)
		p.showStatus(fmt.Sprintf(i18n.T("rp.import_fail"), err))
		return
	}

	msg := fmt.Sprintf(i18n.T("rp.import_ok_count"), len(batch))
	if len(errs) > 0 {
		msg += fmt.Sprintf(i18n.T("rp.skip_count"), len(errs))
		log.Printf("[ruleproviders] paste import skipped: %v", errs)
	}

	providersList, _ := p.getProviderService().GetRuleProviders()
	ui.Updater.PostUi(func() {
		p.mu.Lock()
		p.providers = providersList
		p.mu.Unlock()
		p.updateSubList()
		p.status.SetText(msg)
	})
}

// UpdateTexts refreshes all localized labels on the rule providers page
func (p *Page) UpdateTexts() {
	ui.Updater.PostUi(func() {
		p.SetTitle(fmt.Sprintf(" %s ", i18n.T("rp.title")))
		if p.subList != nil {
			p.subList.SetTitle(fmt.Sprintf(" %s ", i18n.T("rp.list_title")))
		}
		if p.detailView != nil {
			p.detailView.SetTitle(fmt.Sprintf(" %s ", i18n.T("rp.detail_title")))
		}
		if p.status != nil {
			p.status.SetText(i18n.T("rp.status_ready"))
		}
		p.updateSubList()
	})
}
