package widgets

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/ui"
)

type sale struct {
	ID     int
	City   string
	Item   string
	Amount int
}

var sales = []sale{{1, "Rome", "Hat", 5}, {2, "Oslo", "Shoe", 7}, {3, "Rome", "Shoe", 2}, {4, "Oslo", "Hat", 1}, {5, "Bern", "Hat", 9}}

func saleColumns() []Column[sale] {
	return []Column[sale]{
		{Title: "ID", Width: 60, Frozen: true, Value: func(s sale) string { return fmt.Sprint("#", s.ID) }},
		{Title: "City", Group: "Place", Value: func(s sale) string { return s.City }},
		{Title: "Item", Group: "Goods", Value: func(s sale) string { return s.Item }},
		{Title: "Amount", Group: "Goods", Value: func(s sale) string { return fmt.Sprint(s.Amount) }, Compare: By(func(s sale) int { return s.Amount }),
			Summary: func(rows []sale) string {
				n := 0
				for _, r := range rows {
					n += r.Amount
				}
				return fmt.Sprint("=", n)
			}},
	}
}

// grid runs a DataGrid of the given width with the sales.
func grid(t *testing.T, width float64, change func(*DataGridProps[sale, int]), script func(window)) {
	t.Helper()
	run(t, func(ctx ui.Context) ui.Node {
		p := DataGridProps[sale, int]{Rows: sales, Key: func(s sale) int { return s.ID }, Columns: saleColumns()}
		change(&p)
		return page(ui.BoxWithProps(ui.BoxProps{Style: ui.Style{Width: ui.Px(width), Height: ui.Px(420)}}, DataGrid(p)))
	}, script)
}

func (w window) contains(step, want string) {
	w.t.Helper()
	if w.Frame(); !strings.Contains(w.Text(), want) {
		w.t.Errorf("%s: %q is not in %q", step, want, w.Text())
	}
}

func TestGridFrozenColumns(t *testing.T) {
	grid(t, 300, func(p *DataGridProps[sale, int]) {}, func(w window) {
		id, city := w.Find("#1").X, w.Find("Rome").X
		w.Move(200, 150)
		w.Frame(backend.Event{Kind: backend.EventScroll, DX: 50})
		if x := w.Find("#1").X; x != id || w.Find("ID").X != id {
			t.Errorf("the frozen cell moved to %v from %v", x, id)
		}
		if x := w.Find("City").X; x != city-50 {
			t.Errorf("the title is at %v, was at %v", x, city)
		}
		// The keyboard reveals columns that are hidden behind the frozen one.
		w.Click("#1")
		for range 3 {
			w.keys(ui.KeyArrowRight)
		}
		w.contains("last column", "|=24")
		w.keys(ui.KeyArrowLeft, ui.KeyArrowLeft)
		if x := w.Find("City").X; x < 80 {
			t.Errorf("the title is at %v", x)
		}
	})
}

func TestGridLayout(t *testing.T) {
	var layout GridLayout
	order := func() string { return strings.Join(layout.Order, " ") }
	run(t, func(ctx ui.Context) ui.Node {
		l := ui.UseState(ctx, "layout", GridLayout{Order: []string{"Gone", "Item"}})
		layout = l.Get()
		return page(ColumnMenu(saleColumns(), l.Bind()), ui.BoxWithProps(ui.BoxProps{Style: ui.Style{Width: ui.Px(700), Height: ui.Px(300)}},
			DataGrid(DataGridProps[sale, int]{Rows: sales, Key: func(s sale) int { return s.ID }, Columns: saleColumns(), Layout: l.Bind()})))
	}, func(w window) {
		w.contains("saved order", "Goods|Place|Goods|Item|City|Amount|ID")
		city := w.Find("City")
		w.Move(city.X+5, city.Y+5)
		w.Button(true)
		w.Move(city.X-100, city.Y+5)
		w.Button(false)
		if order() != "ID City Item Amount Gone" {
			t.Errorf("order %q", order())
		}
		w.contains("moving does not sort", "|Rome|Hat|5|")
		w.Move(city.X-100, city.Y+5)
		w.Button(true)
		w.Move(0, city.Y+5) // not into the frozen ones
		w.Button(false)
		if order() != "ID City Item Amount Gone" {
			t.Errorf("order %q", order())
		}
		w.Click("Columns")
		w.popup().Click("Item")
		w.contains("hidden", "Columns|Place|Goods|City|Amount|ID")
		b, err := json.Marshal(layout)
		if err != nil || string(b) != `{"order":["ID","City","Item","Amount","Gone"],"hidden":["Item"]}` {
			t.Errorf("saved %s, %v", b, err)
		}
		w.Click("Columns")
		w.popup().Click("Reset")
		w.contains("reset", "City|Item|Amount")
	})
}

func TestGridGroupsAndFilters(t *testing.T) {
	var chosen Selection[int]
	grid(t, 700, func(p *DataGridProps[sale, int]) {
		p.GroupBy, p.Filters, p.Mode, p.OnSelect = "City", true, SelectMany, func(s Selection[int]) { chosen = s }
	}, func(w window) {
		w.contains("groups", "=9|Bern|1|Bern|Hat|9|#5|=8|Oslo|2|Oslo|Shoe|7|#2|Oslo|Hat|1|#4|=7|Rome|2|")
		w.Click("#5")
		w.keys(ui.KeyArrowDown) // skips the title of a group
		if !slices.Equal(chosen.Keys(), []int{2}) {
			t.Errorf("chosen %v", chosen.Keys())
		}
		oslo := w.Find("=8")
		w.ClickAt(oslo.X+2, oslo.Y+2)
		w.contains("closed", "=8|Oslo|2|=7|Rome")
		w.ClickAt(oslo.X+2, oslo.Y+2)

		item := w.Find("Item")
		w.ClickAt(item.X+20, item.Y+32)
		w.Type("ha")
		w.contains("filtered", "=9|Bern|1|Bern|Hat|9|#5|=1|Oslo|1|Oslo|Hat|1|#4|=5|Rome|1|Rome|Hat|5|#1|=15")
		w.Type("x")
		if w.Frame(); strings.Contains(w.Text(), "#") {
			t.Errorf("nothing should match: %q", w.Text())
		}
		w.keys(ui.KeyBackspace)
		w.Click("City")
		w.Click("City")
		if a, b := w.Find("Rome").Y, w.Find("Bern").Y; a > b {
			t.Errorf("the groups are not descending: %v, %v", a, b)
		}
	})
}

func TestGridCells(t *testing.T) {
	grid(t, 700, func(p *DataGridProps[sale, int]) { p.Mode = SelectCells }, func(w window) {
		copied := func(step, want string) {
			t.Helper()
			w.Press(ui.KeyC, primary())
			if s, _ := w.ReadClipboard(); s != want {
				t.Errorf("%s: copied %q, want %q", step, s, want)
			}
		}
		w.Click("Oslo")
		copied("one cell", "Oslo\n")
		w.Press(ui.KeyArrowRight, ui.ModShift)
		w.Press(ui.KeyArrowDown, ui.ModShift)
		copied("keyboard", "Oslo\tShoe\nRome\tShoe\n")
		w.keys(ui.KeyArrowUp)
		copied("moved", "Shoe\n")
		a, b := w.Find("#1"), w.Find("7")
		w.Move(a.X+1, a.Y+1)
		w.Button(true)
		w.Move(b.X+1, b.Y+1)
		w.Button(false)
		w.Move(b.X+1, b.Y+100)
		copied("pointer", "#1\tRome\tHat\t5\n#2\tOslo\tShoe\t7\n")
		w.Press(ui.KeyA, primary())
		w.Press(ui.KeyC, primary())
		if s, _ := w.ReadClipboard(); strings.Count(s, "\n") != 5 || strings.Count(s, "\t") != 15 {
			t.Errorf("everything: %q", s)
		}
	})
}
