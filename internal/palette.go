package app

import (
	"fmt"
	"strings"

	"mihomoTui/internal/api"
	"mihomoTui/internal/config"
	"mihomoTui/internal/events"
	"mihomoTui/internal/i18n"
	"mihomoTui/internal/ui"
	"mihomoTui/internal/ui/components"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type paletteItem struct {
	title    string
	subtitle string
	keywords string
	action   func()
}

func (a *App) buildPaletteItems() []paletteItem {
	var items []paletteItem

	// 1. Page navigation
	for index, item := range a.pageInfo {
		if item.Separator {
			continue
		}
		pageIdx := index
		label := item.Label()
		items = append(items, paletteItem{
			title:    label,
			subtitle: strings.TrimSpace(item.Function + "  " + item.Alt),
			keywords: strings.ToLower(label + " " + item.ID + " nav goto page"),
			action: func() {
				a.switchPage(pageIdx)
			},
		})
	}

	// 2. Proxy mode switching actions
	modes := []struct {
		mode  string
		label string
	}{
		{"rule", i18n.T("cmd.mode_rule")},
		{"global", i18n.T("cmd.mode_global")},
		{"direct", i18n.T("cmd.mode_direct")},
	}
	for _, m := range modes {
		mode := m.mode
		items = append(items, paletteItem{
			title:    m.label,
			subtitle: i18n.T("cmd.category_mode"),
			keywords: "mode " + mode,
			action: func() {
				go func() {
					if api.Client == nil {
						return
					}
					if err := api.Client.PatchConfig(map[string]interface{}{"mode": mode}); err == nil && a.eventBus != nil {
						a.eventBus.Publish(events.TopicProxyModeChanged, events.ProxyModeChangedEvent{Mode: mode})
					}
				}()
			},
		})
	}

	// 3. Mihomo core & cache operations
	items = append(items,
		paletteItem{
			title:    i18n.T("cmd.flush_fakeip"),
			subtitle: i18n.T("cmd.category_op"),
			keywords: "flush fakeip cache clear",
			action: func() {
				go func() {
					if api.Client != nil {
						_ = api.Client.FlushFakeIPCache()
					}
				}()
			},
		},
		paletteItem{
			title:    i18n.T("cmd.flush_dns"),
			subtitle: i18n.T("cmd.category_op"),
			keywords: "flush dns cache clear",
			action: func() {
				go func() {
					if api.Client != nil {
						_ = api.Client.FlushDNSCache()
					}
				}()
			},
		},
		paletteItem{
			title:    i18n.T("cmd.close_all_conns"),
			subtitle: i18n.T("cmd.category_op"),
			keywords: "close kill all connections",
			action: func() {
				ui.Updater.ShowConfirm(i18n.T("conn.title"), i18n.T("conn.close_all_confirm"), func() {
					go func() {
						if api.Client != nil {
							_ = api.Client.CloseAllConnections()
						}
					}()
				})
			},
		},
		paletteItem{
			title:    i18n.T("cmd.restart_core"),
			subtitle: i18n.T("cmd.category_op"),
			keywords: "restart reload core mihomo",
			action: func() {
				ui.Updater.ShowConfirm(i18n.T("dash.op_restart_core"), i18n.T("dash.restart_confirm"), func() {
					go func() {
						if api.Client != nil {
							_ = api.Client.RestartCore()
						}
					}()
				})
			},
		},
		paletteItem{
			title:    i18n.T("cmd.dns_lookup"),
			subtitle: i18n.T("cmd.category_op"),
			keywords: "dns lookup query resolve domain",
			action: func() {
				a.showDNSLookupModal()
			},
		},
	)

	// 4. Saved controller endpoints + save current
	if a.configManager != nil {
		for _, ep := range a.configManager.GetEndpoints() {
			endpoint := ep
			items = append(items, paletteItem{
				title:    fmt.Sprintf(i18n.T("cmd.switch_endpoint"), endpoint.Name),
				subtitle: endpoint.BaseURL,
				keywords: "endpoint api server switch " + strings.ToLower(endpoint.Name+" "+endpoint.BaseURL),
				action: func() {
					api.UpdateClient(endpoint.BaseURL, endpoint.Secret)
					_ = a.configManager.SetEndpoint(endpoint.BaseURL, endpoint.Secret)
					if a.eventBus != nil {
						a.eventBus.Publish(events.TopicAPIClientChanged, events.APIClientChangedEvent{BaseURL: endpoint.BaseURL})
					}
				},
			})
		}
		items = append(items, paletteItem{
			title:    i18n.T("cmd.save_endpoint"),
			subtitle: i18n.T("cmd.category_op"),
			keywords: "save add endpoint api server",
			action: func() {
				a.showSaveEndpointModal()
			},
		})
	}

	// 5. Theme switching
	for _, th := range ui.AvailableThemes() {
		theme := th
		display := theme.DisplayName()
		items = append(items, paletteItem{
			title:    fmt.Sprintf(i18n.T("cmd.theme"), display),
			subtitle: theme.ID,
			keywords: "theme color palette " + strings.ToLower(theme.ID+" "+theme.Name+" "+display),
			action: func() {
				ui.ApplyTheme(theme.ID)
				if a.configManager != nil {
					_ = a.configManager.SetTheme(theme.ID)
				}
				if a.eventBus != nil {
					a.eventBus.Publish(events.TopicThemeChanged, events.ThemeChangedEvent{Theme: theme.ID})
				}
			},
		})
	}

	// 6. Language toggle
	items = append(items, paletteItem{
		title:    i18n.T("cmd.toggle_lang"),
		subtitle: i18n.T("cmd.category_ui"),
		keywords: "language lang zh en chinese english",
		action: func() {
			next := i18n.LangEnglish
			if i18n.GetLanguage() == i18n.LangEnglish {
				next = i18n.LangChinese
			}
			i18n.SetLanguage(next)
			if a.configManager != nil {
				_ = a.configManager.SetLanguage(string(next))
			}
			if a.eventBus != nil {
				a.eventBus.Publish(events.TopicLanguageChanged, events.LanguageChangedEvent{Language: string(next)})
			}
		},
	})

	return items
}

func (a *App) showCommandPalette() {
	if a.showingPalette {
		return
	}
	a.showingPalette = true
	a.paletteReturnFocus = a.app.GetFocus()

	allItems := a.buildPaletteItems()

	input := tview.NewInputField().
		SetLabel(i18n.T("command.label")).
		SetPlaceholder(i18n.T("command.placeholder"))
	components.StyleInputField(input)

	list := components.StyleSelectableList(tview.NewList())
	list.ShowSecondaryText(true)

	var visible []paletteItem
	rebuild := func(query string) {
		query = strings.ToLower(strings.TrimSpace(query))
		visible = visible[:0]
		list.Clear()
		for _, item := range allItems {
			if query != "" && !strings.Contains(strings.ToLower(item.title+" "+item.subtitle+" "+item.keywords), query) {
				continue
			}
			visible = append(visible, item)
			list.AddItem(item.title, item.subtitle, 0, nil)
		}
		if len(visible) > 0 {
			list.SetCurrentItem(0)
		}
	}
	choose := func() {
		index := list.GetCurrentItem()
		if index >= 0 && index < len(visible) {
			action := visible[index].action
			a.hideCommandPalette()
			if action != nil {
				action()
			}
		}
	}

	rebuild("")
	input.SetChangedFunc(rebuild)
	input.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyDown:
			if n := list.GetItemCount(); n > 0 {
				list.SetCurrentItem((list.GetCurrentItem() + 1) % n)
			}
			return nil
		case tcell.KeyUp:
			if n := list.GetItemCount(); n > 0 {
				list.SetCurrentItem((list.GetCurrentItem() - 1 + n) % n)
			}
			return nil
		case tcell.KeyEnter:
			choose()
			return nil
		case tcell.KeyTab:
			a.app.SetFocus(list)
			return nil
		}
		return event
	})
	list.SetSelectedFunc(func(_ int, _ string, _ string, _ rune) { choose() })
	list.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyBacktab || (event.Key() == tcell.KeyTab && event.Modifiers()&tcell.ModShift != 0) {
			a.app.SetFocus(input)
			return nil
		}
		return event
	})

	panel := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(input, 1, 0, true).
		AddItem(list, 0, 1, false)
	panel.SetBackgroundColor(ui.ThemeBgColor)
	panel.SetBorder(true)
	panel.SetTitle(" " + i18n.T("command.title") + " ")
	panel.SetTitleColor(ui.ThemeTitleColor)
	panel.SetBorderColor(ui.ThemeFocusColor)

	center := tview.NewFlex().
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(nil, 0, 1, false).
			AddItem(panel, 0, 3, true).
			AddItem(nil, 0, 1, false), 0, 4, true).
		AddItem(nil, 0, 1, false)
	a.rootPages.AddPage("command-palette", center, true, true)
	a.app.SetFocus(input)
}

func (a *App) hideCommandPalette() {
	if !a.showingPalette {
		return
	}
	a.rootPages.RemovePage("command-palette")
	a.showingPalette = false
	if a.paletteReturnFocus != nil {
		a.app.SetFocus(a.paletteReturnFocus)
		a.paletteReturnFocus = nil
	}
}

func (a *App) showDNSLookupModal() {
	if a.rootPages == nil {
		return
	}
	returnFocus := a.app.GetFocus()
	closeModal := func() {
		a.rootPages.RemovePage("dns-lookup")
		if returnFocus != nil {
			a.app.SetFocus(returnFocus)
		}
	}

	resultView := tview.NewTextView().SetDynamicColors(true).SetWordWrap(true)
	resultView.SetBackgroundColor(ui.ThemeBgColor)
	resultView.SetTextColor(ui.ThemeTextColor)
	resultView.SetText(ui.AdaptTags("[gray]" + i18n.T("dns.hint") + "[-]"))

	types := []string{"A", "AAAA", "CNAME", "TXT"}
	selectedType := "A"

	form := tview.NewForm()
	form.SetBackgroundColor(ui.ThemeBgColor)
	form.SetFieldBackgroundColor(ui.ThemeInputBg)
	form.SetFieldTextColor(ui.ThemeTextColor)
	form.SetLabelColor(ui.ThemeTextColor)
	form.SetButtonStyle(tcell.StyleDefault.Background(ui.ThemeButtonBg).Foreground(ui.ThemeButtonTextColor))
	form.SetButtonActivatedStyle(tcell.StyleDefault.Background(ui.ThemeButtonFocusBg).Foreground(ui.ThemeButtonFocusText))
	form.AddInputField(i18n.T("dns.domain_label"), "", 0, nil, nil)
	form.AddDropDown(i18n.T("dns.type_label"), types, 0, func(option string, _ int) {
		selectedType = option
	})
	form.AddButton(i18n.T("dns.query_btn"), func() {
		domain := strings.TrimSpace(form.GetFormItem(0).(*tview.InputField).GetText())
		if domain == "" {
			resultView.SetText(ui.AdaptTags("[red]" + i18n.T("dns.domain_empty") + "[-]"))
			return
		}
		resultView.SetText(ui.AdaptTags("[yellow]" + i18n.T("dns.querying") + "[-]"))
		qtype := selectedType
		go func() {
			if api.Client == nil {
				return
			}
			resp, err := api.Client.QueryDNS(domain, qtype)
			if err != nil {
				ui.Updater.PostUi(func() {
					resultView.SetText(ui.AdaptTags(fmt.Sprintf("[red]%s[-]", err.Error())))
				})
				return
			}
			var b strings.Builder
			if len(resp.Answer) == 0 {
				b.WriteString("[gray]" + i18n.T("dns.no_answer") + "[-]")
			} else {
				for _, ans := range resp.Answer {
					fmt.Fprintf(&b, "[green]%s[-]  [gray]TTL=%ds[-]  [white]%s[-]\n", ans.Name, ans.TTL, ans.Data)
				}
			}
			out := ui.AdaptTags(b.String())
			ui.Updater.PostUi(func() {
				resultView.SetText(out)
			})
		}()
	})
	form.AddButton(i18n.T("common.cancel"), closeModal)

	panel := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(form, 7, 0, true).
		AddItem(resultView, 0, 1, false)
	panel.SetBackgroundColor(ui.ThemeBgColor)
	panel.SetBorder(true)
	panel.SetTitle(" " + i18n.T("cmd.dns_lookup") + " ")
	panel.SetTitleColor(ui.ThemeTitleColor)
	panel.SetBorderColor(ui.ThemeFocusColor)
	panel.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			closeModal()
			return nil
		}
		return event
	})

	center := tview.NewFlex().
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(nil, 0, 1, false).
			AddItem(panel, 0, 2, true).
			AddItem(nil, 0, 1, false), 0, 3, true).
		AddItem(nil, 0, 1, false)
	a.rootPages.AddPage("dns-lookup", center, true, true)
	a.app.SetFocus(form)
}

func (a *App) showSaveEndpointModal() {
	if a.rootPages == nil || a.configManager == nil {
		return
	}
	returnFocus := a.app.GetFocus()
	closeModal := func() {
		a.rootPages.RemovePage("save-endpoint")
		if returnFocus != nil {
			a.app.SetFocus(returnFocus)
		}
	}

	cur := a.configManager.GetAPI()
	form := tview.NewForm()
	form.SetBackgroundColor(ui.ThemeBgColor)
	form.SetFieldBackgroundColor(ui.ThemeInputBg)
	form.SetFieldTextColor(ui.ThemeTextColor)
	form.SetLabelColor(ui.ThemeTextColor)
	form.SetButtonStyle(tcell.StyleDefault.Background(ui.ThemeButtonBg).Foreground(ui.ThemeButtonTextColor))
	form.SetButtonActivatedStyle(tcell.StyleDefault.Background(ui.ThemeButtonFocusBg).Foreground(ui.ThemeButtonFocusText))
	form.AddInputField(i18n.T("ep.name_label"), "", 0, nil, nil)
	form.AddInputField(i18n.T("cfg.api_address"), cur.BaseURL, 0, nil, nil)
	form.AddInputField(i18n.T("cfg.api_secret"), cur.Secret, 0, nil, nil)
	form.AddButton(i18n.T("common.save"), func() {
		name := strings.TrimSpace(form.GetFormItem(0).(*tview.InputField).GetText())
		baseURL := strings.TrimSpace(form.GetFormItem(1).(*tview.InputField).GetText())
		secret := form.GetFormItem(2).(*tview.InputField).GetText()
		if name == "" || baseURL == "" {
			return
		}
		_ = a.configManager.UpsertEndpoint(config.NamedEndpoint{
			Name:    name,
			BaseURL: baseURL,
			Secret:  secret,
		})
		closeModal()
	})
	form.AddButton(i18n.T("common.cancel"), closeModal)
	form.SetBorder(true)
	form.SetTitle(" " + i18n.T("cmd.save_endpoint") + " ")
	form.SetTitleColor(ui.ThemeTitleColor)
	form.SetBorderColor(ui.ThemeFocusColor)
	form.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			closeModal()
			return nil
		}
		return event
	})

	center := tview.NewFlex().
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(nil, 0, 1, false).
			AddItem(form, 11, 0, true).
			AddItem(nil, 0, 1, false), 0, 3, true).
		AddItem(nil, 0, 1, false)
	a.rootPages.AddPage("save-endpoint", center, true, true)
	a.app.SetFocus(form)
}
