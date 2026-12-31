package ui

import (
	"fmt"
	"image"
	"strings"
	"testing"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/geom"
)

var (
	down = backend.Event{Kind: backend.EventPointerButton, Down: true}
	up   = backend.Event{Kind: backend.EventPointerButton}
)

// tile is a fixed-size box that logs its pointer events.
func tile(name string, log *[]string, s Style, children ...Node) Node {
	add := func(kind string) func(*PointerEvent) {
		return func(e *PointerEvent) { *log = append(*log, fmt.Sprintf("%s:%s", name, kind)) }
	}
	return BoxWithProps(BoxProps{
		Style: s, OnClick: add("click"), OnPointerDown: add("down"), OnPointerUp: add("up"),
		OnPointerEnter: add("enter"), OnPointerLeave: add("leave"),
	}, children...)
}

func (w *window) at(x, y float64, events ...backend.Event) {
	w.Frame(append([]backend.Event{{Kind: backend.EventPointerMove, X: x, Y: y}}, events...)...)
}

func TestPropagationAndCapture(t *testing.T) {
	var log []string
	w := open(t, func(ctx Context) Node {
		return tile("outer", &log, Style{Height: Px(100)},
			tile("inner", &log, Style{Height: Px(50)}))
	})
	check := func(step, want string) {
		t.Helper()
		if got := strings.Join(log, " "); got != want {
			t.Errorf("%s:\n got %q\nwant %q", step, got, want)
		}
		log = nil
	}
	w.at(10, 10)
	check("enter from outside in", "outer:enter inner:enter")
	w.at(10, 10, down)
	check("down", "inner:down outer:down")
	w.at(10, 70)
	check("leave the inner box only", "inner:leave")
	w.at(10, 70, up)
	check("release elsewhere", "inner:up outer:up outer:click")
	w.at(10, 200, down, up)
	check("outside", "outer:leave")
}

func TestLocalCoordinatesAndStopPropagation(t *testing.T) {
	var got PointerEvent
	outer := 0
	w := open(t, func(ctx Context) Node {
		return BoxWithProps(BoxProps{Style: Style{Padding: Insets(20)}, OnClick: func(*PointerEvent) { outer++ }},
			BoxWithProps(BoxProps{Style: Style{Height: Px(50)}, OnClick: func(e *PointerEvent) { got = *e; e.StopPropagation() }}))
	})
	w.at(25, 27, down, up)
	if got.X != 5 || got.Y != 7 || got.WindowX != 25 || got.WindowY != 27 {
		t.Errorf("event: %+v", got)
	}
	if outer != 0 {
		t.Error("event was propagated")
	}
}

func TestDisabledSwallowsInput(t *testing.T) {
	clicks := 0
	var disabled State[bool]
	w := open(t, func(ctx Context) Node {
		disabled = UseState(ctx, "disabled", false)
		return BoxWithProps(BoxProps{OnClick: func(*PointerEvent) { clicks += 100 }},
			BoxWithProps(BoxProps{Disabled: disabled.Get()},
				Button("Go", func() { clicks++; disabled.Set(true) })))
	})
	w.Click("Go")
	w.Frame(down, up) // without moving
	w.Click("Go")
	if clicks != 1 {
		t.Errorf("clicks: %d", clicks)
	}
	disabled.Set(false)
	w.Click("Go")
	if clicks != 2 {
		t.Errorf("clicks after enabling: %d", clicks)
	}
}

func TestTargetRemovedWhilePressed(t *testing.T) {
	var gone State[bool]
	w := open(t, func(ctx Context) Node {
		gone = UseState(ctx, "gone", false)
		if gone.Get() {
			return nil
		}
		return Button("Go", func() { t.Error("removed button was clicked") })
	})
	w.moveTo("Go")
	w.Button(true)
	gone.Set(true)
	w.Button(false)
}

func TestHoverRepaintsWithoutEvaluation(t *testing.T) {
	red, green, blue := RGB(255, 0, 0), RGB(0, 255, 0), RGB(0, 0, 255)
	evals := 0
	w := open(t, func(ctx Context) Node {
		evals++
		return BoxWithProps(BoxProps{
			Style: Style{Height: Px(50), Background: red},
			Hover: StateStyle{Background: green}, Active: StateStyle{Background: blue},
		})
	})
	check := func(step string, want Color) {
		t.Helper()
		if got := w.Commands(backend.KindFill)[1].Color; got != want {
			t.Errorf("%s: %v, want %v", step, got, want)
		}
	}
	check("rest", red)
	w.at(5, 5)
	check("hover", green)
	w.at(5, 5, down)
	check("pressed", blue)
	w.at(5, 100)
	check("dragged off", red)
	w.at(5, 5)
	check("dragged back", blue)
	w.at(5, 5, up)
	check("released", green)
	if evals != 1 {
		t.Errorf("%d evaluations", evals)
	}
}

func TestClipping(t *testing.T) {
	clicks := 0
	w := open(t, func(ctx Context) Node {
		return BoxWithProps(BoxProps{Style: Style{Height: Px(20), Clip: true}},
			BoxWithProps(BoxProps{Style: Style{Height: Px(15)}}),
			BoxWithProps(BoxProps{Style: Style{Height: Px(100), Background: RGB(1, 1, 1)}, OnClick: func(*PointerEvent) { clicks++ }}),
			BoxWithProps(BoxProps{Style: Style{Height: Px(10), Background: RGB(2, 2, 2)}}))
	})
	if n := len(w.Commands(backend.KindFill)); n != 2 { // window and the partly visible box
		t.Errorf("%d fills; hidden boxes were not culled", n)
	}
	w.at(5, 50, down, up)
	if clicks != 0 {
		t.Error("clicked an invisible part")
	}
	w.at(5, 17, down, up)
	if clicks != 1 {
		t.Error("could not click the visible part")
	}
}

func TestTextColorAndTheme(t *testing.T) {
	red := RGB(255, 0, 0)
	var dark State[bool]
	light, night := LightTheme(), DarkTheme()
	w := open(t, func(ctx Context) Node {
		dark = UseState(ctx, "dark", false)
		th := light
		if dark.Get() {
			th = night
		}
		return ThemeProvider(th,
			Text("themed"),
			BoxWithProps(BoxProps{Style: Style{TextColor: red, Opacity: 0.5}}, Text("inherited"),
				StyledText(TextStyle{Color: RGB(1, 2, 3)}, "own")))
	})
	color := func(s string) Color {
		for _, c := range w.Output.Commands {
			if c.Text == s {
				return c.Color
			}
		}
		return Color{}
	}
	if color("themed") != tokensOf(light).Colors.Text || color("inherited") != red.WithAlpha(0.5) ||
		color("own") != RGB(1, 2, 3).WithAlpha(0.5) {
		t.Error("wrong colors:", color("themed"), color("inherited"), color("own"))
	}
	dark.Set(true)
	w.Frame()
	if color("themed") != tokensOf(night).Colors.Text {
		t.Error("theme change did not reach the text")
	}
}

func TestImageKeepsAspectRatio(t *testing.T) {
	bmp := NewBitmap(image.NewRGBA(image.Rect(0, 0, 40, 20)))
	w := open(t, func(ctx Context) Node {
		return column(Image(bmp, ImageProps{}), Image(bmp, ImageProps{Width: Px(100)}), Image(nil, ImageProps{}))
	})
	var rects []geom.Rect
	for _, c := range w.Output.Commands {
		if c.Kind == backend.KindImage {
			rects = append(rects, c.Rect)
		}
	}
	if len(rects) != 2 || rects[0] != (geom.Rect{W: 40, H: 20}) || rects[1] != (geom.Rect{Y: 20, W: 100, H: 50}) {
		t.Errorf("images at %v", rects)
	}
}

func TestResize(t *testing.T) {
	w := open(t, func(ctx Context) Node {
		return ColumnWithProps(StackProps{Grow: 1, Align: AlignEnd, Justify: JustifyEnd}, Text("corner"))
	})
	before := w.Find("corner")
	w.SetSize(500, 330)
	if !w.Frame() {
		t.Error("no redraw after a resize")
	}
	if after := w.Find("corner"); after.X != before.X+100 || after.Y != before.Y+30 {
		t.Errorf("moved from %v to %v", before, after)
	}
}

func TestHex(t *testing.T) {
	for s, want := range map[string]Color{
		"#123": RGB(0x11, 0x22, 0x33), "#18181B": RGB(0x18, 0x18, 0x1b), "#01020304": RGBA(1, 2, 3, 4),
	} {
		if c, err := ParseHex(s); err != nil || c != want {
			t.Errorf("ParseHex(%q) = %v, %v", s, c, err)
		}
	}
	for _, s := range []string{"", "#", "#12", "#GGGGGG", "#1234567", "#123456789", "+12345"} {
		if _, err := ParseHex(s); err == nil {
			t.Errorf("ParseHex(%q) succeeded", s)
		}
	}
}
