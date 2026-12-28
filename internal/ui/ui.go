package ui

import (
	"fmt"
	"sync"

	"mihomoTui/internal/i18n"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const (
	uiQueueCapacity = 512
	uiMaxBatchSize  = 16
)

var (
	once    sync.Once
	Updater *UiUpdater
)

type uiDispatcher struct {
	app      *tview.Application
	queue    chan func()
	stopCh   chan struct{}
	stopOnce sync.Once
}

func newUIDispatcher(app *tview.Application) *uiDispatcher {
	d := &uiDispatcher{
		app:    app,
		queue:  make(chan func(), uiQueueCapacity),
		stopCh: make(chan struct{}),
	}
	go d.run()
	return d
}

func (d *uiDispatcher) stop() {
	d.stopOnce.Do(func() {
		close(d.stopCh)
	})
}

func (d *uiDispatcher) enqueue(fn func()) {
	if fn == nil {
		return
	}
	select {
	case <-d.stopCh:
		return
	case d.queue <- fn:
	default:
		// Queue saturated — drop oldest/newest? Non-blocking return avoids deadlocking callers.
	}
}

func runSafe(fn func()) {
	defer func() {
		_ = recover()
	}()
	fn()
}

func (d *uiDispatcher) run() {
	batch := make([]func(), 0, uiMaxBatchSize)
	for {
		select {
		case <-d.stopCh:
			return
		case fn := <-d.queue:
			batch = batch[:0]
			batch = append(batch, fn)
		drain:
			for len(batch) < uiMaxBatchSize {
				select {
				case next := <-d.queue:
					batch = append(batch, next)
				default:
					break drain
				}
			}

			// Copy slice items before passing to QueueUpdateDraw
			toRun := make([]func(), len(batch))
			copy(toRun, batch)
			func() {
				defer func() {
					_ = recover()
				}()
				d.app.QueueUpdateDraw(func() {
					for _, f := range toRun {
						runSafe(f)
					}
				})
			}()
		}
	}
}

type UiUpdater struct {
	mu         sync.RWMutex
	app        *tview.Application
	overlays   *tview.Pages
	dispatcher *uiDispatcher
}

func InitUpdater(app *tview.Application) {
	once.Do(func() {
		Updater = &UiUpdater{}
	})
	if Updater == nil {
		return
	}
	Updater.mu.Lock()
	old := Updater.dispatcher
	Updater.app = app
	if app != nil {
		Updater.dispatcher = newUIDispatcher(app)
	} else {
		Updater.dispatcher = nil
	}
	Updater.mu.Unlock()
	if old != nil {
		old.stop()
	}
}

// Shutdown stops the active UI dispatcher goroutine.
func (u *UiUpdater) Shutdown() {
	if u == nil {
		return
	}
	u.mu.Lock()
	d := u.dispatcher
	u.dispatcher = nil
	u.mu.Unlock()
	if d != nil {
		d.stop()
	}
}

// ShutdownFor stops the active UI dispatcher only if it belongs to app.
func (u *UiUpdater) ShutdownFor(app *tview.Application) {
	if u == nil || app == nil {
		return
	}
	u.mu.Lock()
	var d *uiDispatcher
	if u.dispatcher != nil && u.dispatcher.app == app {
		d = u.dispatcher
		u.dispatcher = nil
	}
	u.mu.Unlock()
	if d != nil {
		d.stop()
	}
}

func (u *UiUpdater) GetApp() *tview.Application {
	if u == nil {
		return nil
	}
	u.mu.RLock()
	defer u.mu.RUnlock()
	return u.app
}

func (u *UiUpdater) SetOverlayPages(pages *tview.Pages) {
	if u == nil {
		return
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	u.overlays = pages
}

// ShowConfirm displays a shared confirmation dialog above the current page.
func (u *UiUpdater) ShowConfirm(title, message string, onConfirm func()) {
	u.showConfirm(title, message, i18n.T("common.confirm"), onConfirm)
}

func (u *UiUpdater) showConfirm(title, message, confirmLabel string, onConfirm func()) {
	u.PostUi(func() {
		u.mu.RLock()
		overlays := u.overlays
		app := u.app
		u.mu.RUnlock()
		if overlays == nil || app == nil {
			return
		}
		returnFocus := app.GetFocus()
		closeModal := func() {
			overlays.RemovePage("confirm")
			if returnFocus != nil {
				app.SetFocus(returnFocus)
			}
		}
		modal := tview.NewModal().
			SetText(message).
			AddButtons([]string{i18n.T("common.cancel"), confirmLabel}).
			SetDoneFunc(func(buttonIndex int, _ string) {
				closeModal()
				if buttonIndex == 1 && onConfirm != nil {
					onConfirm()
				}
			})
		modal.SetTitle(" " + title + " ")
		modal.SetTitleAlign(tview.AlignCenter)
		modal.SetBackgroundColor(ThemeBgColor)
		modal.SetTextColor(ThemeTextColor)
		modal.SetBorderColor(ThemeFocusColor)
		modal.SetButtonBackgroundColor(ThemeButtonBg)
		modal.SetButtonTextColor(ThemeButtonTextColor)
		modal.SetButtonActivatedStyle(tcell.StyleDefault.Background(ThemeButtonFocusBg).Foreground(ThemeButtonFocusText))
		modal.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
			if event.Key() == tcell.KeyEscape {
				closeModal()
				return nil
			}
			return event
		})
		overlays.AddPage("confirm", modal, true, true)
		app.SetFocus(modal)
	})
}

func (u *UiUpdater) ConfirmDelete(label string, onConfirm func()) {
	u.showConfirm(
		i18n.T("common.delete_confirm_title"),
		fmt.Sprintf(i18n.T("common.delete_confirm"), label),
		i18n.T("common.delete"),
		onConfirm,
	)
}

func (u *UiUpdater) UpdateUi(fn func()) {
	u.PostUi(fn)
}

// PostUi queues a UI update without blocking the caller.
// Callbacks execute in strict FIFO order on the tview UI goroutine.
func (u *UiUpdater) PostUi(fn func()) {
	if u == nil || fn == nil {
		return
	}
	u.mu.RLock()
	d := u.dispatcher
	u.mu.RUnlock()
	if d == nil {
		return
	}
	d.enqueue(fn)
}

func (u *UiUpdater) SetFocus(focusable tview.Primitive) {
	if u == nil || focusable == nil {
		return
	}
	u.PostUi(func() {
		u.mu.RLock()
		app := u.app
		u.mu.RUnlock()
		if app != nil {
			app.SetFocus(focusable)
		}
	})
}
