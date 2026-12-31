package main

import (
	"strings"
	"testing"
	"time"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/examples/internal/kit"
	"github.com/mcisback/go-react-gui/themes"
	"github.com/mcisback/go-react-gui/ui"
)

// run starts the application on the headless backend, with its data in dir.
func run(t *testing.T, dir string, look kit.Look, script func(*headless.Window)) {
	t.Helper()
	o := options
	o.Dir, o.Look, o.Backend = dir, look, headless.New(script)
	if err := kit.Run(o, App); err != nil {
		t.Fatal(err)
	}
}

func primary() ui.Modifiers {
	if ui.ModMeta.Primary() {
		return ui.ModMeta
	}
	return ui.ModControl
}

func TestTasks(t *testing.T) {
	dir := t.TempDir()
	run(t, dir, kit.Look{}, func(w *headless.Window) {
		shows := func(step string, want ...string) {
			t.Helper()
			w.Advance(time.Second) // until everything has appeared
			for _, s := range want {
				if no := strings.TrimPrefix(s, "!"); strings.Contains(w.Text(), no) == (no != s) {
					t.Fatalf("%s: want %q in %q", step, s, w.Text())
				}
			}
		}
		shows("start", "5 open, 1 completed", "Call the dentist")

		// The buttons of a task appear when the pointer is over it.
		press := func(task, button string) {
			t.Helper()
			r := w.Find(task)
			w.Move(r.X+1, r.Y+1)
			w.Advance(time.Second)
			w.Click(button)
		}

		// The field has the focus from the start.
		w.Type("Water the plants")
		w.Press(ui.KeyEnter, 0)
		shows("add", "6 open", "Water the plants")
		w.Press(ui.KeyZ, primary())
		shows("undo", "5 open", "!Water the plants")

		w.Click("Work")
		shows("a list", "2 open, 0 completed", "!Call the dentist")
		w.Click("Normal")
		w.Windows[0].Press(ui.KeyArrowDown, 0)
		w.Windows[0].Press(ui.KeyArrowDown, 0)
		w.Windows[0].Press(ui.KeyEnter, 0)
		w.Press(ui.KeyN, primary())
		w.Type("Fix the printer")
		w.Press(ui.KeyEnter, 0)
		w.Click("Important")
		shows("priority chosen with the keyboard", "2 open", "Fix the printer")

		w.Press(ui.KeyF, primary())
		w.Type("printer")
		shows("search", "1 open", "!Send the")
		press("Fix the printer", "Edit")
		w.Press(ui.KeyEnd, 0)
		w.Type(" now")
		w.Press(ui.KeyEnter, 0)
		shows("edit", "Fix the printer now", "!Save")
		press("Fix the printer now", "Edit")
		w.Type("nonsense")
		w.Press(ui.KeyEscape, 0)
		shows("cancel", "Fix the printer now", "!nonsense")

		press("Fix the printer now", "Delete")
		shows("delete", "Deleted: Fix the printer now", "Nothing found")
		w.Click("Undo")
		shows("undo with the notice", "1 open")

		w.Click("+ New list")
		w.Type("Garden")
		w.Press(ui.KeyEnter, 0)
		shows("new list", "0 open, 0 completed", "Delete list")
	})
	run(t, dir, kit.Look{}, func(w *headless.Window) {
		w.Advance(time.Second)
		if !strings.Contains(w.Text(), "6 open, 1 completed|") || !strings.Contains(w.Text(), "Fix the printer now") || !strings.Contains(w.Text(), "Garden") {
			t.Errorf("the changes were not saved: %q", w.Text())
		}
	})
}

func TestChoosingAThemeKeepsTheWork(t *testing.T) {
	dir := t.TempDir()
	run(t, dir, kit.Look{Mode: "light"}, func(w *headless.Window) {
		w.Click("Shopping")
		w.Press(ui.KeyComma, primary())
		w.Click("Bulma")
		w.Move(500, 300)
		w.Frame(backend.Event{Kind: backend.EventScroll, DY: 1000})
		w.Click("Dark")
		w.Press(ui.KeyComma, primary())
		if w.Advance(time.Second); !strings.Contains(w.Text(), "1 open, 1 completed") {
			t.Errorf("another view: %q", w.Text())
		}
	})
	var look kit.Look
	if err := kit.Load(dir, "look", &look); err != nil || look.Theme != "Bulma" || look.Mode != "dark" {
		t.Errorf("saved %+v, %v", look, err)
	}
}

func TestAllThemesAndSizes(t *testing.T) {
	for _, theme := range themes.All() {
		run(t, t.TempDir(), kit.Look{
			Theme:   theme.Name,
			Density: "spacious",
		}, func(w *headless.Window) {
			for _, width := range []int{1200, 760, 420} {
				w.SetSize(width, 600)
				w.Advance(time.Second)
				for _, c := range w.Output.Commands {
					if c.Text != "" && c.Rect.X+c.Rect.W > float64(width)+0.5 {
						t.Errorf("%s: %q ends at %.0f in a window of %d", theme.Name, c.Text, c.Rect.X+c.Rect.W, width)
					}
				}
			}
			w.Click("Menu")
			if len(w.Windows) != 1 || !strings.Contains(w.Windows[0].Text(), "Personal") {
				t.Errorf("%s: no menu", theme.Name)
			}
		})
	}
}

func TestDueLabel(t *testing.T) {
	today := time.Date(2026, 12, 30, 0, 0, 0, 0, time.Local)
	for days, want := range map[int]string{
		-3: "Overdue",
		0:  "Today",
		1:  "Tomorrow",
		3:  "Saturday",
		9:  "8 Jan",
	} {
		if got, late := dueLabel(today.AddDate(0, 0, days), today); got != want || late != (days < 0) {
			t.Errorf("%d days: %q, %v", days, got, late)
		}
	}
}
