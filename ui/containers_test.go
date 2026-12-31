package ui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/icons"
)

func TestTextArea(t *testing.T) {
	var got string
	submitted := 0
	w := open(t, func(ctx Context) Node {
		s := UseState(ctx, "text", "")
		got = s.Get()
		return column(TextArea(TextAreaProps{Rows: 3, Tab: true, TextFieldProps: TextFieldProps{
			Value: got, OnChange: s.Set, AutoFocus: true, OnSubmit: func() { submitted++ }}}))
	})
	step := func(name, want string, fn func()) {
		t.Helper()
		fn()
		if w.Frame(); got != want {
			t.Fatalf("%s: %q, want %q", name, got, want)
		}
	}
	step("lines", "first\nsecond\nx", func() {
		w.Type("first")
		w.Press(KeyEnter, 0)
		w.Type("second")
		w.Press(KeyEnter, 0)
		w.Type("x")
	})
	step("up keeps the column", "fi|rst\nsecond\nx", func() { w.Press(KeyArrowUp, 0); w.Press(KeyArrowUp, 0); w.Type("|") })
	step("home and end", "<fi|rst>\nsecond\nx", func() { w.Press(KeyHome, 0); w.Type("<"); w.Press(KeyEnd, 0); w.Type(">") })
	step("tab", "<fi|rst>\n\tsecond\nx", func() { w.Press(KeyArrowDown, 0); w.Press(KeyHome, 0); w.Press(KeyTab, 0) })
	step("paste keeps lines", "a\nb", func() {
		w.WriteClipboard("a\r\nb")
		primary := ModControl
		if !primary.Primary() {
			primary = ModMeta
		}
		w.Press(KeyA, primary)
		w.Press(KeyV, primary)
		w.Press(KeyEnter, primary)
	})
	if submitted != 1 {
		t.Errorf("submitted %d times", submitted)
	}
	// The caret stays visible while the text grows.
	for i := range 12 {
		w.Press(KeyEnter, 0)
		w.Type(fmt.Sprint("line", i))
	}
	if r := w.Find("line11"); r.Y > 90 || strings.Contains(w.Text(), "|a|") {
		t.Errorf("the last line is at %v; visible is %q", r, w.Text())
	}
}

func TestPasswordAndReadOnly(t *testing.T) {
	var got string
	w := open(t, func(ctx Context) Node {
		s := UseState(ctx, "text", "secret")
		got = s.Get()
		return column(TextField(TextFieldProps{Value: got, OnChange: s.Set, Password: true, AutoFocus: true}),
			TextField(TextFieldProps{Value: "fixed", ReadOnly: true, OnChange: func(string) { t.Error("changed") }}))
	})
	w.expect("••••••|fixed")
	primary := ModControl
	if !primary.Primary() {
		primary = ModMeta
	}
	w.Press(KeyC, primary)
	if s, _ := w.ReadClipboard(); s != "" {
		t.Errorf("the password was copied: %q", s)
	}
	w.Press(KeyEnd, 0)
	w.Type("!")
	if w.Frame(); got != "secret!" {
		t.Errorf("password %q", got)
	}
	w.Click("fixed")
	w.Type("x")
	w.Press(KeyBackspace, 0)
	w.Press(KeyA, primary)
	w.Press(KeyC, primary)
	if s, _ := w.ReadClipboard(); s != "fixed" {
		t.Errorf("copied %q", s)
	}
}

func TestVirtualList(t *testing.T) {
	made := map[int]int{}
	var h *ScrollHandle
	w := open(t, func(ctx Context) Node {
		h = UseScroll(ctx, "list")
		return ColumnWithProps(StackProps{Grow: 1}, VirtualList(VirtualListProps{Count: 100_000, RowHeight: 20, Handle: h, Row: func(i int) Node {
			made[i]++
			return Text(fmt.Sprint("row ", i))
		}}))
	})
	if len(made) > 30 {
		t.Errorf("%d rows were made at the start", len(made))
	}
	w.Find("row 14")
	clear(made)
	w.Move(10, 10)
	w.Frame(backend.Event{Kind: backend.EventScroll, DY: 20})
	if w.Find("row 1").Y > 5 || len(made) > 0 {
		t.Errorf("a small movement made %d rows; %q", len(made), w.Text())
	}
	h.ScrollTo(0, 1e9)
	w.Frame()
	if r := w.Find("row 99999"); r.Y+r.H > 300 || len(made) > 40 {
		t.Errorf("the last row is at %v, %d rows were made", r, len(made))
	}
	if n := strings.Count(w.Text(), "row"); n > 17 {
		t.Errorf("%d rows are visible", n)
	}
	h.Reveal(500*20, 501*20)
	w.Frame()
	w.Find("row 500")
}

func TestHorizontalScroll(t *testing.T) {
	var h *ScrollHandle
	w := open(t, func(ctx Context) Node {
		h = UseScroll(ctx, "h")
		wide := RowWithProps(StackProps{Style: Style{Width: Px(900)}}, Text("left"), Spacer(), Text("right"))
		return ColumnWithProps(StackProps{Grow: 1},
			BoxWithProps(BoxProps{Style: Style{Clip: true}}.Follows(h), RowWithProps(StackProps{Style: Style{Width: Px(900)}}, Text("head"))),
			ScrollViewWithProps(ScrollProps{Horizontal: true, Handle: h}, wide))
	})
	x := w.Find("head").X
	h.ScrollTo(10, 0)
	w.Frame()
	if got := w.Find("head").X; got != x-10 {
		t.Errorf("the header is at %v instead of %v", got, x-10)
	}
	if max, _ := h.Max(); max != 500 {
		t.Errorf("can scroll by %v", max)
	}
	h.ScrollTo(1e6, 0)
	w.Frame()
	if r := w.Find("right"); r.X+r.W > 400 {
		t.Errorf("the end is at %v", r)
	}
}

func TestWindowPopups(t *testing.T) {
	var log []string
	w := open(t, func(ctx Context) Node {
		typed := UseState(ctx, "typed", "")
		return ColumnWithProps(StackProps{Grow: 1}, TextField(TextFieldProps{Value: typed.Get(), OnChange: typed.Set, AutoFocus: true}),
			Popup(PopupProps{Inside: true, Persistent: true, Placement: PlaceBottomRight, Gap: 10, OnDismiss: func() { t.Error("dismissed") }},
				Button("Note", func() { log = append(log, "note") })))
	})
	if r := w.Find("Note"); r.X+r.W > 390 || r.Y+r.H > 290 || r.Y < 240 || r.X < 300 {
		t.Errorf("the note is at %v", r)
	}
	w.Type("typed")
	w.expect("typed|Note")
	w.Click("Note")
	w.ClickAt(10, 200)
	if len(log) != 1 {
		t.Error("the note was not clicked")
	}

	closed := 0
	w = open(t, func(ctx Context) Node {
		return ColumnWithProps(StackProps{Grow: 1}, Button("Behind", func() { t.Error("clicked behind") }),
			Popup(PopupProps{Inside: true, Placement: PlaceFill, OnDismiss: func() { closed++ }},
				ColumnWithProps(StackProps{Grow: 1, Align: AlignCenter, Justify: JustifyCenter}, Text("Dialog"))))
	})
	if r := w.Find("Dialog"); r.X < 150 || r.Y < 130 || r.Y > 160 {
		t.Errorf("the dialog is at %v", r)
	}
	w.Click("Behind")
	w.Press(KeyEscape, 0)
	if closed != 1 {
		t.Errorf("closed %d times", closed)
	}
}

func TestCanvasAndIcons(t *testing.T) {
	app := func(ctx Context) Node {
		return column(
			Canvas(BoxProps{Style: Style{Width: Px(100), Height: Px(50)}}, func(c *Painter) {
				c.Rect(Rect{W: c.Width, H: c.Height}, 4, RGB(1, 2, 3))
				c.Line(0, 0, 100, 50, 2, RGB(255, 0, 0))
				c.Circle(20, 20, 5, RGB(0, 255, 0))
				c.Text(50, 25, "label", TextOptions{Align: AlignCenter, Middle: true})
				p := Path{}
				p.MoveTo(0, 0)
				p.LineTo(10, 0)
				p.LineTo(5, 5)
				p.LineTo(10, 10)
				p.LineTo(0, 10)
				p.Close()
				c.Fill(&p, RGB(0, 0, 255))
			}),
			Icon(IconProps{Icon: icons.Search, Size: 24}))
	}
	w := open(t, app)
	meshes := w.Commands(backend.KindMesh)
	if len(meshes) != 3 { // the line and circle, the path, the icon
		t.Fatalf("%d meshes", len(meshes))
	}
	if r := w.Find("label"); r.X < 25 || r.X > 40 || r.Y < 12 || r.Y > 22 {
		t.Errorf("the label is at %v", r)
	}
	for _, m := range meshes {
		for _, i := range m.Mesh.Indices {
			if v := m.Mesh.Vertices[i]; v.X < -2 || v.Y < -2 || v.X > 260 || v.Y > 80 || v.X != v.X {
				t.Fatalf("a corner is at %v, %v", v.X, v.Y)
			}
		}
	}
	w = open(t, func(ctx Context) Node { return Canvas(BoxProps{}, func(c *Painter) { panic("broken") }) })
	w.SetSize(300, 300)
	w = open(t, func(ctx Context) Node {
		return Canvas(BoxProps{Style: Style{Height: Px(10)}}, func(c *Painter) { panic("broken") })
	})
	w.expectError("drawing function", "broken")
}

func TestAllIconsAreValid(t *testing.T) {
	for _, i := range []*icons.Icon{icons.Settings, icons.Star, icons.Globe, icons.Phone, icons.Database, {D: "M1e1 5-3.5.5"}} {
		if _, err := i.Path(); err != nil {
			t.Error(err)
		}
	}
	for _, d := range []string{"12h16", "M4", "M4 4a1 1 0 2 0 3 3", "M1 1x"} {
		if _, err := ParsePath(d); err == nil {
			t.Errorf("%q was accepted", d)
		}
	}
}

func TestBinding(t *testing.T) {
	type props struct {
		Value   Binding[int]
		Default int
	}
	reported := 0
	control := func(ctx Context, p props) Node {
		v := UseBinding(ctx, "value", p.Value, p.Default, func(int) { reported++ })
		return Button(fmt.Sprint("v", v.Get()), func() { v.Set(v.Get() + 1) })
	}
	w := open(t, func(ctx Context) Node {
		s := UseState(ctx, "s", 10)
		return column(ComponentWithProps(control, props{Default: 3}), ComponentWithProps(control, props{Value: s.Bind()}),
			ComponentWithProps(control, props{Value: Bind(0, nil), Default: 7}))
	})
	w.expect("v3|v10|v0")
	w.Click("v3")
	w.Click("v10")
	w.Click("v0")
	w.expect("v4|v11|v0")
	if reported != 3 {
		t.Errorf("reported %d times", reported)
	}
}

func TestPositionInStylesheets(t *testing.T) {
	w := styled(t, `
		.corner { position: absolute; top: 5px; right: 10px }
		.tags { flex-direction: row; flex-wrap: wrap }
		.one { line-clamp: 1 }
		.frame { aspect-ratio: 2; background-color: red }
		grid::part(cell) { color: #ff0000 }
		grid::part(cell).other { color: #00ff00 }
		.frame.wide::part(x).y { color: #00ff00 }
	`, func(ctx Context) Node {
		return ColumnWithProps(StackProps{Grow: 1},
			TextWithProps(TextProps{CSSClasses: []string{"corner"}}, "X"),
			TextWithProps(TextProps{CSSClasses: []string{"one"}}, strings.Repeat("long ", 50)),
			BoxWithProps(BoxProps{CSSClasses: []string{"tags"}}, Text("aaaaaaaaaaaaaaaaaaaaaaaaa"), Text("bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb")),
			BoxWithProps(BoxProps{CSSClasses: []string{"frame"}}),
			// Parts inside of a scroll view belong to what is around it.
			BoxWithProps(BoxProps{Name: "grid", Composite: true}, ScrollViewWithProps(ScrollProps{Style: Style{Height: Px(50)}}, TextWithProps(TextProps{Part: "cell"}, "cell"), TextWithProps(TextProps{Part: "cell", CSSClasses: []string{"other"}}, "other"))))
	})
	if r := w.Find("X"); r.X+r.W != 390 || r.Y < 4 || r.Y > 10 {
		t.Errorf("the corner is at %v", r)
	}
	if a, b := w.Find("aaaaaaaaaaaaaaaaaaaaaaaaa"), w.Find("bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"); a.X != b.X || b.Y <= a.Y {
		t.Errorf("not wrapped: %v, %v", a, b)
	}
	if !strings.Contains(w.Text(), "…") {
		t.Errorf("not truncated: %q", w.Text())
	}
	for _, c := range w.Commands(backend.KindText) {
		if c.Text == "cell" && c.Color.R != 255 {
			t.Errorf("the part has the color %v", c.Color)
		}
		if c.Text == "other" && c.Color.G != 255 {
			t.Errorf("the part with a class has the color %v", c.Color)
		}
	}
	if f := w.Commands(backend.KindFill)[0].Rect; f.H != f.W/2 {
		t.Errorf("frame %v", f)
	}
}
