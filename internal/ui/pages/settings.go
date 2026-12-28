package pages

import (
	"fmt"

	"mihomoTui/internal/config"
	"mihomoTui/internal/events"
	"mihomoTui/internal/i18n"
	"mihomoTui/internal/ui"
	"mihomoTui/internal/ui/components"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// Settings is the application settings page.
type Settings struct {
	*tview.Flex
	configManager *config.Manager
	bus           *events.Bus

	backupSection *tview.Flex
	langSection   *tview.Flex
	themeSection  *tview.Flex
	aboutSection  *tview.Flex

	backupBtn  *tview.Button
	restoreBtn *tview.Button
	statusText *tview.TextView

	langBtn    *tview.Button
	langStatus *tview.TextView

	themeBtn    *tview.Button
	themeStatus *tview.TextView

	aboutText *tview.TextView
	appName   string
	appVer    string

	focusNav *components.FocusNavigator
}

func newSettingsPage(cm *config.Manager, appName, appVersion string, bus *events.Bus) *Settings {
	s := &Settings{
		Flex:          tview.NewFlex().SetDirection(tview.FlexRow),
		configManager: cm,
		bus:           bus,
		appName:       appName,
		appVer:        appVersion,
	}

	s.backupSection = s.buildBackupSection()
	s.langSection = s.buildLangSection()
	s.themeSection = s.buildThemeSection()
	s.aboutSection = s.buildAboutSection(appName, appVersion)

	s.AddItem(s.backupSection, 0, 1, true)
	s.AddItem(s.langSection, 0, 1, false)
	s.AddItem(s.themeSection, 0, 1, false)
	s.AddItem(s.aboutSection, 0, 1, false)

	s.focusNav = components.NewFocusNavigator(s.backupBtn, s.restoreBtn, s.langBtn, s.themeBtn)

	s.SetBorder(false)
	s.SetTitle(fmt.Sprintf(" %s ", i18n.T("setting.title")))

	return s
}

func (s *Settings) buildBackupSection() *tview.Flex {
	s.statusText = tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignCenter)
	s.statusText.SetBorder(false)

	s.backupBtn = tview.NewButton(i18n.T("setting.backup_btn"))
	components.StyleButton(s.backupBtn, components.ButtonPrimary)
	s.backupBtn.SetSelectedFunc(func() {
		if err := s.configManager.Backup(); err != nil {
			s.showStatus(fmt.Sprintf(i18n.T("setting.backup_fail"), err.Error()))
		} else {
			s.showStatus(i18n.T("setting.backup_ok"))
		}
	})

	s.restoreBtn = tview.NewButton(i18n.T("setting.restore_btn"))
	components.StyleButton(s.restoreBtn, components.ButtonDanger)
	s.restoreBtn.SetSelectedFunc(func() {
		ui.Updater.ShowConfirm(i18n.T("setting.restore_btn"), i18n.T("setting.restore_confirm"), func() {
			if err := s.configManager.Restore(); err != nil {
				s.showStatus(fmt.Sprintf(i18n.T("setting.restore_fail"), err.Error()))
			} else {
				s.showStatus(i18n.T("setting.restore_ok"))
			}
		})
	})

	btnFlex := tview.NewFlex().
		AddItem(nil, 0, 1, false).
		AddItem(s.backupBtn, 14, 0, true).
		AddItem(nil, 2, 0, false).
		AddItem(s.restoreBtn, 14, 0, false).
		AddItem(nil, 0, 1, false)

	section := tview.NewFlex().SetDirection(tview.FlexRow)
	section.SetBorder(true)
	section.SetTitle(fmt.Sprintf(" %s ", i18n.T("setting.backup_section")))
	section.AddItem(btnFlex, 3, 0, true)
	section.AddItem(s.statusText, 1, 0, false)

	return section
}

func (s *Settings) buildLangSection() *tview.Flex {
	currentLang := i18n.GetLanguage()
	langDisplay := i18n.T("setting.lang_zh")
	if currentLang == i18n.LangEnglish {
		langDisplay = i18n.T("setting.lang_en")
	}

	s.langStatus = tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignCenter)
	s.langStatus.SetText(fmt.Sprintf(i18n.T("setting.lang_current"), langDisplay))

	s.langBtn = tview.NewButton(i18n.T("setting.lang_switch_btn"))
	components.StyleButton(s.langBtn, components.ButtonNormal)
	s.langBtn.SetSelectedFunc(func() {
		currentLang := i18n.GetLanguage()
		var newLang i18n.Language
		if currentLang == i18n.LangChinese {
			newLang = i18n.LangEnglish
		} else {
			newLang = i18n.LangChinese
		}
		i18n.SetLanguage(newLang)
		s.configManager.SetLanguage(string(newLang))

		s.refreshTexts()
		s.showStatus(i18n.T("setting.lang_switched"))

		if s.bus != nil {
			s.bus.Publish(events.TopicLanguageChanged, events.LanguageChangedEvent{Language: string(newLang)})
		}
	})

	btnFlex := tview.NewFlex().
		AddItem(nil, 0, 1, false).
		AddItem(s.langBtn, 18, 0, false).
		AddItem(nil, 0, 1, false)

	section := tview.NewFlex().SetDirection(tview.FlexRow)
	section.SetBorder(true)
	section.SetTitle(fmt.Sprintf(" %s ", i18n.T("setting.lang_section")))
	section.AddItem(btnFlex, 3, 0, false)
	section.AddItem(s.langStatus, 1, 0, false)

	return section
}

func (s *Settings) buildThemeSection() *tview.Flex {
	s.themeStatus = tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignCenter)
	s.themeStatus.SetText(fmt.Sprintf(i18n.T("setting.theme_current"), ui.CurrentTheme().DisplayName()))

	s.themeBtn = tview.NewButton(i18n.T("setting.theme_switch_btn"))
	components.StyleButton(s.themeBtn, components.ButtonNormal)
	s.themeBtn.SetSelectedFunc(func() {
		nextID := ui.NextThemeID(ui.CurrentTheme().ID)
		ui.ApplyTheme(nextID)
		_ = s.configManager.SetTheme(nextID)
		s.themeStatus.SetText(fmt.Sprintf(i18n.T("setting.theme_current"), ui.CurrentTheme().DisplayName()))
		s.showStatus(ui.AdaptTags(fmt.Sprintf(i18n.T("setting.theme_switched"), ui.CurrentTheme().DisplayName())))
		if s.bus != nil {
			s.bus.Publish(events.TopicThemeChanged, events.ThemeChangedEvent{Theme: nextID})
		}
	})

	btnFlex := tview.NewFlex().
		AddItem(nil, 0, 1, false).
		AddItem(s.themeBtn, 18, 0, false).
		AddItem(nil, 0, 1, false)

	section := tview.NewFlex().SetDirection(tview.FlexRow)
	section.SetBorder(true)
	section.SetTitle(fmt.Sprintf(" %s ", i18n.T("setting.theme_section")))
	section.AddItem(btnFlex, 3, 0, false)
	section.AddItem(s.themeStatus, 1, 0, false)

	return section
}

// refreshTexts updates all UI texts that can change on language or theme switch
func (s *Settings) refreshTexts() {
	s.SetTitle(fmt.Sprintf(" %s ", i18n.T("setting.title")))
	if s.backupSection != nil {
		s.backupSection.SetTitle(fmt.Sprintf(" %s ", i18n.T("setting.backup_section")))
	}
	if s.langSection != nil {
		s.langSection.SetTitle(fmt.Sprintf(" %s ", i18n.T("setting.lang_section")))
	}
	if s.themeSection != nil {
		s.themeSection.SetTitle(fmt.Sprintf(" %s ", i18n.T("setting.theme_section")))
	}
	if s.aboutSection != nil {
		s.aboutSection.SetTitle(fmt.Sprintf(" %s ", i18n.T("setting.about_section")))
	}
	if s.backupBtn != nil {
		s.backupBtn.SetLabel(i18n.T("setting.backup_btn"))
	}
	if s.restoreBtn != nil {
		s.restoreBtn.SetLabel(i18n.T("setting.restore_btn"))
	}
	if s.langBtn != nil {
		s.langBtn.SetLabel(i18n.T("setting.lang_switch_btn"))
	}
	if s.langStatus != nil {
		langDisplay := i18n.T("setting.lang_zh")
		if i18n.GetLanguage() == i18n.LangEnglish {
			langDisplay = i18n.T("setting.lang_en")
		}
		s.langStatus.SetText(fmt.Sprintf(i18n.T("setting.lang_current"), langDisplay))
	}
	if s.themeBtn != nil {
		s.themeBtn.SetLabel(i18n.T("setting.theme_switch_btn"))
	}
	if s.themeStatus != nil {
		s.themeStatus.SetText(fmt.Sprintf(i18n.T("setting.theme_current"), ui.CurrentTheme().DisplayName()))
	}
	if s.aboutText != nil {
		s.aboutText.SetText(fmt.Sprintf(i18n.T("setting.about_format"), s.appName, s.appVer))
	}
}

func (s *Settings) buildAboutSection(appName, appVersion string) *tview.Flex {
	s.aboutText = tview.NewTextView().
		SetTextAlign(tview.AlignCenter)
	s.aboutText.SetText(fmt.Sprintf(i18n.T("setting.about_format"), appName, appVersion))

	section := tview.NewFlex().SetDirection(tview.FlexRow)
	section.SetBorder(true)
	section.SetTitle(fmt.Sprintf(" %s ", i18n.T("setting.about_section")))
	section.AddItem(nil, 0, 1, false)
	section.AddItem(s.aboutText, 3, 0, false)
	section.AddItem(nil, 0, 1, false)

	return section
}

func (s *Settings) showStatus(message string) {
	s.statusText.SetText(ui.AdaptTags(message))
}

// ApplyTheme reapplies theme colors across all settings sections and buttons.
func (s *Settings) ApplyTheme() {
	components.ApplyThemeTree(s.Flex)
	if s.backupBtn != nil {
		components.StyleButton(s.backupBtn, components.ButtonPrimary)
	}
	if s.restoreBtn != nil {
		components.StyleButton(s.restoreBtn, components.ButtonDanger)
	}
	if s.langBtn != nil {
		components.StyleButton(s.langBtn, components.ButtonNormal)
	}
	if s.themeBtn != nil {
		components.StyleButton(s.themeBtn, components.ButtonNormal)
	}
	s.refreshTexts()
}

func (s *Settings) buttons() []*tview.Button {
	return []*tview.Button{s.backupBtn, s.restoreBtn, s.langBtn, s.themeBtn}
}

func (s *Settings) GetInputCapture() func(event *tcell.EventKey) *tcell.EventKey {
	return func(event *tcell.EventKey) *tcell.EventKey {
		isBacktab := event.Key() == tcell.KeyBacktab || (event.Key() == tcell.KeyTab && event.Modifiers()&tcell.ModShift != 0)
		if isBacktab {
			s.focusNav.Prev()
			return nil
		}
		if event.Key() == tcell.KeyTab {
			s.focusNav.Next()
			return nil
		}
		return event
	}
}
