package pages

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
	"time"

	"mihomoTui/internal/api"
	"mihomoTui/internal/events"
	"mihomoTui/internal/models"
)

// newDashboardMockServer creates an httptest.Server that serves the minimal
// endpoints needed by the Dashboard page:
//   - GET /configs     — used by periodicUpdates → updateProxyStatusData
//   - GET /connections — used by periodicUpdates → updateConnectionsData
//   - GET /memory      — blocks until request context is cancelled, simulating
//     the long-lived SSE connection of the real /memory endpoint
//
// The /memory handler is designed so that startStreamMemoryUsage exits promptly
// when Deactivate cancels the dashboard's context, avoiding a 5-second retry sleep.
func newDashboardMockServer() *httptest.Server {
	mux := http.NewServeMux()

	mux.HandleFunc("/configs", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(models.Config{
			Port:      7890,
			SocksPort: 7891,
			MixedPort: 7890,
			AllowLan:  false,
			Mode:      "rule",
			LogLevel:  "info",
			Tun:       map[string]interface{}{"enable": true},
		})
	})

	mux.HandleFunc("/connections", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(struct {
			Connections     []models.Connection `json:"connections"`
			ConnectionCount int                 `json:"connectionCount"`
		}{
			Connections:     []models.Connection{},
			ConnectionCount: 0,
		})
	})

	// /memory holds the connection open (simulating SSE) until the client
	// cancels the request context.  This lets startStreamMemoryUsage observe
	// the cancellation and exit without the 5s retry sleep.
	mux.HandleFunc("/memory", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		<-r.Context().Done()
	})

	return httptest.NewServer(mux)
}

// ---------------------------------------------------------------------------
// TestNewDashboardPage_NonNil
// ---------------------------------------------------------------------------

func TestNewDashboardPage_NonNil(t *testing.T) {
	dash := NewDashboardPage()
	if dash == nil {
		t.Fatal("NewDashboardPage() returned nil")
	}
	if _, ok := interface{}(dash).(ActivatablePage); !ok {
		t.Fatal("NewDashboardPage() does not implement ActivatablePage")
	}
}

// ---------------------------------------------------------------------------
// TestDashboard_ActivateDeactivate_GoroutineLeak
// ---------------------------------------------------------------------------

func TestDashboard_ActivateDeactivate_GoroutineLeak(t *testing.T) {
	srv := newDashboardMockServer()
	defer srv.Close()
	api.UpdateClient(srv.URL, "")

	baseCount := runtime.NumGoroutine()

	dash := NewDashboardPage()
	dash.Activate()
	dash.Deactivate()

	// Give background goroutines time to observe the cancelled context and
	// exit.  periodicUpdates reads ctx.Done() and returns; the blocking
	// /memory mock unblocks when the request context is cancelled so
	// startStreamMemoryUsage also returns quickly.
	time.Sleep(500 * time.Millisecond)

	finalCount := runtime.NumGoroutine()
	diff := finalCount - baseCount
	if diff > 2 {
		t.Errorf("expected at most 2 leaked goroutines, got %d (base=%d, final=%d)",
			diff, baseCount, finalCount)
	}
}

// ---------------------------------------------------------------------------
// TestDashboard_BasicLayout
// ---------------------------------------------------------------------------

func TestDashboard_BasicLayout(t *testing.T) {
	dash := NewDashboardPage()
	if dash == nil {
		t.Fatal("NewDashboardPage() returned nil")
	}

	// All of these are created in setupLayout / create* helpers and must be
	// non-nil after construction.

	if dash.connectionsBox == nil {
		t.Error("connectionsBox is nil — expected *tview.TextView")
	}
	if dash.systemInfoBox == nil {
		t.Error("systemInfoBox is nil — expected *tview.TextView")
	}
	if dash.controlButtons == nil {
		t.Error("controlButtons is nil — expected *tview.Flex")
	}
	if dash.allowLanBtn == nil {
		t.Error("allowLanBtn is nil — expected *tview.Button")
	}
	if dash.tunBtn == nil {
		t.Error("tunBtn is nil — expected *tview.Button")
	}
	if dash.statusText == nil {
		t.Error("statusText is nil — expected *tview.TextView")
	}
	if dash.operationStatus == nil {
		t.Error("operationStatus is nil — expected *tview.TextView")
	}
	if dash.buttonNav == nil {
		t.Error("buttonNav is nil — expected *components.FocusNavigator")
	}
	if dash.Flex == nil {
		t.Error("Flex is nil — expected *tview.Flex")
	}
}

// ---------------------------------------------------------------------------
// TestDashboard_RefreshDoesNotPanic
// ---------------------------------------------------------------------------

func TestDashboard_RefreshDoesNotPanic(t *testing.T) {
	srv := newDashboardMockServer()
	defer srv.Close()
	api.UpdateClient(srv.URL, "")

	dash := NewDashboardPage()

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Refresh panicked: %v", r)
		}
	}()

	// Refresh is synchronous (it launches a goroutine and returns), but the
	// goroutine it spawns calls updateConnectionsData, updateProxyStatusData
	// and updateSystemInfo, all of which make API calls and queue UI updates.
	dash.Refresh()

	// Allow the spawned goroutine to complete its work.
	time.Sleep(500 * time.Millisecond)
}

func TestRenderSparkline(t *testing.T) {
	if got := renderSparkline(nil, 5); got != "▁▁▁▁▁" {
		t.Fatalf("empty sparkline = %q, want ▁▁▁▁▁", got)
	}
	got := renderSparkline([]int64{0, 50, 100}, 4)
	if len([]rune(got)) != 4 {
		t.Fatalf("expected width 4, got %d (%q)", len([]rune(got)), got)
	}
	if !strings.HasSuffix(got, "█") {
		t.Fatalf("expected peak bar at end, got %q", got)
	}
}

func TestBuildConnectionsSummary(t *testing.T) {
	conns := []models.Connection{
		{ID: "1", Metadata: models.ConnectionMetadata{Network: "tcp", Host: "google.com"}, Upload: 100, Download: 900, Chains: []string{"HK-01"}},
		{ID: "2", Metadata: models.ConnectionMetadata{Network: "udp", Host: "dns.google"}, Upload: 50, Download: 50, Chains: []string{"DIRECT"}},
	}
	out := buildConnectionsSummary(conns)
	for _, want := range []string{"TCP: 1", "UDP: 1", "google.com", "HK-01"} {
		if !strings.Contains(out, want) {
			t.Fatalf("summary missing %q: %s", want, out)
		}
	}
}

func TestDashboard_TrafficEventUpdatesTotals(t *testing.T) {
	bus := events.NewBus()
	dash := NewDashboardPage(bus)
	dash.Activate()
	defer dash.Deactivate()

	bus.Publish(events.TopicTrafficUpdated, events.TrafficUpdatedEvent{Up: 128, Down: 1024})
	dash.mutex.RLock()
	totUp, totDown := dash.totalUp, dash.totalDown
	dash.mutex.RUnlock()
	if totUp != 128 || totDown != 1024 {
		t.Fatalf("totals = (%d, %d), want (128, 1024)", totUp, totDown)
	}
}
