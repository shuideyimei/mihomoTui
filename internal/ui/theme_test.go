package ui

import (
	"strings"
	"testing"
)

func TestThemes_OnlyDarkAndLight(t *testing.T) {
	themes := AvailableThemes()
	if len(themes) != 2 {
		t.Fatalf("expected exactly 2 themes (dark, light), got %d", len(themes))
	}
	if themes[0].ID != "dark" || themes[1].ID != "light" {
		t.Fatalf("expected [dark, light], got [%s, %s]", themes[0].ID, themes[1].ID)
	}
	defer ApplyTheme("dark")

	if ApplyTheme("nonexistent-theme") {
		t.Fatal("expected ApplyTheme to return false for unknown theme")
	}
	if ApplyTheme("tokyo-night") {
		t.Fatal("expected old theme tokyo-night to be removed")
	}

	if !ApplyTheme("light") {
		t.Fatal("ApplyTheme(light) failed")
	}
	if !IsLightTheme() {
		t.Fatal("expected IsLightTheme() == true after applying light")
	}
	if NextThemeID("light") != "dark" {
		t.Fatalf("NextThemeID(light) = %q, want dark", NextThemeID("light"))
	}
	if NextThemeID("dark") != "light" {
		t.Fatalf("NextThemeID(dark) = %q, want light", NextThemeID("dark"))
	}
	if got := AdaptTags("[white]hello [gray]world[-]"); strings.Contains(got, "[white]") || strings.Contains(got, "[gray]") {
		t.Fatalf("AdaptTags did not convert tags in light mode: %q", got)
	}

	ApplyTheme("dark")
	if IsLightTheme() {
		t.Fatal("expected IsLightTheme() == false after applying dark")
	}
	if got := AdaptTags("[white]hello[-]"); got != "[white]hello[-]" {
		t.Fatalf("AdaptTags should be no-op in dark mode, got %q", got)
	}
}

func TestDelayColor(t *testing.T) {
	defer ApplyTheme("dark")
	for _, id := range []string{"dark", "light"} {
		ApplyTheme(id)
		if got := DelayColor(0); got != CurrentTheme().SecondaryText {
			t.Fatalf("[%s] DelayColor(0) = %v, want SecondaryText", id, got)
		}
		if got := DelayColor(80); got != CurrentTheme().DelayGood {
			t.Fatalf("[%s] DelayColor(80) = %v, want DelayGood", id, got)
		}
		if got := DelayColor(250); got != CurrentTheme().DelayWarn {
			t.Fatalf("[%s] DelayColor(250) = %v, want DelayWarn", id, got)
		}
		if got := DelayColor(600); got != CurrentTheme().DelayBad {
			t.Fatalf("[%s] DelayColor(600) = %v, want DelayBad", id, got)
		}
	}
}
