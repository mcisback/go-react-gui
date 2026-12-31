package ui

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/backend/headless"
)

func square(size float64) Style { return Style{Width: Px(size), Height: Px(size)} }

// journal collects what happened, separated by spaces.
type journal struct{ entries []string }

func (j *journal) add(format string, args ...any) {
	j.entries = append(j.entries, fmt.Sprintf(format, args...))
}

func (j *journal) take(t testing.TB, step, want string) {
	t.Helper()
	if got := strings.Join(j.entries, " "); got != want {
		t.Errorf("%s: %q, want %q", step, got, want)
	}
	j.entries = nil
}

func key(k Key, down bool) backend.Event {
	return backend.Event{Kind: backend.EventKey, Key: k, Down: down}
}

func copyKey() Key {
	if (backend.ModMeta).Primary() { // macOS
		return KeyAltLeft
	}
	return KeyControlLeft
}

func TestDrag(t *testing.T) {
	var j journal
	names := map[DropResult]string{DropCanceled: "canceled", DropMoved: "moved", DropCopied: "copied"}
	w := open(t, func(ctx Context) Node {
		source := Drag("card")
		source.OnEnd = func(r DropResult) { j.add("%s", names[r]) }
		return Row(
			BoxWithProps(BoxProps{
				Style: square(100), Drag: source,
				OnClick: func(*PointerEvent) { j.add("click") }, OnPointerUp: func(*PointerEvent) { j.add("up") },
			}),
			BoxWithProps(BoxProps{Style: square(100), Drop: Drop(func(s string, e *DropEvent) { j.add("outer:%s", s) })},
				BoxWithProps(BoxProps{Style: square(50), Drop: &DropTarget{
					Accept:  Accepts[string],
					OnOver:  func(e *DropEvent) { j.add("over:%v,%v", e.X, e.Y) },
					OnLeave: func() { j.add("leave") },
					OnDrop:  func(e *DropEvent) { j.add("inner:%v:%v", e.Data, e.Copy) },
				}}),
				BoxWithProps(BoxProps{Style: square(20), Drop: Drop(func(int, *DropEvent) { j.add("number") })})),
			BoxWithProps(BoxProps{Style: square(100), Disabled: true, Drop: Drop(func(string, *DropEvent) { j.add("disabled") })}))
	})

	// A little movement is still a click.
	w.Move(50, 50)
	w.Button(true)
	w.Move(53, 50)
	w.Button(false)
	j.take(t, "click", "up click")

	w.Move(50, 50)
	w.Button(true)
	w.Move(60, 50)
	j.take(t, "begin", "up")
	if c := w.Output.Cursor; c != backend.CursorNotAllowed {
		t.Errorf("cursor over the source: %v", c)
	}
	w.Move(110, 10)
	w.Move(120, 20)
	w.Frame() // nothing new
	j.take(t, "over", "over:10,10 over:20,20")
	if c := w.Output.Cursor; c != backend.CursorMove {
		t.Errorf("cursor over the target: %v", c)
	}
	w.Button(false)
	j.take(t, "drop", "leave inner:card:false moved")
	if c := w.Output.Cursor; c != backend.CursorDefault {
		t.Errorf("cursor afterwards: %v", c)
	}

	w.Drag(50, 50, 180, 80)
	j.take(t, "the box around", "up outer:card moved")
	w.Drag(50, 50, 110, 60)
	j.take(t, "data of another type goes to the box around", "up outer:card moved")
	w.Drag(50, 50, 250, 50)
	j.take(t, "disabled", "up canceled")
	w.Drag(50, 50, 50, 250)
	j.take(t, "nowhere", "up canceled")
	w.Drag(50, 50, 1000, 1000)
	j.take(t, "outside", "up canceled")

	begin := func() {
		t.Helper()
		w.Move(50, 50)
		w.Button(true)
		w.Move(60, 50)
		w.Move(110, 10)
		j.take(t, "begin again", "up over:10,10")
	}
	begin()
	w.Frame(key(copyKey(), true))
	j.take(t, "modifier", "over:10,10")
	w.Button(false)
	j.take(t, "copy", "leave inner:card:true copied")
	w.Frame(key(copyKey(), false))

	begin()
	w.Frame(key(KeyEscape, true))
	j.take(t, "escape", "leave canceled")
	w.Move(50, 50)
	w.Button(false)
	j.take(t, "release after escape", "")

	begin()
	w.Frame(backend.Event{Kind: backend.EventPointerButton, Button: ButtonSecondary, Down: true})
	j.take(t, "another button", "leave canceled")
	w.Button(false)
	begin()
	w.Frame(backend.Event{Kind: backend.EventFocusLost})
	j.take(t, "another application", "leave canceled")
	w.Button(false)
	begin()
	w.Close()
	j.take(t, "closed", "leave canceled")
}

func TestDragNeedsData(t *testing.T) {
	var j journal
	w := open(t, func(ctx Context) Node {
		value := UseRef(ctx, "value", 0.0)
		return Column(
			BoxWithProps(BoxProps{Style: square(50), Drag: &DragSource{Data: func() any { return nil }}, OnClick: func(*PointerEvent) { j.add("click") }}),
			BoxWithProps(BoxProps{Style: square(100), Drag: Drag(1)},
				// Something that follows the pointer itself.
				BoxWithProps(BoxProps{Style: square(50), OnPointerMove: func(e *PointerEvent) { value.Current = e.X; j.add("move") }}),
				BoxWithProps(BoxProps{Style: square(20), OnPointerDown: func(e *PointerEvent) { e.StopPropagation() }, OnClick: func(*PointerEvent) { j.add("inner") }})),
			BoxWithProps(BoxProps{Style: square(50), Drop: Drop(func(i int, e *DropEvent) { j.add("dropped:%d", i) })}))
	})
	w.Drag(10, 10, 40, 40)
	j.take(t, "without data", "click")
	w.Move(5, 160) // not over the slider
	w.Drag(10, 60, 10, 180)
	if s := strings.Join(j.entries, " "); strings.Contains(s, "dropped") || !strings.Contains(s, "move move") {
		t.Errorf("the slider lost the pointer: %s", s)
	}
	j.entries = nil
	w.Drag(5, 105, 15, 115)
	j.take(t, "a box that stops the press", "inner")
	w.Drag(80, 80, 10, 180)
	j.take(t, "beside them", "dropped:1")
}

func TestDragPreview(t *testing.T) {
	theme := NewTheme("t", css(t, `
:root { --x: #ff0000; color: #000000; }
box.card:dragging { opacity: 0.25; }
dragpreview { background-color: #00ff00; padding: 4px; }
.red { color: var(--x); }
`))
	preview := func() Node { return nil }
	count := NewContext("count", 0) // is one around the source
	w := openThemed(t, headless.New(nil).Capabilities(), theme, func(ctx Context) Node {
		plain, own := Drag("a"), Drag("b")
		own.Preview = func() Node { return preview() }
		return Column(
			BoxWithProps(BoxProps{Style: square(50), CSSClasses: []string{"card"}, Drag: plain}, Text("Plain")),
			count.Provide(1, BoxWithProps(BoxProps{Style: square(50), Drag: own}, Text("Own"))))
	})
	drag := func(y float64) {
		w.Move(10, y)
		w.Button(true)
		w.Move(10, y+10)
		w.Move(110, y+100)
	}
	texts := func(s string) (out []backend.Command) {
		for _, c := range w.Commands(backend.KindText) {
			if c.Text == s {
				out = append(out, c)
			}
		}
		return out
	}
	drag(10)
	found := texts("Plain")
	if len(found) != 2 {
		t.Fatalf("no picture of the box: %s", w.Text())
	}
	if dx, dy := found[1].Rect.X-found[0].Rect.X, found[1].Rect.Y-found[0].Rect.Y; dx != 100 || dy != 100 {
		t.Errorf("the picture is at %v, %v", dx, dy)
	}
	if found[0].Color.A > 70 || found[1].Color.A != 255 {
		t.Errorf("colors %v and %v", found[0].Color, found[1].Color)
	}
	if l := w.Commands(backend.KindLayer); len(l) != 1 || l[0].Color.A > 230 {
		t.Errorf("layers: %+v", l)
	}
	w.Button(false)
	w.expect("Plain|Own")

	drag(60)
	w.expect("Plain|Own") // nothing at the pointer
	w.Button(false)
	mounted := 0
	preview = func() Node {
		return Component(func(ctx Context) Node {
			UseEffect(ctx, "count", func() func() { mounted++; return func() { mounted-- } }, On())
			n := UseState(ctx, "n", UseContext(ctx, count))
			UseEffect(ctx, "more", func() func() { n.Set(n.Get() + 1); return nil }, On())
			return TextWithProps(TextProps{CSSClasses: []string{"red"}}, fmt.Sprint(n.Get(), " items"))
		})
	}
	drag(60)
	w.expect("Plain|Own|2 items")
	c := texts("2 items")[0]
	if c.Color.R != 255 || c.Rect.X != 110+12+4 {
		t.Errorf("%+v", c)
	}
	w.Move(399, 299)
	if c = texts("2 items")[0]; c.Rect.X+c.Rect.W > 400 || c.Rect.Y+c.Rect.H > 300 {
		t.Errorf("outside of the window: %+v", c.Rect)
	}
	if mounted != 1 {
		t.Errorf("%d previews", mounted)
	}
	w.Button(false)
	if w.expect("Plain|Own"); mounted != 0 {
		t.Errorf("%d previews remain", mounted)
	}
}

func TestDragStates(t *testing.T) {
	theme := NewTheme("t", css(t, `
box { background-color: #000001; }
box:drop-ready { background-color: #000002; }
box:drop-over { background-color: #000003; }
box:dragging { background-color: #000004; }
`))
	var show State[bool]
	w := openThemed(t, headless.New(nil).Capabilities(), theme, func(ctx Context) Node {
		show = UseState(ctx, "show", false)
		number := func() Node {
			return BoxWithProps(BoxProps{Style: square(50), Drop: Drop(func(int, *DropEvent) {})})
		}
		var late Node
		if show.Get() {
			late = number()
		}
		return Column(BoxWithProps(BoxProps{Style: square(50), Drag: Drag(1)}), number(),
			BoxWithProps(BoxProps{Style: square(50), Drop: Drop(func(string, *DropEvent) {})}), late)
	})
	colors := func(step string, want ...uint8) {
		t.Helper()
		var got []uint8
		for _, c := range w.Commands(backend.KindFill) {
			if c.Rect.X == 0 { // not the picture at the pointer
				got = append(got, c.Color.B)
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: %v, want %v", step, got, want)
		}
	}
	colors("before", 1, 1, 1)
	w.Move(10, 10)
	w.Button(true)
	w.Move(30, 10)
	colors("dragging", 4, 2, 1)
	w.Move(30, 60)
	colors("over", 4, 3, 1)
	show.Set(true)
	w.Frame()
	colors("a new target", 4, 3, 1, 2)
	w.Move(30, 110)
	colors("over another", 4, 2, 1, 2)
	w.Button(false)
	colors("after", 1, 1, 1, 1)
	w.Frame(backend.Event{Kind: backend.EventDragOver, X: 30, Y: 60})
	colors("files are not accepted", 1, 1, 1, 1)
	w.Frame(backend.Event{Kind: backend.EventDragLeave})
}

func TestDragScrolls(t *testing.T) {
	var j journal
	handle := &ScrollHandle{}
	w := open(t, func(ctx Context) Node {
		return Column(VirtualList(VirtualListProps{
			Count: 1000, RowHeight: 20, Handle: handle, Style: Style{Height: Px(200)},
			Row: func(i int) Node {
				d := Drag(i)
				d.Preview = func() Node { return Text("preview") }
				d.OnEnd = func(r DropResult) { j.add("end:%d", r) }
				return BoxWithProps(BoxProps{
					Style: Style{Grow: 1}, Drag: d,
					Drop: Drop(func(from int, e *DropEvent) {
						_, y := handle.ContentAt(e.WindowX, e.WindowY)
						j.add("%d->%d:%v", from, i, int(y)/20 == i)
					}),
				}, Text(fmt.Sprint("row ", i)))
			},
		}))
	})
	w.Move(50, 10)
	w.Button(true)
	w.Move(50, 100)
	for range 20 {
		w.Advance(50 * time.Millisecond)
	}
	if _, y := handle.Position(); y != 0 {
		t.Errorf("scrolled to %v in the middle", y)
	}
	w.Move(50, 199)
	w.Advance(100 * time.Millisecond)
	if _, y := handle.Position(); y != 0 {
		t.Errorf("scrolled to %v without a delay", y)
	}
	for range 60 {
		w.Advance(50 * time.Millisecond)
	}
	_, y := handle.Position()
	if y < 2000 || y > 2800 {
		t.Fatalf("scrolled to %v in three seconds", y)
	}
	if s := w.Text(); strings.Contains(s, "row 0|") || !strings.Contains(s, "preview") {
		t.Errorf("on screen: %s", s)
	}
	if !w.Woken() {
		t.Error("the next step was not requested")
	}
	w.Frame(backend.Event{Kind: backend.EventScroll, DY: 100})
	if _, now := handle.Position(); now < y+100 {
		t.Errorf("the wheel does not scroll: %v after %v", now, y)
	}
	w.Move(50, 100)
	_, y = handle.Position()
	w.Button(false)
	j.take(t, "source is not visible anymore", fmt.Sprintf("0->%d:true end:%d", int(y+100)/20, DropMoved))

	// And back up.
	w.Move(50, 100)
	w.Button(true)
	w.Move(50, 1)
	for range 100 {
		w.Advance(50 * time.Millisecond)
	}
	if _, y := handle.Position(); y != 0 {
		t.Errorf("not back at the top: %v", y)
	}
	if w.Advance(50 * time.Millisecond); w.Woken() {
		t.Error("frames without an end")
	}
	w.Frame(key(KeyEscape, true))
}

func TestDragTargetDisappears(t *testing.T) {
	var j journal
	var shown State[bool]
	w := open(t, func(ctx Context) Node {
		shown = UseState(ctx, "shown", true)
		var target, source Node
		target = BoxWithProps(BoxProps{Style: square(50), Drop: &DropTarget{OnLeave: func() { j.add("leave") }, OnDrop: func(*DropEvent) { j.add("drop") }}})
		source = BoxWithProps(BoxProps{Style: square(50), Drag: &DragSource{Data: func() any { return 1 }, OnEnd: func(r DropResult) { j.add("end:%d", r) }}})
		if !shown.Get() {
			target, source = nil, nil
		}
		return Column(source, target)
	})
	w.Move(10, 10)
	w.Button(true)
	w.Move(10, 60)
	shown.Set(false)
	w.Frame()
	j.take(t, "removed", "leave")
	w.Button(false)
	j.take(t, "released", "end:0")

	// Both happen in the same frame.
	shown.Set(true)
	w.Move(10, 10)
	w.Button(true)
	w.Move(10, 60)
	shown.Set(false)
	w.Button(false)
	j.take(t, "removed and released at once", "leave end:0")
}

func TestDragBetweenWindows(t *testing.T) {
	var j journal
	c := headless.New(nil).Capabilities()
	w := openWith(t, c, func(ctx Context) Node {
		target := func(name string) Node {
			return BoxWithProps(BoxProps{Style: Style{Grow: 1}, Drop: &DropTarget{
				Accept: Accepts[string], OnOver: func(e *DropEvent) { j.add("%s:%v,%v", name, e.X, e.Y) },
				OnLeave: func() { j.add("left") }, OnDrop: func(e *DropEvent) { j.add("%s:%v", name, e.Data) },
			}}, Text(name))
		}
		return ColumnWithProps(StackProps{Grow: 1}, BoxWithProps(BoxProps{Style: square(50), Drag: Drag("x")}, Text("source")), target("first"),
			SubWindow(WindowProps{Title: "Second", Width: 200, Height: 100}, target("second")))
	})
	second := w.Windows[0]
	second.SetPosition(500, 0)
	w.Move(10, 10)
	w.Button(true)
	w.Move(10, 60)
	j.take(t, "in the window", "first:10,10")
	w.Move(450, 60)
	j.take(t, "between the windows", "left")
	if strings.Contains(w.Text(), "first|source") {
		t.Error("the picture is still in the first window")
	}
	w.Move(510, 60)
	j.take(t, "in the second", "second:10,60")
	if s := second.Text(); s != "second|source" {
		t.Errorf("in the second window: %q", s)
	}
	w.Button(false)
	j.take(t, "dropped", "left second:x")
	if s := second.Text(); s != "second" {
		t.Errorf("in the second window afterwards: %q", s)
	}

	// Files of other applications.
	second.DropFiles(20, 30, "/a", "/b")
	j.take(t, "not accepted", "")
}

func TestDropFiles(t *testing.T) {
	var j journal
	w := open(t, func(ctx Context) Node {
		files := DropFiles(func(paths []string, e *DropEvent) { j.add("%s:%v:%v", strings.Join(paths, ","), e.X, e.Copy) })
		files.OnOver = func(e *DropEvent) { j.add("over:%d", len(e.Files)) }
		files.OnLeave = func() { j.add("leave") }
		return Column(BoxWithProps(BoxProps{Style: square(100), Drop: files}),
			BoxWithProps(BoxProps{Style: square(100), Drop: Drop(func(string, *DropEvent) { j.add("text") })}))
	})
	w.DropFiles(20, 30, "/a b", "/ü\n")
	j.take(t, "files", "over:0 leave /a b,/ü\n:20:true")
	w.DropFiles(20, 130, "/a")
	j.take(t, "elsewhere", "")
	w.Frame(backend.Event{Kind: backend.EventDragOver, X: 1, Y: 1})
	w.Frame(backend.Event{Kind: backend.EventFocusLost}) // the other application is active
	w.Frame(backend.Event{Kind: backend.EventDragLeave})
	j.take(t, "left", "over:0 leave")
	// Without an event before.
	w.Frame(backend.Event{Kind: backend.EventDropFile, Text: "/c"}, backend.Event{Kind: backend.EventDrop, X: 1, Y: 1})
	j.take(t, "at once", "over:0 leave /c:1:true")
}

func TestDragOutOfPopup(t *testing.T) {
	for _, native := range []bool{true, false} {
		var j journal
		c := headless.New(nil).Capabilities()
		c.Popups = native
		w := openWith(t, c, func(ctx Context) Node {
			return ColumnWithProps(StackProps{Grow: 1},
				BoxWithProps(BoxProps{Style: Style{Height: Px(20)}}, Text("anchor"), Popup(PopupProps{OnDismiss: func() { j.add("dismissed") }},
					BoxWithProps(BoxProps{Style: square(60), Drag: Drag("x")}, Text("source")),
					BoxWithProps(BoxProps{Style: square(60), Drop: Drop(func(string, *DropEvent) { j.add("popup") })}, Text("inner")))),
				BoxWithProps(BoxProps{Style: Style{Grow: 1}, Drop: Drop(func(s string, e *DropEvent) { j.add("window:%v,%v", e.WindowX, e.WindowY) })}))
		})
		from, dy := w.Window, 20.0
		if native {
			from, dy = w.Windows[0], 0
		}
		from.Drag(10, dy+10, 200, dy+200)
		j.take(t, fmt.Sprintf("native %v: to the window", native), "window:200,220")
		from.Drag(10, dy+10, 10, dy+100)
		j.take(t, fmt.Sprintf("native %v: within the popup", native), "popup")
	}
}
