package pages

import (
	"runtime"
	"testing"
	"time"

	"mihomoTui/internal/api"
	"mihomoTui/internal/models"
	"mihomoTui/internal/testapi"
	"mihomoTui/internal/ui"

	"github.com/rivo/tview"
)

func init() {
	api.InitClient("http://test:9090", "test-secret")
	ui.InitUpdater(tview.NewApplication())
}

func TestNewConnectionsPage_NonNil(t *testing.T) {
	c := NewConnectionsPage()
	if c == nil {
		t.Fatal("NewConnectionsPage() returned nil")
	}
	if _, ok := interface{}(c).(ActivatablePage); !ok {
		t.Fatal("NewConnectionsPage() does not implement ActivatablePage")
	}
}

func TestConnections_ActivateDeactivate_GoroutineLeak(t *testing.T) {
	srv := testapi.NewMockMihomoServer()
	defer srv.Close()
	api.InitClient(srv.URL, "")

	c := NewConnectionsPage()
	c.Activate()
	time.Sleep(50 * time.Millisecond)

	baseCount := runtime.NumGoroutine()

	c.Deactivate()

	// Allow goroutines to settle: the auto-refresh goroutine (started by
	// Activate) must observe the cancelled context and exit.
	time.Sleep(200 * time.Millisecond)

	finalCount := runtime.NumGoroutine()
	diff := finalCount - baseCount
	if diff > 2 {
		t.Errorf("expected at most 2 leaked goroutines, got %d (base=%d, final=%d)",
			diff, baseCount, finalCount)
	}
}

func TestConnections_DeactivateNoPanic(t *testing.T) {
	c := NewConnectionsPage()

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Deactivate panicked: %v", r)
		}
	}()

	// Deactivate without calling Activate first — must not panic when
	// refreshCancel and refreshTicker are nil.
	c.Deactivate()
}

func TestShortConnID(t *testing.T) {
	if got := shortConnID("abc"); got != "abc" {
		t.Fatalf("shortConnID(abc) = %q, want abc", got)
	}
	if got := shortConnID("1234567890"); got != "12345678" {
		t.Fatalf("shortConnID(1234567890) = %q, want 12345678", got)
	}
}

func TestConnections_FilteredAndSortedSelectionMatchesRowID(t *testing.T) {
	c := NewConnectionsPage()
	c.connections = []models.Connection{
		{ID: "id-a", Metadata: models.ConnectionMetadata{Host: "alpha.com"}, Download: 100, Upload: 50},
		{ID: "id-b", Metadata: models.ConnectionMetadata{Host: "beta.com"}, Download: 5000, Upload: 10},
		{ID: "id-c", Metadata: models.ConnectionMetadata{Host: "gamma.com"}, Download: 200, Upload: 900},
	}
	c.filterText = "beta"
	c.updateConnectionsTable()

	if rows := c.connectionsTable.GetRowCount() - 1; rows != 1 {
		t.Fatalf("expected 1 filtered row, got %d", rows)
	}
	ref, _ := c.connectionsTable.GetCell(1, 0).GetReference().(string)
	if ref != "id-b" {
		t.Fatalf("row 1 reference = %q, want id-b", ref)
	}
	conn, ok := c.findConnectionByID(ref)
	if !ok || conn.Metadata.Host != "beta.com" {
		t.Fatalf("expected beta.com for id-b, got %+v (ok=%v)", conn, ok)
	}

	// Clear filter and sort by download descending
	c.filterText = ""
	c.sortMode = connSortDownload
	c.updateConnectionsTable()
	if got, _ := c.connectionsTable.GetCell(1, 0).GetReference().(string); got != "id-b" {
		t.Fatalf("download sort row 1 = %q, want id-b", got)
	}
}
