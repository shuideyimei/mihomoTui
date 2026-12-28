package app

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"mihomoTui/internal/events"
	"mihomoTui/internal/testapi"
	"mihomoTui/internal/ui"
	"mihomoTui/internal/ui/pages"

	"github.com/gdamore/tcell/v2"
	"github.com/mattn/go-runewidth"
)

func screenSnapshot(a *App, sim tcell.SimulationScreen) string {
	read := func() string {
		cells, w, h := sim.GetContents()
		var b strings.Builder
		b.Grow((w + 1) * h)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				idx := y*w + x
				if idx < len(cells) && len(cells[idx].Runes) > 0 {
					r := cells[idx].Runes[0]
					b.WriteRune(r)
					if runewidth.RuneWidth(r) == 2 {
						x++ // skip continuation cell for wide CJK glyphs
					}
				} else {
					b.WriteByte(' ')
				}
			}
			b.WriteByte('\n')
		}
		return b.String()
	}

	if a == nil || a.app == nil {
		return read()
	}
	resCh := make(chan string, 1)
	go func() {
		a.app.QueueUpdate(func() {
			resCh <- read()
		})
	}()
	select {
	case snap := <-resCh:
		return snap
	case <-time.After(500 * time.Millisecond):
		return ""
	}
}

func waitForScreen(t *testing.T, a *App, sim tcell.SimulationScreen, substr string, timeout time.Duration) string {
	t.Helper()
	deadline := time.Now().Add(timeout)
	var last string
	for time.Now().Before(deadline) {
		last = screenSnapshot(a, sim)
		if strings.Contains(last, substr) {
			return last
		}
		time.Sleep(40 * time.Millisecond)
	}
	t.Fatalf("timed out after %v waiting for %q on screen.\n--- LAST SCREEN ---\n%s", timeout, substr, last)
	return last
}

func sendKey(a *App, key tcell.Key, r rune, mod tcell.ModMask) {
	a.app.QueueEvent(tcell.NewEventKey(key, r, mod))
}

func sendRune(a *App, r rune) {
	sendKey(a, tcell.KeyRune, r, tcell.ModNone)
}

func TestRealTUI_FullInteractiveJourney(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	srv := testapi.NewMockMihomoServer()
	defer func() {
		srv.CloseClientConnections()
		srv.Close()
	}()

	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatalf("failed to init simulation screen: %v", err)
	}
	sim.SetSize(120, 35)

	appInstance := NewApp("mihomoTui", "v0.1.0-e2e")
	appInstance.SetOverrides(srv.URL, "e2e-secret", "dark")
	appInstance.app.SetScreen(sim)

	if err := appInstance.Initialize(); err != nil {
		t.Fatalf("Initialize failed: %v", err)
	}

	runErrCh := make(chan error, 1)
	go func() {
		runErrCh <- appInstance.Run()
	}()
	// Ensure app.Stop() always runs before srv.Close() if a test fails early.
	defer appInstance.Stop()

	// Wait briefly for app.Run() to invoke sim.Init(), then resize to 120x35.
	time.Sleep(150 * time.Millisecond)
	sim.SetSize(120, 35)
	appInstance.app.QueueEvent(tcell.NewEventResize(120, 35))

	// 1. Dashboard: live header connection status, core version, top hosts, TCP/UDP counts, sparkline.
	waitForScreen(t, appInstance, sim, "已连接", 5*time.Second)
	waitForScreen(t, appInstance, sim, "v1.19.25-mock", 3*time.Second)
	waitForScreen(t, appInstance, sim, "TCP: 2", 4*time.Second)
	waitForScreen(t, appInstance, sim, "UDP: 1", 3*time.Second)
	waitForScreen(t, appInstance, sim, "www.youtube.com", 3*time.Second)
	dashScreen := waitForScreen(t, appInstance, sim, "█", 4*time.Second)
	if !strings.Contains(dashScreen, "▁") && !strings.Contains(dashScreen, "▄") && !strings.Contains(dashScreen, "█") {
		t.Fatalf("expected Unicode sparkline on dashboard:\n%s", dashScreen)
	}
	t.Log("PASS: Dashboard rendered live connection status, version, stats, and sparkline")

	// 2. Proxies (F2): group list, nodes, group delay test (Space), sort by delay (s), search input.
	sendKey(appInstance, tcell.KeyF2, 0, tcell.ModNone)
	waitForScreen(t, appInstance, sim, "Proxy", 4*time.Second)
	waitForScreen(t, appInstance, sim, "HK", 4*time.Second)

	// Focus nodes list and trigger group delay test + sort by delay.
	sendRune(appInstance, 'l')
	time.Sleep(150 * time.Millisecond)
	sendRune(appInstance, ' ')
	waitForScreen(t, appInstance, sim, "50ms", 4*time.Second)
	sendRune(appInstance, 's')
	waitForScreen(t, appInstance, sim, "延迟↑", 3*time.Second)

	// Search input should accept 'h' and 'r' without hijacking shortcuts.
	sendRune(appInstance, '/')
	time.Sleep(100 * time.Millisecond)
	sendRune(appInstance, 'h')
	sendRune(appInstance, 'k')
	time.Sleep(150 * time.Millisecond)
	proxySearchScreen := screenSnapshot(appInstance, sim)
	if !strings.Contains(proxySearchScreen, "HK") {
		t.Fatalf("expected filtered proxy node HK after typing 'hk':\n%s", proxySearchScreen)
	}
	// Clear search with Esc (returns focus to nodes table).
	sendKey(appInstance, tcell.KeyEscape, 0, tcell.ModNone)
	time.Sleep(100 * time.Millisecond)
	t.Log("PASS: Proxies page loaded groups/nodes, ran delay test, sorted, and filtered via search input")

	// 3. Connections (F3): live connections + sort by download (s).
	sendKey(appInstance, tcell.KeyF3, 0, tcell.ModNone)
	waitForScreen(t, appInstance, sim, "www.google.com", 4*time.Second)
	waitForScreen(t, appInstance, sim, "www.youtube.com", 4*time.Second)
	sendRune(appInstance, 's')
	waitForScreen(t, appInstance, sim, "下载↓", 3*time.Second)
	t.Log("PASS: Connections page displayed active connections and sorted by download")

	// 4. Logs (F4): streaming logs from /logs endpoint.
	sendKey(appInstance, tcell.KeyF4, 0, tcell.ModNone)
	waitForScreen(t, appInstance, sim, "mock warning", 5*time.Second)
	t.Log("PASS: Logs page received and rendered live streaming logs")

	// 5. Command Palette (:): verify DNS lookup and theme entries exist, close with Esc.
	sendRune(appInstance, ':')
	palScreen := waitForScreen(t, appInstance, sim, "命令面板", 3*time.Second)
	if !strings.Contains(palScreen, "DNS 查询诊断") {
		// Filter directly in palette input to verify DNS action appears.
		for _, ch := range "dns" {
			sendRune(appInstance, ch)
		}
		waitForScreen(t, appInstance, sim, "DNS 查询诊断", 3*time.Second)
	}
	sendKey(appInstance, tcell.KeyEscape, 0, tcell.ModNone)
	time.Sleep(120 * time.Millisecond)
	// Return to sidebar if focus returned to logs, ensure clean global key handling.
	t.Log("PASS: Command palette opened, filtered DNS lookup action, and closed cleanly")

	// 6. Help (?): verify fixed Ctrl+5 shortcut numbering for Profiles.
	sendRune(appInstance, '?')
	helpScreen := waitForScreen(t, appInstance, sim, "F5 / Ctrl+5", 3*time.Second)
	if !strings.Contains(helpScreen, "页面导航") {
		t.Fatalf("expected help overlay navigation section:\n%s", helpScreen)
	}
	sendKey(appInstance, tcell.KeyEscape, 0, tcell.ModNone)
	time.Sleep(120 * time.Millisecond)
	t.Log("PASS: Help overlay showed corrected shortcut numbering (F5 / Ctrl+5)")

	// 7. Settings (F8): verify API address field and theme switcher section.
	sendKey(appInstance, tcell.KeyF8, 0, tcell.ModNone)
	waitForScreen(t, appInstance, sim, "API地址", 4*time.Second)
	waitForScreen(t, appInstance, sim, "主题配色", 3*time.Second)
	if ui.CurrentTheme().ID != "dark" {
		t.Fatalf("expected CLI override theme dark, got %q", ui.CurrentTheme().ID)
	}
	t.Log("PASS: Settings page rendered API config and theme section with active dark theme")

	// 8. Clean quit via Ctrl+Q.
	sendKey(appInstance, tcell.KeyCtrlQ, 0, tcell.ModCtrl)
	select {
	case err := <-runErrCh:
		if err != nil {
			t.Fatalf("app.Run() returned error on Ctrl+Q: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("app.Run() did not exit within 3s after Ctrl+Q")
	}
	t.Log("PASS: Clean exit on Ctrl+Q")
}

func TestRealBinary_PTYSmokeTest(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("PTY smoke test uses POSIX pty module")
	}
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 not available for PTY smoke test")
	}

	tmpHome := t.TempDir()
	binPath := filepath.Join(t.TempDir(), "mihomoTui")

	// Build real binary from repo root.
	buildCmd := exec.Command("go", "build", "-o", binPath, ".")
	buildCmd.Dir = ".."
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("failed to build binary: %v\n%s", err, string(out))
	}

	srv := testapi.NewMockMihomoServer()
	defer func() {
		srv.CloseClientConnections()
		srv.Close()
	}()

	// Run real binary inside a real 120x35 OS PTY using Python stdlib pty.
	pyScript := `
import errno, fcntl, os, pty, select, signal, struct, sys, termios, time

bin_path, api_url, tmp_home = sys.argv[1], sys.argv[2], sys.argv[3]
env = os.environ.copy()
env["HOME"] = tmp_home
env["TERM"] = "xterm-256color"

pid, fd = pty.fork()
if pid == 0:
    os.execve(bin_path, [bin_path, "-u", api_url, "-s", "e2e-secret", "-t", "light"], env)

# Set real PTY size to 120x35
winsize = struct.pack("HHHH", 35, 120, 0, 0)
fcntl.ioctl(fd, termios.TIOCSWINSZ, winsize)

chunks = []
def pump(duration):
    end = time.time() + duration
    while time.time() < end:
        r, _, _ = select.select([fd], [], [], 0.05)
        if fd in r:
            try:
                data = os.read(fd, 65536)
                if not data:
                    return False
                chunks.append(data)
            except OSError as e:
                if e.errno == errno.EIO:
                    return False
                raise
    return True

# Wait for initial render and API connection
pump(1.5)
# Send F2 (Proxies), wait, ':' + Esc (Command Palette), '?' + Esc (Help), then Ctrl+Q (Quit)
for seq, wait in [
    (b"\x1bOQ", 0.5),
    (b":", 0.4),
    (b"\x1b", 0.3),
    (b"?", 0.4),
    (b"\x1b", 0.3),
    (b"\x11", 0.5),
]:
    try:
        os.write(fd, seq)
    except OSError:
        break
    if not pump(wait):
        break

# Wait up to 3s for clean exit
deadline = time.time() + 3.0
exit_code = None
while time.time() < deadline:
    wpid, status = os.waitpid(pid, os.WNOHANG)
    if wpid == pid:
        exit_code = os.waitstatus_to_exitcode(status)
        break
    pump(0.1)

if exit_code is None:
    os.kill(pid, signal.SIGTERM)
    _, status = os.waitpid(pid, 0)
    exit_code = os.waitstatus_to_exitcode(status)
    sys.stderr.write("TIMEOUT: binary did not exit on Ctrl+Q\n")

raw = b"".join(chunks).decode("utf-8", errors="replace")
os.close(fd)

missing = [tok for tok in ["mihomoTui", "v1.19.25-mock"] if tok not in raw]
print(f"PTY_BYTES={len(raw)} EXIT_CODE={exit_code} MISSING={missing}")
if missing or exit_code != 0:
    sys.exit(1)
`

	cmd := exec.Command("python3", "-c", pyScript, binPath, srv.URL, tmpHome)
	out, err := cmd.CombinedOutput()
	t.Log(fmt.Sprintf("PTY runner output: %s", strings.TrimSpace(string(out))))
	if err != nil {
		t.Fatalf("real binary PTY smoke test failed: %v\n%s", err, string(out))
	}
}

func TestLightTheme_RuntimeSwitchLeavesNoDarkBackgrounds(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	srv := testapi.NewMockMihomoServer()
	defer func() {
		srv.CloseClientConnections()
		srv.Close()
	}()

	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatalf("failed to init simulation screen: %v", err)
	}

	appInstance := NewApp("mihomoTui", "v0.1.0-theme")
	appInstance.SetOverrides(srv.URL, "theme-secret", "dark")
	appInstance.app.SetScreen(sim)

	if err := appInstance.Initialize(); err != nil {
		t.Fatalf("Initialize failed: %v", err)
	}
	go appInstance.Run()
	// LIFO defer order: appInstance.Stop() must run BEFORE resetting theme to dark.
	defer ui.ApplyTheme("dark")
	defer appInstance.Stop()

	time.Sleep(150 * time.Millisecond)
	sim.SetSize(120, 35)
	appInstance.app.QueueEvent(tcell.NewEventResize(120, 35))
	time.Sleep(250 * time.Millisecond)

	// Switch from dark -> light at runtime on the UI goroutine (just like Settings/Command Palette).
	switchDone := make(chan struct{})
	ui.Updater.PostUi(func() {
		ui.ApplyTheme("light")
		appInstance.eventBus.Publish(events.TopicThemeChanged, events.ThemeChangedEvent{Theme: "light"})
		close(switchDone)
	})
	<-switchDone
	time.Sleep(300 * time.Millisecond)

	staleDarkBg := tcell.NewRGBColor(17, 19, 23)     // dark ThemeBgColor (#111317)
	staleDarkChrome := tcell.NewRGBColor(28, 31, 38) // dark Header/StatusBar (#1c1f26)

	assertNoStaleDark := func(label string) {
		t.Helper()
		badCount := 0
		var samples []string
		done := make(chan struct{})
		go func() {
			appInstance.app.QueueUpdateDraw(func() {
				cells, w, h := sim.GetContents()
				for y := 0; y < h; y++ {
					for x := 0; x < w; x++ {
						c := cells[y*w+x]
						if len(c.Runes) > 0 && runewidth.RuneWidth(c.Runes[0]) == 2 {
							// Inspect the wide glyph's primary cell, skip its unused continuation cell.
							_, bg, _ := c.Style.Decompose()
							if bg == staleDarkBg || bg == staleDarkChrome {
								badCount++
								if len(samples) < 8 {
									samples = append(samples, fmt.Sprintf("(%d,%d)=%q:%s", x, y, c.Runes[0], bg.CSS()))
								}
							}
							x++
							continue
						}
						_, bg, _ := c.Style.Decompose()
						if bg == staleDarkBg || bg == staleDarkChrome {
							badCount++
							if len(samples) < 8 {
								r := ' '
								if len(c.Runes) > 0 {
									r = c.Runes[0]
								}
								samples = append(samples, fmt.Sprintf("(%d,%d)=%q:%s", x, y, r, bg.CSS()))
							}
						}
					}
				}
				close(done)
			})
		}()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatalf("[%s] timed out inspecting screen cells", label)
		}
		if badCount > 0 {
			t.Errorf("[%s] found %d cells with stale dark background: %v", label, badCount, samples)
		}
	}

	checks := []struct {
		name    string
		pageIdx int
		subtab  int
	}{
		{"dashboard", 0, -1},
		{"proxies", 1, -1},
		{"connections", 2, -1},
		{"logs", 3, -1},
		{"configmgr", 5, -1},
		{"subscriptions", 6, -1},
		{"editor-proxygroups", 7, 0},
		{"editor-rules", 7, 1},
		{"editor-ruleproviders", 7, 2},
		{"settings", 8, -1},
	}

	for _, tc := range checks {
		done := make(chan struct{})
		ui.Updater.PostUi(func() {
			appInstance.switchPage(tc.pageIdx)
			if tc.subtab >= 0 {
				if ed, ok := appInstance.pageLifecycle["editor"].(*pages.EditorPage); ok {
					ed.SwitchTab(tc.subtab)
				}
			}
			close(done)
		})
		<-done
		time.Sleep(180 * time.Millisecond)
		assertNoStaleDark(tc.name)
	}
}
