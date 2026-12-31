package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/examples/internal/kit"
	"github.com/mcisback/go-react-gui/themes"
	"github.com/mcisback/go-react-gui/ui"
)

func run(t *testing.T, dir string, look kit.Look, script func(*headless.Window)) {
	t.Helper()
	o := options
	o.Dir, o.Look, o.Backend = dir, look, headless.New(script)
	if err := kit.Run(o, App); err != nil {
		t.Fatal(err)
	}
}

func TestBudget(t *testing.T) {
	dir := t.TempDir()
	// Known data, so that sums can be checked on any day.
	if err := os.WriteFile(filepath.Join(dir, "budget.json"),
		[]byte(`{"categories": [{"name": "Food", "budget": 10000}, {"name": "Fun", "budget": 5000}], "expenses": [], "next": 1}`), 0o600); err != nil {
		t.Fatal(err)
	}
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
		shows("start", "0 expenses", "$0.00", "of $150.00")
		w.Click("Add expense")
		w.Type("twelve")
		shows("no complaints yet", "!Enter an amount")
		w.Press(ui.KeyEnter, 0)
		shows("problems", "Enter an amount", "What was it for?")
		w.Type("120.50") // the wrong field has the focus; its text is not selected
		shows("still wrong", "Enter an amount")
		w.Press(ui.KeyA, ui.ModControl)
		w.Press(ui.KeyA, ui.ModMeta)
		w.Type("120.50")
		shows("corrected", "!Enter an amount", "What was it for?")
		w.Press(ui.KeyTab, 0)
		w.Type("Dinner")
		w.Press(ui.KeyEnter, 0)
		shows("saved", "Dinner added.", "$120.50 of $100.00", "$29.50", "!Description")

		w.Click("Expenses")
		shows("list", "1 expense", "Dinner")
		w.Click("Delete")
		shows("deleted", "0 expenses", "No expenses")
		w.Click("Undo")
		shows("undone", "1 expense", "Dinner")

		w.Click("Budgets")
		w.Click("100.00")
		w.Press(ui.KeyEnd, 0)
		w.Type("x")
		shows("wrong budget", "Enter an amount")
		w.Press(ui.KeyBackspace, 0)
		w.Press(ui.KeyHome, 0)
		w.Type("2")
		w.Press(ui.KeyEnter, 0)
		shows("budget", "Budget for Food saved.", "$2,150.00")
	})
	var saved Book
	if err := kit.Load(dir, "budget", &saved); err != nil || saved.budget() != 215000 || sum(saved.Expenses) != 12050 {
		t.Errorf("saved %+v, %v", saved, err)
	}
}

func TestDamagedFileIsKept(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "budget.json")
	if err := os.WriteFile(file, []byte("{oops"), 0o600); err != nil {
		t.Fatal(err)
	}
	run(t, dir, kit.Look{}, func(w *headless.Window) {
		if w.Advance(time.Second); !strings.Contains(w.Text(), "Changes are not saved.") {
			t.Errorf("no message: %q", w.Text())
		}
		w.Click("Expenses")
		w.Advance(time.Second)
		w.Click("Delete")
	})
	if b, _ := os.ReadFile(file); string(b) != "{oops" {
		t.Errorf("the file was replaced: %q", b)
	}
}

func TestAllThemesAndSizes(t *testing.T) {
	for _, theme := range themes.All() {
		run(t, t.TempDir(), kit.Look{
			Theme:   theme.Name,
			Density: "spacious",
		}, func(w *headless.Window) {
			for _, width := range []int{1200, 760, 420} {
				w.SetSize(width, 700)
				w.Advance(time.Second)
				for _, page := range pages {
					w.Click(page)
					w.Advance(time.Second)
					for _, c := range w.Output.Commands {
						if c.Text != "" && c.Rect.X+c.Rect.W > float64(width)+0.5 {
							t.Errorf("%s, %s: %q ends at %.0f in a window of %d", theme.Name, page, c.Text, c.Rect.X+c.Rect.W, width)
						}
					}
				}
			}
		})
	}
}

func TestMoney(t *testing.T) {
	for in, want := range map[string]int{
		"12":        1200,
		"12.5":      1250,
		"$1,200.05": 120005,
		".5":        50,
		"0":         0,
		"":          0,
		"-3":        0,
		"1.234":     0,
		"abc":       0,
		"99999999":  0,
	} {
		if got, err := parseMoney(in); got != want || (err == nil) != (want > 0) {
			t.Errorf("parseMoney(%q) = %d, %v", in, got, err)
		}
	}
	for in, want := range map[int]string{
		5:         "$0.05",
		123456789: "$1,234,567.89",
		-100000:   "-$1,000.00",
	} {
		if got := money(in); got != want {
			t.Errorf("money(%d) = %q, want %q", in, got, want)
		}
	}
}
