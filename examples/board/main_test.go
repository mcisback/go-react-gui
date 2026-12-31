package main

import (
	"slices"
	"strings"
	"testing"
	"time"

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

// order returns the first words of the cards, with "|" between the columns.
func order(t *testing.T, dir string) string {
	t.Helper()
	b := example()
	if err := kit.Load(dir, "board", &b); err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, c := range b.Columns {
		var words []string
		for _, card := range b.column(c) {
			word, _, _ := strings.Cut(card.Title, " ")
			words = append(words, word)
		}
		out = append(out, strings.Join(words, " "))
	}
	return strings.Join(out, "|")
}

func TestBoard(t *testing.T) {
	dir := t.TempDir()
	run(t, dir, kit.Look{}, func(w *headless.Window) {
		step := func(name, want string) {
			t.Helper()
			w.Advance(time.Second)
			if got := order(t, dir); got != want {
				t.Fatalf("%s: %q, want %q", name, got, want)
			}
		}
		step("at first", "Drag Drop Choose|Compare Write|Book")
		w.DragTo("Book the room", "Compare the offers")
		step("before another card", "Drag Drop Choose|Book Compare Write|")
		w.DragTo("Compare the offers", "No cards")
		step("into an empty column", "Drag Drop Choose|Book Write|Compare")
		a, done := w.Find("Drag this card to another column"), w.Find("Done")
		w.Drag(a.X, a.Y+5, done.X+20, 450)
		step("into the free space", "Drop Choose|Book Write|Compare Drag")
		w.DragTo("Book the room", "Drop a card here to delete it")
		step("into the trash", "Drop Choose|Write|Compare Drag")
		w.Click("Undo")
		step("undo", "Drop Choose|Book Write|Compare Drag")

		// Without a mouse.
		w.Click("Write the invitation")
		w.Press(ui.KeyArrowUp, ui.ModAlt)
		step("keyboard", "Drop Choose|Write Book|Compare Drag")

		w.Click("Add a card")
		w.Type("Celebrate")
		w.Press(ui.KeyEnter, 0)
		step("new", "Drop Choose Celebrate|Write Book|Compare Drag")

		r := w.Find("Book the room")
		w.DropFiles(r.X, r.Y, "/home/ada/Plan.pdf", "/home/ada/Seats.txt")
		w.DropFiles(r.X, r.Y, "/home/ada/Plan.pdf")
		w.Advance(time.Second)
		if s := w.Text(); strings.Count(s, "Plan.pdf") != 1 || !strings.Contains(s, "Seats.txt") {
			t.Errorf("files: %s", s)
		}
	})
}

func TestPut(t *testing.T) {
	b := example()
	ids := func(b Board, column string) (out []int) {
		for _, c := range b.column(column) {
			out = append(out, c.ID)
		}
		return out
	}
	for at, want := range [][]int{{1, 2, 3}, {2, 1, 3}, {2, 3, 1}, {2, 3, 1}} {
		if got := ids(b.put(b.Cards[0], "To do", at), "To do"); !slices.Equal(got, want) {
			t.Errorf("to %d: %v, want %v", at, got, want)
		}
	}
	if len(b.Cards) != 6 || b.Cards[0].ID != 1 {
		t.Error("the board was changed instead of replaced")
	}
}

func TestEveryTheme(t *testing.T) {
	for _, theme := range themes.All() {
		run(t, t.TempDir(), kit.Look{Theme: theme.Name}, func(w *headless.Window) {
			r := w.Find("Compare the offers")
			w.Move(r.X, r.Y+5)
			w.Button(true)
			w.Move(r.X+200, r.Y+100)
			if !strings.HasSuffix(w.Text(), "Compare the offers|Office") {
				t.Errorf("%s: nothing at the pointer: %s", theme.Name, w.Text())
			}
			w.Button(false)
		})
	}
}
