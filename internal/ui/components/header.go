package components

import (
	"context"
	"fmt"
	"log"
	"mihomoTui/internal/api"
	"mihomoTui/internal/events"
	"mihomoTui/internal/i18n"
	"mihomoTui/internal/ui"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/rivo/tview"
)

// Header represents the top header bar
type Header struct {
	*tview.TextView
	mu          sync.RWMutex
	appName     string
	appVersion  string
	coreVersion string
	endpoint    string
	connected   bool

	bus    *events.Bus
	unsubs []func()
	ctx    context.Context
	cancel context.CancelFunc
}

// NewHeader creates a new header component
func NewHeader(appName, version string) *Header {
	header := &Header{
		TextView:   tview.NewTextView(),
		appName:    appName,
		appVersion: version,
		connected:  false,
	}

	header.setupStyle()
	header.updateContent()
	return header
}

// setupStyle configures the header appearance
func (h *Header) setupStyle() {
	h.SetBorderPadding(0, 0, 1, 1)
	h.SetTextAlign(tview.AlignLeft)
	h.SetDynamicColors(true)
	h.SetWrap(false)
	h.SetBackgroundColor(ui.ThemeHeaderBg)
	h.SetTextColor(ui.ThemeTextColor)
}

// ApplyTheme reapplies theme colors to the header.
func (h *Header) ApplyTheme() {
	ui.Updater.PostUi(func() {
		h.SetBackgroundColor(ui.ThemeHeaderBg)
		h.SetTextColor(ui.ThemeTextColor)
		h.mu.RLock()
		h.updateContent()
		h.mu.RUnlock()
	})
}

func formatEndpointHost(raw string) string {
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	if u.Host != "" {
		return u.Host
	}
	return raw
}

// updateContent updates the header content. Caller must hold h.mu or be on UI thread during init.
func (h *Header) updateContent() {
	status := ui.ThemeTagDisconnected + "○ " + i18n.T("header.disconnected") + ui.ThemeTagWhite
	if h.connected {
		status = ui.ThemeTagConnected + "● " + i18n.T("header.connected") + ui.ThemeTagWhite
	}

	coreVer := h.coreVersion
	if coreVer == "" {
		coreVer = "unknown"
	}

	content := strings.Builder{}
	content.WriteString(fmt.Sprintf("%s %s", h.appName, h.appVersion))
	content.WriteString(fmt.Sprintf(" | %s: %s", i18n.T("header.core"), coreVer))
	if h.endpoint != "" {
		content.WriteString(fmt.Sprintf(" | [gray]%s[white]", h.endpoint))
	}
	content.WriteString(fmt.Sprintf(" | %s", status))

	h.SetText(ui.AdaptTags(content.String()))
}

// StartMonitoring performs an initial health check, subscribes to API/theme events,
// and starts a periodic 10s health-check loop until Deactivate is called.
func (h *Header) StartMonitoring(bus *events.Bus) {
	h.Deactivate()

	h.mu.Lock()
	h.bus = bus
	ctx, cancel := context.WithCancel(context.Background())
	h.ctx = ctx
	h.cancel = cancel
	if bus != nil {
		h.unsubs = append(h.unsubs,
			bus.Subscribe(events.TopicAPIClientChanged, func(_ interface{}) {
				go h.SetHeaderInfo()
			}),
			bus.Subscribe(events.TopicThemeChanged, func(_ interface{}) {
				h.ApplyTheme()
			}),
		)
	}
	h.mu.Unlock()

	h.SetHeaderInfo()

	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if ctx.Err() != nil {
					return
				}
				h.SetHeaderInfo()
			}
		}
	}()
}

// Deactivate stops header background monitoring and unsubscribes event handlers.
func (h *Header) Deactivate() {
	h.mu.Lock()
	if h.cancel != nil {
		h.cancel()
		h.cancel = nil
	}
	unsubs := h.unsubs
	h.unsubs = nil
	h.mu.Unlock()

	for _, unsub := range unsubs {
		unsub()
	}
}

// SetHeaderInfo retrieves basic information about the connected Mihomo core.
// All tview UI updates run on the UI goroutine via PostUi.
func (h *Header) SetHeaderInfo() {
	if api.Client == nil {
		return
	}
	endpoint := formatEndpointHost(api.Client.GetBaseURL())
	err := api.Client.HealthCheck()
	if err != nil {
		log.Printf("Failed to check health: %v", err)
	}
	connected := err == nil

	var coreVersion string
	if connected {
		version, vErr := api.Client.GetVersion()
		if vErr != nil {
			log.Printf("Failed to get version: %v", vErr)
		}
		if version != nil {
			coreVersion = version.Version
		} else {
			coreVersion = "unknown"
		}
	} else {
		coreVersion = "unknown"
	}

	h.mu.RLock()
	bus := h.bus
	h.mu.RUnlock()

	if bus != nil {
		bus.Publish(events.TopicConnectionStatus, events.ConnectionStatusEvent{
			Connected:   connected,
			CoreVersion: coreVersion,
		})
	}

	ui.Updater.PostUi(func() {
		h.mu.Lock()
		h.connected = connected
		h.coreVersion = coreVersion
		h.endpoint = endpoint
		h.updateContent()
		h.mu.Unlock()
	})
}

// UpdateTexts refreshes the header labels when language changes.
func (h *Header) UpdateTexts() {
	ui.Updater.PostUi(func() {
		h.mu.RLock()
		h.updateContent()
		h.mu.RUnlock()
	})
}
