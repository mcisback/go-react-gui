package ui

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/internal/stylecompiler"
	"github.com/mcisback/go-react-gui/themes"
)

func css(t testing.TB, src string) *Stylesheet {
	t.Helper()
	s, err := stylecompiler.Compile("test.scss", []byte(src), stylecompiler.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func styled(t testing.TB, src string, app func(Context) Node) *window {
	return openThemed(t, headless.New(nil).Capabilities(), NewTheme("test", css(t, src)), app)
}

// fill returns the color of the n-th filled rectangle.
func (w *window) fill(n int) Color {
	w.t.Helper()
	f := w.Commands(backend.KindFill)
	if n >= len(f) {
		w.t.Fatalf("there are only %d filled rectangles", len(f))
	}
	return f[n].Color
}

func TestIDsClassesAndNames(t *testing.T) {
	w := styled(t, `
		button { width: 10px; height: 10px; background-color: #010000 }
		.danger-button { background-color: #020000 }
		#login { background-color: #030000 }
		column > box { height: 10px; background-color: #040000 }
		text { color: #050000 }
		.big { font-size: 30px }
		LoginForm { padding: 7px }
	`, func(ctx Context) Node {
		return Column(
			ButtonWithProps(ButtonProps{}), ButtonWithProps(ButtonProps{CSSClasses: []string{"danger-button"}}), ButtonWithProps(ButtonProps{ID: "login"}),
			Box(), BoxWithProps(BoxProps{Style: Style{Background: RGB(9, 0, 0)}}),
			Scoped(ScopeProps{Name: "LoginForm"}, Box(TextWithProps(TextProps{CSSClasses: []string{"big"}}, "hi"))))
	})
	for i, want := range []uint8{1, 2, 3, 4, 9, 4} {
		if got := w.fill(i).R; got != want {
			t.Errorf("rectangle %d has the color %d, want %d", i, got, want)
		}
	}
	text := w.Commands(backend.KindText)[0]
	if text.Color.R != 5 || w.Find("hi").H < 30 || w.Find("hi").X != 7 {
		t.Errorf("text: %+v", text)
	}
}

func TestHoverRestylesOnlyWhatDependsOnIt(t *testing.T) {
	evaluations := 0
	w := styled(t, `
		button { padding: 5px; background-color: #010000 }
		button:hover { background-color: #020000 }
		.list:hover .marked { opacity: 0.5 }
		checkbox::part(indicator) { width: 10px; height: 10px }
		checkbox:hover::part(indicator) { background-color: #ff0000 }
	`, func(ctx Context) Node {
		evaluations++
		var rows []Node
		for i := range 200 {
			rows = append(rows, Row(Text(fmt.Sprint("row ", i))))
		}
		return Column(
			Button("A", nil), Button("B", nil), Checkbox(CheckProps{Label: "C"}),
			ColumnWithProps(StackProps{CSSClasses: []string{"list"}, Style: Style{Height: Px(20)}}, TextWithProps(TextProps{CSSClasses: []string{"marked"}}, "M")),
			Fragment(rows...))
	})
	step := func(name string, most int, fn func()) {
		t.Helper()
		before := w.view.Restyled()
		fn()
		if n := w.view.Restyled() - before; n > most {
			t.Errorf("%s: %d styles were computed, want at most %d", name, n, most)
		}
	}
	step("nothing", 0, func() { w.Frame() })
	step("enter a button", 1, func() { w.moveTo("A") })
	if w.fill(0).R != 2 {
		t.Error("no hover color")
	}
	step("move within it", 0, func() { w.Move(w.Find("A").X+3, w.Find("A").Y+3) })
	step("to another button", 2, func() { w.moveTo("B") })
	step("to a checkbox with parts", 7, func() { w.moveTo("C") })
	if w.fill(2).R != 255 {
		t.Error("the part does not see the state of the checkbox")
	}
	step("to a list", 8, func() { w.moveTo("M") })
	if a := w.Commands(backend.KindText)[3].Color.A; a != 128 {
		t.Errorf("alpha of the marked text: %d", a)
	}
	step("to a row without rules", 3, func() { w.moveTo("row 3") })
	if evaluations != 1 {
		t.Errorf("%d evaluations", evaluations)
	}
}

func TestResponsiveLayout(t *testing.T) {
	w := styled(t, `
		.dashboard { flex-direction: row }
		@media (max-width: 300px) { .dashboard { flex-direction: column } .side { display: none } }
	`, func(ctx Context) Node {
		return BoxWithProps(BoxProps{CSSClasses: []string{"dashboard"}},
			BoxWithProps(BoxProps{CSSClasses: []string{"side"}, Focusable: true}, Text("side")), Text("a"), Text("b"))
	})
	if a, b := w.Find("a"), w.Find("b"); a.Y != b.Y || a.X >= b.X {
		t.Errorf("wide: %v, %v", a, b)
	}
	before := w.view.Restyled()
	w.SetSize(350, 300)
	w.Frame()
	if n := w.view.Restyled() - before; n != 0 {
		t.Errorf("a size without a breakpoint computed %d styles", n)
	}
	w.SetSize(300, 300)
	w.Frame()
	if a, b := w.Find("a"), w.Find("b"); a.X != b.X || a.Y >= b.Y || a.X != 0 {
		t.Errorf("narrow: %v, %v", a, b)
	}
	if w.Text() != "a|b" {
		t.Errorf("hidden elements are shown: %q", w.Text())
	}
	w.SetSize(400, 300)
	w.expect("side|a|b")
}

func TestThemeSwitchKeepsState(t *testing.T) {
	mounted := 0
	theme := NewTheme("test", css(t, `
		:root { --bg: #ffffff } @media (prefers-color-scheme: dark) { :root { --bg: #000000 } }
		window { background-color: var(--bg) }
		button { padding: 5px } button:focus-visible { outline: 2px solid red }
	`))
	counter := func(ctx Context) Node {
		n := UseState(ctx, "n", 0)
		UseEffect(ctx, "m", func() func() { mounted++; return nil }, Once())
		dark := UseTheme(ctx).Dark
		return column(Button("Add", func() { n.Set(n.Get() + 1) }), Text(fmt.Sprint(n.Get(), " ", dark)))
	}
	w := openThemed(t, headless.New(nil).Capabilities(), theme, func(ctx Context) Node { return Component(counter) })
	w.Press(KeyTab, 0)
	w.Press(KeyEnter, 0)
	w.expect("Add|1 false")
	theme.SetMode(ThemeDark)
	if !w.Woken() {
		t.Error("the change does not wake the window")
	}
	w.expect("Add|1 true")
	if w.fill(0) != RGB(0, 0, 0) || len(w.Commands(backend.KindStroke)) != 1 {
		t.Errorf("background %v, outlines %d", w.fill(0), len(w.Commands(backend.KindStroke)))
	}
	w.Press(KeyEnter, 0)
	w.expect("Add|2 true")

	theme.SetMode(ThemeSystem)
	w.expect("Add|2 false")
	w.Appearance = backend.AppearanceDark
	w.Frame()
	w.expect("Add|2 true")
	if mounted != 1 {
		t.Errorf("mounted %d times", mounted)
	}
}

func TestTransition(t *testing.T) {
	evaluations := 0
	w := styled(t, `
		box { height: 20px; background-color: #000000; transition: background-color 100ms linear, transform 200ms linear 50ms }
		box:hover { background-color: #c80000; transform: translateX(10px) }
	`, func(ctx Context) Node { evaluations++; return Box() })
	if w.Woken() {
		t.Error("frames are requested although nothing moves")
	}
	w.Move(5, 5)
	red := func(want uint8) {
		t.Helper()
		if got := int(w.fill(0).R); got < int(want)-1 || got > int(want)+1 {
			t.Errorf("red is %d, want %d", got, want)
		}
	}
	red(1)
	if !w.Woken() {
		t.Error("no frame is requested for the transition")
	}
	restyled := w.view.Restyled()
	w.Advance(50 * time.Millisecond)
	red(100)
	w.Advance(25 * time.Millisecond)
	red(150)
	if x := w.Commands(backend.KindTransform)[0].Matrix.X; x < 1.2 || x > 1.3 {
		t.Errorf("moved by %v after a delay", x)
	}
	if w.view.Restyled() != restyled || evaluations != 1 {
		t.Errorf("%d styles and %d evaluations during the transition", w.view.Restyled()-restyled, evaluations)
	}
	// Interrupted, it returns from where it is.
	w.Move(5, 200)
	red(150)
	w.Advance(50 * time.Millisecond)
	red(75)
	w.Advance(time.Second)
	red(0)
	w.Frame()
	if w.Woken() || w.Frame() {
		t.Error("frames are still requested after the end")
	}
}

func TestReducedMotion(t *testing.T) {
	theme := NewTheme("test", css(t, `
		box { height: 20px; background-color: #000000; transition: background-color 100ms; animation: x 1s forwards }
		box:hover { background-color: #c80000 }
		@keyframes x { to { opacity: 0.5 } }
	`)).SetReducedMotion(true)
	w := openThemed(t, headless.New(nil).Capabilities(), theme, func(ctx Context) Node { return Box() })
	w.Move(5, 5)
	if c := w.fill(0); c.R != 200 || c.A != 128 || w.Woken() {
		t.Errorf("color %v, woken %v", c, w.Woken())
	}
}

func TestKeyframes(t *testing.T) {
	w := styled(t, `
		box { height: 20px; background-color: #ffffff; animation: fade 100ms linear 2 alternate }
		.forever { animation: move 100ms linear infinite; background-color: transparent }
		.grow { height: 10px; background-color: transparent; animation: grow 100ms linear }
		@keyframes fade { from { opacity: 0 } 50% { opacity: 0.8 } to { opacity: 1 } }
		@keyframes move { to { transform: translateX(100px) } }
		@keyframes grow { from { height: 0px } to { height: 100px } }
	`, func(ctx Context) Node {
		return column(Box(), BoxWithProps(BoxProps{CSSClasses: []string{"grow"}}), Text("below"), BoxWithProps(BoxProps{CSSClasses: []string{"forever"}}, Text("x")))
	})
	alpha := func(at time.Duration, want int) {
		t.Helper()
		w.Time = time.Unix(1_000_000, 0).Add(at)
		w.Frame()
		got := 0
		if f := w.Commands(backend.KindFill); len(f) > 0 {
			got = int(f[0].Color.A)
		}
		if got < want-2 || got > want+2 {
			t.Errorf("after %v alpha is %d, want %d", at, got, want)
		}
	}
	alpha(0, 0)
	alpha(25*time.Millisecond, 102)
	alpha(75*time.Millisecond, 230)
	alpha(150*time.Millisecond, 204) // back again
	if y := w.Find("below").Y; y > 33 {
		t.Errorf("the layout did not return: %v", y)
	}
	alpha(250*time.Millisecond, 255) // over
	m := w.Commands(backend.KindTransform)[0].Matrix
	if m.X < 49 || m.X > 51 || !w.Woken() {
		t.Errorf("the endless animation is at %v", m.X)
	}
	w.Time = time.Unix(1_000_000, 0)
}

func TestLayoutAnimation(t *testing.T) {
	w := styled(t, `box { height: 10px; transition: height 100ms linear } box:hover { height: 110px }`,
		func(ctx Context) Node { return column(Box(), Text("below")) })
	y := w.Find("below").Y
	w.Move(5, 5)
	w.Advance(50 * time.Millisecond)
	if got := w.Find("below").Y - y; got < 49 || got > 51 {
		t.Errorf("moved by %v", got)
	}
}

func TestTransformedHitTesting(t *testing.T) {
	var at PointerEvent
	w := styled(t, `box { width: 20px; height: 20px; transform: translateX(100px) scale(2) }`, func(ctx Context) Node {
		return BoxWithProps(BoxProps{Style: Style{AlignSelf: AlignStart}, OnClick: func(e *PointerEvent) { at = *e }})
	})
	w.ClickAt(5, 5)
	if at.WindowX != 0 {
		t.Error("clicked at the original place")
	}
	w.ClickAt(95, 10) // covers 90 to 130
	if at.X != 2.5 || at.Y != 10 {
		t.Errorf("local position %v, %v", at.X, at.Y)
	}
}

func TestLayersAreUsedOnlyWhenNeeded(t *testing.T) {
	src := `
		box { height: 20px; background-color: #ff0000 }
		.faded { opacity: 0.5 } .group { opacity: 0.5; isolation: isolate } .blur { filter: blur(4px) }
		.glass { backdrop-filter: blur(8px); background-color: rgba(255,255,255,.2); border-radius: 5px }
	`
	app := func(ctx Context) Node {
		return column(BoxWithProps(BoxProps{CSSClasses: []string{"faded"}}), BoxWithProps(BoxProps{CSSClasses: []string{"group"}}, Text("x")),
			BoxWithProps(BoxProps{CSSClasses: []string{"blur"}}), BoxWithProps(BoxProps{CSSClasses: []string{"glass"}}))
	}
	w := styled(t, src, app)
	layers := w.Commands(backend.KindLayer)
	if len(layers) != 2 || layers[0].Color.A != 128 || layers[1].Width != 4 || layers[1].Rect.H != 20+4*3+12 && layers[1].Rect.H <= 20 {
		t.Errorf("layers: %+v", layers)
	}
	if b := w.Commands(backend.KindBackdrop); len(b) != 1 || b[0].Radius != 5 || b[0].Width != 8 {
		t.Errorf("backdrop: %+v", b)
	}
	if w.fill(0).A != 128 {
		t.Error("simple opacity is not part of the color")
	}
	// Without the capability everything is drawn, only without the effects.
	w = openThemed(t, backend.Capabilities{}, NewTheme("t", css(t, src)), app)
	if len(w.Commands(backend.KindLayer))+len(w.Commands(backend.KindBackdrop)) != 0 || w.fill(1).A != 128 || w.fill(3).A != 51 {
		t.Error("the fallback is wrong")
	}
}

func TestGlass(t *testing.T) {
	src := `
		box { height: 20px; border: 1px solid #000000; box-shadow: 0 2px 8px rgba(0, 0, 0, 0.5) }
		.glass { backdrop-filter: blur(8px) refract(12px); background-color: rgba(255,255,255,.2); border-image: linear-gradient(#ffffff, #000000) }
		.glass:not(.plain) { opacity: 0.5 }
		.solid { background-color: #ffffff }
		.plain { backdrop-filter: none; border-image: none; box-shadow: none }
	`
	w := styled(t, src, func(ctx Context) Node {
		return column(BoxWithProps(BoxProps{CSSClasses: []string{"glass"}}), BoxWithProps(BoxProps{CSSClasses: []string{"solid"}}),
			BoxWithProps(BoxProps{CSSClasses: []string{"glass", "plain"}}),
			BoxWithProps(BoxProps{CSSClasses: []string{"glass", "plain"}, Style: Style{BorderColor: Hex("#ff0000")}}))
	})
	if b := w.Commands(backend.KindBackdrop); len(b) != 1 || b[0].Width != 8 || b[0].Bend != 12 || b[0].Color.A != 128 {
		t.Errorf("backdrop: %+v", b)
	}
	if s := w.Commands(backend.KindStroke); len(s) != 4 || s[0].Gradient == nil || s[1].Gradient != nil || s[2].Gradient != nil || s[3].Color.R != 255 {
		t.Errorf("borders: %+v", s)
	}
	// Its own shadow is not behind the glass.
	first := slices.IndexFunc(w.Output.Commands, func(c backend.Command) bool { return c.Kind == backend.KindBackdrop || c.Kind == backend.KindShadow })
	if first < 0 || w.Output.Commands[first].Kind != backend.KindBackdrop {
		t.Error("the shadow of the glass is drawn before what is behind it was blurred")
	}
	// Only the shadow of the translucent element needs a hole.
	if h, s := w.Commands(backend.KindHole), w.Commands(backend.KindShadow); len(h) != 1 || h[0].Rect.H != 20 || len(s) != 2 {
		t.Errorf("holes %+v, shadows %+v", h, s)
	}
}

func TestScopedComponent(t *testing.T) {
	sheet := css(t, `:host { background-color: #00ff00; &:hover { background-color: #00c800 } } button { gap: 1px } .icon { width: 4px; height: 4px; background-color: #0000ff }`)
	login := func(ctx Context) Node {
		return Scoped(ScopeProps{Name: "LoginButton", Styles: sheet, ID: "it"},
			ButtonWithProps(ButtonProps{Text: "Login"}, BoxWithProps(BoxProps{CSSClasses: []string{"icon"}})))
	}
	theme := NewTheme("test", css(t, `button { padding: 5px; background-color: #ff0000; color: #ffffff } .icon { height: 9px }`))
	w := openThemed(t, headless.New(nil).Capabilities(), theme, func(ctx Context) Node {
		return column(Component(login), Component(login), Button("Other", nil), BoxWithProps(BoxProps{CSSClasses: []string{"icon"}}))
	})
	if f := w.Commands(backend.KindFill); len(f) != 5 || f[0].Color != RGB(0, 255, 0) || f[1].Color != RGB(0, 0, 255) || f[1].Rect.H != 4 || f[4].Color != RGB(255, 0, 0) {
		t.Errorf("%+v", f)
	}
	w.moveTo("Login")
	if w.fill(0) != RGB(0, 200, 0) || w.fill(2) != RGB(0, 255, 0) {
		t.Error("the instances do not have a state of their own")
	}
	theme.OverrideComponent("LoginButton", css(t, `:host { background-color: #123456 }`))
	w.Move(-1, -1)
	if w.fill(0) != RGB(0x12, 0x34, 0x56) || w.fill(4) != RGB(255, 0, 0) {
		t.Errorf("after the override: %v, %v", w.fill(0), w.fill(4))
	}
}

func TestControls(t *testing.T) {
	var log []string
	w := open(t, func(ctx Context) Node {
		checked, on, size := UseState(ctx, "c", false), UseState(ctx, "s", true), UseState(ctx, "r", "M")
		set := func(name string, s State[bool]) func(bool) {
			return func(v bool) { s.Set(v); log = append(log, fmt.Sprint(name, v)) }
		}
		radio := func(v string) Node {
			return Radio(RadioProps{Label: v, Checked: size.Get() == v, OnSelect: func() { size.Set(v); log = append(log, v) }})
		}
		return column(Checkbox(CheckProps{Label: "Check", Checked: checked.Get(), OnChange: set("check ", checked)}),
			Switch(CheckProps{Label: "Switch", Checked: on.Get(), OnChange: set("switch ", on)}), radio("M"), radio("L"),
			Checkbox(CheckProps{Label: "Off", Disabled: true, OnChange: func(bool) { t.Error("disabled") }}))
	})
	fills := len(w.Commands(backend.KindFill))
	w.Click("Check")
	w.Advance(time.Second)
	if got := len(w.Commands(backend.KindFill)) - fills; got != 3 { // the box and two lines of the mark
		t.Errorf("checking adds %d shapes", got)
	}
	w.Click("Check")
	w.Click("Switch")
	w.Click("M")
	w.Click("L")
	w.Click("Off")
	w.Press(KeyTab, 0)
	w.Press(KeySpace, 0)
	if got := strings.Join(log, " "); got != "check true check false switch false L check true" {
		t.Errorf("log %q", got)
	}
}

func TestAllThemesWork(t *testing.T) {
	for _, x := range themes.All() {
		for _, mode := range []ThemeMode{ThemeLight, ThemeDark} {
			for _, density := range []string{"compact", "", "spacious"} {
				theme := x.New().SetMode(mode).SetDensity(density)
				w := openThemed(t, headless.New(nil).Capabilities(), theme, func(ctx Context) Node {
					return column(Button("Button", nil), Checkbox(CheckProps{Label: "Check", Checked: true}), Divider(),
						BoxWithProps(BoxProps{CSSClasses: []string{"card"}}, Text("Card"), Popup(PopupProps{CSSClasses: []string{"menu"}}, Text("Menu"))))
				})
				w.Press(KeyTab, 0)
				w.expect("Button|Check|Card")
				if len(w.Commands(backend.KindStroke)) == 0 {
					t.Errorf("%s: the focus is not visible", x.Name)
				}
			}
		}
	}
}

func BenchmarkHoverIn1000Buttons(b *testing.B) {
	w := open(b, func(ctx Context) Node {
		var rows []Node
		for i := range 1000 {
			rows = append(rows, Button(fmt.Sprint(i), nil))
		}
		return column(rows...)
	})
	b.ReportAllocs()
	for b.Loop() {
		w.Move(20, 10)
		w.Move(20, 60)
	}
}

func BenchmarkThemeSwitch1000Rows(b *testing.B) {
	theme := themes.Default()
	w := openThemed(b, headless.New(nil).Capabilities(), theme, func(ctx Context) Node {
		var rows []Node
		for i := range 1000 {
			rows = append(rows, Row(Text(fmt.Sprint(i)), Spacer(), Button("Select", nil)))
		}
		return column(rows...)
	})
	dark := false
	b.ReportAllocs()
	for b.Loop() {
		dark = !dark
		if dark {
			theme.SetMode(ThemeDark)
		} else {
			theme.SetMode(ThemeLight)
		}
		w.Frame()
	}
}

func BenchmarkAnimate100Elements(b *testing.B) {
	w := styled(b, `box { height: 2px; background-color: red; animation: m 1s linear infinite } @keyframes m { to { transform: translateX(50px); opacity: 0.2 } }`,
		func(ctx Context) Node {
			var rows []Node
			for range 100 {
				rows = append(rows, Box())
			}
			return column(rows...)
		})
	b.ReportAllocs()
	for b.Loop() {
		w.Advance(time.Millisecond)
	}
}

// Extreme sizes come from animations, from mistakes, and from typing into the inspector. They do not have to look good, but
// they must neither end the application nor use up the memory.
func TestExtremeSizes(t *testing.T) {
	for _, css := range []string{
		"transform: scale(1e30)", "transform: scale(1e30) rotate(1e30deg)", "transform: scale(100000)", "transform: scale(0)", "font-size: 1e30px", "font-size: 5000px", "font-size: 0px",
		"filter: blur(1e38px)", "backdrop-filter: blur(1e38px) refract(1e38px)", "box-shadow: 0 0 1e38px red", "border: 1e38px solid red", "border-radius: 1e38px", "width: 1e38px; height: 1e38px",
	} {
		w := styled(t, "box { "+css+" }", func(ctx Context) Node {
			return column(BoxWithProps(BoxProps{Style: Style{Background: Hex("#ffffff")}}, Text("Some text"), Icon(IconProps{Icon: icons.Check, Size: 16}), Icon(IconProps{Icon: icons.Search, Size: 16})))
		})
		points := 0
		for _, c := range w.Output.Commands {
			if c.Mesh != nil {
				points += len(c.Mesh.Vertices)
			}
		}
		if points > 100_000 {
			t.Errorf("%s: %d points", css, points)
		}
	}
}
