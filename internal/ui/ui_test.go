package ui

import (
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestUiUpdater_PostUiFIFOOrder(t *testing.T) {
	app := tview.NewApplication()
	sim := tcell.NewSimulationScreen("")
	if err := sim.Init(); err != nil {
		t.Fatalf("failed to init sim screen: %v", err)
	}
	app.SetScreen(sim)
	InitUpdater(app)
	go app.Run()
	defer func() {
		app.Stop()
		Updater.ShutdownFor(app)
	}()

	var mu sync.Mutex
	var got []int
	done := make(chan struct{})

	const n = 25
	for i := 0; i < n; i++ {
		val := i
		Updater.PostUi(func() {
			mu.Lock()
			got = append(got, val)
			if len(got) == n {
				close(done)
			}
			mu.Unlock()
		})
	}

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for PostUi FIFO callbacks")
	}

	want := make([]int, n)
	for i := 0; i < n; i++ {
		want[i] = i
	}
	mu.Lock()
	defer mu.Unlock()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FIFO order violated: got %v, want %v", got, want)
	}
}
