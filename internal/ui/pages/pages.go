package pages

import (
	"mihomoTui/internal/config"
	"mihomoTui/internal/events"
	"mihomoTui/internal/service"
	"mihomoTui/internal/ui"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// ActivatablePage interface for pages that need activation/deactivation control
type ActivatablePage interface {
	Activate()
	Deactivate()
}

// NavigationGuard lets a page defer navigation while it confirms unsaved work.
type NavigationGuard interface {
	RequestDeactivate(continueNavigation func()) bool
}

// UnifiedSettingsPage wraps the API Config and UI Settings side by side
type UnifiedSettingsPage struct {
	*tview.Flex
	configPage *ConfigPage
	settings   *Settings
}

func NewUnifiedSettings(configManager *config.Manager, appName, appVersion string, bus *events.Bus) *UnifiedSettingsPage {
	u := &UnifiedSettingsPage{
		Flex:       tview.NewFlex().SetDirection(tview.FlexColumn),
		configPage: NewConfigPage(configManager, bus),
		settings:   newSettingsPage(configManager, appName, appVersion, bus),
	}

	u.AddItem(u.configPage, 0, 1, true)
	u.AddItem(u.settings, 0, 1, false)

	// Allow Tab/Shift+Tab to move smoothly within the config form and across
	// all settings buttons without hijacking form navigation. Ctrl+Left/Right
	// also jumps directly between the two panels.
	u.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyLeft && event.Modifiers()&tcell.ModCtrl != 0 {
			ui.Updater.SetFocus(u.configPage.form)
			return nil
		}
		if event.Key() == tcell.KeyRight && event.Modifiers()&tcell.ModCtrl != 0 {
			btns := u.settings.buttons()
			if len(btns) > 0 {
				ui.Updater.SetFocus(btns[0])
			}
			return nil
		}

		isBacktab := event.Key() == tcell.KeyBacktab || (event.Key() == tcell.KeyTab && event.Modifiers()&tcell.ModShift != 0)
		isTab := event.Key() == tcell.KeyTab && !isBacktab
		if !isTab && !isBacktab {
			return event
		}

		form := u.configPage.form
		if form != nil && form.HasFocus() {
			formItem, btnIdx := form.GetFocusedItemIndex()
			lastBtn := form.GetButtonCount() - 1
			if isTab && btnIdx >= 0 && btnIdx == lastBtn {
				btns := u.settings.buttons()
				if len(btns) > 0 {
					ui.Updater.SetFocus(btns[0])
					return nil
				}
			}
			if isBacktab && formItem == 0 && btnIdx == -1 {
				btns := u.settings.buttons()
				if len(btns) > 0 {
					ui.Updater.SetFocus(btns[len(btns)-1])
					return nil
				}
			}
			// Let tview.Form handle normal internal Tab/Shift+Tab.
			return event
		}

		btns := u.settings.buttons()
		for i, btn := range btns {
			if btn != nil && btn.HasFocus() {
				if isTab {
					if i == len(btns)-1 {
						form.SetFocus(0)
						ui.Updater.SetFocus(form)
					} else {
						ui.Updater.SetFocus(btns[i+1])
					}
					return nil
				}
				if isBacktab {
					if i == 0 {
						form.SetFocus(form.GetFormItemCount() + form.GetButtonCount() - 1)
						ui.Updater.SetFocus(form)
					} else {
						ui.Updater.SetFocus(btns[i-1])
					}
					return nil
				}
			}
		}

		return event
	})

	return u
}

func (u *UnifiedSettingsPage) Activate() {
	if u.configPage != nil {
		u.configPage.Activate()
	}
}

func (u *UnifiedSettingsPage) Deactivate() {
	if u.configPage != nil {
		u.configPage.Deactivate()
	}
}

func (u *UnifiedSettingsPage) UpdateTexts() {
	if u.settings != nil {
		u.settings.refreshTexts()
	}
	if u.configPage != nil {
		u.configPage.UpdateTexts()
	}
}

// ApplyTheme reapplies theme colors to both config and settings panels.
func (u *UnifiedSettingsPage) ApplyTheme() {
	u.SetBackgroundColor(ui.ThemeBgColor)
	if u.configPage != nil {
		u.configPage.ApplyTheme()
	}
	if u.settings != nil {
		u.settings.ApplyTheme()
	}
}

func NewConfigManager(profileService *service.ProfileService, bus *events.Bus) *ConfigManager {
	return newConfigManagerPage(profileService, bus)
}
