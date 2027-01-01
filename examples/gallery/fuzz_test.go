package main

import (
	"log"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/examples/internal/kit"
)

// FuzzUse clicks, drags, scrolls and types anywhere on the pages of the gallery, as an impatient user does.
func FuzzUse(f *testing.F) {
	for i := range demos {
		if i == 0 || demos[i].Category != demos[i-1].Category {
			f.Add(i, []byte("click here, there and everywhere, then type something and scroll down"))
		}
	}
	keys := []backend.Key{backend.KeyTab, backend.KeyEnter, backend.KeySpace, backend.KeyEscape, backend.KeyArrowDown, backend.KeyArrowUp, backend.KeyArrowLeft, backend.KeyArrowRight, backend.KeyHome, backend.KeyEnd, backend.KeyPageDown, backend.KeyPageUp, backend.KeyDelete, backend.KeyBackspace, backend.KeyA, backend.KeyF}
	f.Fuzz(func(t *testing.T, page int, actions []byte) {
		if len(actions) > 150 || page < 0 {
			t.Skip()
		}
		// The application goes on after a panic in an event handler, and only writes it into the log.
		var problems strings.Builder
		log.SetOutput(&problems)
		defer log.SetOutput(os.Stderr)
		o := options
		o.Dir, o.Look, o.Height = t.TempDir(), kit.Look{}, 1100
		o.Backend = headless.New(func(w *headless.Window) {
			w.Click(demos[page%len(demos)].Category)
			for i := 0; i+2 < len(actions); i += 3 {
				// Menus and dialogs are windows of their own.
				at := w
				for n := len(w.Windows); n > 0 && actions[i]&128 == 0; n = len(at.Windows) {
					at = at.Windows[n-1]
				}
				x, y := 220+float64(actions[i+1])*3.5, float64(actions[i+2])*4.3
				if at != w {
					x -= 220
				}
				event := backend.Event{Kind: backend.EventPointerButton}
				switch actions[i] % 8 {
				case 0, 1:
					at.ClickAt(x, y)
				case 2:
					at.Move(x, y)
				case 3:
					event.Down = true
					at.Frame(event)
				case 4:
					at.Frame(event)
				case 5:
					at.Frame(backend.Event{Kind: backend.EventScroll, DX: float64(actions[i+1]) - 128, DY: (float64(actions[i+2]) - 128) * 20})
				case 6:
					at.Press(keys[int(actions[i+1])%len(keys)], backend.Modifiers(actions[i+2]%16))
				case 7:
					at.Type(string(rune(actions[i+1])))
				}
				w.Advance(time.Duration(actions[i]) * time.Millisecond)
				if s := problems.String(); s != "" || strings.Contains(w.Text(), "panic") {
					t.Fatalf("%s, action %d: %.3000s", demos[page%len(demos)].Category, i/3, s)
				}
			}
		})
		if err := kit.Run(o, App); err != nil {
			t.Error(err)
		}
	})
}
