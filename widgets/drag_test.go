package widgets

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/ui"
)

func TestMoves(t *testing.T) {
	for _, c := range []struct {
		rows  []int
		gap   int
		want  string
		steps int
	}{
		{[]int{0}, 3, "bcade", 1}, {[]int{4}, 0, "eabcd", 1}, {[]int{2}, 2, "abcde", 0}, {[]int{2}, 3, "abcde", 0}, {[]int{0}, 5, "bcdea", 1},
		{[]int{0, 1}, 4, "cdabe", 2}, {[]int{0, 2, 4}, 3, "baced", 2}, {[]int{1, 3}, 0, "bdace", 2}, {[]int{0, 4}, 2, "baecd", 2},
		{[]int{3, 4}, 5, "abcde", 0}, {[]int{1, 3, 4}, 5, "acbde", 1}, {[]int{0, 2}, 4, "bdace", 2}, {nil, 2, "abcde", 0},
	} {
		s := strings.Split("abcde", "")
		steps := moves(c.rows, c.gap)
		for _, m := range steps {
			s = Move(s, m[0], m[1])
		}
		if got := strings.Join(s, ""); got != c.want || len(steps) != c.steps {
			t.Errorf("%v to %d: %s in %d steps, want %s in %d", c.rows, c.gap, got, len(steps), c.want, c.steps)
		}
	}
}

// fixed gives a component a size.
func fixed(width, height float64, n ui.Node) ui.Node {
	return ui.Column(ui.StackProps{Style: ui.Style{Width: ui.Px(width), Height: ui.Px(height)}}, n)
}

func names(s string) []string { return strings.Fields(s) }

func TestListsExchangeRows(t *testing.T) {
	var log []string
	var left, right ui.State[[]string]
	list := func(s ui.State[[]string], name string, move bool) ui.Node {
		p := ListProps[string, string]{
			Items: s.Get(), Key: func(s string) string { return s }, Row: func(s string) ui.Node { return ui.Text(s) }, Mode: SelectMany, RowHeight: 30,
			Drag: true,
			OnTaken: func(items []string) {
				s.Set(slices.DeleteFunc(slices.Clone(s.Get()), func(x string) bool { return slices.Contains(items, x) }))
			},
			OnDrop: func(e *ui.DropEvent, at int) {
				items := e.Data.([]string)
				if e.Copy {
					items = names(strings.Join(items, "' ") + "'")
				}
				s.Set(slices.Insert(slices.Clone(s.Get()), at, items...))
			},
		}
		if move {
			p.OnMove = func(from, to int) {
				log = append(log, fmt.Sprint(from, ">", to))
				s.Set(Move(s.Get(), from, to))
			}
		}
		return fixed(150, 300, List(p))
	}
	app := func(ctx ui.Context) ui.Node {
		left, right = ui.UseState(ctx, "left", names("a b c d e")), ui.UseState(ctx, "right", []string(nil))
		return page(ui.Row(ui.StackProps{}, list(left, "left", true), list(right, "right", false)))
	}
	run(t, app, func(w window) {
		expect := func(step, l, r string) {
			t.Helper()
			if a, b := strings.Join(left.Get(), " "), strings.Join(right.Get(), " "); a != l || b != r {
				t.Errorf("%s: %q and %q, want %q and %q", step, a, b, l, r)
			}
		}
		row := func(n int) float64 { r := w.Find("a"); return r.Y + r.H/2 + float64(n)*30 }
		zero := row(0)
		at := func(gap float64) float64 { return zero - 15 + gap*30 }
		lines := func() int {
			n := 0
			for _, c := range w.Commands(backend.KindFill) {
				if c.Rect.H == 2 {
					n++
				}
			}
			return n
		}

		w.Move(40, zero)
		w.Button(true)
		w.Move(40, at(1.2))
		if lines() != 0 {
			t.Error("a line where nothing would change")
		}
		w.Move(40, at(3.1))
		if lines() != 1 {
			t.Errorf("%d lines", lines())
		}
		w.Button(false)
		expect("moved", "b c a d e", "")
		if lines() != 0 {
			t.Error("the line remains")
		}
		// Escape changes nothing.
		w.Move(40, zero)
		w.Button(true)
		w.Move(40, at(3.1))
		w.keys(ui.KeyEscape)
		w.Button(false)
		expect("canceled", "b c a d e", "")

		// Into an empty list.
		w.Drag(40, zero, 200, 200)
		expect("to the other", "c a d e", "b")
		// Several, in their order, to the beginning.
		w.ClickAt(40, zero+30) // a
		w.Frame(backend.Event{Kind: backend.EventKey, Key: ui.KeyShiftLeft, Down: true})
		w.ClickAt(40, zero+90) // e
		w.Frame(backend.Event{Kind: backend.EventKey, Key: ui.KeyShiftLeft})
		w.Move(40, zero+60)
		w.Button(true)
		w.Move(200, at(0.2))
		if s := w.Text(); !strings.Contains(s, "|d|3") {
			t.Errorf("the number of rows is not shown: %s", s)
		}
		w.Button(false)
		expect("three", "c", "a d e b")
		// A copy.
		mod := ui.KeyControlLeft
		if primary() == ui.ModMeta {
			mod = ui.KeyAltLeft
		}
		w.Move(200, zero)
		w.Button(true)
		w.Move(40, at(1.4))
		w.Frame(backend.Event{Kind: backend.EventKey, Key: mod, Down: true})
		w.Button(false)
		w.Frame(backend.Event{Kind: backend.EventKey, Key: mod})
		expect("copy", "c a'", "a d e b")
		// This list does not change its order.
		w.Drag(200, zero, 200, at(3.1))
		expect("without OnMove", "c a'", "a d e b")

		// Several within the list.
		left.Set(names("a b c d e"))
		w.Frame()
		w.ClickAt(40, zero)
		held := map[bool]ui.Key{true: ui.KeyMetaLeft, false: ui.KeyControlLeft}[primary() == ui.ModMeta]
		w.Frame(backend.Event{Kind: backend.EventKey, Key: held, Down: true})
		w.ClickAt(40, zero+60)
		w.Frame(backend.Event{Kind: backend.EventKey, Key: held})
		log = nil
		w.Drag(40, zero+60, 40, at(4.1))
		expect("two at once", "b d a c e", "a d e b")
		if len(log) != 2 {
			t.Errorf("moves: %v", log)
		}
	})
}

func TestSeveralRowsStaySelected(t *testing.T) {
	var chosen []string
	run(t, func(ctx ui.Context) ui.Node {
		return page(fixed(200, 200, List(ListProps[string, string]{
			Items: names("a b c"), Key: func(s string) string { return s }, Row: func(s string) ui.Node { return ui.Text(s) }, Mode: SelectMany, Drag: true,
			OnSelect: func(s Selection[string]) { chosen = slices.Sorted(slices.Values(s.Keys())) },
		})))
	}, func(w window) {
		w.Click("a")
		w.Press(ui.KeyA, primary())
		w.Press(ui.KeyA, 0) // nothing is held anymore
		b := w.Find("b")
		w.Move(b.X, b.Y+5)
		w.Button(true)
		if len(chosen) != 3 {
			t.Errorf("pressed: %v", chosen)
		}
		w.Button(false)
		if !slices.Equal(chosen, []string{"b"}) {
			t.Errorf("clicked: %v", chosen)
		}
	})
}

func TestGridRows(t *testing.T) {
	var rows ui.State[[]string]
	var dropped string
	run(t, func(ctx ui.Context) ui.Node {
		rows = ui.UseState(ctx, "rows", names("c a b"))
		return page(ui.Row(ui.StackProps{}, fixed(300, 250, DataGrid(DataGridProps[string, string]{
			Rows: rows.Get(), Key: func(s string) string { return s }, Mode: SelectOne, RowHeight: 30, Drag: true,
			Columns: []Column[string]{{Title: "Frozen", Frozen: true, Width: 100, Value: func(s string) string { return s }}, {Title: "Other", Width: 120, Value: func(s string) string { return s + s }}},
			OnMove:  func(from, to int) { rows.Set(Move(rows.Get(), from, to)) },
			Accept:  ui.AcceptsFiles,
			OnDrop:  func(e *ui.DropEvent, at int) { dropped = fmt.Sprint(e.Files, at) },
		})), ui.Box(ui.BoxProps{Style: ui.Style{Width: ui.Px(80), Height: ui.Px(100)}, Drop: ui.Drop(func(s []string, _ *ui.DropEvent) { dropped = strings.Join(s, " ") })}, ui.Text("target"))))
	}, func(w window) {
		c, b := w.Find("cc"), w.Find("bb")
		w.Drag(c.X, c.Y+5, c.X, b.Y+b.H+5)
		if s := strings.Join(rows.Get(), " "); s != "a b c" {
			t.Errorf("moved: %s", s)
		}
		w.DragTo("bb", "target")
		if dropped != "b" {
			t.Errorf("dropped outside: %q", dropped)
		}
		a := w.Find("aa")
		w.DropFiles(a.X, a.Y+a.H+8, "/f")
		if dropped != "[/f] 1" {
			t.Errorf("files: %q", dropped)
		}
		// Sorted, the place means nothing.
		w.Click("Frozen")
		w.Click("Frozen")
		c, a = w.Find("cc"), w.Find("aa")
		if c.Y > a.Y {
			t.Fatal("not sorted")
		}
		w.Drag(c.X, c.Y+5, c.X, a.Y+a.H+5)
		if s := strings.Join(rows.Get(), " "); s != "a b c" {
			t.Errorf("moved while sorted: %s", s)
		}
		w.DropFiles(c.X, c.Y, "/f")
		if dropped != "[/f] 3" {
			t.Errorf("files while sorted: %q", dropped)
		}
	})
}

func TestTreeDrag(t *testing.T) {
	var kids ui.State[map[string][]string]
	var log []string
	limit := false
	run(t, func(ctx ui.Context) ui.Node {
		kids = ui.UseState(ctx, "kids", map[string][]string{"": names("docs src go.mod"), "docs": names("guide"), "src": names("ui main"), "ui": names("box text")})
		return page(ui.Row(ui.StackProps{}, fixed(220, 300, Tree(TreeProps[string]{
			Roots: kids.Get()[""], Children: func(k string) []string { return kids.Get()[k] }, Label: func(k string) string { return k },
			Default: names("src ui"), RowHeight: 40, Mode: SelectMany, Drag: true,
			OnMove: func(keys []string, to TreePlace[string]) {
				log = append(log, fmt.Sprintf("%s to %q %d %v", strings.Join(keys, "+"), to.Parent, to.Index, to.Top))
				next := maps.Clone(kids.Get())
				for k, list := range next {
					next[k] = slices.DeleteFunc(slices.Clone(list), func(s string) bool { return slices.Contains(keys, s) })
				}
				next[to.Parent] = slices.Insert(next[to.Parent], to.Index, keys...)
				kids.Set(next)
			},
			CanMove: func(keys []string, to TreePlace[string]) bool { return !limit || to.Into && to.Parent != "docs" },
			OnDrop:  func(e *ui.DropEvent, to TreePlace[string]) { log = append(log, fmt.Sprint(e.Files, to)) },
			Accept:  func(e *ui.DropEvent, to TreePlace[string]) bool { return e.External && to.Into },
			OnTaken: func(keys []string) { log = append(log, "taken "+strings.Join(keys, "+")) },
		})), ui.Box(ui.BoxProps{Style: ui.Style{Width: ui.Px(80), Height: ui.Px(100)}, Drop: ui.Drop(func([]string, *ui.DropEvent) {})}, ui.Text("bin"))))
	}, func(w window) {
		step := func(name, want string) {
			t.Helper()
			if got := strings.Join(log, "; "); got != want {
				t.Errorf("%s: %s, want %s", name, got, want)
			}
			log = nil
		}
		// drag goes to a part of a row, from 0 at the top to 1 at the bottom.
		drag := func(from, to string, part, dx float64) {
			t.Helper()
			a, b := w.Find(from), w.Find(to)
			w.Drag(a.X+2, a.Y+a.H/2, b.X+dx, b.Y+b.H/2-20+part*40)
		}
		w.sees("at first", "docs|src|ui|box|text|main|go.mod|bin")
		drag("go.mod", "docs", 0.1, 5)
		step("before", `go.mod to "" 0 true`)
		w.sees("moved", "go.mod|docs|src|ui|box|text|main|bin")
		drag("go.mod", "docs", 0.9, 5)
		step("after a closed one", `go.mod to "" 1 true`)
		drag("main", "docs", 0.5, 5)
		step("into", `main to "docs" 1 false`)
		w.sees("into a closed one", "docs|go.mod|src|ui|box|text|bin")
		drag("src", "ui", 0.5, 5)
		step("into itself", "")
		drag("src", "box", 0.1, 5)
		step("between its own", "")
		drag("go.mod", "ui", 0.1, 5)
		step("between children", `go.mod to "src" 0 false`)
		drag("go.mod", "ui", 0.9, 5)
		step("first child of an open one", `go.mod to "ui" 0 false`)
		// Behind the last row of all levels, the pointer chooses the level.
		drag("go.mod", "text", 0.9, 0)
		step("level 2", `go.mod to "ui" 2 false`)
		drag("go.mod", "text", 0.9, -40)
		step("level 1", "") // not reached: the row under the pointer is go.mod
		w.sees("order", "docs|src|ui|box|text|go.mod|bin")
		drag("go.mod", "go.mod", 0.9, -30)
		step("one level up", `go.mod to "src" 1 false`)
		drag("go.mod", "go.mod", 0.9, -30)
		step("to the top", `go.mod to "" 2 true`)
		drag("docs", "go.mod", 1.5, 0)
		step("below everything", `docs to "" 2 true`)
		w.sees("at the end", "src|ui|box|text|go.mod|docs|bin")

		// Waiting opens a closed node.
		a, b := w.Find("go.mod"), w.Find("docs")
		w.Move(a.X, a.Y+a.H/2)
		w.Button(true)
		w.Move(b.X, b.Y+b.H/2+2)
		for deadline := time.Now().Add(3 * time.Second); !strings.Contains(w.Text(), "guide") && time.Now().Before(deadline); {
			time.Sleep(20 * time.Millisecond)
			w.Frame()
		}
		g := w.Find("guide")
		w.Move(g.X, g.Y+g.H/2-17)
		w.Button(false)
		step("after waiting", `go.mod to "docs" 0 false`)

		// The keyboard.
		w.Click("text")
		w.Press(ui.KeyArrowUp, ui.ModAlt)
		w.Press(ui.KeyArrowUp, ui.ModAlt)
		w.Press(ui.KeyArrowDown, ui.ModAlt)
		step("keyboard", `text to "ui" 0 false; text to "ui" 1 false`)
		w.Click("src")
		w.Press(ui.KeyArrowDown, ui.ModAlt)
		w.Press(ui.KeyArrowUp, ui.ModAlt)
		step("keyboard with content", `src to "" 1 true; src to "" 0 true`)

		limit = true
		drag("box", "docs", 0.5, 5)
		step("forbidden", "")
		drag("text", "go.mod", 0.1, 5)
		step("only into", `text to "go.mod" 0 false`)
		limit = false
		drag("box", "bin", 0.5, 5)
		step("to somewhere else", "taken box")
		d := w.Find("docs")
		w.DropFiles(d.X, d.Y+d.H/2-15, "/f")
		step("files", `[/f] {docs false 3 true}`)
	})
}

func TestSortable(t *testing.T) {
	type card struct {
		name   string
		column int
	}
	var cards ui.State[[]card]
	horizontal := false
	app := func(ctx ui.Context) ui.Node {
		cards = ui.UseState(ctx, "cards", []card{{"a", 0}, {"b", 0}, {"c", 1}, {"d", 0}})
		column := func(n int) ui.Node {
			var mine []card
			for _, c := range cards.Get() {
				if c.column == n {
					mine = append(mine, c)
				}
			}
			put := func(c card, at int) {
				rest := slices.DeleteFunc(slices.Clone(cards.Get()), func(o card) bool { return o.name == c.name })
				c.column = n
				i := len(rest)
				seen := 0
				for j, o := range rest {
					if o.column == n {
						if seen == at {
							i = j
							break
						}
						seen++
					}
				}
				cards.Set(slices.Insert(rest, i, c))
			}
			return ui.Box(ui.BoxProps{Style: ui.Style{Width: ui.Px(170), Height: ui.Px(300)}}, Sortable(SortableProps[card, string]{
				Items: mine, Key: func(c card) string { return c.name }, Horizontal: horizontal, Drag: true, Style: ui.Style{Grow: 1}, Gap: 10,
				Item: func(c card) ui.Node {
					h := 30.0
					if c.name == "b" {
						h = 90
					}
					return ui.Box(ui.BoxProps{Style: ui.Style{Height: ui.Px(h), Width: ui.Px(40)}}, ui.Text(c.name))
				},
				OnMove: func(from, to int) { put(mine[from], to) }, Empty: ui.Text("empty"),
				OnDrop: func(e *ui.DropEvent, at int) { put(e.Data.([]card)[0], at) },
			}))
		}
		return page(ui.Row(ui.StackProps{}, column(0), column(1)))
	}
	order := func() string {
		s := ""
		for i := range 2 {
			for _, c := range cards.Get() {
				if c.column == i {
					s += c.name
				}
			}
			s += "|"
		}
		return s
	}
	run(t, app, func(w window) {
		step := func(name, want string) {
			t.Helper()
			if got := order(); got != want {
				t.Errorf("%s: %s, want %s", name, got, want)
			}
		}
		b := w.Find("b")
		w.Drag(w.Find("a").X+2, w.Find("a").Y+5, b.X+5, b.Y+40)
		step("upper half", "abd|c|")
		w.Drag(w.Find("a").X+2, w.Find("a").Y+5, b.X+5, b.Y+60)
		step("lower half", "bad|c|")
		w.Drag(w.Find("d").X+2, w.Find("d").Y+5, w.Find("c").X+5, w.Find("c").Y+250)
		step("other column, free space", "ba|cd|")
		w.Drag(w.Find("a").X+2, w.Find("a").Y+5, w.Find("c").X+5, w.Find("c").Y+34)
		step("between two", "b|cad|")
		w.Drag(w.Find("b").X+2, w.Find("b").Y+5, w.Find("c").X+5, w.Find("c").Y+2)
		step("before the first", "|bcad|")
		w.Drag(w.Find("a").X+2, w.Find("a").Y+5, w.Find("empty").X+2, w.Find("empty").Y+100)
		step("into an empty one", "a|bcd|")
		w.Click("c")
		w.Press(ui.KeyArrowUp, ui.ModAlt)
		step("keyboard", "a|cbd|")
		w.Press(ui.KeyArrowUp, ui.ModAlt)
		w.Press(ui.KeyArrowDown, ui.ModAlt)
		w.Press(ui.KeyArrowDown, ui.ModAlt)
		step("the focus goes along", "a|bdc|")
	})
	horizontal = true
	run(t, app, func(w window) {
		w.Drag(w.Find("d").X+2, w.Find("d").Y+5, w.Find("a").X+4, w.Find("a").Y+5)
		if s := order(); s != "dab|c|" {
			t.Errorf("next to each other: %s", s)
		}
		w.Click("d")
		w.Press(ui.KeyArrowRight, ui.ModAlt)
		if s := order(); s != "adb|c|" {
			t.Errorf("keyboard: %s", s)
		}
	})
}

func TestFileDrop(t *testing.T) {
	var got []string
	p := FileDropProps{OnFiles: func(paths []string) { got = append(got, strings.Join(paths, ",")) }}
	app := func(ui.Context) ui.Node { return page(fixed(320, 160, FileDrop(p))) }
	step := func(name string, want ...string) {
		t.Helper()
		if !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
		got = nil
	}
	run(t, app, func(w window) {
		w.DropFiles(50, 50, "/folder")
		step("anything", "/folder")
		w.DropFiles(50, 50, "/a", "/b")
		step("too many")
		w.sees("reason", "Drop a file here|Only one file can be used here.")
		w.DropFiles(50, 50, "/a")
		step("again", "/a")
		w.sees("no reason", "Drop a file here")
		w.keys(ui.KeyTab, ui.KeyEnter)
		if len(w.Files) != 1 || w.Files[0].Multiple {
			t.Fatalf("no dialog: %+v", w.Files)
		}
		w.Files[0].Done([]string{"/c"}, nil)
		step("dialog", "/c")
	})
	p.Extensions, p.Multiple = []string{"png", ".jpg", "gif"}, true
	run(t, app, func(w window) {
		w.sees("hint", "Drop files here|PNG, JPG or GIF")
		w.DropFiles(50, 50, "/a.PNG", "/b.txt", "/c.jpg", "/folder")
		step("only some", "/a.PNG,/c.jpg")
		w.sees("reason", "Drop files here|PNG, JPG or GIF|Only PNG, JPG or GIF can be used here.")
		w.Click("Drop files here")
		if f := w.Files[0].Filters; len(f) != 1 || !slices.Equal(f[0].Extensions, []string{"png", "jpg", "gif"}) {
			t.Errorf("filters: %+v", f)
		}
		w.Files[0].Done(nil, nil)
		step("canceled")
	})
	p.Disabled = true
	run(t, app, func(w window) {
		w.DropFiles(50, 50, "/a.png")
		step("disabled")
	})
}
