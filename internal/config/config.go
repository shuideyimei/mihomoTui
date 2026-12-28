package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// NamedEndpoint represents a saved Mihomo controller endpoint.
type NamedEndpoint struct {
	Name    string `json:"name"`
	BaseURL string `json:"base_url"`
	Secret  string `json:"secret"`
}

// AppConfig represents the application configuration
type AppConfig struct {
	// API settings
	API APIConfig `json:"api"`

	// Language setting ("zh" or "en")
	Language string `json:"language"`

	// Theme setting ("dark" or "light")
	Theme string `json:"theme,omitempty"`

	// Delay test settings
	DelayTestURL string `json:"delay_test_url,omitempty"`
	DelayTimeout int    `json:"delay_timeout,omitempty"`

	// Saved controller endpoints
	Endpoints []NamedEndpoint `json:"endpoints,omitempty"`
}

// GetValue returns configuration value by label
func (c *AppConfig) GetValue(label string) string {
	switch label {
	case "API地址":
		return c.API.BaseURL
	case "API密钥":
		return c.API.Secret
	default:
		return ""
	}
}

// SetValue sets configuration value by label
func (c *AppConfig) SetValue(label, value string) {
	switch label {
	case "API地址":
		c.API.BaseURL = value
	case "API密钥":
		c.API.Secret = value
	default:
		return
	}
}

// APIConfig represents API configuration
type APIConfig struct {
	BaseURL string `json:"base_url"`
	Secret  string `json:"secret"`
}

const (
	DefaultTheme        = "dark"
	DefaultDelayTestURL = "http://www.gstatic.com/generate_204"
	DefaultDelayTimeout = 3000
)

// DefaultConfig returns the default configuration
func DefaultConfig() *AppConfig {
	return &AppConfig{
		API: APIConfig{
			BaseURL: "http://127.0.0.1:9090",
			Secret:  "",
		},
		Language:     "zh",
		Theme:        DefaultTheme,
		DelayTestURL: DefaultDelayTestURL,
		DelayTimeout: DefaultDelayTimeout,
	}
}

// Manager handles application configuration
type Manager struct {
	config     *AppConfig
	configPath string
}

// NewManager creates a new configuration manager
func NewManager() *Manager {
	homeDir, _ := os.UserHomeDir()
	configDir := filepath.Join(homeDir, ".config", "mihomoTui")
	configPath := filepath.Join(configDir, "config.json")

	return &Manager{
		config:     DefaultConfig(),
		configPath: configPath,
	}
}

// Load loads configuration from file
func (m *Manager) Load() error {
	// Create config directory if it doesn't exist
	if err := os.MkdirAll(filepath.Dir(m.configPath), 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// Check if config file exists
	if _, err := os.Stat(m.configPath); os.IsNotExist(err) {
		// Config file doesn't exist, create with default values
		return m.Save()
	}

	// Read config file
	data, err := os.ReadFile(m.configPath)
	if err != nil {
		return fmt.Errorf("failed to read config file: %w", err)
	}

	// Parse JSON
	if err := json.Unmarshal(data, m.config); err != nil {
		return fmt.Errorf("failed to parse config file: %w", err)
	}

	// Fill defaults for fields added in newer versions
	if m.config.Language == "" {
		m.config.Language = "zh"
	}
	if m.config.Theme == "" {
		m.config.Theme = DefaultTheme
	}
	if m.config.DelayTestURL == "" {
		m.config.DelayTestURL = DefaultDelayTestURL
	}
	if m.config.DelayTimeout <= 0 {
		m.config.DelayTimeout = DefaultDelayTimeout
	}

	return nil
}

// Save saves configuration to file
func (m *Manager) Save() error {
	// Create config directory if it doesn't exist
	if err := os.MkdirAll(filepath.Dir(m.configPath), 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// Marshal to JSON
	data, err := json.MarshalIndent(m.config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := WriteFileAtomic(m.configPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// Get returns the current configuration
func (m *Manager) Get() *AppConfig {
	return m.config
}

// Set updates the configuration and persists to disk
func (m *Manager) Set(config *AppConfig) error {
	m.config = config
	return m.Save()
}

// SetInMemory updates the configuration in memory without persisting to disk.
func (m *Manager) SetInMemory(config *AppConfig) {
	m.config = config
}

// GetLanguage returns the current language setting
func (m *Manager) GetLanguage() string {
	if m.config.Language == "" {
		return "zh"
	}
	return m.config.Language
}

// SetLanguage sets the language and persists to disk
func (m *Manager) SetLanguage(lang string) error {
	m.config.Language = lang
	return m.Save()
}

// GetTheme returns the configured UI theme ID.
func (m *Manager) GetTheme() string {
	if m.config.Theme == "" {
		return DefaultTheme
	}
	return m.config.Theme
}

// SetTheme sets the UI theme ID and persists to disk.
func (m *Manager) SetTheme(theme string) error {
	if theme == "" {
		theme = DefaultTheme
	}
	m.config.Theme = theme
	return m.Save()
}

// GetDelayTestURL returns the configured delay test URL.
func (m *Manager) GetDelayTestURL() string {
	if m.config.DelayTestURL == "" {
		return DefaultDelayTestURL
	}
	return m.config.DelayTestURL
}

// GetDelayTimeout returns the configured delay test timeout in milliseconds.
func (m *Manager) GetDelayTimeout() int {
	if m.config.DelayTimeout <= 0 {
		return DefaultDelayTimeout
	}
	return m.config.DelayTimeout
}

// SetDelayTestConfig updates delay test URL and timeout and persists to disk.
func (m *Manager) SetDelayTestConfig(url string, timeout int) error {
	if url == "" {
		url = DefaultDelayTestURL
	}
	if timeout <= 0 {
		timeout = DefaultDelayTimeout
	}
	m.config.DelayTestURL = url
	m.config.DelayTimeout = timeout
	return m.Save()
}

// GetEndpoints returns a copy of saved named endpoints.
func (m *Manager) GetEndpoints() []NamedEndpoint {
	out := make([]NamedEndpoint, len(m.config.Endpoints))
	copy(out, m.config.Endpoints)
	return out
}

// UpsertEndpoint inserts or updates a saved endpoint by name and persists to disk.
func (m *Manager) UpsertEndpoint(ep NamedEndpoint) error {
	if ep.Name == "" {
		return fmt.Errorf("endpoint name cannot be empty")
	}
	if ep.BaseURL == "" {
		return fmt.Errorf("endpoint base URL cannot be empty")
	}
	for i, existing := range m.config.Endpoints {
		if existing.Name == ep.Name {
			m.config.Endpoints[i] = ep
			return m.Save()
		}
	}
	m.config.Endpoints = append(m.config.Endpoints, ep)
	return m.Save()
}

// DeleteEndpoint removes a saved endpoint by name and persists to disk.
func (m *Manager) DeleteEndpoint(name string) error {
	for i, existing := range m.config.Endpoints {
		if existing.Name == name {
			m.config.Endpoints = append(m.config.Endpoints[:i], m.config.Endpoints[i+1:]...)
			return m.Save()
		}
	}
	return fmt.Errorf("endpoint %q not found", name)
}

// GetAPI returns API configuration
func (m *Manager) GetAPI() APIConfig {
	return m.config.API
}

// SetAPI updates API configuration
func (m *Manager) SetAPI(config APIConfig) error {
	m.config.API = config
	return m.Save()
}

// Reset resets configuration to defaults
func (m *Manager) Reset() error {
	m.config = DefaultConfig()
	return m.Save()
}

// GetConfigPath returns the configuration file path
func (m *Manager) GetConfigPath() string {
	return m.configPath
}

// Backup creates a backup of the current configuration
func (m *Manager) Backup() error {
	backupPath := m.configPath + ".backup"

	// Read current config
	data, err := os.ReadFile(m.configPath)
	if err != nil {
		return fmt.Errorf("failed to read config for backup: %w", err)
	}

	// Write backup
	if err := WriteFileAtomic(backupPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write backup: %w", err)
	}

	return nil
}

// Restore restores configuration from backup
func (m *Manager) Restore() error {
	backupPath := m.configPath + ".backup"

	// Check if backup exists
	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		return fmt.Errorf("backup file not found")
	}

	// Read backup
	data, err := os.ReadFile(backupPath)
	if err != nil {
		return fmt.Errorf("failed to read backup: %w", err)
	}

	// Parse backup
	var config AppConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("failed to parse backup: %w", err)
	}

	// Update current config
	m.config = &config

	// Save restored config
	return m.Save()
}

// Validate validates the current configuration
func (m *Manager) Validate() error {
	config := m.config

	// Validate API config
	if config.API.BaseURL == "" {
		return fmt.Errorf("API base URL cannot be empty")
	}

	return nil
}

// Export exports configuration to a specified file
func (m *Manager) Export(path string) error {
	data, err := json.MarshalIndent(m.config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := WriteFileAtomic(path, data, 0600); err != nil {
		return fmt.Errorf("failed to write export file: %w", err)
	}

	return nil
}

// Import imports configuration from a specified file
func (m *Manager) Import(path string) error {
	// Read import file
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read import file: %w", err)
	}

	// Parse imported config
	var config AppConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("failed to parse import file: %w", err)
	}

	// Create temporary manager to validate
	tempManager := &Manager{config: &config}
	if err := tempManager.Validate(); err != nil {
		return fmt.Errorf("imported config is invalid: %w", err)
	}

	// Update current config
	m.config = &config

	// Save imported config
	return m.Save()
}

// GetEndpoint returns the full API endpoint with secret
func (m *Manager) GetEndpoint() (string, string) {
	return m.config.API.BaseURL, m.config.API.Secret
}

// SetEndpoint updates API endpoint and secret
func (m *Manager) SetEndpoint(baseURL, secret string) error {
	m.config.API.BaseURL = baseURL
	m.config.API.Secret = secret
	return m.Save()
}

// GetDataDir returns a default data directory
func (m *Manager) GetDataDir() string {
	homeDir, _ := os.UserHomeDir()
	return filepath.Join(homeDir, ".config", "mihomoTui")
}

// EnsureDataDir ensures the data directory exists
func (m *Manager) EnsureDataDir() error {
	return os.MkdirAll(m.GetDataDir(), 0755)
}
