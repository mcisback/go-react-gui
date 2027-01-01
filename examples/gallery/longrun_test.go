package main

import (
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/examples/internal/kit"
)

// TestLongRun uses all pages again and again, as an application that is open for weeks. Memory, goroutines and textures must
// not grow. GOREACTGUI_LONGRUN is how long it takes, such as 1h; without it, it does only a few rounds.
func TestLongRun(t *testing.T) {
	long, err := time.ParseDuration(os.Getenv("GOREACTGUI_LONGRUN"))
	if err != nil && os.Getenv("GOREACTGUI_LONGRUN") != "" {
		t.Fatal(err)
	}
	run(t, kit.Look{}, func(w *headless.Window) {
		// Every page, with clicks everywhere, so that menus and dialogs open and close.
		round := func() {
			category := ""
			for _, d := range demos {
				if d.Category == category {
					continue
				}
				category = d.Category
				w.Click(category)
				for y := 60.0; y < 1100; y += 90 {
					for x := 250.0; x < 1000; x += 150 {
						w.ClickAt(x, y)
						w.Advance(300 * time.Millisecond)
						for range 3 { // a dialog can contain a menu
							w.Press(backend.KeyEscape, 0)
							w.Advance(300 * time.Millisecond)
						}
					}
				}
				w.Frame(backend.Event{Kind: backend.EventScroll, DY: 500})
			}
			w.Click(demos[0].Category)
			w.Advance(10 * time.Second) // messages disappear
		}
		measure := func() (memory, goroutines, textures int) {
			runtime.GC()
			runtime.GC()
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			return int(m.HeapAlloc), runtime.NumGoroutine(), len(w.Textures)
		}
		for range 3 { // until the caches are full
			round()
		}
		memory, goroutines, textures := measure()
		rounds := 0
		for begin := time.Now(); rounds < 4 || time.Since(begin) < long; rounds++ {
			round()
		}
		m, g, x := measure()
		t.Logf("%d rounds: memory %d → %d kB, goroutines %d → %d, textures %d → %d, windows %d", rounds, memory>>10, m>>10, goroutines, g, textures, x, len(w.Windows))
		if m > memory+memory/4+2<<20 {
			t.Errorf("the memory grew from %d to %d kB", memory>>10, m>>10)
		}
		if g > goroutines+3 {
			t.Errorf("there are %d goroutines instead of %d", g, goroutines)
		}
		if x > textures+2 {
			t.Errorf("there are %d textures instead of %d", x, textures)
		}
	})
}
