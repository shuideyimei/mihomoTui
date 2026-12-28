package components

import (
	"mihomoTui/internal/ui"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type ButtonKind int

const (
	ButtonNormal ButtonKind = iota
	ButtonPrimary
	ButtonDanger
)

// StyleButton applies the shared button states used across the application.
func StyleButton(button *tview.Button, kind ButtonKind) *tview.Button {
	background := ui.ThemeButtonBg
	foreground := ui.ThemeButtonTextColor
	if kind == ButtonDanger {
		foreground = ui.ThemeDangerColor
	}
	button.SetStyle(tcell.StyleDefault.Background(background).Foreground(foreground))
	button.SetActivatedStyle(tcell.StyleDefault.Background(ui.ThemeButtonFocusBg).Foreground(ui.ThemeButtonFocusText).Bold(kind == ButtonPrimary))
	return button
}

func NewButton(label string, kind ButtonKind, selected func()) *tview.Button {
	button := StyleButton(tview.NewButton(label), kind)
	button.SetSelectedFunc(selected)
	return button
}

// StyleSelectableList makes focused, blurred, and selected states distinct,
// and explicitly sets background colors on main/secondary/shortcut text styles
// so switching between dark and light themes never leaves stale color blocks.
func StyleSelectableList(list *tview.List) *tview.List {
	list.SetBackgroundColor(ui.ThemeBgColor)
	list.SetBorderColor(ui.ThemeBorderColor)
	list.SetTitleColor(ui.ThemeTitleColor)
	list.SetMainTextStyle(tcell.StyleDefault.Foreground(ui.ThemeTextColor).Background(ui.ThemeBgColor))
	list.SetSecondaryTextStyle(tcell.StyleDefault.Foreground(ui.ThemeMutedTextColor).Background(ui.ThemeBgColor))
	list.SetShortcutStyle(tcell.StyleDefault.Foreground(ui.ThemeTitleColor).Background(ui.ThemeBgColor))

	applyFocused := func() {
		list.SetBorderColor(ui.ThemeFocusColor)
		list.SetSelectedStyle(tcell.StyleDefault.Foreground(ui.ThemeSelTextFocus).Background(ui.ThemeSelectionColor))
	}
	applyBlurred := func() {
		list.SetBorderColor(ui.ThemeBorderColor)
		list.SetSelectedStyle(tcell.StyleDefault.Foreground(ui.ThemeSelTextBlur).Background(ui.ThemeSelectionBlurColor))
	}
	if list.HasFocus() {
		applyFocused()
	} else {
		applyBlurred()
	}
	list.SetFocusFunc(applyFocused)
	list.SetBlurFunc(applyBlurred)
	return list
}

func StyleStatusLine(view *tview.TextView) *tview.TextView {
	view.SetBorder(false)
	view.SetDynamicColors(true)
	view.SetTextAlign(tview.AlignLeft)
	view.SetBackgroundColor(ui.ThemeBgColor)
	view.SetTextColor(ui.ThemeTextColor)
	return view
}

func StyleActionBar(bar *tview.Flex) *tview.Flex {
	bar.SetBorder(false)
	bar.SetBackgroundColor(ui.ThemeBgColor)
	return bar
}

// StyleInputField applies theme-aware background, text, label, and placeholder styles.
func StyleInputField(field *tview.InputField) *tview.InputField {
	field.SetBackgroundColor(ui.ThemeBgColor)
	field.SetLabelStyle(tcell.StyleDefault.Foreground(ui.ThemeTextColor).Background(ui.ThemeBgColor))
	field.SetFieldStyle(tcell.StyleDefault.Foreground(ui.ThemeTextColor).Background(ui.ThemeInputBg))
	field.SetPlaceholderStyle(tcell.StyleDefault.Foreground(ui.ThemeMutedTextColor).Background(ui.ThemeInputBg))
	return field
}

// ApplyThemeTree recursively applies the active theme palette to a tview
// primitive tree so nested Flex/Pages/ResponsiveSplit containers and widgets
// never retain stale background or text styles after a runtime theme switch.
func ApplyThemeTree(p tview.Primitive) {
	if p == nil {
		return
	}
	switch v := p.(type) {
	case *Header:
		v.SetBackgroundColor(ui.ThemeHeaderBg)
		v.SetTextColor(ui.ThemeTextColor)
	case *StatusBar:
		v.SetBackgroundColor(ui.ThemeStatusBarBg)
		v.SetTextColor(ui.ThemeTextColor)
	case *NavBar:
		v.ApplyTheme()
	case *ResponsiveSplit:
		v.SetBackgroundColor(ui.ThemeBgColor)
		v.SetBorderColor(ui.ThemeBorderColor)
		v.SetTitleColor(ui.ThemeTitleColor)
		ApplyThemeTree(v.first)
		ApplyThemeTree(v.second)
	case *tview.Flex:
		v.SetBackgroundColor(ui.ThemeBgColor)
		v.SetBorderColor(ui.ThemeBorderColor)
		v.SetTitleColor(ui.ThemeTitleColor)
		for i := 0; i < v.GetItemCount(); i++ {
			ApplyThemeTree(v.GetItem(i))
		}
	case *tview.Pages:
		v.SetBackgroundColor(ui.ThemeBgColor)
		if _, front := v.GetFrontPage(); front != nil {
			ApplyThemeTree(front)
		}
	case *tview.List:
		StyleSelectableList(v)
	case *tview.Table:
		v.SetBackgroundColor(ui.ThemeBgColor)
		v.SetBorderColor(ui.ThemeBorderColor)
		v.SetTitleColor(ui.ThemeTitleColor)
		v.SetBordersColor(ui.ThemeBorderColor)
		v.SetSelectedStyle(tcell.StyleDefault.Foreground(ui.ThemeSelTextFocus).Background(ui.ThemeSelectionColor))
	case *tview.TextView:
		v.SetBackgroundColor(ui.ThemeBgColor)
		v.SetTextColor(ui.ThemeTextColor)
		v.SetBorderColor(ui.ThemeBorderColor)
		v.SetTitleColor(ui.ThemeTitleColor)
	case *tview.TextArea:
		v.SetBackgroundColor(ui.ThemeBgColor)
		v.SetBorderColor(ui.ThemeBorderColor)
		v.SetTitleColor(ui.ThemeTitleColor)
		v.SetTextStyle(tcell.StyleDefault.Foreground(ui.ThemeTextColor).Background(ui.ThemeInputBg))
		v.SetPlaceholderStyle(tcell.StyleDefault.Foreground(ui.ThemeMutedTextColor).Background(ui.ThemeInputBg))
		v.SetSelectedStyle(tcell.StyleDefault.Foreground(ui.ThemeSelTextFocus).Background(ui.ThemeSelectionColor))
	case *tview.InputField:
		StyleInputField(v)
	case *tview.DropDown:
		v.SetBackgroundColor(ui.ThemeBgColor)
		v.SetLabelColor(ui.ThemeTextColor)
		v.SetFieldBackgroundColor(ui.ThemeInputBg)
		v.SetFieldTextColor(ui.ThemeTextColor)
		v.SetListStyles(
			tcell.StyleDefault.Background(ui.ThemeButtonBg).Foreground(ui.ThemeTextColor),
			tcell.StyleDefault.Background(ui.ThemeSelectionColor).Foreground(ui.ThemeSelTextFocus),
		)
	case *tview.Form:
		v.SetBackgroundColor(ui.ThemeBgColor)
		v.SetBorderColor(ui.ThemeBorderColor)
		v.SetTitleColor(ui.ThemeTitleColor)
		v.SetLabelColor(ui.ThemeTextColor)
		v.SetFieldBackgroundColor(ui.ThemeInputBg)
		v.SetFieldTextColor(ui.ThemeTextColor)
		v.SetButtonStyle(tcell.StyleDefault.Background(ui.ThemeButtonBg).Foreground(ui.ThemeButtonTextColor))
		v.SetButtonActivatedStyle(tcell.StyleDefault.Background(ui.ThemeButtonFocusBg).Foreground(ui.ThemeButtonFocusText))
		for i := 0; i < v.GetFormItemCount(); i++ {
			ApplyThemeTree(v.GetFormItem(i))
		}
	case *tview.Button:
		StyleButton(v, ButtonNormal)
	case *tview.Box:
		v.SetBackgroundColor(ui.ThemeBgColor)
		v.SetBorderColor(ui.ThemeBorderColor)
		v.SetTitleColor(ui.ThemeTitleColor)
	}
}

type focusableBox interface {
	SetFocusFunc(func()) *tview.Box
	SetBlurFunc(func()) *tview.Box
	SetBorderColor(tcell.Color) *tview.Box
}

func StyleFocusBorder(box focusableBox) {
	box.SetFocusFunc(func() { box.SetBorderColor(ui.ThemeFocusColor) })
	box.SetBlurFunc(func() { box.SetBorderColor(ui.ThemeBorderColor) })
}
