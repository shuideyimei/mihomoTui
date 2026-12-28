package ui

import (
	"strings"
	"sync"

	"mihomoTui/internal/i18n"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// ThemeSpec defines a complete terminal color palette for mihomoTui.
type ThemeSpec struct {
	ID              string
	Name            string
	LabelKey        string
	BgColor         tcell.Color
	BorderColor     tcell.Color
	TitleColor      tcell.Color
	HighlightBg     tcell.Color
	SelBgFocus      tcell.Color
	SelTextFocus    tcell.Color
	SelBgBlur       tcell.Color
	SelTextBlur     tcell.Color
	HeaderBg        tcell.Color
	StatusBarBg     tcell.Color
	FocusColor      tcell.Color
	ActiveColor     tcell.Color
	DangerColor     tcell.Color
	ButtonBg        tcell.Color
	ButtonText      tcell.Color
	ButtonFocusBg   tcell.Color
	ButtonFocusText tcell.Color
	InputBg         tcell.Color
	PrimaryText     tcell.Color
	SecondaryText   tcell.Color
	InverseText     tcell.Color
	DelayGood       tcell.Color
	DelayWarn       tcell.Color
	DelayBad        tcell.Color
}

// DisplayName returns the localized display name of the theme.
func (t ThemeSpec) DisplayName() string {
	if t.LabelKey != "" {
		if label := i18n.T(t.LabelKey); label != "" && label != t.LabelKey {
			return label
		}
	}
	return t.Name
}

var builtinThemes = []ThemeSpec{
	{
		ID:              "dark",
		Name:            "Dark",
		LabelKey:        "theme.dark",
		BgColor:         tcell.NewRGBColor(17, 19, 23),
		BorderColor:     tcell.NewRGBColor(58, 64, 76),
		TitleColor:      tcell.NewRGBColor(240, 242, 245),
		HighlightBg:     tcell.NewRGBColor(230, 232, 236),
		SelBgFocus:      tcell.NewRGBColor(230, 232, 236),
		SelTextFocus:    tcell.NewRGBColor(17, 19, 23),
		SelBgBlur:       tcell.NewRGBColor(43, 48, 59),
		SelTextBlur:     tcell.NewRGBColor(208, 213, 221),
		HeaderBg:        tcell.NewRGBColor(28, 31, 38),
		StatusBarBg:     tcell.NewRGBColor(28, 31, 38),
		FocusColor:      tcell.NewRGBColor(240, 242, 245),
		ActiveColor:     tcell.NewRGBColor(63, 185, 80),
		DangerColor:     tcell.NewRGBColor(248, 81, 73),
		ButtonBg:        tcell.NewRGBColor(38, 43, 53),
		ButtonText:      tcell.NewRGBColor(240, 242, 245),
		ButtonFocusBg:   tcell.NewRGBColor(240, 242, 245),
		ButtonFocusText: tcell.NewRGBColor(17, 19, 23),
		InputBg:         tcell.NewRGBColor(34, 38, 47),
		PrimaryText:     tcell.NewRGBColor(236, 239, 244),
		SecondaryText:   tcell.NewRGBColor(139, 148, 158),
		InverseText:     tcell.NewRGBColor(17, 19, 23),
		DelayGood:       tcell.NewRGBColor(63, 185, 80),
		DelayWarn:       tcell.NewRGBColor(210, 153, 34),
		DelayBad:        tcell.NewRGBColor(248, 81, 73),
	},
	{
		ID:              "light",
		Name:            "Light",
		LabelKey:        "theme.light",
		BgColor:         tcell.NewRGBColor(248, 249, 250),
		BorderColor:     tcell.NewRGBColor(156, 163, 175),
		TitleColor:      tcell.NewRGBColor(17, 24, 39),
		HighlightBg:     tcell.NewRGBColor(31, 41, 55),
		SelBgFocus:      tcell.NewRGBColor(31, 41, 55),
		SelTextFocus:    tcell.NewRGBColor(255, 255, 255),
		SelBgBlur:       tcell.NewRGBColor(209, 213, 219),
		SelTextBlur:     tcell.NewRGBColor(31, 41, 55),
		HeaderBg:        tcell.NewRGBColor(229, 231, 235),
		StatusBarBg:     tcell.NewRGBColor(229, 231, 235),
		FocusColor:      tcell.NewRGBColor(17, 24, 39),
		ActiveColor:     tcell.NewRGBColor(21, 128, 61),
		DangerColor:     tcell.NewRGBColor(185, 28, 28),
		ButtonBg:        tcell.NewRGBColor(216, 220, 227),
		ButtonText:      tcell.NewRGBColor(17, 24, 39),
		ButtonFocusBg:   tcell.NewRGBColor(17, 24, 39),
		ButtonFocusText: tcell.NewRGBColor(248, 249, 250),
		InputBg:         tcell.NewRGBColor(229, 231, 235),
		PrimaryText:     tcell.NewRGBColor(17, 24, 39),
		SecondaryText:   tcell.NewRGBColor(75, 85, 99),
		InverseText:     tcell.NewRGBColor(255, 255, 255),
		DelayGood:       tcell.NewRGBColor(21, 128, 61),
		DelayWarn:       tcell.NewRGBColor(180, 83, 9),
		DelayBad:        tcell.NewRGBColor(185, 28, 28),
	},
}

// Theme color variables updated whenever ApplyTheme runs.
var (
	themeMu                 sync.RWMutex
	activeTheme             = builtinThemes[0]
	applyThemeOnce          bool
	ThemeBgColor            = builtinThemes[0].BgColor
	ThemeBorderColor        = builtinThemes[0].BorderColor
	ThemeTitleColor         = builtinThemes[0].TitleColor
	ThemeHighlightBg        = builtinThemes[0].HighlightBg
	ThemeSelBgFocus         = builtinThemes[0].SelBgFocus
	ThemeSelTextFocus       = builtinThemes[0].SelTextFocus
	ThemeSelBgBlur          = builtinThemes[0].SelBgBlur
	ThemeSelTextBlur        = builtinThemes[0].SelTextBlur
	ThemeHeaderBg           = builtinThemes[0].HeaderBg
	ThemeStatusBarBg        = builtinThemes[0].StatusBarBg
	ThemeFocusColor         = builtinThemes[0].FocusColor
	ThemeActiveColor        = builtinThemes[0].ActiveColor
	ThemeDangerColor        = builtinThemes[0].DangerColor
	ThemeSelectionColor     = builtinThemes[0].SelBgFocus
	ThemeSelectionBlurColor = builtinThemes[0].SelBgBlur
	ThemeButtonBg           = builtinThemes[0].ButtonBg
	ThemeButtonTextColor    = builtinThemes[0].ButtonText
	ThemeButtonFocusBg      = builtinThemes[0].ButtonFocusBg
	ThemeButtonFocusText    = builtinThemes[0].ButtonFocusText
	ThemeInputBg            = builtinThemes[0].InputBg
	ThemeTextColor          = builtinThemes[0].PrimaryText
	ThemeMutedTextColor     = builtinThemes[0].SecondaryText
	ThemeInverseTextColor   = builtinThemes[0].InverseText
)

var lightTagReplacer = strings.NewReplacer(
	"[white::b]", "[#111827::b]",
	"[white]", "[#111827]",
	"[gray]", "[#4b5563]",
	"[yellow::b]", "[#b45309::b]",
	"[yellow]", "[#b45309]",
	"[green::b]", "[#15803d::b]",
	"[green]", "[#15803d]",
	"[cyan]", "[#0369a1]",
	"[red]", "[#b91c1c]",
	"[blue]", "[#1d4ed8]",
)

// IsLightTheme reports whether the active theme is the light theme.
func IsLightTheme() bool {
	themeMu.RLock()
	defer themeMu.RUnlock()
	return activeTheme.ID == "light"
}

// AdaptTags converts dark-oriented inline tview color tags to high-contrast
// equivalents when the light theme is active. In dark mode it is a no-op.
func AdaptTags(s string) string {
	if !IsLightTheme() || s == "" {
		return s
	}
	return lightTagReplacer.Replace(s)
}

// AvailableThemes returns a copy of all built-in theme definitions.
func AvailableThemes() []ThemeSpec {
	out := make([]ThemeSpec, len(builtinThemes))
	copy(out, builtinThemes)
	return out
}

// CurrentTheme returns the currently active ThemeSpec.
func CurrentTheme() ThemeSpec {
	themeMu.RLock()
	defer themeMu.RUnlock()
	return activeTheme
}

// NextThemeID returns the theme ID following current in the built-in list.
func NextThemeID(current string) string {
	for i, th := range builtinThemes {
		if th.ID == current {
			return builtinThemes[(i+1)%len(builtinThemes)].ID
		}
	}
	return builtinThemes[0].ID
}

// DelayColor returns the semantic latency color for the active theme.
func DelayColor(delay int) tcell.Color {
	themeMu.RLock()
	th := activeTheme
	themeMu.RUnlock()

	if delay <= 0 {
		return th.SecondaryText
	}
	if delay < 150 {
		return th.DelayGood
	}
	if delay < 400 {
		return th.DelayWarn
	}
	return th.DelayBad
}

// ApplyTheme activates the theme with the given ID ("dark" or "light") and updates tview global styles.
// Returns false if the theme ID does not exist.
func ApplyTheme(id string) bool {
	var found *ThemeSpec
	for i := range builtinThemes {
		if builtinThemes[i].ID == id {
			found = &builtinThemes[i]
			break
		}
	}
	if found == nil {
		return false
	}

	themeMu.Lock()
	activeTheme = *found
	applyThemeOnce = true
	ThemeBgColor = found.BgColor
	ThemeBorderColor = found.BorderColor
	ThemeTitleColor = found.TitleColor
	ThemeHighlightBg = found.HighlightBg
	ThemeSelBgFocus = found.SelBgFocus
	ThemeSelTextFocus = found.SelTextFocus
	ThemeSelBgBlur = found.SelBgBlur
	ThemeSelTextBlur = found.SelTextBlur
	ThemeHeaderBg = found.HeaderBg
	ThemeStatusBarBg = found.StatusBarBg
	ThemeFocusColor = found.FocusColor
	ThemeActiveColor = found.ActiveColor
	ThemeDangerColor = found.DangerColor
	ThemeSelectionColor = found.SelBgFocus
	ThemeSelectionBlurColor = found.SelBgBlur
	ThemeButtonBg = found.ButtonBg
	ThemeButtonTextColor = found.ButtonText
	ThemeButtonFocusBg = found.ButtonFocusBg
	ThemeButtonFocusText = found.ButtonFocusText
	ThemeInputBg = found.InputBg
	ThemeTextColor = found.PrimaryText
	ThemeMutedTextColor = found.SecondaryText
	ThemeInverseTextColor = found.InverseText
	themeMu.Unlock()

	tview.Styles.PrimitiveBackgroundColor = found.BgColor
	tview.Styles.BorderColor = found.BorderColor
	tview.Styles.TitleColor = found.TitleColor
	tview.Styles.GraphicsColor = found.BorderColor
	tview.Styles.ContrastBackgroundColor = found.InputBg
	tview.Styles.MoreContrastBackgroundColor = found.ButtonFocusBg
	tview.Styles.PrimaryTextColor = found.PrimaryText
	tview.Styles.SecondaryTextColor = found.SecondaryText
	tview.Styles.TertiaryTextColor = found.SecondaryText
	tview.Styles.InverseTextColor = found.InverseText
	tview.Styles.ContrastSecondaryTextColor = found.SecondaryText
	return true
}

// InitTheme applies the global theme defaults to tview's style system.
// Idempotent: safe to call multiple times at startup.
func InitTheme() {
	themeMu.RLock()
	already := applyThemeOnce
	themeMu.RUnlock()
	if already {
		return
	}
	ApplyTheme("dark")
}

// StripFlagEmoji removes Regional Indicator characters (U+1F1E6-U+1F1FF)
// from display strings. These characters form flag emojis (e.g. 🇭🇰) but
// their terminal rendering width often mismatches the TUI library's width
// calculation, causing screen ghosting artifacts when content changes.
func StripFlagEmoji(s string) string {
	result := make([]rune, 0, len(s))
	for _, r := range s {
		if r >= 0x1F1E6 && r <= 0x1F1FF {
			continue
		}
		result = append(result, r)
	}
	return string(result)
}

// Theme tag constants (tview tag strings for inline text coloring)
const (
	ThemeTagError        = "[red]"
	ThemeTagSuccess      = "[green]"
	ThemeTagInfo         = "[yellow]"
	ThemeTagWhite        = "[white]"
	ThemeTagGray         = "[gray]"
	ThemeTagModeRule     = "[white]"  // subtle — default mode
	ThemeTagModeGlobal   = "[yellow]" // mild attention
	ThemeTagModeDirect   = "[green]"  // calm positive
	ThemeTagConnected    = "[green]"
	ThemeTagDisconnected = "[gray]"
)
