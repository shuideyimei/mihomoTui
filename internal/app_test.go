package app

import (
	"reflect"
	"sync"
	"testing"
	"time"

	"mihomoTui/internal/ui/pages"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type lifecycleRecorder struct {
	name   string
	mu     *sync.Mutex
	events *[]string
}

type navigationGuardRecorder struct {
	lifecycleRecorder
	requested bool
}

func (g *navigationGuardRecorder) RequestDeactivate(func()) bool {
	g.requested = true
	return false
}

func (r *lifecycleRecorder) Activate() {
	r.record("activate:" + r.name)
}

func TestGlobalShortcutsDoNotInterceptTextInput(t *testing.T) {
	app := NewApp("test", "test")
	input := tview.NewInputField()
	app.app.SetFocus(input)
	event := tcell.NewEventKey(tcell.KeyRune, '?', tcell.ModNone)

	if got := app.handleGlobalKeys(event); got != event {
		t.Fatal("text input event should be returned to the focused input")
	}
	if app.showingHelp {
		t.Fatal("typing ? in an input should not open help")
	}
}

func TestConnectionsPageOwnsF5Refresh(t *testing.T) {
	app := NewApp("test", "test")
	app.currentPage = 2
	event := tcell.NewEventKey(tcell.KeyF5, 0, tcell.ModNone)

	if got := app.handleGlobalKeys(event); got != event {
		t.Fatal("F5 should be returned to the connections page")
	}
	if app.currentPage != 2 {
		t.Fatal("F5 on connections should not navigate to logs")
	}
}

func TestNavigationGuardCanDeferPageSwitch(t *testing.T) {
	var mu sync.Mutex
	var events []string
	guard := &navigationGuardRecorder{
		lifecycleRecorder: lifecycleRecorder{name: "guard", mu: &mu, events: &events},
	}
	app := NewApp("test", "test")
	app.pageLifecycle["dashboard"] = guard

	app.switchPage(1)

	if !guard.requested {
		t.Fatal("expected current page navigation guard to be consulted")
	}
	if app.currentPage != 0 {
		t.Fatal("guarded navigation should leave the current page unchanged")
	}
}

func TestCommandPaletteOpensAndCloses(t *testing.T) {
	app := NewApp("test", "test")
	app.rootPages = tview.NewPages()
	previous := tview.NewBox()
	app.app.SetFocus(previous)

	app.showCommandPalette()
	if !app.showingPalette {
		t.Fatal("command palette should be visible")
	}
	app.hideCommandPalette()
	if app.showingPalette {
		t.Fatal("command palette should be hidden")
	}
	if app.app.GetFocus() != previous {
		t.Fatal("closing command palette should restore previous focus")
	}
}

func TestCommandPaletteIncludesActionsAndThemes(t *testing.T) {
	app := NewApp("test", "test")
	items := app.buildPaletteItems()
	if len(items) <= len(app.pageInfo) {
		t.Fatalf("expected command palette to include actions beyond pages, got %d items", len(items))
	}
	foundDNS, foundDark, foundLight := false, false, false
	for _, it := range items {
		if it.keywords == "dns lookup query resolve domain" {
			foundDNS = true
		}
		if it.subtitle == "dark" {
			foundDark = true
		}
		if it.subtitle == "light" {
			foundLight = true
		}
	}
	if !foundDNS {
		t.Fatal("expected DNS lookup action in command palette")
	}
	if !foundDark || !foundLight {
		t.Fatalf("expected dark and light theme actions in command palette (dark=%v, light=%v)", foundDark, foundLight)
	}
}

func TestGlobalShortcutsHandleKeyCtrlQ(t *testing.T) {
	app := NewApp("test", "test")
	app.statusBar = nil
	// Real terminals emit byte 0x11 as KeyCtrlQ with Rune()==0 and ModNone.
	ev := tcell.NewEventKey(tcell.KeyCtrlQ, 0, tcell.ModNone)
	if got := app.handleGlobalKeys(ev); got != nil {
		t.Fatal("expected KeyCtrlQ to be handled by global quit shortcut")
	}
}

func TestCommandPaletteShortcuts_ColonFullWidthAndCtrlP(t *testing.T) {
	triggers := []*tcell.EventKey{
		tcell.NewEventKey(tcell.KeyRune, ':', tcell.ModNone),
		tcell.NewEventKey(tcell.KeyRune, '：', tcell.ModNone),
		tcell.NewEventKey(tcell.KeyRune, ';', tcell.ModShift),
		tcell.NewEventKey(tcell.KeyCtrlP, 0, tcell.ModNone),
	}
	for _, ev := range triggers {
		app := NewApp("test", "test")
		app.rootPages = tview.NewPages()
		if got := app.handleGlobalKeys(ev); got != nil {
			t.Fatalf("expected trigger %v to open command palette", ev.Name())
		}
		if !app.showingPalette {
			t.Fatalf("expected showingPalette=true for %v", ev.Name())
		}
		// Ctrl+P should also close the open command palette.
		if got := app.handleGlobalKeys(tcell.NewEventKey(tcell.KeyCtrlP, 0, tcell.ModNone)); got != nil {
			t.Fatal("expected Ctrl+P to close command palette")
		}
		if app.showingPalette {
			t.Fatal("expected showingPalette=false after Ctrl+P close")
		}
	}
}

func TestCommandPaletteColonDoesNotInterruptInputField(t *testing.T) {
	app := NewApp("test", "test")
	app.rootPages = tview.NewPages()
	input := tview.NewInputField()
	app.app.SetFocus(input)

	ev := tcell.NewEventKey(tcell.KeyRune, ':', tcell.ModNone)
	if got := app.handleGlobalKeys(ev); got != ev {
		t.Fatal("typing ':' inside InputField should pass through")
	}
	if app.showingPalette {
		t.Fatal("typing ':' inside InputField should not open command palette")
	}
	// Ctrl+P should still open palette even when InputField has focus.
	if got := app.handleGlobalKeys(tcell.NewEventKey(tcell.KeyCtrlP, 0, tcell.ModNone)); got != nil {
		t.Fatal("expected Ctrl+P to open command palette from InputField")
	}
	if !app.showingPalette {
		t.Fatal("expected showingPalette=true after Ctrl+P from InputField")
	}
}

func TestHelpFullWidthQuestionMark(t *testing.T) {
	app := NewApp("test", "test")
	app.rootPages = tview.NewPages()
	app.helpPage = tview.NewBox()
	app.rootPages.AddPage("help", app.helpPage, true, false)
	previous := tview.NewBox()
	app.app.SetFocus(previous)

	ev := tcell.NewEventKey(tcell.KeyRune, '？', tcell.ModNone)
	if got := app.handleGlobalKeys(ev); got != nil {
		t.Fatal("expected full-width '？' to open help")
	}
	if !app.showingHelp {
		t.Fatal("expected showingHelp=true after full-width '？'")
	}
	if got := app.handleGlobalKeys(ev); got != nil {
		t.Fatal("expected full-width '？' to close help")
	}
	if app.showingHelp {
		t.Fatal("expected showingHelp=false after second full-width '？'")
	}
}

func TestHelpAllowsScrollKeys(t *testing.T) {
	app := NewApp("test", "test")
	app.showingHelp = true
	event := tcell.NewEventKey(tcell.KeyPgDn, 0, tcell.ModNone)

	if got := app.handleGlobalKeys(event); got != event {
		t.Fatal("help should pass scroll keys to the help view")
	}
}

func (r *lifecycleRecorder) Deactivate() {
	r.record("deactivate:" + r.name)
}

func (r *lifecycleRecorder) record(event string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	*r.events = append(*r.events, event)
}

func TestLifecycleTransitionsAreOrdered(t *testing.T) {
	var mu sync.Mutex
	var events []string
	first := &lifecycleRecorder{name: "first", mu: &mu, events: &events}
	second := &lifecycleRecorder{name: "second", mu: &mu, events: &events}

	app := NewApp("test", "test")
	app.pageLifecycle = map[string]pages.ActivatablePage{
		"first":  first,
		"second": second,
	}
	go app.runLifecycle()

	app.activatePage("first")
	app.transitionPages("first", "second")
	app.enqueueLifecycle(lifecycleTransition{deactivate: second, stop: true})

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		done := len(events) == 4
		mu.Unlock()
		if done {
			break
		}
		time.Sleep(time.Millisecond)
	}

	mu.Lock()
	defer mu.Unlock()
	want := []string{
		"activate:first",
		"deactivate:first",
		"activate:second",
		"deactivate:second",
	}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("expected lifecycle order %v, got %v", want, events)
	}
}
