package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestManager_ThemeDelayAndEndpoints(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	m := &Manager{config: DefaultConfig(), configPath: path}

	if err := m.SetTheme("light"); err != nil {
		t.Fatalf("SetTheme failed: %v", err)
	}
	if err := m.SetDelayTestConfig("https://cp.cloudflare.com/generate_204", 4500); err != nil {
		t.Fatalf("SetDelayTestConfig failed: %v", err)
	}
	if err := m.UpsertEndpoint(NamedEndpoint{Name: "home", BaseURL: "http://10.0.0.1:9090", Secret: "s1"}); err != nil {
		t.Fatalf("UpsertEndpoint failed: %v", err)
	}
	if err := m.UpsertEndpoint(NamedEndpoint{Name: "home", BaseURL: "http://10.0.0.2:9090", Secret: "s2"}); err != nil {
		t.Fatalf("UpsertEndpoint update failed: %v", err)
	}
	if eps := m.GetEndpoints(); len(eps) != 1 || eps[0].BaseURL != "http://10.0.0.2:9090" {
		t.Fatalf("unexpected endpoints after upsert: %+v", eps)
	}

	// Reload from disk and verify persistence
	reloaded := &Manager{config: DefaultConfig(), configPath: path}
	if err := reloaded.Load(); err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if got := reloaded.GetTheme(); got != "light" {
		t.Fatalf("theme = %q, want light", got)
	}
	if got := reloaded.GetDelayTestURL(); got != "https://cp.cloudflare.com/generate_204" {
		t.Fatalf("delayTestURL = %q", got)
	}
	if got := reloaded.GetDelayTimeout(); got != 4500 {
		t.Fatalf("delayTimeout = %d, want 4500", got)
	}
	if err := reloaded.DeleteEndpoint("home"); err != nil {
		t.Fatalf("DeleteEndpoint failed: %v", err)
	}
	if len(reloaded.GetEndpoints()) != 0 {
		t.Fatalf("expected 0 endpoints after delete")
	}
}

func TestManager_LoadLegacyConfigFillsDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	legacy := []byte(`{"api":{"base_url":"http://127.0.0.1:9091","secret":"abc"}}`)
	if err := os.WriteFile(path, legacy, 0600); err != nil {
		t.Fatalf("write legacy config failed: %v", err)
	}

	m := &Manager{config: &AppConfig{}, configPath: path}
	if err := m.Load(); err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if m.GetLanguage() != "zh" {
		t.Fatalf("expected default language zh, got %q", m.GetLanguage())
	}
	if m.GetTheme() != DefaultTheme {
		t.Fatalf("expected default theme %q, got %q", DefaultTheme, m.GetTheme())
	}
	if m.GetDelayTestURL() != DefaultDelayTestURL {
		t.Fatalf("expected default delay URL, got %q", m.GetDelayTestURL())
	}
	if m.GetDelayTimeout() != DefaultDelayTimeout {
		t.Fatalf("expected default delay timeout, got %d", m.GetDelayTimeout())
	}
}
