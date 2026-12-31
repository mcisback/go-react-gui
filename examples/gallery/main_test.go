package main

import (
	"strings"
	"testing"
	"time"

	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/examples/internal/kit"
	"github.com/mcisback/go-react-gui/themes"
)

func run(t *testing.T, look kit.Look, script func(*headless.Window)) {
	t.Helper()
	o := options
	o.Dir, o.Look, o.Backend = t.TempDir(), look, headless.New(script)
	o.Height = 1100 // the whole navigation is visible, also in themes with large controls
	if err := kit.Run(o, App); err != nil {
		t.Fatal(err)
	}
}

func TestEveryDemoInEveryTheme(t *testing.T) {
	for _, theme := range themes.All() {
		run(t, kit.Look{Theme: theme.Name}, func(w *headless.Window) {
			for _, d := range demos {
				w.Click(d.Category)
				w.Advance(time.Second)
				w.Find(d.Category)
				if strings.Contains(w.Text(), "panic") {
					t.Fatalf("%s, %s: %q", theme.Name, d.Category, w.Text())
				}
			}
		})
	}
}

func TestSourceAndSearch(t *testing.T) {
	for _, d := range demos {
		if s := sourceOf(d.Func); !strings.Contains(s, "return ") {
			t.Errorf("no source of %s: %q", d.Func, s)
		}
	}
	run(t, kit.Look{}, func(w *headless.Window) {
		w.Click("Search")
		w.Type("slider")
		w.Click("Code")
		w.Frame()
		if !strings.Contains(w.Text(), "func Sliders(ctx ui.Context) ui.Node {") {
			t.Errorf("no code: %q", w.Text())
		}
	})
}
