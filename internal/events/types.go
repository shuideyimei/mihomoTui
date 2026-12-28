package events

// Event topics
const (
	TopicLanguageChanged  = "language.changed"
	TopicConfigSwitched   = "config.switched"
	TopicProxyModeChanged = "proxymode.changed"
	TopicThemeChanged     = "theme.changed"
	TopicAPIClientChanged = "api.changed"
	TopicTrafficUpdated   = "traffic.updated"
	TopicConnectionStatus = "connection.status"
)

// LanguageChangedEvent is triggered when the UI language changes.
type LanguageChangedEvent struct {
	Language string
}

// ConfigSwitchedEvent is triggered when Mihomo config profile is switched.
type ConfigSwitchedEvent struct {
	Path string
}

// ProxyModeChangedEvent is triggered when proxy mode (rule/global/direct) changes.
type ProxyModeChangedEvent struct {
	Mode string
}

// ThemeChangedEvent is triggered when the UI color theme changes.
type ThemeChangedEvent struct {
	Theme string
}

// APIClientChangedEvent is triggered when the Mihomo controller endpoint changes.
type APIClientChangedEvent struct {
	BaseURL string
}

// TrafficUpdatedEvent carries a live traffic sample from the status bar stream.
type TrafficUpdatedEvent struct {
	Up   int64
	Down int64
}

// ConnectionStatusEvent reflects the controller health check status.
type ConnectionStatusEvent struct {
	Connected   bool
	CoreVersion string
}
